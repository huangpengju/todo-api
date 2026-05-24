package logic

import (
	"strings"
	"todo/internal/errx"
)

func validateTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return errx.BadRequest("title 不能为空")
	}
	return nil
}

func validateStatus(status int) error {

	if status != 0 && status != 1 {
		return errx.BadRequest("status 只能是 0（待办）或 1（已完成）")
	}
	return nil
}
