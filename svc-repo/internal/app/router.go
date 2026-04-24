package app

import (
	"github.com/gin-gonic/gin"

	producthandler "svc-repo/internal/product/handler"
)

func NewRouter(productHandler *producthandler.Handler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	producthandler.RegisterRoutes(router, productHandler)

	return router
}
