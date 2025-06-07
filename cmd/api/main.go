package main

import (
	"context" // Added context
	"financial-control/internal/adapters/http"
	"financial-control/internal/adapters/metrics"
	"financial-control/internal/adapters/persistence"
	"financial-control/internal/core/ports" // Corrected import
	"financial-control/internal/core/services"
	"log"
	"net/http" // Standard net/http for server
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Initialize metrics
	metrics.InitMetrics()

	// Setup persistence
	inMemoryRepo := persistence.NewInMemoryRepository()

	// Setup core services
	var accountRepo ports.AccountRepository = inMemoryRepo
	var transactionRepo ports.TransactionRepository = inMemoryRepo
	accountService := services.NewAccountServiceImpl(accountRepo, transactionRepo)

	// Setup HTTP router and handlers from our http adapter package
	// The variable 'router' will shadow the 'http' package name if we call our package 'http'.
	// To avoid confusion, let's call our adapter's router 'appRouter'.
	// And the package alias for "financial-control/internal/adapters/http" could be "apphttp"
	// For now, the existing http.NewRouter call refers to the function in our adapter.
	appRouter := http.NewRouter(accountService) // http here is our adapter's package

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
