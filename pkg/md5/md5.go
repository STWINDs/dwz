package md5

import (
	"crypto/md5"
	"encoding/hex"
)

func Sum(data []byte) string {
	h := md5.New()
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil)) // 将md5值转换为32位16进制字符串
}
