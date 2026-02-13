package handlers

import (
	"github.com/gofiber/fiber/v2"

	"strconv"

	"fiber/services"

	"fiber/models"

	"fiber/responses"
)

// 	users.Get("/:id", handlers.GetUserByID)

func GetUserByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return responses.Error(c, 400, "invalid id")
	}

	user, err := services.GetUserByID(id)
	if err != nil {
		return responses.Error(c, 404, "user not found")
	}

	return responses.Success(c, user)
}

// 	users.Patch("/:id", handlers.UpdateUser)

func UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	user, err := services.UpdateUser(id, data)
	if err != nil {
		return responses.Error(c, 404, "not found")
	}
	return c.JSON(user)
}

// 	users.Delete("/:id", handlers.DeleteUser)

// func DeleteUser(c *fiber.Ctx) error {
// 	id, err := strconv.Atoi(c.Params("id"))
// 	if err != nil {
// 		return responses.Error(c, 400, "invalid id")
// 	}

// 	err = services.DeleteUser(id)
// 	if err != nil {
// 		// если сервис возвращает "user not found" — тогда 404
// 		if err.Error() == "user not found" {
// 			return responses.Error(c, 404, "user not found")
// 		}
// 		return responses.Error(c, 500, err.Error())
// 	}

// 	return responses.Success(c, 200)
// }

// func DeleteUser(c *fiber.Ctx) error {
// 	id, err := strconv.Atoi(c.Params("id"))
// 	if err != nil {
// 		return responses.Error(c, 400, "invalid id")
// 	}

// 	err = services.DeleteUser(id)
// 	if err != nil {
// 		if err.Error() == "user not found" {
// 			return responses.Error(c, 500, err.Error())
// 		}
// 	}
// 	return responses.Success(c, 200)
// }

func DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	if err := services.DeleteUser(id); err != nil {
		if err.Error() == "user not found" {
			return responses.Error(c, 404, "user not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message": "user deleted",
		"id":      id,
	})

}

// 	users.Get("/", handlers.GetUsers)

func GetUsers(c *fiber.Ctx) error {
	limit, err := strconv.Atoi(c.Query("limit", "10"))
	if err != nil || limit <= 0 {
		limit = 10
	}

	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page <= 0 {
		page = 1
	}

	name := c.Query("name")

	users, err := services.GetUsers(limit, page, name)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, users)
}

// 	users.Post("/", handlers.CreateUser)

func CreateUser(c *fiber.Ctx) error {
	var user models.User
	if err := c.BodyParser(&user); err != nil {
		return responses.Error(c, 400, "invalid json")

	}
	createdUser, err := services.CreateUser(user)
	if err != nil {
		return responses.Error(c, 500, "servererror")

	}
	return responses.Success(c, createdUser)
}

// 	users.Put("/:id", handlers.UpdateUserFull)

func UpdateUserFull(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))

	var updated models.User
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")

	}
	updatedUser, err := services.UpdateUserFull(updated, id)
	if err != nil {
		return responses.Error(c, 400, "not found")

	}
	return c.JSON(updatedUser)
}
