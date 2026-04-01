// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"shorturl/internal/svc"
	"shorturl/internal/types"
	"shorturl/pkg/connect"
	"shorturl/pkg/md5"
	"shorturl/pkg/urltool"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ConvertLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConvertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConvertLogic {
	return &ConvertLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 转链
func (l *ConvertLogic) Convert(req *types.ConvertRequest) (resp *types.ConvertResponse, err error) {
	// 1. 校验长链接
	// 1.1 长链接是否为空
	// if req.LongURL == "" {}
	// 使用第三方库进行参数校验 "Validate"，在 handler 层进行参数校验，校验失败直接返回错误响应
	// 1.2 长链接是否能访问
	if ok := connect.Get(req.LongURL); !ok {
		logx.Error("long url is not accessible", logx.Field("long_url", req.LongURL))
		return nil, errors.New("long url is not accessible")
	}
	// 1.3 长链接是否已转链过
	// 1.3.1 计算长链接的md5值
	md5Value := md5.Sum([]byte(req.LongURL))

	// 1.3.2 根据md5值查询映射表，如果存在且未删除，直接返回对应的短链接
	u, err := l.svcCtx.ShortUrlModel.FindOneByMd5(l.ctx, sql.NullString{Valid: true, String: md5Value})
	if err != sqlx.ErrNotFound {
		if err == nil {
			logx.Infow("long url already converted", logx.Field("long_url", req.LongURL), logx.Field("short_url", u.Surl))
			return nil, fmt.Errorf("该链接已转链过了，短链接是：%s", u.Surl.String)
		}
		logx.Errorw("ShortUrlModel FindOneByMd5 failed", logx.Field("md5", md5Value), logx.Field("error", err))
		return nil, errors.New("internal error")
	}

	// 1.4 避免循环转链，输入的长链接不能是短链接
	// 输入的已经是完整的url了，解析用户输入的长链接，拿到用户输入的path部分，判断用户输入的path部分是否以短链接的前缀开头，如果是，则说明用户输入的长链接是一个短链接，不能转链
	basePath, err := urltool.GetBasePath(req.LongURL)
	if err != nil {
		logx.Errorw("urltool.GetBasePath failed", logx.Field("long_url", req.LongURL), logx.Field("error", err))
		return nil, errors.New("invalid long url")
	}
	u2, err := l.svcCtx.ShortUrlModel.FindOneBySurl(l.ctx, sql.NullString{Valid: true, String: basePath})
	if err != sqlx.ErrNotFound {
		if err == nil {
			logx.Infow("long url is a short url", logx.Field("long_url", req.LongURL), logx.Field("short_url", u2.Surl))
			return nil, errors.New("该链接已经是一个短链接，不能转链")
		}
		logx.Errorw("ShortUrlModel FindOneBySurl failed", logx.Field("surl", basePath), logx.Field("error", err))
		return nil, errors.New("internal error")
	}
	// 2. 取号
	// 3. 号码转链
	// 4. 存储映射关系
	// 5. 返回响应

	return
}
