package utils

import (
	"time"

	"github.com/nadhir-dev/url-shortener/internal/domain"
)

func GetDefault[T string|time.Time|domain.Visibility](v T,d T)T{
	var zero T
	if v == zero {
		return d
	}
	return v
}
