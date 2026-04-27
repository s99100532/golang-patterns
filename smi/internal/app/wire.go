package app

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"smi/internal/product"
	producthandler "smi/internal/product/handler"
	productrepo "smi/internal/product/repo"
	productservice "smi/internal/product/service"
	productservicecache "smi/internal/product/servicecache"
	shareddb "smi/internal/shared/db"
	"smi/internal/shared/redisx"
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

	// Service depends on single-method repo interfaces. The concrete repo satisfies them all.
	productService := productservice.New(
		productRepo, // ProductCreator
		productRepo, // ProductByIDGetter
		productRepo, // ProductBySKUGetter
		productRepo, // ProductUpdater
		productRepo, // ProductLister
		productRepo, // ProductDeleter
	)

	// Handler depends on endpoint single-method interfaces. The concrete service satisfies them all.
	var svc producthandler.ProductCreateSvc = productService
	var getSvc producthandler.ProductGetSvc = productService
	var listSvc producthandler.ProductListSvc = productService
	var patchSvc producthandler.ProductPatchSvc = productService
	var delSvc producthandler.ProductDeleteSvc = productService

	// Optional cache decorator (matches svc-repo behavior).
	if cfg, ok := redisx.ConfigFromEnv(); ok {
		redisClient := redisx.NewClient(cfg)
		cache := productservicecache.NewRedisCache(redisClient)
		cached := productservicecache.New(productService, cache, productservicecache.ConfigFromEnv())

		svc = cached
		getSvc = cached
		listSvc = cached
		patchSvc = cached
		delSvc = cached
	}

	productHandler := producthandler.New(svc, getSvc, listSvc, patchSvc, delSvc)

	return &App{
		Router: NewRouter(productHandler),
		DB:     gdb,
	}, nil
}

