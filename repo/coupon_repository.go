package repo

import (
	"couponManagement/commons"
	"sync"
	"time"

	"github.com/google/uuid"
)

// CouponRepository defines the interface for coupon data operations
type CouponRepository interface {
	Create(coupon *commons.Coupon) (*commons.Coupon, error)
	GetAll() ([]commons.Coupon, error)
	GetByID(id string) (*commons.Coupon, error)
	Update(id string, coupon *commons.Coupon) (*commons.Coupon, error)
	Delete(id string) error
}

// InMemoryCouponRepository is an in-memory implementation of CouponRepository
type InMemoryCouponRepository struct {
	coupons map[string]commons.Coupon
	mu      sync.RWMutex
}

// NewInMemoryCouponRepository creates a new in-memory coupon repository
func NewInMemoryCouponRepository() *InMemoryCouponRepository {
	return &InMemoryCouponRepository{
		coupons: make(map[string]commons.Coupon),
	}
}

// Create adds a new coupon to the repository
func (r *InMemoryCouponRepository) Create(coupon *commons.Coupon) (*commons.Coupon, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	coupon.ID = uuid.New().String()
	coupon.CreatedAt = time.Now()
	coupon.UpdatedAt = time.Now()
	coupon.IsActive = true

	r.coupons[coupon.ID] = *coupon
	return coupon, nil
}

// GetAll retrieves all coupons from the repository
func (r *InMemoryCouponRepository) GetAll() ([]commons.Coupon, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	coupons := make([]commons.Coupon, 0, len(r.coupons))
	for _, coupon := range r.coupons {
		coupons = append(coupons, coupon)
	}
	return coupons, nil
}

// GetByID retrieves a coupon by its ID
func (r *InMemoryCouponRepository) GetByID(id string) (*commons.Coupon, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	coupon, exists := r.coupons[id]
	if !exists {
		return nil, commons.ErrCouponNotFound
	}
	return &coupon, nil
}

// Update updates an existing coupon
func (r *InMemoryCouponRepository) Update(id string, updatedCoupon *commons.Coupon) (*commons.Coupon, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.coupons[id]
	if !exists {
		return nil, commons.ErrCouponNotFound
	}

	updatedCoupon.ID = id
	updatedCoupon.CreatedAt = existing.CreatedAt
	updatedCoupon.UpdatedAt = time.Now()

	r.coupons[id] = *updatedCoupon
	return updatedCoupon, nil
}

// Delete removes a coupon from the repository
func (r *InMemoryCouponRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.coupons[id]; !exists {
		return commons.ErrCouponNotFound
	}

	delete(r.coupons, id)
	return nil
}
