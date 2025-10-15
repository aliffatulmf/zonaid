package domain

import (
	"time"
)

type Kota struct {
	ID           int64     `json:"-"`
	Code         int32     `json:"code"`
	Name         string    `json:"name"`
	ProvinsiCode int64     `json:"-"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}
