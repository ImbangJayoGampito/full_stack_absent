package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"regexp"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func validateRange(text string, min int, max int) error {
	if len([]rune(text)) < min {
		return fmt.Errorf("must be at least %d characters", min)
	}
	if len([]rune(text)) > max {
		return fmt.Errorf("must be less than %d characters", max)
	}
	return nil
}
func validateEmailFormat(email string) error {
	_, err := mail.ParseAddress(email)
	if err != nil {
		return errors.New("invalid email format")
	}
	return nil
}
func validateLowercaseOnly(username string) error {
	re := regexp.MustCompile(`[A-Z]`)
	if re.MatchString(username) {
		return errors.New("must not contain uppercase letters")
	}
	return nil
}
func validateNoSpaces(username string) error {
	re := regexp.MustCompile(`\s`)
	if re.MatchString(username) {
		return errors.New("must not contain spaces")
	}
	return nil
}

func verifyPassword(password string) error {
	minChar := 6
	if len([]rune(password)) < minChar {
		return errors.New(fmt.Sprintf("password must be at least %d characters", minChar))
	}
	return nil
}
func verifyRegistration(username string) error {
	minChar := 6
	if len([]rune(username)) < minChar {
		return errors.New(fmt.Sprintf("username must be at least %d characters", minChar))
	}
	disallowedName := `[A-Z\s]`
	re := regexp.MustCompile(disallowedName)
	matches := re.FindAllString(username, -1)
	if len(matches) > 0 {
		return errors.New("username isn't lowercase or it has spaces")
	}
	return nil
}
func CheckValidation(validators []func(string) error) func(string) error {
	return func(input string) error {
		for _, v := range validators {
			if err := v(input); err != nil {
				return err
			}
		}
		return nil
	}
}
func ValidateUsername(username string) error {
	if err := validateRange(username, 5, 30); err != nil {
		return err
	}
	validators := []func(string) error{

		validateLowercaseOnly,
		validateNoSpaces,
	}
	return CheckValidation(validators)(username)
}
func ValidatePassword(password string) error {
	if err := validateRange(password, 8, 30); err != nil {
		return err
	}
	return nil
}
func CreateNewUser(username, email, password string) *User {
	return &User{
		Username: username,
		Email:    email,
		Password: password,
	}
}
func checkPasswordHash(password, hash string) error {
	log.Printf("Comparing password: input='%s' with stored hash='%s'", password, hash)

	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

type RegisterInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func registerUser(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	UValidationErr := ValidateUsername(input.Username)
	if UValidationErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": UValidationErr.Error()})
		return
	}
	PValidationErr := ValidatePassword(input.Password)
	if PValidationErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": PValidationErr.Error()})
		return
	}
	EValidationErr := validateEmailFormat(input.Email)
	if EValidationErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": EValidationErr.Error()})
		return
	}
	bytes, hashErr := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if hashErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": hashErr.Error()})
		return
	}
	hashed := string(bytes)
	user := CreateNewUser(input.Username, input.Email, hashed)
	if err := DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":  "User registered successfully",
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	})

}
func login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	var user User
	if err := DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username"})
		return
	}
	if err := checkPasswordHash(input.Password, user.Password); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "User registered successfully",
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	})


}
