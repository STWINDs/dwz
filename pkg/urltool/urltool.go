package urltool

import (
	"errors"
	"net/url"
	"path"

	"github.com/zeromicro/go-zero/core/logx"
)

func GetBasePath(targeturl string) (string, error) {

	MyUrl, err := url.Parse(targeturl)
	if err != nil {
		logx.Errorw("url.Parse failed", logx.Field("long_url", targeturl), logx.Field("error", err))
		return "", errors.New("invalid long url")
	}
	basePath := path.Base(MyUrl.Path)

	return basePath, nil
}
