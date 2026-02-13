package routes

import (
	"fiber/handlers"

	"github.com/gofiber/fiber/v2"
)

func UserRoutes(app *fiber.App) {
	users := app.Group("/users")

	users.Get("/", handlers.GetUsers)
	users.Get("/:id", handlers.GetUserByID)
	users.Get("/:id/posts", handlers.GetPostsByUser)

	users.Post("/", handlers.CreateUser)
	users.Put("/:id", handlers.UpdateUserFull)
	users.Patch("/:id", handlers.UpdateUser)
	users.Delete("/:id", handlers.DeleteUser)

}
