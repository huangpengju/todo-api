// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"todo/internal/svc"
	"todo/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateTodoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Create todo
func NewCreateTodoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTodoLogic {
	return &CreateTodoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTodoLogic) CreateTodo(req *types.CreateTodoReq) (resp *types.CreateTodoResp, err error) {
	// todo: add your logic here and delete this line

	if err = validateTitle(req.Title); err != nil {
		return nil, err
	}
	if err = validateStatus(req.Status); err != nil {
		return nil, err
	}

	todo := l.svcCtx.TodoStore.Create(req.Title, req.Description, req.Status)
	return &types.CreateTodoResp{Id: todo.Id}, nil

}
