package persist

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// FileStore JSON 文件存储。
type FileStore struct {
	path string
}

// NewFileStore 构造。
func NewFileStore(path string) *FileStore {
	return &FileStore{path: path}
}

// Save 原子写：先写临时文件再 Rename。
func (f *FileStore) Save(snap Snapshot) error {
	if f.path == "" {
		return fmt.Errorf("persist: empty path")
	}
	dir := filepath.Dir(f.path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	data, err := Encode(snap)
	if err != nil {
		return err
	}
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, f.path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// Load 读取。
func (f *FileStore) Load() (Snapshot, error) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			return Snapshot{}, nil
		}
		return Snapshot{}, err
	}
	return Decode(data)
}

// Path 路径。
func (f *FileStore) Path() string { return f.path }

// Exists 是否存在。
func (f *FileStore) Exists() bool {
	_, err := os.Stat(f.path)
	return err == nil
}

var _ Store = (*FileStore)(nil)

// raw helper for tests
func dumpJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
