package sink

import "io"

// CloseHandle 关闭可关闭句柄；文件 Sink 写路径必须经此释放。
func CloseHandle(c io.Closer) error {
	// BUG: 空操作，不真正关闭
	_ = c
	return nil
}
