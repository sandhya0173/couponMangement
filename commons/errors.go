package commons

import "errors"

var (
	// ErrCouponNotFound is returned when a coupon is not found
	ErrCouponNotFound = errors.New("coupon not found")

	// ErrInvalidCouponType is returned when an invalid coupon type is provided
	ErrInvalidCouponType = errors.New("invalid coupon type")

	// ErrCouponExpired is returned when a coupon has expired
	ErrCouponExpired = errors.New("coupon has expired")

	// ErrCouponInactive is returned when a coupon is not active
	ErrCouponInactive = errors.New("coupon is not active")

	// ErrCouponNotApplicable is returned when coupon conditions are not met
	ErrCouponNotApplicable = errors.New("coupon conditions not met")

	// ErrInvalidInput is returned when the input is invalid
	ErrInvalidInput = errors.New("invalid input")

	// ErrCartTotalBelowThreshold is returned when cart total is below the required threshold
	ErrCartTotalBelowThreshold = errors.New("cart total is below the required threshold")

	// ErrProductNotInCart is returned when the required product is not in the cart
	ErrProductNotInCart = errors.New("required product not found in cart")

	// ErrInsufficientBuyProducts is returned when there aren't enough buy products for BxGy
	ErrInsufficientBuyProducts = errors.New("insufficient buy products for BxGy coupon")

	// ErrNoGetProductsInCart is returned when no get products are in the cart for BxGy
	ErrNoGetProductsInCart = errors.New("no 'get' products found in cart for BxGy coupon")

	// ErrMissingCouponDetails is returned when required coupon details are missing
	ErrMissingCouponDetails = errors.New("missing required coupon details")
)

// APIError represents a structured API error response
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// NewAPIError creates a new APIError
func NewAPIError(code int, message string) APIError {
	return APIError{
		Code:    code,
		Message: message,
	}
}
