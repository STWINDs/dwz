package connect

import (
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

var client = &http.Client{
	Transport: &http.Transport{
		DisableKeepAlives: true,
	},
	Timeout: 3 * time.Second,
}

// Get判断Url是否能请求成功（返回200），能访问返回true，不能访问返回false
func Get(url string) bool {
	resp, err := client.Get(url)
	if err != nil {
		logx.Errorw("SHORTURL_pkg_connect_get failed", logx.Field("url", url), logx.Field("error", err))
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK // 即使是重定向（3xx），也认为是不可达的
}
