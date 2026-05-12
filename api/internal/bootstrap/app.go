package bootstrap

import (
	"wemoove-data-api/api/database"

	"github.com/gin-gonic/gin"
)


func NewApp() *gin.Engine {
	database.ConnectMongo()

	container := BuildContainer()

	r := gin.Default()

	SetupRoutes(r, container)

	return r
}