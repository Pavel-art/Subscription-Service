package api

import (
	"SubscriptionService/internal/api/dto"
	"SubscriptionService/internal/application/app_interfaces"
	"SubscriptionService/internal/core/models"
	"SubscriptionService/pkg/validate"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type Handler struct {
	route        *gin.Engine
	service      app_interfaces.ISubService
	customLogger *zerolog.Logger
}

func NewHandler(r *gin.Engine, s app_interfaces.ISubService, l *zerolog.Logger) *Handler {
	handler := &Handler{
		route:        r,
		service:      s,
		customLogger: l,
	}
	handler.registerRoutes()
	return handler
}

func (h *Handler) registerRoutes() {
	h.route.GET("/health", h.Health)

	api := h.route.Group("/api/v1")
	{
		subs := api.Group("/subscriptions")
		{
			subs.POST("", h.Create)
			subs.GET("/cost", h.CalculateCost)
			subs.GET("/:id", h.GetById)
			subs.GET("", h.GetAll)
			subs.PUT("/:id", h.Update)
			subs.DELETE("/:id", h.Delete)
		}
	}
}

func (h *Handler) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func (h *Handler) Create(ctx *gin.Context) {
	h.customLogger.Debug().Msg("Create subscription: started")

	var request dto.CreateSubscriptionRequest
	if !bindAndValidateJSON(ctx, &request) {
		return
	}

	created, err := h.service.Create(ctx, request)
	if err != nil {
		h.customLogger.Error().Err(err).Msg("Create subscription: service error")
		status := http.StatusInternalServerError
		if isValidationError(err) {
			status = http.StatusBadRequest
		}
		ctx.JSON(status, gin.H{"error": err.Error()})
		return
	}

	h.customLogger.Info().
		Str("service", created.ServiceName).
		Str("createdId", created.Id.String()).
		Msg("Create subscription: created")

	ctx.JSON(http.StatusCreated, created)
}

func (h *Handler) GetById(ctx *gin.Context) {
	h.customLogger.Debug().Msg("Get subscription by id: started")

	idStr := ctx.Param("id")
	if idStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id format"})
		return
	}

	sub, err := h.service.GetById(ctx, id)
	if err != nil {
		h.customLogger.Error().Err(err).Str("id", id.String()).Msg("Get subscription by id: service error")
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, sub)
}

func (h *Handler) GetAll(ctx *gin.Context) {
	var query dto.ListSubscriptionsQuery
	if !bindAndValidateQuery(ctx, &query) {
		return
	}

	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 100 {
		query.PageSize = 20
	}

	res, err := h.service.GetAll(ctx, query)
	if err != nil {
		h.customLogger.Error().Err(err).Msg("Get all subscriptions: service error")
		if strings.Contains(err.Error(), "invalid UUID") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get all subscriptions"})
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func (h *Handler) Update(ctx *gin.Context) {
	idS := ctx.Param("id")
	id, err := uuid.Parse(idS)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id format"})
		return
	}

	var request dto.UpdateSubscriptionRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": err.Error()})
		return
	}
	if err := validate.Struct(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "validation failed", "details": err.Error()})
		return
	}

	updated, err := h.service.Update(ctx, id, request)
	if err != nil {
		status := http.StatusInternalServerError
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		} else if isValidationError(err) {
			status = http.StatusBadRequest
		}
		ctx.JSON(status, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, updated)
}

func (h *Handler) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id format"})
		return
	}

	if err := h.service.Delete(ctx, id); err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}

func (h *Handler) CalculateCost(ctx *gin.Context) {
	var request dto.CostCalculationQueryRequest
	if !bindAndValidateQuery(ctx, &request) {
		return
	}

	totalCost, err := h.service.CalculateTotalCost(ctx, request)
	if err != nil {
		h.customLogger.Error().Err(err).Msg("Calculate cost: service error")
		if strings.Contains(err.Error(), "invalid UUID") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to calculate total cost"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_cost": totalCost,
		"currency":   "RUB",
		"filters":    request,
	})
}

func isValidationError(err error) bool {
	return errors.Is(err, models.ErrServiceNameRequired) ||
		errors.Is(err, models.ErrPriceInvalid) ||
		errors.Is(err, models.ErrStartDateRequired) ||
		errors.Is(err, models.ErrEndDateBeforeStart)
}
