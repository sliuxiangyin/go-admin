package response

import (
	"fmt"
	"github.com/gofiber/fiber/v3"
)

type Response struct {
	Status int         `json:"status"`
	Msg    string      `json:"msg"`
	Data   interface{} `json:"data"`
}

func Ok(ctx fiber.Ctx, message string, data interface{}) error {
	return ctx.JSON(Response{
		Status: 0,
		Msg:    message,
		Data:   data,
	})
}
func Error(ctx fiber.Ctx, message string, err error) error {
	msg := ""
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error() // 提取错误详情
		msg = fmt.Sprintf("%s: %s", message, errorMsg)
	} else {
		msg = message
	}
	return ctx.Status(fiber.StatusBadRequest).JSON(Response{
		Status: 1,
		Msg:    msg,
		Data:   nil,
	})
}
