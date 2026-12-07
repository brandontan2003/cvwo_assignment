package users

import (
	"github.com/brandontan2003/cvwo_assignment/backend/internal/database"
	"github.com/brandontan2003/cvwo_assignment/backend/internal/models"
)

func List(db *database.Database) ([]models.User, error) {
	users := []models.User{
		{
			ID:   1,
			Name: "CVWO",
		},
	}
	return users, nil
}
