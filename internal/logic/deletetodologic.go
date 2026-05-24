// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"todo/internal/errx"
	"todo/internal/svc"
	"todo/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteTodoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Delete todo
func NewDeleteTodoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteTodoLogic {
	return &DeleteTodoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteTodoLogic) DeleteTodo(req *types.DeleteTodoReq) error {
	// todo: add your logic here and delete this line
	if req.Id <= 0 {
		return errx.BadRequest("id 无效")
	}
	if !l.svcCtx.TodoStore.Delete(req.Id) {
		return errx.NotFound("代办不存在")
	}
	return nil
}
