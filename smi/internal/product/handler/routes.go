package handler

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRoutes, h *Handler) {
	r.POST("/products", h.Create)
	r.GET("/products", h.List)
	r.GET("/products/:id", h.Get)
	r.PATCH("/products/:id", h.Patch)
	r.DELETE("/products/:id", h.Delete)
}

