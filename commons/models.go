package commons

import (
	"time"
)

// CouponType defines the type of coupon
type CouponType string

const (
	CartWise    CouponType = "cart-wise"
	ProductWise CouponType = "product-wise"
	BxGy        CouponType = "bxgy"
)

// Coupon represents the main coupon entity
type Coupon struct {
	ID             string       `json:"id"`
	Type           CouponType   `json:"type"`
	Details        CouponDetail `json:"details"`
	Description    string       `json:"description,omitempty"`
	ExpirationDate *time.Time   `json:"expiration_date,omitempty"`
	IsActive       bool         `json:"is_active"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

// CouponDetail holds the specific details for each coupon type
type CouponDetail struct {
	// Cart-wise coupon fields
	Threshold float64 `json:"threshold,omitempty"`
	Discount  float64 `json:"discount,omitempty"`

	// Product-wise coupon fields
	ProductID int `json:"product_id,omitempty"`

	// BxGy coupon fields
	BuyProducts     []ProductQuantity `json:"buy_products,omitempty"`
	GetProducts     []ProductQuantity `json:"get_products,omitempty"`
	RepetitionLimit int               `json:"repition_limit,omitempty"` // Note: Using 'repition' to match API spec
}

// ProductQuantity represents a product with its quantity for BxGy coupons
type ProductQuantity struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

// CartItem represents an item in the shopping cart
type CartItem struct {
	ProductID     int     `json:"product_id"`
	Quantity      int     `json:"quantity"`
	Price         float64 `json:"price"`
	TotalDiscount float64 `json:"total_discount,omitempty"`
}

// Cart represents a shopping cart
type Cart struct {
	Items []CartItem `json:"items"`
}

// CartRequest wraps the cart for API requests
type CartRequest struct {
	Cart Cart `json:"cart"`
}

// ApplicableCoupon represents a coupon that can be applied to a cart
type ApplicableCoupon struct {
	CouponID string     `json:"coupon_id"`
	Type     CouponType `json:"type"`
	Discount float64    `json:"discount"`
}

// ApplicableCouponsResponse is the response for applicable coupons endpoint
type ApplicableCouponsResponse struct {
	ApplicableCoupons []ApplicableCoupon `json:"applicable_coupons"`
}

// UpdatedCart represents the cart after applying a coupon
type UpdatedCart struct {
	Items         []CartItem `json:"items"`
	TotalPrice    float64    `json:"total_price"`
	TotalDiscount float64    `json:"total_discount"`
	FinalPrice    float64    `json:"final_price"`
}

// ApplyCouponResponse is the response for apply coupon endpoint
type ApplyCouponResponse struct {
	UpdatedCart UpdatedCart `json:"updated_cart"`
}

// CreateCouponRequest represents the request body for creating a coupon
type CreateCouponRequest struct {
	Type           CouponType   `json:"type"`
	Details        CouponDetail `json:"details"`
	Description    string       `json:"description,omitempty"`
	ExpirationDate *time.Time   `json:"expiration_date,omitempty"`
}

// UpdateCouponRequest represents the request body for updating a coupon
type UpdateCouponRequest struct {
	Type           CouponType    `json:"type,omitempty"`
	Details        *CouponDetail `json:"details,omitempty"`
	Description    string        `json:"description,omitempty"`
	ExpirationDate *time.Time    `json:"expiration_date,omitempty"`
	IsActive       *bool         `json:"is_active,omitempty"`
}
