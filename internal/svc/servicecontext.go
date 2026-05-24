// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package svc

import (
	"todo/internal/config"
	"todo/internal/model"
)

type ServiceContext struct {
	Config    config.Config
	TodoStore *model.TodoStore
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:    c,
		TodoStore: model.NewTodoStore(),
	}
}
