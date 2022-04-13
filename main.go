package main

import (
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/romitou/pegasus/routers"
	"github.com/romitou/pegasus/routers/oauth"
	"github.com/romitou/pegasus/storage"
	"github.com/romitou/pegasus/structs"
	"log"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	storage.Users = make(map[string]*structs.User)
	engine := gin.Default()
	engine.LoadHTMLGlob("templates/*")
	engine.GET("/oauth/authorize", oauth.Authorize)
	engine.POST("/oauth/authorize", oauth.Authorize)
	engine.POST("/oauth/token", oauth.Token)
	engine.GET("/api/core/me", oauth.Me)
	engine.NoRoute(routers.Index)
	engine.Static("/assets", "./assets")
	engine.Run(":8080")
}
