package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

const maxBodyBytes = 1 << 20

// decodeJSON 读取并解析 JSON 请求体，限制体量以避免资源滥用。
func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	return decoder.Decode(dst)
}

// actorOf 从请求头读取操作者身份，缺省使用匿名身份。
func actorOf(r *http.Request) string {
	if actor := r.Header.Get("X-Actor"); actor != "" {
		return actor
	}
	return "anonymous"
}

// parseTimeValue 解析 RFC3339 时间字符串。
func parseTimeValue(value string) (time.Time, error) {
	return time.Parse(time.RFC3339, value)
}
