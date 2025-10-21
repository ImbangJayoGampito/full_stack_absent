package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Role int

const (
	Admin Role = iota
	Moderator
	RegularUser
)

func InitDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
	if err != nil {
		log.Printf("Failed to connect to database: %v", err)
		return nil, err
	}
	log.Println("Connected to SQLite database: users.db")
	return db, nil
}

func DBMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		//fmt.Println("Before request")
		c.Set("db", db)

		// Process request
		c.Next()

		//fmt.Println("After request")
	}

}

type User struct {
	gorm.Model
	Username string `gorm:"size:255;not null;unique" json:"username"`
	Password string `gorm:"size:255;not null"`
	Email    string `gorm:"size:255;not null;unique" json:"email"`
}

func getUsers(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var users []User
	if err := db.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"users": users})
}

var DB *gorm.DB

func main() {
	db, err := InitDB()
	if err != nil {
		log.Fatalf("InitDB returned error: %v", err)
	}
	DB = db
	db.AutoMigrate(&User{})
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	r.GET("/api/users", getUsers)
	log.Println("Server running on http://0.0.0.0:8080")
	r.POST("/api/users/login", login)
	r.POST("/api/users/register", registerUser)
	r.GET("/api/products", sendProduct)
	r.Run("0.0.0.0:8080")

}
