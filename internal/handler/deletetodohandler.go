// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"todo/internal/logic"
	"todo/internal/response"
	"todo/internal/svc"
	"todo/internal/types"
)

// Delete todo
func DeleteTodoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DeleteTodoReq
		if err := httpx.Parse(r, &req); err != nil {
			response.ParseFail(r.Context(), w, err)
			return
		}
		l := logic.NewDeleteTodoLogic(r.Context(), svcCtx)
		err := l.DeleteTodo(&req)
		if err != nil {
			response.Fail(r.Context(), w, err)
			return
		}
		response.Ok(r.Context(), w, nil)
	}
}
