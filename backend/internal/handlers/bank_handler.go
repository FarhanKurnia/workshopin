package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/workshopin/backend/internal/services"
	"github.com/workshopin/backend/pkg/response"
)

// BankHandler handles HTTP requests for bank listing operations.
type BankHandler struct {
	bankService services.BankService
}

// NewBankHandler creates a new BankHandler instance.
func NewBankHandler(bankService services.BankService) *BankHandler {
	return &BankHandler{
		bankService: bankService,
	}
}

// List godoc
// @Summary List supported banks
// @Description Returns all supported banks. Public endpoint.
// @Tags Banks
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/banks [get]
func (h *BankHandler) List(c *gin.Context) {
	results, err := h.bankService.List()
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, results)
}
