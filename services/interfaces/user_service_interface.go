package interfaces

import "github.com/STREAM-BUSTER/stream-buster/models"

type UserServiceInterface interface {
	GetAllUsers(includeDeleted bool, full bool) ([]models.FireUser, error)
	GetUser(id int, includeDeleted bool, full bool) (*models.FireUser, error)
	GetUserByEmail(email string, includeDeleted bool, full bool) (*models.FireUser, error)
	CreateUser(user *models.FireUser) (*models.FireUser, error)
	UpdateUser(updatedUser *models.FireUser) (*models.FireUser, error)
	DeleteUser(id int, softDelete bool) error
	GetUserUsageByUserId(userId int) ([]models.UserEndpointUsage, error)
}
