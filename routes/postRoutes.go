package routes

import (
	"fiber/handlers"

	"github.com/gofiber/fiber/v2"
)

func PostRoutes(app *fiber.App) {
	posts := app.Group("/posts")

	posts.Get("/", handlers.GetPosts)
	posts.Get("/:id", handlers.GetPostByID)

	posts.Post("/", handlers.CreatePost)

	posts.Put("/:id", handlers.UpdatePostFull)
	posts.Patch("/:id", handlers.UpdatePost)
	posts.Delete("/:id", handlers.DeletePost)

}
