package routes

import (
	"fiber/handlers"

	"github.com/gofiber/fiber/v2"
)

func CommentRoutes(app *fiber.App) {
	comment := app.Group("/comments")

	comment.Get("/", handlers.GetComments)
	comment.Get("/:id", handlers.GetCommentByID)

	comment.Post("/", handlers.CreateComment)
	comment.Patch("/:id", handlers.UpdateComment)
	comment.Put("/:id", handlers.UpdateCommentFull)

	comment.Delete("/:id", handlers.DeleteComment)

}
