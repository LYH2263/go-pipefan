package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// ListenAndServe 启动 HTTP。
func ListenAndServe(addr string, h http.Handler) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return srv.ListenAndServe()
}

// ServeContext 可取消服务。
func ServeContext(ctx context.Context, addr string, h http.Handler) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		return ctx.Err()
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

// DefaultAddr 默认地址。
func DefaultAddr() string { return ":8098" }

// NormalizeAddr 校正。
func NormalizeAddr(addr string) string {
	if addr == "" {
		return DefaultAddr()
	}
	if _, err := net.ResolveTCPAddr("tcp", addr); err != nil {
		return fmt.Sprintf("invalid:%s", addr)
	}
	return addr
}
