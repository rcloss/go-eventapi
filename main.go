package main

import (
	"goapi/db"
	"goapi/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()

	db.InitDB()

	routes.RegisterRoutes(server)

	server.Run(":8080")
}

