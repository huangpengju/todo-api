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

type UpdateTodoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Update todo
func NewUpdateTodoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTodoLogic {
	return &UpdateTodoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateTodoLogic) UpdateTodo(req *types.UpdateTodoReq) error {
	// todo: add your logic here and delete this line
	if req.Id <= 0 {
		return errx.BadRequest("id 无效")
	}
	var title, description *string
	if req.Title != "" {
		if err := validateTitle(req.Title); err != nil {
			return err
		}
		title = &req.Title
	}
	if req.Description != "" {
		description = &req.Description
	}
	var status *int
	if req.Status != nil {
		if err := validateStatus(*req.Status); err != nil {
			return err
		}
		status = req.Status
	}
	if title == nil && description == nil && status == nil {
		return errx.BadRequest("至少提供一个更新字段")
	}
	_, ok := l.svcCtx.TodoStore.Update(req.Id, title, description, status)
	if !ok {
		return errx.NotFound("待办不存在")
	}
	return nil
}
