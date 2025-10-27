package services

import (
	"errors"

	"github.com/Mendoan7/project-management-backend/models"
	"github.com/Mendoan7/project-management-backend/repositories"
	"github.com/Mendoan7/project-management-backend/utils"
	"github.com/google/uuid"
)

type UserService interface {
	// Define user service methods here
	Register(user *models.User) error
	Login(email, password string) (*models.User, error)
	GetUserID(id uint) (*models.User, error)
	GetUserPublicID(id string) (*models.User, error)
	GetAllPaginated(filter, sort string, limit, offset int) ([]models.User,int64, error)
	Update(user *models.User) error
	Delete(id uint) error 
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{repo}
}

func (s *userService) Register(user *models.User) error{
	// kita harus mengecek email sudah ada atau belum
	existingUser, _ := s.repo.FindByEmail(user.Email)
	if existingUser.InternalID != 0 {
		return errors.New("email already in use")
	}
	// hash password
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword
	// set role user
	user.Role = "user"
	user.PublicID = uuid.New()
	//simpan ke database
	return s.repo.CreateUser(user)
}

func (s *userService) Login (email string, password string) (*models.User, error) {
	// cari user berdasarkan email
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return nil, errors.New("invalid credential")
	}
	// check password
	if !utils.CheckPasswordHash(password,user.Password){
		return nil, errors.New("invalid credential")
	}
	return user, nil
}

func (s *userService) GetUserID (id uint) (*models.User, error) {
	return s.repo.FindByID(id)
}

func (s *userService) GetUserPublicID (id string) (*models.User, error) {
	return s.repo.FindByPublicID(id)
}

func (s *userService) GetAllPaginated (filter, sort string, limit, offset int) ([]models.User,int64, error) {
	return s.repo.FindAllPaginated(filter, sort, limit, offset)
}

func (s *userService) Update (user *models.User) error {
	return s.repo.Update(user)
}

func (s *userService) Delete (id uint) error {
	return s.repo.Delete(id)
}