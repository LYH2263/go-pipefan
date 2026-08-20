package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"example.com/pipefan/internal/record"
)

// File 追加写 JSON Lines 文件 Sink。
type File struct {
	name string
	path string
	mu   sync.Mutex
}

// NewFile 构造；确保目录存在。
func NewFile(name, path string) (*File, error) {
	if path == "" {
		return nil, fmt.Errorf("sink: empty file path")
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	return &File{name: name, path: path}, nil
}

func (f *File) Name() string { return f.name }

// Write 打开文件、写入一行、关闭句柄（defer Close）。
func (f *File) Write(ctx context.Context, rec record.Record) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	fh, err := os.OpenFile(f.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("sink %s open: %w", f.name, err)
	}
	// 关键：必须 Close 文件句柄
	defer CloseHandle(fh)

	enc := json.NewEncoder(fh)
	if err := enc.Encode(fileLine{
		ID: rec.ID, Topic: rec.Topic, Payload: rec.Payload, Headers: rec.Headers,
		CreatedAt: rec.CreatedAt,
	}); err != nil {
		return fmt.Errorf("sink %s encode: %w", f.name, err)
	}
	return nil
}

// Close 无长期句柄。
func (f *File) Close() error { return nil }

// Path 路径。
func (f *File) Path() string { return f.path }

type fileLine struct {
	ID        string            `json:"id"`
	Topic     string            `json:"topic"`
	Payload   map[string]any    `json:"payload"`
	Headers   map[string]string `json:"headers,omitempty"`
	CreatedAt interface{}       `json:"created_at,omitempty"`
}
