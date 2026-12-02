package model

import "errors"

var (
	ErrNotFound     = errors.New("record not found")
	ErrInvalidRange = errors.New("from timestamp cannot be greater than to timestamp")
)

type IndexData struct {
	ID        int64
	Ticker    string
	Price     float64
	Timestamp int64
}
