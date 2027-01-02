package handlers

import (
	"cafe-pos-backend/database"
	"cafe-pos-backend/models"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {
	// Ambil input
	var input models.RegisterInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse {
			Status: "error",
			Message: err.Error(),
		})
		return
	}

	// Hash password pakai bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse {
			Status: "error",
			Message: "failed to hash password",
		})
	}

	// Ambil role
	role := input.Role
	if role == "" {
		role = "cashier"
	}

	// Buat struct usernya
	user := models.User {
		Name: input.Name,
		Email: input.Email,
		Password: string(hashedPassword),
		Role: input.Role,
	}

	// Insert data ke DB
	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusConflict, models.APIResponse {
			Status: "error",
			Message: "email already registered",
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse {
		Status: "ok",
		Message: "user registered successfully",
		Data: user,
	})
}

func Login(c *gin.Context) {
	// Ambil input login
	var input models.LoginInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse {
			Status: "error",
			Message: err.Error(),
		})
		return
	}

	// Cari user
	var user models.User

	if err := database.DB.First(&user, "email = ?", input.Email).Error; err != nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse {
			Status: "error",
			Message: "invalid email or password",
		})
		return
	}

	// Buat token JWT
	claims := jwt.MapClaims {
		"user_id": user.ID,
		"role": user.Role,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse {
			Status: "error",
			Message: "failed to generate token",
		})
	}

	c.JSON(http.StatusOK, models.APIResponse {
		Status: "ok",
		Message: "login successful",
		Data: gin.H {
			"token": tokenString,
		},
	})
}