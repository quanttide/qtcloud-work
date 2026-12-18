// qtcloud-work provider：量潮知识工作云服务端（工作区 API 起步）。
//
// 只依赖标准库与文件存储：QTCLOUD_WORK_PROVIDER_DATA 指定数据根目录，
// 工作区对象落在 workbenches/<工作台>/workspaces/<工作区>.json。
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/quanttide/qtcloud-work-provider/internal/store"
	"github.com/quanttide/qtcloud-work-provider/internal/workspace"
)

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	dataDir := os.Getenv("QTCLOUD_WORK_PROVIDER_DATA")
	if dataDir == "" {
		dataDir = "data"
	}

	st, err := store.NewFile(dataDir)
	if err != nil {
		log.Fatalf("store: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","driver":"file"}` + "\n"))
	})
	workspace.NewHandler(st).Register(mux)

	log.Printf("qtcloud-work-provider starting on %s (data=%s)", addr, dataDir)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
