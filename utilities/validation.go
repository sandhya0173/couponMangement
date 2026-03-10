package utilities

import (
	"couponManagement/commons"
	"time"
)

// ValidateCoupon validates the coupon request based on its type
func ValidateCoupon(couponType commons.CouponType, details commons.CouponDetail) error {
	switch couponType {
	case commons.CartWise:
		return validateCartWiseCoupon(details)
	case commons.ProductWise:
		return validateProductWiseCoupon(details)
	case commons.BxGy:
		return validateBxGyCoupon(details)
	default:
		return commons.ErrInvalidCouponType
	}
}

func validateCartWiseCoupon(details commons.CouponDetail) error {
	if details.Threshold <= 0 {
		return commons.ErrMissingCouponDetails
	}
	if details.Discount <= 0 || details.Discount > 100 {
		return commons.ErrMissingCouponDetails
	}
	return nil
}

func validateProductWiseCoupon(details commons.CouponDetail) error {
	if details.ProductID <= 0 {
		return commons.ErrMissingCouponDetails
	}
	if details.Discount <= 0 || details.Discount > 100 {
		return commons.ErrMissingCouponDetails
	}
	return nil
}

func validateBxGyCoupon(details commons.CouponDetail) error {
	if len(details.BuyProducts) == 0 {
		return commons.ErrMissingCouponDetails
	}
	if len(details.GetProducts) == 0 {
		return commons.ErrMissingCouponDetails
	}
	if details.RepetitionLimit < 0 {
		return commons.ErrMissingCouponDetails
	}

	// Validate buy products
	for _, bp := range details.BuyProducts {
		if bp.ProductID <= 0 || bp.Quantity <= 0 {
			return commons.ErrMissingCouponDetails
		}
	}

	// Validate get products
	for _, gp := range details.GetProducts {
		if gp.ProductID <= 0 || gp.Quantity <= 0 {
			return commons.ErrMissingCouponDetails
		}
	}

	return nil
}

// IsCouponExpired checks if the coupon has expired
func IsCouponExpired(expirationDate *time.Time) bool {
	if expirationDate == nil {
		return false
	}
	return time.Now().After(*expirationDate)
}

// ValidateCart validates the cart request
func ValidateCart(cart commons.Cart) error {
	if len(cart.Items) == 0 {
		return commons.ErrInvalidInput
	}

	for _, item := range cart.Items {
		if item.ProductID <= 0 || item.Quantity <= 0 || item.Price < 0 {
			return commons.ErrInvalidInput
		}
	}

	return nil
}

// CalculateCartTotal calculates the total price of the cart
func CalculateCartTotal(cart commons.Cart) float64 {
	var total float64
	for _, item := range cart.Items {
		total += item.Price * float64(item.Quantity)
	}
	return total
}

// Min returns the minimum of two integers
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
