package handlers

import (
	"MoodTracker/internal/storage"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Auth struct {
	Login    string `JSON:"login"`
	Password string `JSON:"password"`
}

type AuthHandler struct {
	storage storage.AuthStorage
}

type MoodHandler struct {
	moodStorage storage.MoodStorage
}

func NewAuthHandler(storage storage.AuthStorage) *AuthHandler {
	return &AuthHandler{storage: storage}
}

func NewMoodHandler(storage storage.MoodStorage) *MoodHandler {
	return &MoodHandler{moodStorage: storage}
}

func (h* AuthHandler) Register(c* gin.Context) {
	var req Auth
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return 
	}

	if err := h.storage.CreateUser(req.Login,req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "User created"})
}

func (h* AuthHandler) Login(c *gin.Context) {
	var req Auth 
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := h.storage.CheckUser(req.Login,req.Password); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Login failed"})
		return
	}

	c.JSON(http.StatusOK,gin.H{"status": "Logged in"})
}

func (h* MoodHandler) AddMood(c *gin.Context) {
	var req struct {
		UserID int    `json:"user_id" binding:"required"`
        Status string `json:"status" binding:"required"`
        Note   string `json:"note"`
        Date   string `json:"date" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	mood, err := h.moodStorage.CreateMood(req.UserID,req.Status,req.Note,req.Date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK,mood)
}

func (h *MoodHandler) UpdateMood(c *gin.Context) {
	moodID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mood ID"})
		return
	}

	var updateData struct {
		Status string `json:"status" binding:"omitempty,oneof=happy neutral sad"`
        Note   string `json:"note" binding:"omitempty,max=500"`
	}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.moodStorage.UpdateMood(moodID, updateData.Status,updateData.Note); err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error": "Update failed"})
		return
	}

	c.JSON(http.StatusOK,gin.H{"status": "updated"})
}

func (h *MoodHandler) DeleteMood(c *gin.Context) {
    moodID, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mood ID"})
        return
    }

    if err := h.moodStorage.DeleteMood(moodID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"status": "Deleted"})
}

func (h* MoodHandler) GetMoodsByUser(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return 
	}

	status := c.Query("status")
	date := c.Query("date")

	moods, err := h.moodStorage.GetMoodsByUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	filteredMoods := make([]storage.Mood, 0)
    for _, mood := range moods {
        if (status == "" || mood.Status == status) &&
           (date == "" || mood.Date == date) {
            filteredMoods = append(filteredMoods, mood)
        }
    }

	c.JSON(http.StatusOK,gin.H{
		"count": len(filteredMoods),
		"data": filteredMoods,
	})
}