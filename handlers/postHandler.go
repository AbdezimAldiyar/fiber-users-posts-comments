package handlers

import (
	"github.com/gofiber/fiber/v2"

	"strconv"

	"fiber/services"

	"fiber/models"

	"fiber/responses"
)

type PatchPost struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	UserID      *int    `json:"user_id"`
}

// posts.Get("/", handlers.GetPosts)

func GetPosts(c *fiber.Ctx) error {
	limit, err := strconv.Atoi(c.Query("limit", "10"))
	if err != nil || limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	posts, err := services.GetPosts(limit, offset)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, posts)
}

// posts.Get("/:id", handlers.GetPostByID)

func GetPostByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	post, err := services.GetPostByID(id)
	if err != nil {
		return responses.Error(c, 404, "not found")
	}
	return c.JSON(post)
}

// 	users.Get("users/:id/posts", handlers.GetPostsByUser)

func GetPostsByUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	posts, err := services.GetPostByUser(id)
	if err != nil {
		return responses.Error(c, 404, "not found")
	}
	return c.JSON(posts)
}

// 	posts.Post("/", handlers.CreatePost)

func CreatePost(c *fiber.Ctx) error {
	var post models.Post
	if err := c.BodyParser(&post); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createPost, err := services.CreatePost(post)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}
	return c.Status(201).JSON(createPost)

}

func UpdatePost(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := services.UpdatePost(id, data)
	if err != nil {
		if err.Error() == "post not found" {
			return responses.Error(c, 404, "post not found")
		}
		return responses.Error(c, 500, "internal server error")
	}
	return responses.Success(c, updated)
}

func UpdatePostFull(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var post models.Post
	if err := c.BodyParser(&post); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := services.UpdatePostFull(id, post.Title, post.Description, post.UserID)
	if err != nil {
		if err.Error() == "post not found" {
			return responses.Error(c, 404, "post not found")
		}
		return responses.Error(c, 500, "internal server error")
	}
	return responses.Success(c, updated)
}

// ДОБЕЙ UpdatePost

func DeletePost(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		responses.Error(c, 400, "invalid id")
	}

	if err := services.DeletePost(id); err != nil {
		if err.Error() == "post not found" {
			return responses.Error(c, 404, "post not found")
		}

		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, fiber.Map{
		"message": "post deleted",
		"id":      id,
	})
}
