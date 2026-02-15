package handlers

import (
	"github.com/gofiber/fiber/v2"

	"strconv"

	"fiber/models"
	"fiber/services"

	"fiber/responses"
)

func CreateComment(c *fiber.Ctx) error {
	var comment models.Comments
	if err := c.BodyParser(&comment); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createComment, err := services.CreateComment(comment)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return responses.Success(c, createComment)
}

func GetComments(c *fiber.Ctx) error {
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

	comment, err := services.GetComments(limit, offset)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, comment)

}

func GetCommentByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	comment, err := services.GetCommentByID(id)

	if err != nil {
		return responses.Error(c, 404, "comment not found")
	}
	return responses.Success(c, comment)
}

func UpdateComment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	updated, err := services.UpdateComment(id, data)
	if err != nil {
		if err.Error() == "comment not found" {
			return responses.Error(c, 404, "comment not found")
		}
		return responses.Error(c, 500, "internal server error")
	}
	return responses.Success(c, updated)
}

// func UpdateCommentFull(c *fiber.Ctx) error {
// 	id, err := strconv.Atoi(c.Params("id"))
// 	if err != nil {
// 		return responses.Error(c, 400, "invalid id")
// 	}

// 	var comm models.Comments
//     if err := c.BodyParser(&comm); err != nil {
//         return responses.Error(c, 400, "invalid json")
//     }

//		if comm.UserID = nil {
//			return responses.Error(c, 400, "invalid json")
//		}
//		updated, err := services.UpdateCommentFull(id, comm.Comment, *comm.UserID, &comm.PostID)
//		if err != nil {
//			if err.Error() == "comment not found" {
//				return responses.Error(c, 404, "comment not found")
//			}
//			return responses.Error(c, 500, err.Error())
//		}
//		return responses.Success(c, updated)
//	}
func UpdateCommentFull(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var comm models.Comments
	if err := c.BodyParser(&comm); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// Для PUT считаем поля обязательными
	if comm.Comment == "" {
		return responses.Error(c, 400, "comment is required")
	}
	if comm.UserID == nil {
		return responses.Error(c, 400, "user_id is required")
	}
	if comm.PostID == 0 {
		return responses.Error(c, 400, "post_id is required")
	}

	updated, err := services.UpdateCommentFull(id, comm.Comment, comm.UserID, comm.PostID)
	if err != nil {
		if err.Error() == "comment not found" {
			return responses.Error(c, 404, "comment not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, updated)
}

func DeleteComment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	if err := services.DeleteComment(id); err != nil {
		if err.Error() == "comment not found" {
			return responses.Error(c, 404, "comment not found")
		}

		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, fiber.Map{
		"message": "comment deleted",
		"id":      id,
	})
}
