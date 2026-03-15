package handler

import (
	"bank/errs"

	"github.com/gofiber/fiber/v2"
)

func handleError(c *fiber.Ctx, err error) error {
	switch e := err.(type) {
	case errs.AppError:
		return c.Status(e.Code).JSON(e.Message)
	default :
		return c.Status(fiber.StatusInternalServerError).JSON(e)
	}
}
