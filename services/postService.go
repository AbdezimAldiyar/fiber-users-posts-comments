package services

import (
	"database/sql"

	"errors"

	"fiber/database"

	"fiber/models"
)

func CreatePost(post models.Post) (models.Post, error) {
	err := database.DB.QueryRow(
		"INSERT INTO posts (title, description, user_id) VALUES ($1, $2, $3) RETURNING id",
		post.Title,
		post.Description,
		post.UserID,
	).Scan(&post.ID)

	if err != nil {
		return models.Post{}, err
	}

	return post, nil

}

func GetPosts(limit, offset int) ([]models.Post, error) {
	rows, err := database.DB.Query(`
		SELECT id, title, description, user_id
		FROM posts
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Description, &post.UserID); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

func GetPostByID(id int) (models.Post, error) {
	var post models.Post
	err := database.DB.QueryRow(
		"SELECT id, title, description, user_id FROM posts WHERE id = $1",
		id,
	).Scan(&post.ID, &post.Title, &post.Description, &post.UserID)

	if err == sql.ErrNoRows {
		return models.Post{}, errors.New("post not found")
	}
	if err != nil {
		return models.Post{}, err
	}

	return post, nil
}

func GetPostByUser(userId int) ([]models.Post, error) {
	rows, err := database.DB.Query(
		"SELECT id, title, description, user_id FROM posts WHERE user_id = $1", userId,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Description, &post.UserID); err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}
	return posts, nil
}

func UpdatePost(id int, data map[string]interface{}) (models.Post, error) {
	post, err := GetPostByID(id)
	if err != nil {
		return models.Post{}, err
	}

	if title, ok := data["title"].(string); ok {
		post.Title = title
	}

	if description, ok := data["description"].(string); ok {
		post.Description = description
	}

	if user, exists := data["user_id"]; exists {
		if user == nil {
			post.UserID = nil
		}
		if number, ok := user.(float64); ok {
			id := int(number)
			post.UserID = &id
		}
	}
	_, err = database.DB.Exec(
		"UPDATE posts SET title = $1, description = $2, user_id = $3 WHERE id = $4",
		post.Title,
		post.Description,
		post.UserID,
		id,
	)
	if err != nil {
		return models.Post{}, err
	}
	return post, nil
}

func UpdatePostFull(id int, title, description string, userID *int) (models.Post, error) {
	var post models.Post

	err := database.DB.QueryRow(`
	UPDATE posts
	SET title = $1, description = $2, user_id = $3
	WHERE id = $4
	RETURNING id, title, description, user_id`,
		title, description, userID, id).Scan(&post.ID, &post.Title, &post.Description, &post.UserID)

	if err == sql.ErrNoRows {
		return models.Post{}, errors.New("post not found")
	}
	if err != nil {
		return models.Post{}, err
	}
	return post, nil
}

func DeletePost(id int) error {
	result, err := database.DB.Exec("DELETE FROM posts WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("post not found")
	}

	return nil
}
