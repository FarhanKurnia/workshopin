package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/config"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/pagination"
	"github.com/workshopin/backend/pkg/response"
)

// TransactionHandler handles HTTP requests for payment transaction operations.
type TransactionHandler struct {
	transactionService services.TransactionService
	paymentConfig      *config.PaymentConfig
}

// NewTransactionHandler creates a new TransactionHandler instance.
func NewTransactionHandler(transactionService services.TransactionService, paymentConfig *config.PaymentConfig) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
		paymentConfig:      paymentConfig,
	}
}

// Create godoc
// @Summary Create a payment transaction
// @Description Create a new payment transaction for a participant registration.
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body dto.CreateTransactionRequest true "Create transaction request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/payments/create [post]
func (h *TransactionHandler) Create(c *gin.Context) {
	var req dto.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responseBadRequest(c, err)
		return
	}

	result, err := h.transactionService.Create(req, h.paymentConfig)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, result)
}

// GetByUUID godoc
// @Summary Get transaction by UUID
// @Description Returns a transaction by UUID.
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param uuid path string true "Transaction UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/transactions/{uuid} [get]
func (h *TransactionHandler) GetByUUID(c *gin.Context) {
	uuid := c.Param("uuid")
	if uuid == "" {
		response.BadRequest(c, "missing transaction uuid", nil)
		return
	}

	result, err := h.transactionService.GetByUUID(uuid)
	respondOrError(c, http.StatusOK, result, err)
}

// List godoc
// @Summary List transactions
// @Description Returns a paginated list of transactions with optional filters.
// @Tags Transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Param payment_status query string false "Filter by payment status"
// @Param payment_method query string false "Filter by payment method"
// @Param search query string false "Search by external reference"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/transactions [get]
func (h *TransactionHandler) List(c *gin.Context) {
	p := pagination.Parse(c)
	filters := parseFilters(c)

	results, total, err := h.transactionService.List(p, filters)
	respondPaginatedOrError(c, results, total, p.Page, p.PageSize, err)
}

// HandleWebhook godoc
// @Summary Handle payment gateway webhook
// @Description Process payment gateway webhook callbacks. Public endpoint called by external payment providers.
// @Tags Payments
// @Accept json
// @Produce json
// @Param body body object true "Webhook payload" example({"external_ref": "ref_123", "status": "paid"})
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/payments/webhook [post]
func (h *TransactionHandler) HandleWebhook(c *gin.Context) {
	var body struct {
		ExternalReference string `json:"external_ref"`
		Status            string `json:"status"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		responseBadRequest(c, err)
		return
	}

	if body.ExternalReference == "" {
		response.BadRequest(c, "missing external_ref", nil)
		return
	}

	if body.Status == "" {
		response.BadRequest(c, "missing status", nil)
		return
	}

	if err := h.transactionService.HandleWebhook(body.ExternalReference, body.Status); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "webhook processed successfully"})
}
