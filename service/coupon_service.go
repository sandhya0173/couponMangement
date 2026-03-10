package service

import (
	"couponManagement/commons"
	"couponManagement/repo"
	"couponManagement/utilities"
	"sort"
)

// CouponService handles coupon business logic
type CouponService struct {
	repo repo.CouponRepository
}

// NewCouponService creates a new coupon service
func NewCouponService(repository repo.CouponRepository) *CouponService {
	return &CouponService{
		repo: repository,
	}
}

// CreateCoupon creates a new coupon
func (s *CouponService) CreateCoupon(req commons.CreateCouponRequest) (*commons.Coupon, error) {
	// Validate coupon type and details
	if err := utilities.ValidateCoupon(req.Type, req.Details); err != nil {
		return nil, err
	}

	coupon := &commons.Coupon{
		Type:           req.Type,
		Details:        req.Details,
		Description:    req.Description,
		ExpirationDate: req.ExpirationDate,
	}

	return s.repo.Create(coupon)
}

// GetAllCoupons retrieves all coupons
func (s *CouponService) GetAllCoupons() ([]commons.Coupon, error) {
	return s.repo.GetAll()
}

// GetCouponByID retrieves a specific coupon
func (s *CouponService) GetCouponByID(id string) (*commons.Coupon, error) {
	return s.repo.GetByID(id)
}

// UpdateCoupon updates an existing coupon
func (s *CouponService) UpdateCoupon(id string, req commons.UpdateCouponRequest) (*commons.Coupon, error) {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Apply updates
	if req.Type != "" {
		existing.Type = req.Type
	}
	if req.Details != nil {
		existing.Details = *req.Details
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.ExpirationDate != nil {
		existing.ExpirationDate = req.ExpirationDate
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	// Re-validate after updates
	if err := utilities.ValidateCoupon(existing.Type, existing.Details); err != nil {
		return nil, err
	}

	return s.repo.Update(id, existing)
}

// DeleteCoupon removes a coupon
func (s *CouponService) DeleteCoupon(id string) error {
	return s.repo.Delete(id)
}

// GetApplicableCoupons returns all coupons that can be applied to the given cart
func (s *CouponService) GetApplicableCoupons(cart commons.Cart) (*commons.ApplicableCouponsResponse, error) {
	if err := utilities.ValidateCart(cart); err != nil {
		return nil, err
	}

	coupons, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	var applicableCoupons []commons.ApplicableCoupon

	for _, coupon := range coupons {
		// Skip inactive or expired coupons
		if !coupon.IsActive || utilities.IsCouponExpired(coupon.ExpirationDate) {
			continue
		}

		discount, err := s.calculateDiscount(coupon, cart)
		if err != nil {
			// Coupon not applicable, skip
			continue
		}

		if discount > 0 {
			applicableCoupons = append(applicableCoupons, commons.ApplicableCoupon{
				CouponID: coupon.ID,
				Type:     coupon.Type,
				Discount: discount,
			})
		}
	}

	return &commons.ApplicableCouponsResponse{
		ApplicableCoupons: applicableCoupons,
	}, nil
}

// ApplyCoupon applies a specific coupon to the cart
func (s *CouponService) ApplyCoupon(couponID string, cart commons.Cart) (*commons.ApplyCouponResponse, error) {
	if err := utilities.ValidateCart(cart); err != nil {
		return nil, err
	}

	coupon, err := s.repo.GetByID(couponID)
	if err != nil {
		return nil, err
	}

	if !coupon.IsActive {
		return nil, commons.ErrCouponInactive
	}

	if utilities.IsCouponExpired(coupon.ExpirationDate) {
		return nil, commons.ErrCouponExpired
	}

	return s.applyCouponToCart(*coupon, cart)
}

// calculateDiscount calculates the discount for a coupon without modifying the cart
func (s *CouponService) calculateDiscount(coupon commons.Coupon, cart commons.Cart) (float64, error) {
	switch coupon.Type {
	case commons.CartWise:
		return s.calculateCartWiseDiscount(coupon.Details, cart)
	case commons.ProductWise:
		return s.calculateProductWiseDiscount(coupon.Details, cart)
	case commons.BxGy:
		return s.calculateBxGyDiscount(coupon.Details, cart)
	default:
		return 0, commons.ErrInvalidCouponType
	}
}

// calculateCartWiseDiscount calculates discount for cart-wise coupons
func (s *CouponService) calculateCartWiseDiscount(details commons.CouponDetail, cart commons.Cart) (float64, error) {
	cartTotal := utilities.CalculateCartTotal(cart)

	if cartTotal < details.Threshold {
		return 0, commons.ErrCartTotalBelowThreshold
	}

	discount := cartTotal * (details.Discount / 100)
	return discount, nil
}

// calculateProductWiseDiscount calculates discount for product-wise coupons
func (s *CouponService) calculateProductWiseDiscount(details commons.CouponDetail, cart commons.Cart) (float64, error) {
	for _, item := range cart.Items {
		if item.ProductID == details.ProductID {
			itemTotal := item.Price * float64(item.Quantity)
			discount := itemTotal * (details.Discount / 100)
			return discount, nil
		}
	}
	return 0, commons.ErrProductNotInCart
}

// calculateBxGyDiscount calculates discount for BxGy coupons
func (s *CouponService) calculateBxGyDiscount(details commons.CouponDetail, cart commons.Cart) (float64, error) {
	// Build a map of cart items for quick lookup
	cartItemMap := make(map[int]commons.CartItem)
	for _, item := range cart.Items {
		cartItemMap[item.ProductID] = item
	}

	// Calculate how many "buy" sets we have
	// A set is complete when we have the required quantities of all buy products
	buySetsAvailable := s.calculateBuySetsAvailable(details.BuyProducts, cartItemMap)

	if buySetsAvailable == 0 {
		return 0, commons.ErrInsufficientBuyProducts
	}

	// Apply repetition limit
	effectiveSets := buySetsAvailable
	if details.RepetitionLimit > 0 && effectiveSets > details.RepetitionLimit {
		effectiveSets = details.RepetitionLimit
	}

	// Calculate total free products value
	discount := s.calculateFreeProductsValue(details.GetProducts, cartItemMap, effectiveSets)

	if discount == 0 {
		return 0, commons.ErrNoGetProductsInCart
	}

	return discount, nil
}

// calculateBuySetsAvailable calculates how many complete buy sets are available
func (s *CouponService) calculateBuySetsAvailable(buyProducts []commons.ProductQuantity, cartItems map[int]commons.CartItem) int {
	// For BxGy, we need to calculate how many times we can fulfill the buy requirement
	// The buy products can be from any of the specified products in the buy array

	// Calculate total required buy quantity
	totalBuyRequired := 0
	for _, bp := range buyProducts {
		totalBuyRequired += bp.Quantity
	}

	// Calculate total available from buy products in cart
	totalBuyAvailable := 0
	for _, bp := range buyProducts {
		if cartItem, exists := cartItems[bp.ProductID]; exists {
			totalBuyAvailable += cartItem.Quantity
		}
	}

	// Calculate how many complete sets we can make
	if totalBuyRequired == 0 {
		return 0
	}

	return totalBuyAvailable / totalBuyRequired
}

// calculateFreeProductsValue calculates the value of free products for BxGy
func (s *CouponService) calculateFreeProductsValue(getProducts []commons.ProductQuantity, cartItems map[int]commons.CartItem, sets int) float64 {
	var totalDiscount float64

	// Calculate total get quantity per set
	totalGetPerSet := 0
	for _, gp := range getProducts {
		totalGetPerSet += gp.Quantity
	}

	totalGetNeeded := totalGetPerSet * sets

	// Collect get products that are in cart with their prices
	type getProductInfo struct {
		productID int
		price     float64
		available int
	}

	var availableGetProducts []getProductInfo
	for _, gp := range getProducts {
		if cartItem, exists := cartItems[gp.ProductID]; exists {
			availableGetProducts = append(availableGetProducts, getProductInfo{
				productID: gp.ProductID,
				price:     cartItem.Price,
				available: cartItem.Quantity,
			})
		}
	}

	// Sort by price ascending to give lowest priced items free (standard retail practice)
	sort.Slice(availableGetProducts, func(i, j int) bool {
		return availableGetProducts[i].price < availableGetProducts[j].price
	})

	// Give free products starting from lowest price
	freeRemaining := totalGetNeeded
	for _, gp := range availableGetProducts {
		if freeRemaining <= 0 {
			break
		}
		freeQty := utilities.Min(freeRemaining, gp.available)
		totalDiscount += gp.price * float64(freeQty)
		freeRemaining -= freeQty
	}

	return totalDiscount
}

// applyCouponToCart applies the coupon and returns the updated cart
func (s *CouponService) applyCouponToCart(coupon commons.Coupon, cart commons.Cart) (*commons.ApplyCouponResponse, error) {
	// Create a copy of cart items with discount information
	updatedItems := make([]commons.CartItem, len(cart.Items))
	for i, item := range cart.Items {
		updatedItems[i] = commons.CartItem{
			ProductID:     item.ProductID,
			Quantity:      item.Quantity,
			Price:         item.Price,
			TotalDiscount: 0,
		}
	}

	var totalDiscount float64

	switch coupon.Type {
	case commons.CartWise:
		totalDiscount = s.applyCartWiseCoupon(coupon.Details, updatedItems)
	case commons.ProductWise:
		totalDiscount = s.applyProductWiseCoupon(coupon.Details, updatedItems)
	case commons.BxGy:
		var err error
		totalDiscount, err = s.applyBxGyCoupon(coupon.Details, updatedItems)
		if err != nil {
			return nil, err
		}
	default:
		return nil, commons.ErrInvalidCouponType
	}

	// Calculate totals
	totalPrice := 0.0
	for _, item := range updatedItems {
		totalPrice += item.Price * float64(item.Quantity)
	}

	finalPrice := totalPrice - totalDiscount

	return &commons.ApplyCouponResponse{
		UpdatedCart: commons.UpdatedCart{
			Items:         updatedItems,
			TotalPrice:    totalPrice,
			TotalDiscount: totalDiscount,
			FinalPrice:    finalPrice,
		},
	}, nil
}

// applyCartWiseCoupon applies a cart-wise coupon
func (s *CouponService) applyCartWiseCoupon(details commons.CouponDetail, items []commons.CartItem) float64 {
	total := 0.0
	for _, item := range items {
		total += item.Price * float64(item.Quantity)
	}

	if total < details.Threshold {
		return 0
	}

	discount := total * (details.Discount / 100)

	// Distribute discount proportionally across items
	for i := range items {
		itemTotal := items[i].Price * float64(items[i].Quantity)
		items[i].TotalDiscount = itemTotal * (details.Discount / 100)
	}

	return discount
}

// applyProductWiseCoupon applies a product-wise coupon
func (s *CouponService) applyProductWiseCoupon(details commons.CouponDetail, items []commons.CartItem) float64 {
	for i := range items {
		if items[i].ProductID == details.ProductID {
			itemTotal := items[i].Price * float64(items[i].Quantity)
			discount := itemTotal * (details.Discount / 100)
			items[i].TotalDiscount = discount
			return discount
		}
	}
	return 0
}

// applyBxGyCoupon applies a BxGy coupon
func (s *CouponService) applyBxGyCoupon(details commons.CouponDetail, items []commons.CartItem) (float64, error) {
	// Build item map
	itemIndexMap := make(map[int]int)
	for i, item := range items {
		itemIndexMap[item.ProductID] = i
	}

	// Calculate available buy sets
	cartItemMap := make(map[int]commons.CartItem)
	for _, item := range items {
		cartItemMap[item.ProductID] = item
	}

	buySetsAvailable := s.calculateBuySetsAvailable(details.BuyProducts, cartItemMap)
	if buySetsAvailable == 0 {
		return 0, commons.ErrInsufficientBuyProducts
	}

	// Apply repetition limit
	effectiveSets := buySetsAvailable
	if details.RepetitionLimit > 0 && effectiveSets > details.RepetitionLimit {
		effectiveSets = details.RepetitionLimit
	}

	// Calculate total get quantity needed
	totalGetPerSet := 0
	for _, gp := range details.GetProducts {
		totalGetPerSet += gp.Quantity
	}
	totalGetNeeded := totalGetPerSet * effectiveSets

	// Collect get products with prices
	type getProductInfo struct {
		productID int
		price     float64
		available int
	}

	var availableGetProducts []getProductInfo
	for _, gp := range details.GetProducts {
		if cartItem, exists := cartItemMap[gp.ProductID]; exists {
			availableGetProducts = append(availableGetProducts, getProductInfo{
				productID: gp.ProductID,
				price:     cartItem.Price,
				available: cartItem.Quantity,
			})
		}
	}

	if len(availableGetProducts) == 0 {
		return 0, commons.ErrNoGetProductsInCart
	}

	// Sort by price ascending
	sort.Slice(availableGetProducts, func(i, j int) bool {
		return availableGetProducts[i].price < availableGetProducts[j].price
	})

	// Apply discounts to get products
	var totalDiscount float64
	freeRemaining := totalGetNeeded

	for _, gp := range availableGetProducts {
		if freeRemaining <= 0 {
			break
		}
		freeQty := utilities.Min(freeRemaining, gp.available)
		discount := gp.price * float64(freeQty)
		totalDiscount += discount

		// Update the item's discount
		if idx, exists := itemIndexMap[gp.productID]; exists {
			items[idx].TotalDiscount = discount
		}

		freeRemaining -= freeQty
	}

	return totalDiscount, nil
}
