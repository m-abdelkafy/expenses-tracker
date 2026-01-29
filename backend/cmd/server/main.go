package main

import (
	"fmt"
	"net/http"
	"os"

	"expenses-tracker/internal/analytics"
	"expenses-tracker/internal/budget"
	"expenses-tracker/internal/config"
	"expenses-tracker/internal/csvimport"
	"expenses-tracker/internal/database"
	"expenses-tracker/internal/expense"
	"expenses-tracker/internal/middleware"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Setup logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.New(cfg.DatabasePath)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize database")
	}
	defer db.Close()

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal().Err(err).Msg("Failed to run migrations")
	}

	// Initialize repositories
	categoryRepo := expense.NewCategoryRepository(db)
	expenseRepo := expense.NewExpenseRepository(db)
	budgetRepo := budget.NewBudgetRepository(db)

	// Initialize services
	categoryService := expense.NewCategoryService(categoryRepo)
	expenseService := expense.NewExpenseService(expenseRepo, categoryRepo)
	budgetService := budget.NewBudgetService(budgetRepo, expenseRepo)
	analyticsService := analytics.NewAnalyticsService(expenseRepo, categoryRepo)
	csvService := csvimport.NewCSVService(expenseRepo, categoryRepo)

	// Initialize handlers
	categoryHandler := expense.NewCategoryHandler(categoryService)
	expenseHandler := expense.NewExpenseHandler(expenseService)
	budgetHandler := budget.NewBudgetHandler(budgetService)
	analyticsHandler := analytics.NewAnalyticsHandler(analyticsService)
	csvHandler := csvimport.NewCSVHandler(csvService)

	// Setup router
	r := chi.NewRouter()

	// Middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(chimiddleware.Recoverer)

	// CORS
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	})
	r.Use(corsHandler.Handler)

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// Categories
		r.Route("/categories", func(r chi.Router) {
			r.Get("/", categoryHandler.List)
			r.Post("/", categoryHandler.Create)
			r.Put("/{id}", categoryHandler.Update)
			r.Delete("/{id}", categoryHandler.Delete)
		})

		// Expenses
		r.Route("/expenses", func(r chi.Router) {
			r.Get("/", expenseHandler.List)
			r.Post("/", expenseHandler.Create)
			r.Get("/{id}", expenseHandler.Get)
			r.Put("/{id}", expenseHandler.Update)
			r.Delete("/{id}", expenseHandler.Delete)
			r.Post("/import", csvHandler.Import)
		})

		// Budgets
		r.Route("/budgets", func(r chi.Router) {
			r.Get("/", budgetHandler.List)
			r.Post("/", budgetHandler.Create)
			r.Put("/{id}", budgetHandler.Update)
			r.Delete("/{id}", budgetHandler.Delete)
			r.Get("/status", budgetHandler.Status)
		})

		// Analytics
		r.Route("/analytics", func(r chi.Router) {
			r.Get("/summary", analyticsHandler.Summary)
			r.Get("/by-category", analyticsHandler.ByCategory)
			r.Get("/daily", analyticsHandler.Daily)
		})
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Info().Str("addr", addr).Msg("Starting server")
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal().Err(err).Msg("Server failed")
	}
}
