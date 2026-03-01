package routes

import (
	"github/berryboylb/repelio/internal/controller"

	"github.com/gofiber/fiber/v2"
)

func GithubRoutes(router fiber.Router) {
	router.Get("/user/repos", controller.GetUserRepos)
	router.Post("/user/summary", controller.Summarize)
}
