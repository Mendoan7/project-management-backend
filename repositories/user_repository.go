package repositories

import (
	"strings"

	"github.com/Mendoan7/project-management-backend/config"
	"github.com/Mendoan7/project-management-backend/models"
)

type UserRepository interface {
	// Define user repository methods here
	CreateUser(user *models.User) error
	FindByEmail(email string) (*models.User, error)
	FindByID(id uint) (*models.User, error)
	FindByPublicID(publicID string) (*models.User, error)
	FindAllPaginated(filter, sort string, limit, ofset int) ([]models.User,int64,error)
	Update(user *models.User) error
	Delete(id uint) error
}

type userRepository struct {

}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) CreateUser(user *models.User) error {
	return config.DB.Create(user).Error
}

func (r *userRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := config.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *userRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := config.DB.First(&user, id).Error
	return &user, err
}

func (r *userRepository) FindByPublicID(publicID string) (*models.User, error) {
	var user models.User
	err := config.DB.Where("public_id = ?",publicID).First(&user).Error
	return &user, err
}

func (r *userRepository) FindAllPaginated(filter, sort string, limit, ofset int) ([]models.User,int64,error) {
	var users []models.User
	var total int64

	query := config.DB.Model(&models.User{})

	//Filtering
	if filter != "" {
		filterPattern := "%" + filter + "%"
		query = query.Where(`name ILIKE ? OR email ILIKE ?`, filterPattern, filterPattern)
	}

	//Count total data
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	//Sorting
	if sort != "" {
		if sort == "-id"{
			sort = "-internal_id"
		} else if sort == "id" {
			sort = "internal_id"
		}
		if strings.HasPrefix(sort, "-") {
			sort = strings.TrimPrefix(sort, "-") + " DESC"
		} else {
			sort += " ASC"
		}

		query = query.Order(sort)
	}
	err := query.Limit(limit).Offset(ofset).Find(&users).Error
	return users,total,err
}

func (r *userRepository) Update(user *models.User) error{
	return config.DB.Model(&models.User{}).Where("public_id = ?", user.PublicID).Updates(map[string]interface{}{
		"name" : user.Name,
	}).Error
}

func (r *userRepository) Delete(id uint) error{
	return config.DB.Delete(&models.User{}, id).Error
}