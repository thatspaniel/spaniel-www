package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/template/django/v3"
)

func main() {

	engine := django.New("./html", ".html")
	server := fiber.New(fiber.Config{
		Views: engine,
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := 500
			var e *fiber.Error
			if errors.As(err, &e) && e != nil {
				code = e.Code
			}
			err = c.Status(code).Render("error", map[string]any{
				"location": c.Path,
				"ecode":    code,
				"ename":    http.StatusText(code),
			})
			if err != nil {
				return c.Status(500).SendString("Internal Server Error")
			}
			return nil
		},
	})

	server.Get("/static/*", static.New("./static"))
	server.Get("/favicon.ico", func(c fiber.Ctx) error {
		return c.SendFile("./static/spaniel/icon_spaniel.jpg.png")
	})
	server.Get("/", func(c fiber.Ctx) error {
		return c.Render("index", map[string]any{
			"location": c.Path(),
		})
	})
	server.Get("/*", func(c fiber.Ctx) error {
		template := fmt.Sprintf("pages%s", c.Path())
		_, err := os.Stat(fmt.Sprintf("./html/%s.html", template))
		if os.IsNotExist(err) {
			return c.Status(404).Render("error", map[string]any{
				"location": c.Path,
				"ecode":    404,
				"ename":    "Not Found",
			})
		}
		return c.Render(template, map[string]any{
			"location": c.Path(),
		})
	})

	log.Fatal(server.Listen(":2284"))

}
