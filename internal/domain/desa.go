package domain

import (
	"time"
)

type Desa struct {
	ID            int64     `json:"-"`
	Code          int32     `json:"code"`
	Name          string    `json:"name"`
	ZipCode       int32     `json:"kodepos"`
	KecamatanCode int64     `json:"-"`
	CreatedAt     time.Time `json:"-"`
	UpdatedAt     time.Time `json:"-"`
}
