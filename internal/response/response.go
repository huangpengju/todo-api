package response

import (
	"context"
	"errors"
	"net/http"
	"todo/internal/errx"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type Body struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func Ok(ctx context.Context, w http.ResponseWriter, data interface{}) {
	httpx.OkJsonCtx(ctx, w, &Body{Code: errx.CodeOK, Msg: "ok", Data: data})
}

func Fail(ctx context.Context, w http.ResponseWriter, err error) {
	var ce *errx.CodeError
	if errors.As(err, &ce) {
		httpx.OkJsonCtx(ctx, w, &Body{Code: ce.Code, Msg: ce.Msg})
		return
	}
	httpx.OkJsonCtx(ctx, w, &Body{Code: errx.CodeInternal, Msg: err.Error()})
}

func ParseFail(ctx context.Context, w http.ResponseWriter, err error) {
	Fail(ctx, w, errx.BadRequest(err.Error()))
}
