package controllers

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"markdown-notes/internal/config"
	"markdown-notes/internal/models"
)

func Register(c *gin.Context) {
	var user models.User
	c.BindJSON(&user)

	hash, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 10)
	user.Password = string(hash)

	_, err := config.DB.Collection("users").
		InsertOne(context.TODO(), user)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User registered"})
}

func Login(c *gin.Context) {
	var creds models.User
	c.BindJSON(&creds)

	var user models.User
	err := config.DB.Collection("users").
		FindOne(context.TODO(), gin.H{"email": creds.Email}).
		Decode(&user)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(creds.Password),
	)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
		return
	}

	claims := jwt.MapClaims{
		"id":  user.ID.Hex(),
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	token, _ := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	).SignedString([]byte(os.Getenv("JWT_SECRET")))

	c.JSON(http.StatusOK, gin.H{"token": token})
}
