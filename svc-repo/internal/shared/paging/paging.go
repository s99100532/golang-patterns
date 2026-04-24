package paging

import (
	"net/http"
	"strconv"
)

type Params struct {
	Limit  int
	Offset int
}

type Config struct {
	DefaultLimit int
	MaxLimit     int
}

func DefaultConfig() Config {
	return Config{
		DefaultLimit: 25,
		MaxLimit:     100,
	}
}

func Parse(r *http.Request, cfg Config) (Params, error) {
	limit := cfg.DefaultLimit
	offset := 0

	if raw := r.URL.Query().Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return Params{}, ErrInvalidParam("limit")
		}
		if v > cfg.MaxLimit {
			v = cfg.MaxLimit
		}
		limit = v
	}

	if raw := r.URL.Query().Get("offset"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			return Params{}, ErrInvalidParam("offset")
		}
		offset = v
	}

	return Params{Limit: limit, Offset: offset}, nil
}

type ParamError struct{ Name string }

func (e ParamError) Error() string { return "invalid param: " + e.Name }

func ErrInvalidParam(name string) error { return ParamError{Name: name} }
