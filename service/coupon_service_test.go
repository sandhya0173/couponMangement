package service

import (
	"couponManagement/commons"
	"couponManagement/repo"
	"testing"
	"time"
)

func setupTestService() *CouponService {
	repository := repo.NewInMemoryCouponRepository()
	return NewCouponService(repository)
}

func TestCreateCartWiseCoupon(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
		Description: "10% off on carts over 100",
	}

	coupon, err := svc.CreateCoupon(req)
	if err != nil {
		t.Fatalf("Failed to create coupon: %v", err)
	}

	if coupon.ID == "" {
		t.Error("Coupon ID should not be empty")
	}
	if coupon.Type != commons.CartWise {
		t.Errorf("Expected type %s, got %s", commons.CartWise, coupon.Type)
	}
	if coupon.Details.Threshold != 100 {
		t.Errorf("Expected threshold 100, got %f", coupon.Details.Threshold)
	}
	if coupon.Details.Discount != 10 {
		t.Errorf("Expected discount 10, got %f", coupon.Details.Discount)
	}
	if !coupon.IsActive {
		t.Error("Coupon should be active by default")
	}
}

func TestCreateProductWiseCoupon(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.ProductWise,
		Details: commons.CouponDetail{
			ProductID: 1,
			Discount:  20,
		},
	}

	coupon, err := svc.CreateCoupon(req)
	if err != nil {
		t.Fatalf("Failed to create coupon: %v", err)
	}

	if coupon.Details.ProductID != 1 {
		t.Errorf("Expected product_id 1, got %d", coupon.Details.ProductID)
	}
}

func TestCreateBxGyCoupon(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.BxGy,
		Details: commons.CouponDetail{
			BuyProducts: []commons.ProductQuantity{
				{ProductID: 1, Quantity: 3},
				{ProductID: 2, Quantity: 3},
			},
			GetProducts: []commons.ProductQuantity{
				{ProductID: 3, Quantity: 1},
			},
			RepetitionLimit: 2,
		},
	}

	coupon, err := svc.CreateCoupon(req)
	if err != nil {
		t.Fatalf("Failed to create coupon: %v", err)
	}

	if len(coupon.Details.BuyProducts) != 2 {
		t.Errorf("Expected 2 buy products, got %d", len(coupon.Details.BuyProducts))
	}
	if len(coupon.Details.GetProducts) != 1 {
		t.Errorf("Expected 1 get product, got %d", len(coupon.Details.GetProducts))
	}
	if coupon.Details.RepetitionLimit != 2 {
		t.Errorf("Expected repetition limit 2, got %d", coupon.Details.RepetitionLimit)
	}
}

func TestCreateCouponInvalidType(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: "invalid-type",
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
	}

	_, err := svc.CreateCoupon(req)
	if err == nil {
		t.Error("Expected error for invalid coupon type")
	}
}

func TestCreateCartWiseCouponMissingDetails(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Discount: 10,
		},
	}

	_, err := svc.CreateCoupon(req)
	if err == nil {
		t.Error("Expected error for missing threshold")
	}
}

func TestGetAllCoupons(t *testing.T) {
	svc := setupTestService()

	for i := 0; i < 3; i++ {
		req := commons.CreateCouponRequest{
			Type: commons.CartWise,
			Details: commons.CouponDetail{
				Threshold: float64(100 + i*50),
				Discount:  float64(10 + i*5),
			},
		}
		svc.CreateCoupon(req)
	}

	coupons, err := svc.GetAllCoupons()
	if err != nil {
		t.Fatalf("Failed to get coupons: %v", err)
	}

	if len(coupons) != 3 {
		t.Errorf("Expected 3 coupons, got %d", len(coupons))
	}
}

func TestGetCouponByID(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
	}

	created, _ := svc.CreateCoupon(req)

	coupon, err := svc.GetCouponByID(created.ID)
	if err != nil {
		t.Fatalf("Failed to get coupon: %v", err)
	}

	if coupon.ID != created.ID {
		t.Errorf("Expected ID %s, got %s", created.ID, coupon.ID)
	}
}

func TestGetCouponByIDNotFound(t *testing.T) {
	svc := setupTestService()

	_, err := svc.GetCouponByID("non-existent-id")
	if err == nil {
		t.Error("Expected error for non-existent coupon")
	}
}

func TestUpdateCoupon(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
	}

	created, _ := svc.CreateCoupon(req)

	isActive := false
	updateReq := commons.UpdateCouponRequest{
		IsActive:    &isActive,
		Description: "Updated description",
	}

	updated, err := svc.UpdateCoupon(created.ID, updateReq)
	if err != nil {
		t.Fatalf("Failed to update coupon: %v", err)
	}

	if updated.IsActive != false {
		t.Error("Coupon should be inactive after update")
	}
	if updated.Description != "Updated description" {
		t.Errorf("Expected description 'Updated description', got '%s'", updated.Description)
	}
}

func TestDeleteCoupon(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
	}

	created, _ := svc.CreateCoupon(req)

	err := svc.DeleteCoupon(created.ID)
	if err != nil {
		t.Fatalf("Failed to delete coupon: %v", err)
	}

	_, err = svc.GetCouponByID(created.ID)
	if err == nil {
		t.Error("Coupon should not exist after deletion")
	}
}

func TestGetApplicableCouponsCartWise(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
	}
	svc.CreateCoupon(req)

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 3, Price: 50},
		},
	}

	response, err := svc.GetApplicableCoupons(cart)
	if err != nil {
		t.Fatalf("Failed to get applicable coupons: %v", err)
	}

	if len(response.ApplicableCoupons) != 1 {
		t.Fatalf("Expected 1 applicable coupon, got %d", len(response.ApplicableCoupons))
	}

	if response.ApplicableCoupons[0].Discount != 15 {
		t.Errorf("Expected discount 15, got %f", response.ApplicableCoupons[0].Discount)
	}
}

func TestGetApplicableCouponsCartBelowThreshold(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 200,
			Discount:  10,
		},
	}
	svc.CreateCoupon(req)

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 2, Price: 50},
		},
	}

	response, err := svc.GetApplicableCoupons(cart)
	if err != nil {
		t.Fatalf("Failed to get applicable coupons: %v", err)
	}

	if len(response.ApplicableCoupons) != 0 {
		t.Errorf("Expected 0 applicable coupons, got %d", len(response.ApplicableCoupons))
	}
}

func TestGetApplicableCouponsProductWise(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.ProductWise,
		Details: commons.CouponDetail{
			ProductID: 1,
			Discount:  20,
		},
	}
	svc.CreateCoupon(req)

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 2, Price: 100},
			{ProductID: 2, Quantity: 1, Price: 50},
		},
	}

	response, err := svc.GetApplicableCoupons(cart)
	if err != nil {
		t.Fatalf("Failed to get applicable coupons: %v", err)
	}

	if len(response.ApplicableCoupons) != 1 {
		t.Fatalf("Expected 1 applicable coupon, got %d", len(response.ApplicableCoupons))
	}

	if response.ApplicableCoupons[0].Discount != 40 {
		t.Errorf("Expected discount 40, got %f", response.ApplicableCoupons[0].Discount)
	}
}

func TestApplyCouponCartWise(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
	}
	coupon, _ := svc.CreateCoupon(req)

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 2, Price: 100},
			{ProductID: 2, Quantity: 1, Price: 200},
		},
	}

	response, err := svc.ApplyCoupon(coupon.ID, cart)
	if err != nil {
		t.Fatalf("Failed to apply coupon: %v", err)
	}

	if response.UpdatedCart.TotalPrice != 400 {
		t.Errorf("Expected total price 400, got %f", response.UpdatedCart.TotalPrice)
	}
	if response.UpdatedCart.TotalDiscount != 40 {
		t.Errorf("Expected total discount 40, got %f", response.UpdatedCart.TotalDiscount)
	}
	if response.UpdatedCart.FinalPrice != 360 {
		t.Errorf("Expected final price 360, got %f", response.UpdatedCart.FinalPrice)
	}
}

func TestApplyCouponExpired(t *testing.T) {
	svc := setupTestService()

	expiredTime := time.Now().Add(-24 * time.Hour)
	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
		ExpirationDate: &expiredTime,
	}
	coupon, _ := svc.CreateCoupon(req)

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 2, Price: 100},
		},
	}

	_, err := svc.ApplyCoupon(coupon.ID, cart)
	if err == nil {
		t.Error("Expected error for expired coupon")
	}
}

func TestApplyCouponInactive(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
	}
	coupon, _ := svc.CreateCoupon(req)

	isActive := false
	svc.UpdateCoupon(coupon.ID, commons.UpdateCouponRequest{IsActive: &isActive})

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 2, Price: 100},
		},
	}

	_, err := svc.ApplyCoupon(coupon.ID, cart)
	if err == nil {
		t.Error("Expected error for inactive coupon")
	}
}

func TestApplyCouponProductWise(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.ProductWise,
		Details: commons.CouponDetail{
			ProductID: 1,
			Discount:  20,
		},
	}
	coupon, _ := svc.CreateCoupon(req)

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 2, Price: 100},
			{ProductID: 2, Quantity: 1, Price: 50},
		},
	}

	response, err := svc.ApplyCoupon(coupon.ID, cart)
	if err != nil {
		t.Fatalf("Failed to apply coupon: %v", err)
	}

	if response.UpdatedCart.TotalPrice != 250 {
		t.Errorf("Expected total price 250, got %f", response.UpdatedCart.TotalPrice)
	}
	if response.UpdatedCart.TotalDiscount != 40 {
		t.Errorf("Expected total discount 40, got %f", response.UpdatedCart.TotalDiscount)
	}
	if response.UpdatedCart.FinalPrice != 210 {
		t.Errorf("Expected final price 210, got %f", response.UpdatedCart.FinalPrice)
	}
}

func TestGetApplicableCouponsExcludesExpired(t *testing.T) {
	svc := setupTestService()

	expiredTime := time.Now().Add(-24 * time.Hour)
	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
		ExpirationDate: &expiredTime,
	}
	svc.CreateCoupon(req)

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 3, Price: 50},
		},
	}

	response, err := svc.GetApplicableCoupons(cart)
	if err != nil {
		t.Fatalf("Failed to get applicable coupons: %v", err)
	}

	if len(response.ApplicableCoupons) != 0 {
		t.Errorf("Expected 0 applicable coupons (expired), got %d", len(response.ApplicableCoupons))
	}
}

func TestGetApplicableCouponsExcludesInactive(t *testing.T) {
	svc := setupTestService()

	req := commons.CreateCouponRequest{
		Type: commons.CartWise,
		Details: commons.CouponDetail{
			Threshold: 100,
			Discount:  10,
		},
	}
	coupon, _ := svc.CreateCoupon(req)

	isActive := false
	svc.UpdateCoupon(coupon.ID, commons.UpdateCouponRequest{IsActive: &isActive})

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 3, Price: 50},
		},
	}

	response, err := svc.GetApplicableCoupons(cart)
	if err != nil {
		t.Fatalf("Failed to get applicable coupons: %v", err)
	}

	if len(response.ApplicableCoupons) != 0 {
		t.Errorf("Expected 0 applicable coupons (inactive), got %d", len(response.ApplicableCoupons))
	}
}

func TestInvalidCart(t *testing.T) {
	svc := setupTestService()

	cart := commons.Cart{
		Items: []commons.CartItem{},
	}

	_, err := svc.GetApplicableCoupons(cart)
	if err == nil {
		t.Error("Expected error for empty cart")
	}
}

func TestCartWithInvalidItem(t *testing.T) {
	svc := setupTestService()

	cart := commons.Cart{
		Items: []commons.CartItem{
			{ProductID: 1, Quantity: 0, Price: 50},
		},
	}

	_, err := svc.GetApplicableCoupons(cart)
	if err == nil {
		t.Error("Expected error for invalid cart item")
	}
}
