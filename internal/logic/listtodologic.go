// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"

	"todo/internal/svc"
	"todo/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTodoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// List todos
func NewListTodoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTodoLogic {
	return &ListTodoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTodoLogic) ListTodo(req *types.ListTodoReq, statusFilter *int) (resp *types.ListTodoResp, err error) {
	// todo: add your logic here and delete this line

	if statusFilter != nil {
		if err = validateStatus(*statusFilter); err != nil {
			return nil, err
		}
	}

	list, total := l.svcCtx.TodoStore.List(statusFilter)

	return &types.ListTodoResp{
		List:  list,
		Total: total,
	}, nil
}
