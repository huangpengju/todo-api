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

// Update todo
func UpdateTodoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateTodoReq
		if err := httpx.Parse(r, &req); err != nil {
			// httpx.ErrorCtx(r.Context(), w, err)
			response.ParseFail(r.Context(), w, err)
			return
		}

		l := logic.NewUpdateTodoLogic(r.Context(), svcCtx)
		err := l.UpdateTodo(&req)
		if err != nil {
			// httpx.ErrorCtx(r.Context(), w, err)
			response.Fail(r.Context(), w, err)
			return
		}
		response.Ok(r.Context(), w, nil)
	}
}
