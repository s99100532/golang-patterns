package app

import (
	"github.com/gin-gonic/gin"

	"svc-repo/internal/product"
	producthandler "svc-repo/internal/product/handler"
	productrepo "svc-repo/internal/product/repo"
	productservice "svc-repo/internal/product/service"
	shareddb "svc-repo/internal/shared/db"
)

func BuildRouter(cfg shareddb.Config) (*gin.Engine, error) {
	gdb, err := shareddb.Open(cfg)
	if err != nil {
		return nil, err
	}

	if err := gdb.AutoMigrate(&product.Product{}); err != nil {
		return nil, err
	}

	productRepo := productrepo.New(gdb)
	productService := productservice.New(productRepo)
	productHandler := producthandler.New(productService)

	return NewRouter(productHandler), nil
}

func BuildRouterFromEnv() (*gin.Engine, error) {
	return BuildRouter(shareddb.ConfigFromEnv())
}
