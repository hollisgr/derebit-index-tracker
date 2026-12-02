package handler

import "derebit-index-tracker/internal/model"

type indexDataResponse struct {
	Ticker    string  `json:"ticker"`
	Price     float64 `json:"price"`
	Timestamp int64   `json:"timestamp"`
}

func toIndexDataResponse(item model.IndexData) indexDataResponse {
	return indexDataResponse{
		Ticker:    item.Ticker,
		Price:     item.Price,
		Timestamp: item.Timestamp,
	}
}

func toIndexDataResponseList(items []model.IndexData) []indexDataResponse {
	res := make([]indexDataResponse, 0, len(items))
	for _, item := range items {
		res = append(res, toIndexDataResponse(item))
	}
	return res
}
