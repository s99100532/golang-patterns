package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"smi/internal/product"
	"smi/internal/product/service"
	"smi/internal/shared/httpx"
)

// Endpoint SMIs (single-method interfaces)
type ProductCreateSvc interface {
	Create(ctx context.Context, in service.CreateInput) (product.Product, error)
}

type ProductGetSvc interface {
	Get(ctx context.Context, id uint) (product.Product, error)
}

type ProductListSvc interface {
	List(ctx context.Context, in service.ListInput) ([]product.Product, error)
}

type ProductPatchSvc interface {
	Patch(ctx context.Context, id uint, in service.PatchInput) (product.Product, error)
}

type ProductDeleteSvc interface {
	Delete(ctx context.Context, id uint) error
}

type Handler struct {
	create ProductCreateSvc
	get    ProductGetSvc
	list   ProductListSvc
	patch  ProductPatchSvc
	del    ProductDeleteSvc
}

func New(create ProductCreateSvc, get ProductGetSvc, list ProductListSvc, patch ProductPatchSvc, del ProductDeleteSvc) *Handler {
	return &Handler{create: create, get: get, list: list, patch: patch, del: del}
}

func (h *Handler) Create(c *gin.Context) {
	var req createProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	if err := req.validate(); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}

	p, err := h.create.Create(c.Request.Context(), service.CreateInput{
		Name:       strings.TrimSpace(req.Name),
		SKU:        strings.TrimSpace(req.SKU),
		PriceCents: req.PriceCents,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, newProductResponse(p))
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	p, err := h.get.Get(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, newProductResponse(p))
}

func (h *Handler) List(c *gin.Context) {
	limit, err := parseOptionalInt(c.Query("limit"), "limit", 1)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}

	offset, err := parseOptionalInt(c.Query("offset"), "offset", 0)
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}

	minPrice, err := parseOptionalInt64(c.Query("min_price"), "min_price")
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}

	maxPrice, err := parseOptionalInt64(c.Query("max_price"), "max_price")
	if err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}

	if minPrice != nil && maxPrice != nil && *minPrice > *maxPrice {
		httpx.BadRequest(c, "min_price must be <= max_price")
		return
	}

	products, err := h.list.List(c.Request.Context(), service.ListInput{
		Query:    strings.TrimSpace(c.Query("query")),
		MinPrice: minPrice,
		MaxPrice: maxPrice,
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, newProductResponses(products))
}

func (h *Handler) Patch(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req patchProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}
	if err := req.validate(); err != nil {
		httpx.BadRequest(c, err.Error())
		return
	}

	p, err := h.patch.Patch(c.Request.Context(), id, service.PatchInput{
		Name:       req.Name,
		SKU:        req.SKU,
		PriceCents: req.PriceCents,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, newProductResponse(p))
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.del.Delete(c.Request.Context(), id); err != nil {
		writeServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func parseID(c *gin.Context) (uint, bool) {
	raw := c.Param("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		httpx.BadRequest(c, "invalid path param: id")
		return 0, false
	}
	return uint(id), true
}

func parseOptionalInt64(raw, name string) (*int64, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, errors.New("invalid query param: " + name)
	}
	if v < 0 {
		return nil, errors.New(name + " must be >= 0")
	}

	return &v, nil
}

func parseOptionalInt(raw, name string, min int) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return 0, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errors.New("invalid query param: " + name)
	}
	if v < min {
		return 0, errors.New(name + " must be >= " + strconv.Itoa(min))
	}

	return v, nil
}

func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		httpx.NotFound(c, err.Error())
	case errors.Is(err, service.ErrSKUConflict):
		httpx.Conflict(c, err.Error())
	default:
		httpx.Internal(c)
	}
}

