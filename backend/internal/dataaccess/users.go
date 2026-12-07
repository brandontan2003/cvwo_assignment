package users

import (
	"github.com/brandontan2003/cvwo_assignment/backend/internal/database"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
)

func List(db *database.Database) ([]models.User, error) {
	var users []models.User
	return users, nil
}
