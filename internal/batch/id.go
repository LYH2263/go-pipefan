package batch

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"time"
)

// MakeID 生成批内记录 ID。
func MakeID(topic string, n int, now time.Time) string {
	h := sha1.New()
	_, _ = fmt.Fprintf(h, "%s|%d|%d", topic, n, now.UnixNano())
	return hex.EncodeToString(h.Sum(nil))[:16]
}
