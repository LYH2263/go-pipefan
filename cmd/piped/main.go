package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"example.com/pipefan"
	"example.com/pipefan/internal/api"
)

func main() {
	addr := flag.String("addr", ":8098", "HTTP 监听地址")
	web := flag.String("web", "web", "静态管理页目录")
	persist := flag.String("persist", "", "管线定义 JSON 路径（可选）")
	name := flag.String("name", "piped", "管线名称")
	flag.Parse()

	opts := []pipefan.Option{
		pipefan.WithName(*name),
		pipefan.WithFailPolicy(pipefan.FailFast),
	}
	if *persist != "" {
		opts = append(opts, pipefan.WithPersistPath(*persist))
	}

	p := pipefan.New(opts...)
	defer p.Close()

	if err := p.RegisterMemorySink("mem"); err != nil {
		log.Fatal(err)
	}
	_ = p.AddFilter("status_ok", "status", "ok")
	_ = p.AddMap("copy_id", "id", "id_copy")

	if *persist != "" {
		if err := p.LoadPersist(); err != nil {
			log.Printf("load persist: %v", err)
		}
	}

	webDir := *web
	if !filepath.IsAbs(webDir) {
		if abs, err := filepath.Abs(webDir); err == nil {
			webDir = abs
		}
	}

	srv := api.New(p, api.Options{WebDir: webDir, AllowCORS: true})
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("piped 监听 %s", *addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch
	_ = httpSrv.Close()
}
