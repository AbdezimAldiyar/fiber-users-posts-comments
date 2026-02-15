package main

import (
	"fiber/database"
	"fiber/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()

	app := fiber.New()

	routes.UserRoutes(app)
	routes.PostRoutes(app)
	routes.CommentRoutes(app)
	app.Listen(":3000")
}
