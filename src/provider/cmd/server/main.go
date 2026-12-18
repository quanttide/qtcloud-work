// qtcloud-work provider：量潮知识工作云服务端（工作区 API）。
//
// 存储驱动：
//   - file（默认）：QTCLOUD_WORK_STORE_PATH 指定本地目录
//   - oss：QTCLOUD_WORK_STORE_PATH 指定桶名，凭据走 QTCLOUD_WORK_OSS_*
//
// 工作区对象键：workspaces/<工作区>.json 与
// workspaces/<工作区>/categories/<类别>/artifacts/<产物>。
//
// 工作区接口须带 X-Qtcloud-Work-Token 头，令牌来自 QTCLOUD_WORK_TOKEN；
// 未配置令牌时不挂载工作区路由（失败关闭）。
package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/quanttide/qtcloud-work-provider/internal/store"
	"github.com/quanttide/qtcloud-work-provider/internal/workspace"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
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
	token := os.Getenv("QTCLOUD_WORK_TOKEN")
	if token != "" {
		workspace.NewHandler(st, token).Register(mux)
	} else {
		log.Printf("qtcloud-work-provider: QTCLOUD_WORK_TOKEN 未配置，工作区接口未启用")
	}

	log.Printf("qtcloud-work-provider starting on %s (store driver=%s path=%s)", addr, driver, path)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
