package main

import (
	"couponManagement/controller"
	"couponManagement/repo"
	"couponManagement/service"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Initialize in-memory repository
	couponRepo := repo.NewInMemoryCouponRepository()

	// Initialize service
	couponService := service.NewCouponService(couponRepo)

	// Initialize controller
	couponController := controller.NewCouponController(couponService)

	// Setup Chi router
	router := chi.NewRouter()

	// Middleware
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.SetHeader("Content-Type", "application/json"))

	// Coupon CRUD endpoints
	router.Post("/coupons", couponController.CreateCoupon)
	router.Get("/coupons", couponController.GetAllCoupons)
	router.Get("/coupons/{id}", couponController.GetCouponByID)
	router.Put("/coupons/{id}", couponController.UpdateCoupon)
	router.Delete("/coupons/{id}", couponController.DeleteCoupon)

	// Cart-related endpoints
	router.Post("/applicable-coupons", couponController.GetApplicableCoupons)
	router.Post("/apply-coupon/{id}", couponController.ApplyCoupon)

	// Start server
	log.Println("Starting Coupon Management API server on :8999")
	if err := http.ListenAndServe(":8999", router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
