package controllers

import (
	"math"
	"strconv"

	"github.com/Mendoan7/project-management-backend/models"
	"github.com/Mendoan7/project-management-backend/services"
	"github.com/Mendoan7/project-management-backend/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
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

func (c *UserController) GetUserPaginated(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page","1"))
	limit, _ := strconv.Atoi(ctx.Query("limit","10"))
	offset := (page -1) * limit

	filter := ctx.Query("filter","")
	sort := ctx.Query("sort","")

	users, total, err := c.service.GetAllPaginated(filter, sort, limit, offset)
	if err != nil {
		return utils.BadRequest(ctx, "Gagal mengambil data", err.Error())
	}
	var userResp []models.UserResponse
	_ = copier.Copy(&userResp, &users)

	meta := utils.PaginationMeta{
		Page: page,
		Limit: limit,
		Total: int(total),
		TotalPage: int(math.Ceil(float64(total) / float64(limit))),
		Filter: filter,
		Sort: sort,
	}

	if total == 0 {
		return utils.NotFoundPagination(ctx, "Data pengguna tidak ditemukan",userResp,meta)
	}
	return utils.SuccessPagination(ctx,"Data ditemukan",userResp,meta)
}

func (c *UserController) UpdateUser(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	publicID, err := uuid.Parse(id)
	if err != nil {
		return utils.BadRequest(ctx, "Invalid id format", err.Error())
	}
	var user models.User
	if err := ctx.BodyParser(&user); err != nil {
		return utils.BadRequest(ctx, "Gagal parsing data", err.Error())
	}
	user.PublicID = publicID

	if err := c.service.Update(&user); err != nil {
		return utils.BadRequest(ctx, "Gagal update data", err.Error())
	}

	userUpdate, err := c.service.GetUserPublicID(id)
	if err != nil {
		return utils.InternalServerError(ctx, "Gagal ambil data", err.Error())
	}

	var userResp models.UserResponse
	err = copier.Copy(&userResp, &userUpdate)
	if err != nil {
		return utils.InternalServerError(ctx, "Error parsing data", err.Error())
	}
	return utils.Success(ctx, "Berhasil update data", userResp)
}

func (c *UserController) DeleteUser(ctx *fiber.Ctx) error{
	id,_ := strconv.Atoi(ctx.Params("id"))
	if err := c.service.Delete(uint(id)); err != nil {
		return utils.InternalServerError(ctx,"Gagal menghapus data", err.Error())
	}
	return utils.Success(ctx, "Berhasil menghapus data", id)
}