package services

import (
	"database/sql"

	"errors"

	"fiber/database"

	"fiber/models"

	"fmt"
)

func CreateUser(user models.User) (models.User, error) {
	err := database.DB.QueryRow("INSERT INTO users(name, age) VALUES ($1, $2) RETURNING id",
		user.Name,
		user.Age,
	).Scan(&user.ID)

	if err != nil {
		return models.User{}, err
	}

	return user, nil

}

func GetUsers(limit, page int, name string) ([]models.User, error) {
	offset := (page - 1) * limit

	query := `SELECT id, name, age
	FROM users
	WHERE 1=1
	`

	args := []interface{}{}
	argID := 1

	if name != "" {
		query += fmt.Sprintf("AND name ILIKE $%d", argID)
		args = append(args, "%"+name+"%")
		argID++
	}

	query += fmt.Sprintf("LIMIT $%d OFFSET $%d", argID, argID+1)
	args = append(args, limit, offset)

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Age); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func GetUserByID(id int) (models.User, error) {
	var user models.User
	err := database.DB.QueryRow(
		"SELECT id, name, age FROM users WHERE id = $1", id,
	).Scan(&user.ID, &user.Name, &user.Age)

	if err == sql.ErrNoRows {
		return models.User{}, errors.New("user not found")
	}
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

func UpdateUser(id int, data map[string]interface{}) (models.User, error) {
	user, err := GetUserByID(id)
	if err != nil {
		return models.User{}, err
	}

	if name, ok := data["name"].(string); ok {
		user.Name = name
	}
	if age, ok := data["age"].(float64); ok {
		user.Age = int(age)
	}

	_, err = database.DB.Exec(
		"UPDATE users SET name = $1, age = $2 WHERE id = $3",
		user.Name,
		user.Age,
		id,
	)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func UpdateUserFull(updated models.User, id int) (models.User, error) {
	result, err := database.DB.Exec(
		"UPDATE users SET name = $1, age = $2 WHERE id = $3",
		updated.Name,
		updated.Age,
		id,
	)
	if err != nil {
		return models.User{}, err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.User{}, errors.New("user not found")
	}
	updated.ID = id
	return updated, nil
}

func DeleteUser(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM users WHERE id = $1",
		id,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("user not found")
	}

	return nil
}
