package main

import (
	"log"
	"net/http"
	"os"
	"tomad/internal/handler"
	"tomad/internal/middleware"
	"tomad/internal/repository"
	"tomad/internal/service"
	"tomad/internal/validator"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	models "tomad/internal/model"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func initDB(dsn string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Shop{},
		&models.Category{},
		&models.Product{},
		&models.ProductImage{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
		&models.SubOrder{},
		&models.OrderItem{},
		&models.Payment{},
		&models.Payout{},
	); err != nil {
		log.Fatalf("auto-migrate failed: %v", err)
	}

	log.Println("database connected and migrated")
	return db
}

func main() {
	_ = godotenv.Load()

	dsn := env("DATABASE_URL", "")
	jwtSecret := env("JWT_SECRET", "change-me-in-production")
	midtransServerKey := env("MIDTRANS_SERVER_KEY", "")
	midtransSandbox := env("MIDTRANS_SANDBOX", "true") == "true"
	port := env("PORT", "8080")

	// DB
	db := initDB(dsn)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	shopRepo := repository.NewShopRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	payoutRepo := repository.NewPayoutRepository(db)

	// Services
	authSvc := service.NewAuthService(userRepo, jwtSecret)
	shopSvc := service.NewShopService(shopRepo, userRepo)
	catSvc := service.NewCategoryService(catRepo)
	productSvc := service.NewProductService(productRepo, shopRepo)
	cartSvc := service.NewCartService(cartRepo, productRepo)
	orderSvc := service.NewOrderService(orderRepo, cartRepo, productRepo, shopRepo, payoutRepo)
	paymentSvc := service.NewPaymentService(paymentRepo, orderRepo, payoutRepo, midtransServerKey, midtransSandbox)

	// Handlers
	authH := handler.NewAuthHandler(authSvc)
	shopH := handler.NewShopHandler(shopSvc)
	catH := handler.NewCategoryHandler(catSvc)
	productH := handler.NewProductHandler(productSvc)
	cartH := handler.NewCartHandler(cartSvc)
	orderH := handler.NewOrderHandler(orderSvc)
	paymentH := handler.NewPaymentHandler(paymentSvc)

	// Echo
	e := echo.New()
	e.HideBanner = true
	e.Validator = validator.New()

	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAuthorization},
	}))

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	api := e.Group("/api/v1")
	jwt := middleware.JWT(jwtSecret)

	// Auth
	auth := api.Group("/auth")
	auth.POST("/register", authH.Register)
	auth.POST("/login", authH.Login)

	me := api.Group("/me", jwt)
	me.GET("", authH.GetProfile)
	me.PUT("", authH.UpdateProfile)
	me.PUT("/password", authH.ChangePassword)

	// Shops
	shops := api.Group("/shops")
	shops.GET("", shopH.ListShops)
	shops.GET("/:slug", shopH.GetShopBySlug)
	shops.POST("", shopH.CreateShop, jwt)
	shops.PUT("", shopH.UpdateShop, jwt, middleware.RequireSeller)
	shops.PUT("/bank", shopH.UpdateBankInfo, jwt, middleware.RequireSeller)
	shops.GET("/me", shopH.GetMyShop, jwt, middleware.RequireSeller)

	// Admin
	admin := api.Group("/admin", jwt, middleware.RequireAdmin)
	admin.GET("/shops", shopH.ListShops)
	admin.PATCH("/shops/:id/status", shopH.UpdateShopStatus)
	admin.GET("/payouts", paymentH.ListPayouts)
	admin.PATCH("/payouts/:id", paymentH.UpdatePayout)

	// Categories
	cats := api.Group("/categories")
	cats.GET("", catH.ListCategories)
	cats.GET("/:id", catH.GetCategory)
	cats.POST("", catH.CreateCategory, jwt, middleware.RequireAdmin)
	cats.PUT("/:id", catH.UpdateCategory, jwt, middleware.RequireAdmin)
	cats.DELETE("/:id", catH.DeleteCategory, jwt, middleware.RequireAdmin)

	// Products
	products := api.Group("/products")
	products.GET("", productH.ListProducts)
	products.GET("/:id", productH.GetProduct)
	products.POST("", productH.CreateProduct, jwt, middleware.RequireSeller)
	products.PUT("/:id", productH.UpdateProduct, jwt, middleware.RequireSeller)
	products.DELETE("/:id", productH.DeleteProduct, jwt, middleware.RequireSeller)
	products.POST("/:id/images", productH.AddProductImage, jwt, middleware.RequireSeller)
	products.DELETE("/:id/images/:imageId", productH.DeleteProductImage, jwt, middleware.RequireSeller)
	products.PATCH("/:id/images/:imageId/primary", productH.SetPrimaryImage, jwt, middleware.RequireSeller)

	// Cart
	cart := api.Group("/cart", jwt)
	cart.GET("", cartH.GetCart)
	cart.POST("/items", cartH.AddItem)
	cart.PUT("/items/:id", cartH.UpdateItem)
	cart.DELETE("/items/:id", cartH.RemoveItem)
	cart.DELETE("", cartH.ClearCart)

	// Orders
	orders := api.Group("/orders", jwt)
	orders.POST("/checkout", orderH.Checkout)
	orders.GET("", orderH.ListOrders)
	orders.GET("/:id", orderH.GetOrder)

	// Seller orders
	sellerOrders := api.Group("/seller/orders", jwt, middleware.RequireSeller)
	sellerOrders.GET("", orderH.ListSellerSubOrders)
	sellerOrders.PATCH("/:id/status", orderH.UpdateSubOrderStatus)

	// Payment
	payment := api.Group("/payment", jwt)
	payment.POST("/snap", paymentH.CreateSnapToken)
	api.POST("/payment/webhook", paymentH.HandleWebhook)

	log.Printf("Tomad API running on :%s", port)
	if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
