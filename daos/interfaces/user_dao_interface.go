package interfaces

import "github.com/STREAM-BUSTER/stream-buster/models"

type UserDaoInterface interface {
	GetAllUsersDao(includeDeleted bool, full bool) ([]models.FireUser, error)
	GetUserDao(id int, includeDeleted bool, full bool) (*models.FireUser, error)
	GetUserByEmailDao(email string, includeDeleted bool, full bool) (*models.FireUser, error)
	CreateUserDao(user *models.FireUser) (*models.FireUser, error)
	UpdateUserDao(updatedUser *models.FireUser) (*models.FireUser, error)
	DeleteUserDao(id int) error
	SoftDeleteUserDao(id int) error
}
