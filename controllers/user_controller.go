package controllers

import (
	"github.com/Mendoan7/project-management-backend/models"
	"github.com/Mendoan7/project-management-backend/services"
	"github.com/Mendoan7/project-management-backend/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/jinzhu/copier"
)

type UserController struct {
	service services.UserService
}

func NewUserController(s services.UserService) *UserController {
	return &UserController{service: s}
}

func (c *UserController) Register(ctx *fiber.Ctx) error {
	user := new(models.User)

	if err := ctx.BodyParser(user); err != nil {
		return utils.BadRequest(ctx, "Gagal parsing data", err.Error())
	}
	if err := c.service.Register(user); err != nil {
		return utils.BadRequest(ctx, "Registrasi gagal", err.Error())
	}

	var userResp models.UserResponse
	_ = copier.Copy(&userResp, user)

	return utils.Success(ctx, "Register successfully", userResp)
}

func (c *UserController) Login(ctx *fiber.Ctx) error {
	var body struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}
	if err := ctx.BodyParser(&body); err != nil {
		return utils.BadRequest(ctx, "Invalid request", err.Error())
	}
	user, err := c.service.Login(body.Email, body.Password)
	if err != nil {
		return utils.Unauthorized(ctx, "Login failed", err.Error())
	}
	token, _ := utils.GenerateToken(user.InternalID,user.Role,user.Email,user.PublicID)
	refreshToken, _ := utils.GenerateRefreshToken(user.InternalID)

	var userResp models.UserResponse
	_ = copier.Copy(&userResp, &user)
	return utils.Success(ctx, "Login succesfully", fiber.Map{
		 "access_token": token,
		 "refresh_token": refreshToken,
		 "user": userResp,
	})
}

func (c *UserController) GetUser(ctx *fiber.Ctx) error {
	// get user id from params
	id := ctx.Params("id")
	user, err := c.service.GetUserPublicID(id)
	if err != nil {
		return utils.NotFound(ctx, "User not found", err.Error())
	}

	var userResp models.UserResponse
	err = copier.Copy(&userResp, user)
	if err != nil {
		return utils.BadRequest(ctx, "Failed to copy user data", err.Error())
	}
	return utils.Success(ctx, "User retrieved successfully", userResp)
}