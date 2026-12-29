// qtcloud-work provider：量潮知识工作云服务端（工作区 API 与工作区对话）。
//
// 存储驱动：
//   - file（默认）：QTCLOUD_WORK_STORE_PATH 指定本地目录
//   - oss：QTCLOUD_WORK_STORE_PATH 指定桶名，凭据走 QTCLOUD_WORK_OSS_*
//
// 工作区对象键：workspaces/<工作区>.json 与
// workspaces/<工作区>/categories/<类别>/artifacts/<产物>；
// 对话对象键：chat/<对话>.json 与 chat/<对话>/messages/<消息>.json；
// 对话会话状态键：assistant/sessions/<会话>.json；
// 表单定义键：forms/<表单ID>.json；表格键：tables/<表单ID>/{meta.json,index.json,records/<记录ID>.json}；
// 附件键：attachments/<表单ID>/<附件ID>/{meta.json,content}。
//
// 工作区、表单、assistant 与 chat 接口须带 Authorization: Bearer <qtcloud-auth 服务 JWT>，
// 校验配置见 internal/auth（QTCLOUD_WORK_AUTH_*）；QTCLOUD_WORK_TOKEN 是过渡期的静态令牌。
// 两套凭据都未配置时不挂载管理路由（失败关闭）；公开填写接口 /public/forms/*
// 挂鉴权中间件之外，以填写令牌作为访问凭据，始终挂载。assistant 与 chat 接口需要
// QTCLOUD_PI_BASE_URL 指向 qtcloud-pi，未配置时只挂载工作区、表单与公开填写接口。
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/assistant"
	"github.com/quanttide/qtcloud-work-provider/internal/auth"
	"github.com/quanttide/qtcloud-work-provider/internal/form"
	"github.com/quanttide/qtcloud-work-provider/internal/pi"
	"github.com/quanttide/qtcloud-work-provider/internal/public"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
	"github.com/quanttide/qtcloud-work-provider/internal/table"
	"github.com/quanttide/qtcloud-work-provider/internal/workspace"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	seconds, err := strconv.Atoi(v)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}

func main() {
	addr := env("LISTEN_ADDR", ":8080")
	driver := env("QTCLOUD_WORK_STORE_DRIVER", "file")
	path := os.Getenv("QTCLOUD_WORK_STORE_PATH")
	if path == "" && strings.EqualFold(driver, "file") {
		path = "data"
	}
	st, err := store.New(store.Config{
		Driver:          driver,
		Path:            path,
		Endpoint:        env("QTCLOUD_WORK_OSS_ENDPOINT", "oss-cn-hangzhou.aliyuncs.com"),
		AccessKeyID:     os.Getenv("QTCLOUD_WORK_OSS_ACCESS_KEY_ID"),
		AccessKeySecret: os.Getenv("QTCLOUD_WORK_OSS_ACCESS_KEY_SECRET"),
	})
	if err != nil {
		log.Fatalf("store: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","driver":"` + driver + `"}` + "\n"))
	})
	authn, err := auth.New(auth.Config{
		JWKSURL:          os.Getenv("QTCLOUD_WORK_AUTH_JWKS_URL"),
		PublicKeyPEM:     os.Getenv("QTCLOUD_WORK_AUTH_PUBLIC_KEY"),
		PublicKeyPEMFile: os.Getenv("QTCLOUD_WORK_AUTH_PUBLIC_KEY_FILE"),
		ServiceIssuer:    os.Getenv("QTCLOUD_WORK_AUTH_ISSUER"),
		ServiceAudience:  os.Getenv("QTCLOUD_WORK_AUTH_AUDIENCE"),
		ServiceScope:     os.Getenv("QTCLOUD_WORK_AUTH_SCOPE"),
		LegacyToken:      os.Getenv("QTCLOUD_WORK_TOKEN"),
	})
	if err != nil {
		log.Fatalf("auth: %v", err)
	}
	tableHandler := table.NewHandler(st, authn)
	public.NewHandler(st, tableHandler).Register(mux)
	if authn != nil {
		workspace.NewHandler(st, authn).Register(mux)
		formsMux := http.NewServeMux()
		formHandler := form.NewHandler(st, authn, env("QTCLOUD_WORK_PUBLIC_BASE_URL", form.DefaultPublicBaseURL))
		formHandler.SetMetaSyncer(func(formID string, fields []form.Field, now string) error {
			return tableHandler.SyncMeta(formID, fields, now)
		})
		formHandler.RegisterRoutes(formsMux)
		tableHandler.RegisterRoutes(formsMux)
		mux.Handle("/forms", authn.Require(formsMux))
		mux.Handle("/forms/", authn.Require(formsMux))
		piClient := pi.NewClient(pi.Config{
			BaseURL:        env("QTCLOUD_PI_BASE_URL", ""),
			CreateTimeout:  envDuration("QTCLOUD_PI_CREATE_TIMEOUT_SECONDS", 180*time.Second),
			RequestTimeout: envDuration("QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS", 30*time.Second),
		})
		if piClient != nil {
			h := assistant.NewHandler(st, piClient, authn)
			h.Register(mux)
			h.RegisterChat(mux)
		} else {
			log.Printf("qtcloud-work-provider: QTCLOUD_PI_BASE_URL 未配置，assistant 与 chat 接口未启用")
		}
	} else {
		log.Printf("qtcloud-work-provider: 未配置 QTCLOUD_WORK_AUTH_* 或 QTCLOUD_WORK_TOKEN，工作区、表单、assistant 与 chat 管理接口未启用；公开填写接口已挂载")
	}

	log.Printf("qtcloud-work-provider starting on %s (store driver=%s path=%s)", addr, driver, path)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
