package seed

import (
	"log"

	"github.com/Mendoan7/project-management-backend/config"
	"github.com/Mendoan7/project-management-backend/models"
	"github.com/Mendoan7/project-management-backend/utils"
	"github.com/google/uuid"
)

func SeedAdmin() {
	// Implementation for seeding admin user goes here
	password, _ := utils.HashPassword("Admin123")

	admin := models.User{
		Name: "Super Admin",
		Email: "admin@mail.com",
		Password: password,
		Role: "admin",
		PublicID: uuid.New(),
	}

	if err:= config.DB.FirstOrCreate(&admin, models.User{Email:admin.Email}).Error; err != nil {
		log.Println("Failed to seed admin user:", err)
	} else {
		log.Println("Admin user seeded successfully")
	}

}