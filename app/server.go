package app

import (
	"github.com/gofiber/fiber/v2"
	API "github/berryboylb/repelio/api"
	"github/berryboylb/repelio/api/routes"
)

func InitializeApp() *fiber.App {
	app := fiber.New()
	api := app.Group("/api")

	routes.IndexRoutes(api.Group("/index"))
	routes.GithubRoutes(api.Group("/github"))

	api.Get("*", func(c *fiber.Ctx) error {
		return API.RespondWithError(c, fiber.StatusNotFound, "Not Found")
	})

	return app
}
