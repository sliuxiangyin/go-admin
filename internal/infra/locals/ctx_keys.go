package locals

import (
	"github.com/gofiber/fiber/v3"
)

type CtxLocalsKey string

const (
	Templates CtxLocalsKey = "__templates__"
	Db        CtxLocalsKey = "__db__"
	Conf      CtxLocalsKey = "__config__"
	Tview     CtxLocalsKey = "__t_view__"
	Validator CtxLocalsKey = "__validator__"
	Claims    CtxLocalsKey = "__claims__"
	App       CtxLocalsKey = "__app__"
)

func Get[T any](c fiber.Ctx, key CtxLocalsKey) (T, bool) {
	var zero T
	val := c.Locals(key)
	if v, ok := val.(T); ok {
		return v, true
	}
	return zero, false
}
