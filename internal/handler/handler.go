package handler

import (
	"context"
	"derebit-index-tracker/internal/model"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Service interface {
	GetAllByTicker(ctx context.Context, ticker string, offset int, limit int) ([]model.IndexData, error)
	GetLatestByTicker(ctx context.Context, ticker string) (model.IndexData, error)
	GetByDateRange(ctx context.Context, ticker string, from int64, to int64) ([]model.IndexData, error)
}

type Handler struct {
	service Service
}

func New(s Service) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1/prices")
	{
		v1.GET("", h.getAllByTicker)
		v1.GET("/latest", h.getLatestByTicker)
		v1.GET("/filter", h.getByDateRange)
	}
}

func (h *Handler) getAllByTicker(c *gin.Context) {
	ticker := strings.TrimSpace(c.Query("ticker"))
	if ticker == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'ticker' is required"})
		return
	}

	offset, err := parseIntFromQuery(c.Query("offset"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid 'offset' query parameter"})
		return
	}

	limit, err := parseIntFromQuery(c.Query("limit"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid 'limit' query parameter"})
		return
	}

	data, err := h.service.GetAllByTicker(c.Request.Context(), ticker, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get prices"})
		return
	}

	c.JSON(http.StatusOK, toIndexDataResponseList(data))
}

func (h *Handler) getLatestByTicker(c *gin.Context) {
	ticker := strings.TrimSpace(c.Query("ticker"))
	if ticker == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'ticker' is required"})
		return
	}

	item, err := h.service.GetLatestByTicker(c.Request.Context(), ticker)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "price record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get latest price"})
		return
	}

	c.JSON(http.StatusOK, toIndexDataResponse(item))
}

func (h *Handler) getByDateRange(c *gin.Context) {
	ticker := strings.TrimSpace(c.Query("ticker"))
	if ticker == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'ticker' is required"})
		return
	}

	from, err := parseInt64FromQuery(c.Query("from"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid 'from' query parameter"})
		return
	}

	to := int64(math.MaxInt64)
	rawTo := strings.TrimSpace(c.Query("to"))
	if rawTo != "" {
		var err error
		to, err = strconv.ParseInt(rawTo, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid 'to' query parameter"})
			return
		}
	}

	data, err := h.service.GetByDateRange(c.Request.Context(), ticker, from, to)
	if err != nil {
		if errors.Is(err, model.ErrInvalidRange) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get prices by date range"})
		return
	}

	c.JSON(http.StatusOK, toIndexDataResponseList(data))
}

func parseIntFromQuery(query string) (int, error) {
	if strings.TrimSpace(query) == "" {
		return 0, nil
	}

	return strconv.Atoi(query)
}

func parseInt64FromQuery(query string) (int64, error) {
	if strings.TrimSpace(query) == "" {
		return 0, nil
	}

	return strconv.ParseInt(query, 10, 64)
}
