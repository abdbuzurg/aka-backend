// Package httpx wires the HTTP router and middleware.
package httpx

import (
	"aka-backend/internal/http/handlers"
	appmiddleware "aka-backend/internal/http/middleware"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// App holds the configured router.
type App struct {
	Router http.Handler
}

// NewRouter builds the chi router with all routes and middleware.
func NewRouter(h *handlers.Handlers) *App {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Route("/api", func(r chi.Router) {
		r.Use(appmiddleware.JWTMiddleware())

		// Brands
		r.Post("/brands", h.CreateBrand)
		r.Put("/brands", h.UpdateBrand)
		r.Delete("/brands/{id}", h.DeleteBrand)

		// Service centers
		r.Post("/service-centers", h.CreateServiceCenter)
		r.Put("/service-centers", h.UpdateServiceCenter)
		r.Delete("/service-centers/{id}", h.DeleteServiceCenter)

		// Services
		r.Post("/services", h.CreateService)
		r.Put("/services", h.UpdateService)
		r.Delete("/services/{id}", h.DeleteService)

		// Service center services
		r.Post("/service-center-services", h.CreateServiceBindingToServiceCenter)
		r.Delete("/service-center-services/{id}", h.DeleteServiceBindingToServiceCenter)

		// Cars
		r.Post("/cars", h.CreateCar)
		r.Put("/cars", h.UpdateCar)
		r.Delete("/cars/{id}", h.DeleteCarByID)
		r.Get("/cars", h.ListCars)
		r.Get("/cars/by-brand", h.ListCarsByBrandID)

		// Spare parts
		r.Post("/spare-parts", h.CreateSparePart)
		r.Put("/spare-parts", h.UpdateSparePart)
		r.Delete("/spare-parts/{id}", h.DeleteSparePart)

		// Staffs
		r.Post("/staffs", h.CreateStaff)
		r.Put("/staffs", h.UpdateStaff)
		r.Delete("/staffs/{id}", h.DeleteStaff)

		// Memberships
		r.Post("/memberships", h.CreateMembership)
		r.Put("/memberships", h.UpdateMembership)
		r.Delete("/memberships/{id}", h.DeleteMembershipByID)

		// Stocks
		r.Post("/car-stocks", h.UpsertCarStock)
		r.Post("/spare-part-stocks", h.UpsertSparePartStock)

		// Inventory histories
		r.Post("/car-inventory-histories", h.CreateCarInventoryHistory)
		r.Put("/car-inventory-histories", h.UpdateCarInventoryHistory)
		r.Delete("/car-inventory-histories/{id}", h.DeleteCarInventoryHistory)

		r.Post("/spare-part-inventory-histories", h.CreateSparePartInventoryHistory)
		r.Put("/spare-part-inventory-histories", h.UpdateSparePartInventoryHistory)
		r.Delete("/spare-part-inventory-histories/{id}", h.DeleteSparePartInventoryHistory)

		r.Post("/service-purchase-histories", h.CreateServicePurchaseHistory)
		r.Put("/service-purchase-histories", h.UpdateServicePurchaseHistory)
		r.Delete("/service-purchase-histories/{id}", h.DeleteServicePurchaseHistory)

		// Excel imports
		r.Post("/excel/car-inventory-history", h.ExtractCarInventoryHistoryFromExcel)
		r.Post("/excel/car-stock", h.ExtractCarStockFromExcel)
		r.Post("/excel/service-purchase-history", h.ExtractServicePurchaseHistoryFromExcel)
		r.Post("/excel/spare-part-inventory-history", h.ExtractSparePartInventoryHistoryFromExcel)
		r.Post("/excel/staff", h.ExtractStaffFromExcel)
	})

	return &App{Router: r}
}
