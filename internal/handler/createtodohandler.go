// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package handler

import (
	"net/http"

	"todo/internal/logic"
	"todo/internal/response"
	"todo/internal/svc"
	"todo/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// Create todo
func CreateTodoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateTodoReq
		if err := httpx.Parse(r, &req); err != nil {
			response.ParseFail(r.Context(), w, err)
			return
		}

		l := logic.NewCreateTodoLogic(r.Context(), svcCtx)
		resp, err := l.CreateTodo(&req)
		// if err != nil {
		// 	httpx.ErrorCtx(r.Context(), w, err)
		// } else {
		// 	httpx.OkJsonCtx(r.Context(), w, resp)
		// }
		if err != nil {
			response.Fail(r.Context(), w, err)
			return
		}
		response.Ok(r.Context(), w, resp)
	}
}
