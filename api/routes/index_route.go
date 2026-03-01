package routes
import (
	"github.com/gofiber/fiber/v2"
    "github/berryboylb/repelio/internal/controller"
)

func IndexRoutes(router fiber.Router) {
    router.Get("/", controller.Index)
}