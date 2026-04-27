package app

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"svc-repo/internal/product"
	producthandler "svc-repo/internal/product/handler"
	productrepo "svc-repo/internal/product/repo"
	productservice "svc-repo/internal/product/service"
	productservicecache "svc-repo/internal/product/servicecache"
	shareddb "svc-repo/internal/shared/db"
	"svc-repo/internal/shared/redisx"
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

	var svc producthandler.Service = productService
	if cfg, ok := redisx.ConfigFromEnv(); ok {
		redisClient := redisx.NewClient(cfg)
		cache := productservicecache.NewRedisCache(redisClient)
		svc = productservicecache.New(productService, cache, productservicecache.ConfigFromEnv())
	}

	productHandler := producthandler.New(svc)

	return &App{
		Router: NewRouter(productHandler),
		DB:     gdb,
	}, nil
}
