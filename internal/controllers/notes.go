package controllers

import (
	"context"
	"net/http"
	"time"

	"markdown-notes/internal/config"
	"markdown-notes/internal/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CREATE NOTE
func CreateNote(c *gin.Context) {
	// get collection AFTER DB is connected
	notesCollection := config.DB.Collection("notes")

	var input struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}

	if err := c.BindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	userIDHex := c.GetString("userID")
	userID, err := primitive.ObjectIDFromHex(userIDHex)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	note := models.Note{
		ID:        primitive.NewObjectID(),
		Title:     input.Title,
		Content:   input.Content,
		UserID:    userID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err = notesCollection.InsertOne(context.TODO(), note)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create note"})
		return
	}

	c.JSON(http.StatusCreated, note)
}

// GET ALL NOTES FOR LOGGED-IN USER
func GetNotes(c *gin.Context) {
	// get collection AFTER DB is connected
	notesCollection := config.DB.Collection("notes")

	userIDHex := c.GetString("userID")
	userID, err := primitive.ObjectIDFromHex(userIDHex)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	cursor, err := notesCollection.Find(
		context.TODO(),
		bson.M{"user_id": userID},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notes"})
		return
	}

	var notes []models.Note
	if err := cursor.All(context.TODO(), &notes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read notes"})
		return
	}

	c.JSON(http.StatusOK, notes)
}
