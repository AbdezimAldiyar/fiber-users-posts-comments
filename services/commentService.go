package services

import (
	"database/sql"

	"errors"

	"fiber/database"

	"fiber/models"
)

func CreateComment(comment models.Comments) (models.Comments, error) {
	err := database.DB.QueryRow(
		"INSERT INTO comments(comment, user_id, post_id) VALUES ($1, $2, $3) RETURNING id",
		comment.Comment,
		comment.UserID,
		comment.PostID,
	).Scan(&comment.ID)

	if err != nil {
		return models.Comments{}, err
	}

	return comment, nil
}

func GetComments(limit, offset int) ([]models.Comments, error) {
	rows, err := database.DB.Query(`
	SELECT id, comment, user_id, post_id 
	FROM comments
	ORDER BY id DESC
	LIMIT $1 OFFSET $2`,
		limit, offset)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comments
	for rows.Next() {
		var comment models.Comments
		if err := rows.Scan(&comment.ID, &comment.Comment, &comment.UserID, &comment.PostID); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil

}

func GetCommentByID(id int) (models.Comments, error) {
	var comment models.Comments
	err := database.DB.QueryRow(
		"SELECT id, comment, user_id, post_id FROM comments WHERE id = $1",
		id,
	).Scan(&comment.ID, &comment.Comment, &comment.UserID, &comment.PostID)

	if err == sql.ErrNoRows {
		return models.Comments{}, errors.New("comment not found")
	}
	if err != nil {
		return models.Comments{}, err
	}
	return comment, nil
}

func UpdateComment(id int, data map[string]interface{}) (models.Comments, error) {
	comm, err := GetCommentByID(id)
	if err != nil {
		return models.Comments{}, err
	}

	if comment, ok := data["comment"].(string); ok {
		comm.Comment = comment
	}

	if user, exists := data["user_id"]; exists {
		if user == nil {
			comm.UserID = nil
		} else if number, ok := user.(float64); ok {
			userID := int(number)
			comm.UserID = &userID
		}
	}
	if post, exists := data["post_id"]; exists {
		if post == nil {
			return models.Comments{}, errors.New("post_id cannot be null")
		}

		if num, ok := post.(float64); ok {
			postID := int(num)
			comm.PostID = postID
		}
	}
	_, err = database.DB.Exec(
		"UPDATE comments SET comment = $1, user_id = $2, post_id = $3 WHERE id = $4",
		comm.Comment,
		comm.UserID,
		comm.PostID,
		id,
	)
	if err != nil {
		return models.Comments{}, err

	}
	return comm, nil

}

func UpdateCommentFull(id int, comment string, user_id *int, post_id int) (models.Comments, error) {
	var comm models.Comments

	err := database.DB.QueryRow(
		`UPDATE comments
		SET comment = $1, user_id = $2, post_id = $3
		WHERE id = $4
		RETURNING id, comment, user_id, post_id`,
		comment, user_id, post_id, id).Scan(&comm.ID, &comm.Comment, &comm.UserID, &comm.PostID)

	if err == sql.ErrNoRows {
		return models.Comments{}, errors.New("comment not found")
	}
	if err != nil {
		return models.Comments{}, err
	}

	return comm, nil
}

func DeleteComment(id int) error {
	result, err := database.DB.Exec("DELETE FROM comments WHERE id = $1", id)

	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("comment not found")
	}
	return nil
}
