package controller

import (
	"encoding/json"
	"strconv"

	"gotest/internal/model"
	"gotest/internal/request"
	"gotest/internal/service"
	"gotest/internal/utils"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	UserService *service.UserService
}

func NewUserController(userService *service.UserService) *UserController {
	return &UserController{
		UserService: userService,
	}
}

// GetUserByID 根据ID获取用户
func (uc *UserController) GetUserByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.FailWithMessage("Invalid user ID", c)
		return
	}

	user, err := uc.UserService.GetUserByID(uint(id))
	if err != nil {
		utils.FailWithMessage("User not found", c)
		return
	}

	utils.OkWithData(user, c)
}

// CreateUser 创建用户
func (uc *UserController) CreateUser(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		utils.FailWithMessage(err.Error(), c)
		return
	}

	err := uc.UserService.CreateUser(&user)
	if err != nil {
		utils.FailWithMessage("Failed to create user: "+err.Error(), c)
		return
	}

	utils.OkDetailed(gin.H{"user": user, "message": "User created successfully"}, "User created successfully", c)
}

// UpdateUser 更新用户
func (uc *UserController) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.FailWithMessage("Invalid user ID", c)
		return
	}

	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		utils.FailWithMessage(err.Error(), c)
		return
	}

	// 先找到用户
	existingUser, err := uc.UserService.GetUserByID(uint(id))
	if err != nil {
		utils.FailWithMessage("User not found", c)
		return
	}

	// 更新字段
	if user.Username != "" {
		existingUser.Username = user.Username
	}
	if user.Email != "" {
		existingUser.Email = user.Email
	}
	if user.Nickname != "" {
		existingUser.Nickname = user.Nickname
	}
	if user.Status != 0 {
		existingUser.Status = user.Status
	}

	userResult, err := uc.UserService.UpdateUser(uint(id), existingUser)
	if err != nil {
		utils.FailWithMessage("Failed to update user: "+err.Error(), c)
		return
	}

	utils.OkDetailed(gin.H{"user": userResult, "message": "User updated successfully"}, "User updated successfully", c)
}

// DeleteUser 删除用户
func (uc *UserController) DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.FailWithMessage("Invalid user ID", c)
		return
	}

	err = uc.UserService.DeleteUser(uint(id))
	if err != nil {
		utils.FailWithMessage("Failed to delete user: "+err.Error(), c)
		return
	}

	utils.OkWithMessage("User deleted successfully", c)
}

func (uc *UserController) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	users, total, err := uc.UserService.ListUsers(page, pageSize)
	if err != nil {
		utils.FailWithMessage("Failed to fetch users: "+err.Error(), c)
		return
	}

	utils.OkDetailed(gin.H{
		"list":  users,
		"total": total,
		"page":  page,
		"size":  pageSize,
	}, "Users fetched successfully", c)
}

func (u *UserController) Login(c *gin.Context) {
	var req request.LoginRequest

	if err := c.ShouldBind(&req); err != nil {
		utils.FailWithCodeAndMessage(1101, "表单格式错误: "+err.Error(), c)
		return
	}

	var param request.LoginParam
	if req.Param != "" {
		if err := json.Unmarshal([]byte(req.Param), &param); err != nil {
			utils.FailWithMessage("param 解析失败", c)
			return
		}
	}

	var deviceDetail request.DeviceInfoDetail
	if param.DeviceInfo != "" {
		_ = json.Unmarshal([]byte(param.DeviceInfo), &deviceDetail)
	}
	c.Set("clientIp", c.ClientIP())

	loginRes, err := u.UserService.Login(c, req, param, deviceDetail)
	if err != nil {
		utils.FailWithMessage("登录失败: "+err.Error(), c)
		return
	}

	utils.OkWithData(loginRes, c)
}
