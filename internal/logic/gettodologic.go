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

type GetTodoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Get todo detail
func NewGetTodoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTodoLogic {
	return &GetTodoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTodoLogic) GetTodo(req *types.GetTodoReq) (resp *types.Todo, err error) {
	// todo: add your logic here and delete this line
	if req.Id <= 0 {
		return nil, errx.BadRequest("id 无效")
	}
	todo, ok := l.svcCtx.TodoStore.Get(req.Id)
	if !ok {
		return nil, errx.NotFound("代办不存在")
	}
	return todo, nil
}
