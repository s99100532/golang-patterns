package service

import "errors"

var (
	ErrNotFound    = errors.New("product not found")
	ErrSKUConflict = errors.New("sku conflict")
)

