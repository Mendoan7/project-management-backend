package main

import (
	"log"

	"github.com/Mendoan7/project-management-backend/config"
	"github.com/Mendoan7/project-management-backend/controllers"
	"github.com/Mendoan7/project-management-backend/database/seed"
	"github.com/Mendoan7/project-management-backend/repositories"
	"github.com/Mendoan7/project-management-backend/routes"
	"github.com/Mendoan7/project-management-backend/services"
	"github.com/gofiber/fiber/v2"
)

func main() {
	config.LoadEnv()
	config.ConnectDB()

	seed.SeedAdmin()

	app := fiber.New()
	//user
	userRepo := repositories.NewUserRepository()
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)

	//board
	boardRepo := repositories.NewBoardRepository()
	boardMemberRepo := repositories.NewBoardMemberRepository()
	boardService := services.NewBoardService(boardRepo, userRepo, boardMemberRepo)
	boardContoller := controllers.NewBoardController(boardService)

	routes.Setup(app, userController, boardContoller)

	port := config.AppConfig.AppPort
	log.Println("Server is running on port :", port)
	app.Listen(":" + port)
	log.Fatal(app.Listen(":" + port))
}