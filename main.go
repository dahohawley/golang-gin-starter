package main

import (
	"log"
	"os"
	"sales/config"
	"sales/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env")
	}
	// Koneksi ke db
	config.ConnectDatabases()

	/* Setup Routing */
	r := gin.Default()
	routes.RegisterRoutes(r)

	/* Run Application */
	appPort := os.Getenv("APP_PORT")
	r.Run(":" + appPort)
}
