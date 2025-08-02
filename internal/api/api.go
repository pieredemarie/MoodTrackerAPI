package api

import (
	"MoodTracker/internal/handlers"
	"MoodTracker/internal/storage"

	"github.com/gin-gonic/gin"
)

type API struct {
    addr   string
    router *gin.Engine
    handlers struct {
        auth *handlers.AuthHandler
        mood *handlers.MoodHandler
    }
}

func NewAPI(
    addr string,
    authStorage storage.AuthStorage,
    moodStorage storage.MoodStorage,
) *API {
    api := &API{
        addr:   addr,
        router: gin.Default(),
    }
    
    api.handlers.auth = handlers.NewAuthHandler(authStorage)
    api.handlers.mood = handlers.NewMoodHandler(moodStorage)
    
    return api
}

func (api* API) SettleRoutes() {
	api.router.POST("/register",api.handlers.auth.Register)
	api.router.POST("/login",api.handlers.auth.Login)
	
	moodGroup := api.router.Group("/moods") 
	{
		moodGroup.POST("/", api.handlers.mood.AddMood)
		moodGroup.GET("/", api.handlers.mood.GetMoodsByUser)
		moodGroup.DELETE("/:id",api.handlers.mood.DeleteMood)
		moodGroup.PUT("/:id", api.handlers.mood.UpdateMood)
	}
}


func (api* API) ListenAndServe() error {
	return api.router.Run(api.addr)
}


