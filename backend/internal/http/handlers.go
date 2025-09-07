package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/agora-ethIstanbul/agora-otc-backend/internal"
	"github.com/agora-ethIstanbul/agora-otc-backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// Handlers contains all HTTP handlers
type Handlers struct {
	dealService       services.DealService
	settlementService services.SettlementService
}

// NewHandlers creates new HTTP handlers
func NewHandlers(dealService services.DealService, settlementService services.SettlementService) *Handlers {
	return &Handlers{
		dealService:       dealService,
		settlementService: settlementService,
	}
}

// Health handles health check requests
func (h *Handlers) Health(c *gin.Context) {
	response := internal.HealthResponse{
		Status:      "ok",
		Version:     "1.0.0",
		Environment: "development", // TODO: Get from config
		Timestamp:   time.Now(),
		Services: map[string]string{
			"database": "ok",
			"yellow":   "ok",
			"ethereum": "ok",
			"polygon":  "ok",
		},
	}

	c.JSON(http.StatusOK, internal.APIResponse{
		Success: true,
		Data:    response,
	})
}

// CreateDeal handles deal creation requests
func (h *Handlers) CreateDeal(c *gin.Context) {
	var req internal.CreateDealRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Msg("Invalid create deal request")
		c.JSON(http.StatusBadRequest, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "INVALID_REQUEST",
				Message: "Invalid request format",
				Details: err.Error(),
			},
		})
		return
	}

	// Get maker address from context (would be set by auth middleware)
	makerAddr := h.extractUserAddress(c)
	if makerAddr == "" {
		c.JSON(http.StatusUnauthorized, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Authentication required",
			},
		})
		return
	}

	// Create deal
	deal, err := h.dealService.CreateDeal(c.Request.Context(), makerAddr, req)
	if err != nil {
		log.Error().Err(err).Str("maker", makerAddr).Msg("Failed to create deal")

		var statusCode int
		var errorCode string
		var errorMsg string

		switch {
		case strings.Contains(err.Error(), "invalid"):
			statusCode = http.StatusBadRequest
			errorCode = "INVALID_DEAL"
			errorMsg = "Invalid deal parameters"
		case strings.Contains(err.Error(), "insufficient"):
			statusCode = http.StatusBadRequest
			errorCode = "INSUFFICIENT_BALANCE"
			errorMsg = "Insufficient token balance"
		default:
			statusCode = http.StatusInternalServerError
			errorCode = "INTERNAL_ERROR"
			errorMsg = "Failed to create deal"
		}

		c.JSON(statusCode, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    errorCode,
				Message: errorMsg,
				Details: err.Error(),
			},
		})
		return
	}

	log.Info().
		Str("deal_id", deal.ID.String()).
		Str("maker", makerAddr).
		Msg("Deal created successfully")

	c.JSON(http.StatusCreated, internal.APIResponse{
		Success: true,
		Data:    deal,
	})
}

// GetDeal handles get deal requests
func (h *Handlers) GetDeal(c *gin.Context) {
	dealIDStr := c.Param("id")
	dealID, err := uuid.Parse(dealIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "INVALID_DEAL_ID",
				Message: "Invalid deal ID format",
			},
		})
		return
	}

	userAddr := h.extractUserAddress(c)

	deal, err := h.dealService.GetDeal(c.Request.Context(), dealID, userAddr)
	if err != nil {
		log.Error().Err(err).Str("deal_id", dealIDStr).Msg("Failed to get deal")

		var statusCode int
		var errorCode string
		var errorMsg string

		switch {
		case strings.Contains(err.Error(), "not found"):
			statusCode = http.StatusNotFound
			errorCode = "DEAL_NOT_FOUND"
			errorMsg = "Deal not found"
		case strings.Contains(err.Error(), "not authorized"):
			statusCode = http.StatusForbidden
			errorCode = "NOT_AUTHORIZED"
			errorMsg = "Not authorized to view this deal"
		default:
			statusCode = http.StatusInternalServerError
			errorCode = "INTERNAL_ERROR"
			errorMsg = "Failed to get deal"
		}

		c.JSON(statusCode, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    errorCode,
				Message: errorMsg,
			},
		})
		return
	}

	c.JSON(http.StatusOK, internal.APIResponse{
		Success: true,
		Data:    deal,
	})
}

// ListDeals handles list deals requests
func (h *Handlers) ListDeals(c *gin.Context) {
	// Parse query parameters
	visibility := c.Query("visibility")
	status := c.Query("status")
	maker := c.Query("maker")
	baseToken := c.Query("base_token")
	quoteToken := c.Query("quote_token")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	// Build filters
	filters := services.DealFilters{
		NotExpired: c.DefaultQuery("not_expired", "true") == "true",
	}

	if visibility != "" {
		vis := internal.Visibility(strings.ToUpper(visibility))
		filters.Visibility = &vis
	}

	if status != "" {
		stat := internal.DealStatus(strings.ToUpper(status))
		filters.Status = &stat
	}

	if maker != "" {
		filters.Maker = &maker
	}

	if baseToken != "" {
		filters.BaseToken = &baseToken
	}

	if quoteToken != "" {
		filters.QuoteToken = &quoteToken
	}

	// For private deals, only show to authenticated users
	userAddr := h.extractUserAddress(c)

	deals, total, err := h.dealService.ListDeals(c.Request.Context(), filters, limit, (page-1)*limit, userAddr)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list deals")
		c.JSON(http.StatusInternalServerError, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "INTERNAL_ERROR",
				Message: "Failed to list deals",
			},
		})
		return
	}

	totalPages := (total + limit - 1) / limit

	c.JSON(http.StatusOK, internal.APIResponse{
		Success: true,
		Data:    deals,
		Meta: &internal.Meta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// FillDeal handles fill deal requests
func (h *Handlers) FillDeal(c *gin.Context) {
	dealIDStr := c.Param("id")
	dealID, err := uuid.Parse(dealIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "INVALID_DEAL_ID",
				Message: "Invalid deal ID format",
			},
		})
		return
	}

	var req internal.FillDealRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "INVALID_REQUEST",
				Message: "Invalid request format",
				Details: err.Error(),
			},
		})
		return
	}

	userAddr := h.extractUserAddress(c)
	if userAddr == "" {
		c.JSON(http.StatusUnauthorized, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Authentication required",
			},
		})
		return
	}

	// Validate taker address matches authenticated user
	if !strings.EqualFold(req.TakerAddress, userAddr) {
		c.JSON(http.StatusForbidden, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "FORBIDDEN",
				Message: "Taker address must match authenticated user",
			},
		})
		return
	}

	err = h.dealService.FillDeal(c.Request.Context(), dealID, req.TakerAddress, req.QuoteProof)
	if err != nil {
		log.Error().Err(err).Str("deal_id", dealIDStr).Str("taker", req.TakerAddress).Msg("Failed to fill deal")

		var statusCode int
		var errorCode string
		var errorMsg string

		switch {
		case strings.Contains(err.Error(), "not found"):
			statusCode = http.StatusNotFound
			errorCode = "DEAL_NOT_FOUND"
			errorMsg = "Deal not found"
		case strings.Contains(err.Error(), "not authorized"), strings.Contains(err.Error(), "not whitelisted"):
			statusCode = http.StatusForbidden
			errorCode = "NOT_AUTHORIZED"
			errorMsg = "Not authorized to fill this deal"
		case strings.Contains(err.Error(), "already filled"):
			statusCode = http.StatusConflict
			errorCode = "DEAL_ALREADY_FILLED"
			errorMsg = "Deal already filled"
		case strings.Contains(err.Error(), "expired"):
			statusCode = http.StatusBadRequest
			errorCode = "DEAL_EXPIRED"
			errorMsg = "Deal has expired"
		default:
			statusCode = http.StatusInternalServerError
			errorCode = "INTERNAL_ERROR"
			errorMsg = "Failed to fill deal"
		}

		c.JSON(statusCode, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    errorCode,
				Message: errorMsg,
				Details: err.Error(),
			},
		})
		return
	}

	log.Info().
		Str("deal_id", dealIDStr).
		Str("taker", req.TakerAddress).
		Msg("Deal filled successfully")

	c.JSON(http.StatusOK, internal.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"message": "Deal filled successfully",
			"deal_id": dealID,
		},
	})
}

// CancelDeal handles cancel deal requests
func (h *Handlers) CancelDeal(c *gin.Context) {
	dealIDStr := c.Param("id")
	dealID, err := uuid.Parse(dealIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "INVALID_DEAL_ID",
				Message: "Invalid deal ID format",
			},
		})
		return
	}

	userAddr := h.extractUserAddress(c)
	if userAddr == "" {
		c.JSON(http.StatusUnauthorized, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Authentication required",
			},
		})
		return
	}

	err = h.dealService.CancelDeal(c.Request.Context(), dealID, userAddr)
	if err != nil {
		log.Error().Err(err).Str("deal_id", dealIDStr).Str("maker", userAddr).Msg("Failed to cancel deal")

		var statusCode int
		var errorCode string
		var errorMsg string

		switch {
		case strings.Contains(err.Error(), "not found"):
			statusCode = http.StatusNotFound
			errorCode = "DEAL_NOT_FOUND"
			errorMsg = "Deal not found"
		case strings.Contains(err.Error(), "not maker"):
			statusCode = http.StatusForbidden
			errorCode = "NOT_MAKER"
			errorMsg = "Only the maker can cancel the deal"
		case strings.Contains(err.Error(), "not pending"):
			statusCode = http.StatusBadRequest
			errorCode = "INVALID_STATUS"
			errorMsg = "Only pending deals can be canceled"
		default:
			statusCode = http.StatusInternalServerError
			errorCode = "INTERNAL_ERROR"
			errorMsg = "Failed to cancel deal"
		}

		c.JSON(statusCode, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    errorCode,
				Message: errorMsg,
			},
		})
		return
	}

	log.Info().
		Str("deal_id", dealIDStr).
		Str("maker", userAddr).
		Msg("Deal canceled successfully")

	c.JSON(http.StatusOK, internal.APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"message": "Deal canceled successfully",
			"deal_id": dealID,
		},
	})
}

// RequestSettlement handles settlement requests
func (h *Handlers) RequestSettlement(c *gin.Context) {
	var req internal.SettlementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "INVALID_REQUEST",
				Message: "Invalid request format",
				Details: err.Error(),
			},
		})
		return
	}

	userAddr := h.extractUserAddress(c)
	if userAddr == "" {
		c.JSON(http.StatusUnauthorized, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "UNAUTHORIZED",
				Message: "Authentication required",
			},
		})
		return
	}

	response, err := h.settlementService.RequestSettlement(c.Request.Context(), req, userAddr)
	if err != nil {
		log.Error().Err(err).Str("deal_id", req.DealID.String()).Msg("Failed to request settlement")

		c.JSON(http.StatusInternalServerError, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "SETTLEMENT_FAILED",
				Message: "Failed to request settlement",
				Details: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, internal.APIResponse{
		Success: true,
		Data:    response,
	})
}

// GetSettlement handles get settlement requests
func (h *Handlers) GetSettlement(c *gin.Context) {
	dealIDStr := c.Param("deal_id")
	dealID, err := uuid.Parse(dealIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "INVALID_DEAL_ID",
				Message: "Invalid deal ID format",
			},
		})
		return
	}

	settlement, err := h.settlementService.GetSettlement(c.Request.Context(), dealID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, internal.APIResponse{
				Success: false,
				Error: &internal.APIError{
					Code:    "SETTLEMENT_NOT_FOUND",
					Message: "Settlement not found",
				},
			})
			return
		}

		c.JSON(http.StatusInternalServerError, internal.APIResponse{
			Success: false,
			Error: &internal.APIError{
				Code:    "INTERNAL_ERROR",
				Message: "Failed to get settlement",
			},
		})
		return
	}

	c.JSON(http.StatusOK, internal.APIResponse{
		Success: true,
		Data:    settlement,
	})
}

// extractUserAddress extracts user address from context
// In a real implementation, this would be set by an authentication middleware
func (h *Handlers) extractUserAddress(c *gin.Context) string {
	// Check for address in header
	if addr := c.GetHeader("X-User-Address"); addr != "" {
		return addr
	}

	// Check for address in context (set by auth middleware)
	if addr, exists := c.Get("user_address"); exists {
		if addrStr, ok := addr.(string); ok {
			return addrStr
		}
	}

	// For demo purposes, allow passing address as query parameter
	if addr := c.Query("user_address"); addr != "" {
		return addr
	}

	return ""
}

// middleware for request logging
func (h *Handlers) LoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	})
}

// CORS middleware
func (h *Handlers) CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-User-Address")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
