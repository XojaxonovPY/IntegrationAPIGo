package main

import (
	"BackendProject/apps"
	"BackendProject/core"
	"BackendProject/db"
	"BackendProject/docs"
	"BackendProject/services"
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func setupCORS(app *gin.Engine) {
	app.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:   []string{"Content-Length"},
		//AllowCredentials: true,
		MaxAge: 12 * time.Hour,
	}))
}
func getSwagger(app *gin.Engine) {
	docs.SwaggerInfo.Title = "Deribite API"
	docs.SwaggerInfo.Description = "Deribite API"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	app.GET("/docs/*any", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})
}

func main() {
	config := core.LoadConfig()
	DB, err := db.ConnectionDB(config.DbType, config.DBurl)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	go services.FetchCryptoPrice(DB)
	app := gin.Default()
	setupCORS(app)
	apps.MainRouter(app)
	getSwagger(app)
	err = app.Run(":8000")
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
