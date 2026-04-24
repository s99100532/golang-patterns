package app

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"svc-repo/internal/product"
	producthandler "svc-repo/internal/product/handler"
	productrepo "svc-repo/internal/product/repo"
	productservice "svc-repo/internal/product/service"
	shareddb "svc-repo/internal/shared/db"
)

// App is the HTTP server surface plus resources held for the process lifetime.
type App struct {
	Router *gin.Engine
	DB     *gorm.DB
}

// Build opens the DB from environment config, runs migrations, wires the product stack, and returns the app.
func Build() (*App, error) {
	gdb, err := shareddb.Open(shareddb.ConfigFromEnv())
	if err != nil {
		return nil, err
	}

	if err := gdb.AutoMigrate(&product.Product{}); err != nil {
		return nil, err
	}

	productRepo := productrepo.New(gdb)
	productService := productservice.New(productRepo)
	productHandler := producthandler.New(productService)

	return &App{
		Router: NewRouter(productHandler),
		DB:     gdb,
	}, nil
}
