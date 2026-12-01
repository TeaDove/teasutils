package main

import (
	"context"
	"time"

	"github.com/cockroachdb/errors"
	"github.com/gofiber/fiber/v3"
	"github.com/teadove/teasutils/fiberutils"
	"github.com/teadove/teasutils/serviceutils/loggerutils"
)

func main() {
	ctx := loggerutils.AddLoggerToCtx(context.Background())
	app := fiber.New(fiber.Config{Immutable: true, ErrorHandler: fiberutils.ErrHandler()})
	app.Use(fiberutils.MiddlewareLogger(ctx))
	app.Use(fiberutils.MiddlewareCtxTimeout(time.Second))

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
	app.Get("/err", func(_ fiber.Ctx) error {
		return errors.New("error occurred")
	})
	app.Get("/parse-err", func(c fiber.Ctx) error {
		return c.JSON(func() {})
	})

	err := app.Listen(":8000")
	if err != nil {
		panic(err)
	}
}
