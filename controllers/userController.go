package controllers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/TNAHOM/ATS-system2/helpers"
	"github.com/TNAHOM/ATS-system2/initializers"
	"github.com/TNAHOM/ATS-system2/models"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var validate = validator.New()

func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		log.Println("Error hashing password:", err)
		return "", errors.New("an error has occured while hashing")
	}
	return string(hashed), nil
}

func VerifyPassword(userPassword string, providedPassword string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(providedPassword), []byte(userPassword))

	if err != nil {
		msg := errors.New("email or password is incorrect")
		return false, msg
	}
	return true, nil
}

func SignUp() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()
		var count int64

		var user models.User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input format"})
			return
		}

		validationErr := validate.Struct(&user)
		if validationErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Error()})
			return
		}

		tx := initializers.DB.Model(&models.User{}).WithContext(ctx).Where("email =?", user.Email).Count(&count)
		defer cancel()

		if tx.Error != nil {
			log.Println(tx.Error.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while checking for the user"})
		}

		password, errPass := HashPassword(user.Password)
		if errPass != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An error has occured"})
			return
		}
		user.Password = password

		tx = initializers.DB.WithContext(ctx).Model(&models.User{}).Where("phone =?", user.Phone).Count(&count)
		defer cancel()
		if tx.Error != nil {
			log.Println(tx.Error.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while checking for the user"})
			// return
		}

		if count > 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "email or phone number already exists"})
		}

		user.ID = uuid.New().String()

		fmt.Println("first")
		token, refreshToken, err := helpers.GenerateTokens(user.Email, user.FirstName, user.LastName, user.UserType, user.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		fmt.Println("tokens")

		user.Token = token
		user.RefreshToken = refreshToken

		result := initializers.DB.Create(&user)
		if result.Error != nil {
			msg := "User item was not created"
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
		defer cancel()
		c.JSON(http.StatusOK, user)
	}

}

func Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var user models.User
		var foundUser models.User

		if err := c.BindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		err := initializers.DB.WithContext(ctx).First(&user, "email = ?", user.Email)
		defer cancel()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "email or password is incorrect"})
		}

		passwordIsValid, msg := VerifyPassword(user.Password, foundUser.Password)
		defer cancel()

		if !passwordIsValid {
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}

		if foundUser.Email == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "user not found"})
			return
		}

		token, refreshToken, _ := helpers.GenerateTokens(foundUser.Email, foundUser.FirstName, foundUser.LastName, foundUser.UserType, foundUser.ID)
		helpers.UpdateTokens(initializers.DB, token, refreshToken, foundUser.ID)

		tx := initializers.DB.WithContext(ctx).First(&foundUser, "id = ?", foundUser.ID)
		defer cancel()
		if tx.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": tx.Error.Error()})
		}

		c.JSON(http.StatusOK, foundUser)
	}
}

func GetUsers() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := helpers.CheckUserType(c, "ADMIN"); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

		// convert to string the passed resultperpage number
		recordPerPage, err := strconv.Atoi(c.Query("recordPerPage"))
		if err != nil || recordPerPage < 1 {
			recordPerPage = 10
		}
		page, err1 := strconv.Atoi(c.Query("page"))
		if err1 != nil || page < 1 {
			page = 1
		}
		var listUsers []models.User
		tx := initializers.DB.WithContext(ctx).Limit(recordPerPage).Offset((page - 1) * recordPerPage).Find(&listUsers)
		defer cancel()

		if tx.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error has occured while retriving data"})
			return
		}
		c.JSON(http.StatusOK, listUsers)
	}
}

func GetUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.Param(("user_id"))

		if err := helpers.MatchUserTypeToUid(c, userId); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)

		var user models.User

		tx := initializers.DB.WithContext(ctx).First(&user, userId)
		defer cancel()

		if tx.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": tx.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, user)
	}
}
