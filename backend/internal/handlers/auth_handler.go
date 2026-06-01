package handlers

import (
	"log"
	"net/http"
	"time"

	"nutrition-backend/internal/config"
	"nutrition-backend/internal/middleware"
	"nutrition-backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct{}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

// 登录 POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}

	if input.Username == "" || input.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "用户名和密码不能为空"})
		return
	}

	// 查找用户（仅已注册用户可登录）
	var user models.User
	result := config.DB.Where("username = ?", input.Username).First(&user)
	log.Printf("[Auth] 登录: username=%s, found=%v, userID=%s", input.Username, result.Error == nil, user.ID)

	if result.Error != nil {
		// 用户不存在，拒绝登录
		log.Printf("[Auth] 用户 %s 不存在，拒绝登录", input.Username)
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "用户名或密码错误"})
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		log.Printf("[Auth] 用户 %s 密码错误", input.Username)
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "用户名或密码错误"})
		return
	}

	role := user.Role
	if role == "" {
		role = "user"
	}

	// 生成 JWT token
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": input.Username,
		"role":     role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(middleware.GetJWTSecret())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "生成令牌失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"token":    tokenStr,
			"username": input.Username,
			"role":     role,
		},
	})
}

// 注册 POST /api/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var input struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}

	if input.Username == "" || input.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "用户名和密码不能为空"})
		return
	}

	// 检查用户名是否已存在
	var existing models.User
	if config.DB.Where("username = ?", input.Username).First(&existing).Error == nil {
		c.JSON(http.StatusConflict, gin.H{"success": false, "error": "用户名已被注册"})
		return
	}

	// 创建用户
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	user := models.User{
		ID:           uuid.New().String(),
		Username:     input.Username,
		PasswordHash: string(hashedPassword),
		Role:         "user",
		IsActive:     true,
	}
	// 邮箱非空才设置（避免空字符串违反唯一约束）
	if input.Email != "" {
		user.Email = &input.Email
	}
	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "注册失败"})
		return
	}

	log.Printf("[Auth] 注册成功: username=%s, email=%s", input.Username, input.Email)

	// 注册完成直接返回 JWT
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": input.Username,
		"role":     user.Role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, _ := token.SignedString(middleware.GetJWTSecret())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"token":    tokenStr,
			"username": input.Username,
			"role":     user.Role,
		},
	})
}
