package main

import (
	"context"                                          // Added context
	apphttp "financial-control/internal/adapters/http" // Alias the adapter's http package
	"financial-control/internal/adapters/metrics"
	"financial-control/internal/adapters/persistence"
	"financial-control/internal/core/services"
	"log"
	"net/http" // Standard net/http for server
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "financial-control/docs" // This is required for swagger

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           Personal Financial Control API
// @version         1.0
// @description     A REST API for personal financial control, built with Golang using hexagonal architecture.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.basic  BasicAuth
func main() {
	// Initialize metrics
	metrics.InitMetrics()

	// Setup persistence
	accountRepo := persistence.NewInMemoryAccountRepository()
	transactionRepo := persistence.NewInMemoryTransactionRepository(accountRepo)

	// Setup core services
	accountService := services.NewAccountService(accountRepo, transactionRepo)

	// Setup HTTP router and handlers from our http adapter package
	appRouter := apphttp.NewRouter(accountService) // Use the aliased package

	// Add Swagger UI handler
	appRouter.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Server configuration
	serverAddr := ":8080"
	log.Printf("Starting server on %s", serverAddr) // Removed newline

	srv := &http.Server{ // Standard http.Server
		Addr:         serverAddr,
		Handler:      appRouter, // Handler is our mux router
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed { // http.ErrServerClosed from standard net/http
			log.Fatalf("ListenAndServe(): %v", err)
		}
	}()
	log.Printf("Server started successfully on %s", serverAddr) // Removed newline
	log.Printf("Swagger UI available at http://localhost%s/swagger/index.html", serverAddr)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Create a deadline to wait for.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Doesn't block if no connections, but will otherwise wait
	// until the timeout deadline.
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
