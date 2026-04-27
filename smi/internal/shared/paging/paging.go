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

func normalizeConfig(cfg Config) Config {
	def := DefaultConfig()
	if cfg.DefaultLimit <= 0 {
		cfg.DefaultLimit = def.DefaultLimit
	}
	if cfg.MaxLimit <= 0 {
		cfg.MaxLimit = def.MaxLimit
	}
	if cfg.MaxLimit < cfg.DefaultLimit {
		cfg.MaxLimit = cfg.DefaultLimit
	}
	return cfg
}

func Parse(r *http.Request, cfg Config) (Params, error) {
	cfg = normalizeConfig(cfg)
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

