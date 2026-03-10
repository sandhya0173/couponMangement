package controller

import (
	"couponManagement/commons"
	"couponManagement/service"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// CouponController handles HTTP requests for coupon operations
type CouponController struct {
	service *service.CouponService
}

// NewCouponController creates a new coupon controller
func NewCouponController(svc *service.CouponService) *CouponController {
	return &CouponController{
		service: svc,
	}
}

// respondJSON writes a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// decodeJSON decodes JSON from request body
func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// CreateCoupon handles POST /coupons
func (c *CouponController) CreateCoupon(w http.ResponseWriter, r *http.Request) {
	var req commons.CreateCouponRequest
	if err := decodeJSON(r, &req); err != nil {
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, "Invalid request body: "+err.Error()))
		return
	}

	coupon, err := c.service.CreateCoupon(req)
	if err != nil {
		handleError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, coupon)
}

// GetAllCoupons handles GET /coupons
func (c *CouponController) GetAllCoupons(w http.ResponseWriter, r *http.Request) {
	coupons, err := c.service.GetAllCoupons()
	if err != nil {
		handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, coupons)
}

// GetCouponByID handles GET /coupons/{id}
func (c *CouponController) GetCouponByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, "Coupon ID is required"))
		return
	}

	coupon, err := c.service.GetCouponByID(id)
	if err != nil {
		handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, coupon)
}

// UpdateCoupon handles PUT /coupons/{id}
func (c *CouponController) UpdateCoupon(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, "Coupon ID is required"))
		return
	}

	var req commons.UpdateCouponRequest
	if err := decodeJSON(r, &req); err != nil {
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, "Invalid request body: "+err.Error()))
		return
	}

	coupon, err := c.service.UpdateCoupon(id, req)
	if err != nil {
		handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, coupon)
}

// DeleteCoupon handles DELETE /coupons/{id}
func (c *CouponController) DeleteCoupon(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, "Coupon ID is required"))
		return
	}

	if err := c.service.DeleteCoupon(id); err != nil {
		handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Coupon deleted successfully"})
}

// GetApplicableCoupons handles POST /applicable-coupons
func (c *CouponController) GetApplicableCoupons(w http.ResponseWriter, r *http.Request) {
	var req commons.CartRequest
	if err := decodeJSON(r, &req); err != nil {
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, "Invalid request body: "+err.Error()))
		return
	}

	response, err := c.service.GetApplicableCoupons(req.Cart)
	if err != nil {
		handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}

// ApplyCoupon handles POST /apply-coupon/{id}
func (c *CouponController) ApplyCoupon(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, "Coupon ID is required"))
		return
	}

	var req commons.CartRequest
	if err := decodeJSON(r, &req); err != nil {
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, "Invalid request body: "+err.Error()))
		return
	}

	response, err := c.service.ApplyCoupon(id, req.Cart)
	if err != nil {
		handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}

// handleError maps domain errors to HTTP responses
func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, commons.ErrCouponNotFound):
		respondJSON(w, http.StatusNotFound, commons.NewAPIError(http.StatusNotFound, err.Error()))
	case errors.Is(err, commons.ErrInvalidCouponType):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	case errors.Is(err, commons.ErrCouponExpired):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	case errors.Is(err, commons.ErrCouponInactive):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	case errors.Is(err, commons.ErrCouponNotApplicable):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	case errors.Is(err, commons.ErrInvalidInput):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	case errors.Is(err, commons.ErrCartTotalBelowThreshold):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	case errors.Is(err, commons.ErrProductNotInCart):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	case errors.Is(err, commons.ErrInsufficientBuyProducts):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	case errors.Is(err, commons.ErrNoGetProductsInCart):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	case errors.Is(err, commons.ErrMissingCouponDetails):
		respondJSON(w, http.StatusBadRequest, commons.NewAPIError(http.StatusBadRequest, err.Error()))
	default:
		respondJSON(w, http.StatusInternalServerError, commons.NewAPIError(http.StatusInternalServerError, "Internal server error"))
	}
}
