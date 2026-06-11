package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"github.com/yezholov/vat-validatior/backend/internal/analytics"
	"github.com/yezholov/vat-validatior/backend/internal/handlers"
	"github.com/yezholov/vat-validatior/backend/internal/middleware"
	"github.com/yezholov/vat-validatior/backend/internal/notify"
	"github.com/yezholov/vat-validatior/backend/internal/queue"
	"github.com/yezholov/vat-validatior/backend/internal/service"
	"github.com/yezholov/vat-validatior/backend/internal/storage"
	"github.com/yezholov/vat-validatior/backend/internal/vies"
	"github.com/yezholov/vat-validatior/backend/internal/worker"
)

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func buildMigrationDBURL(dbURL string) string {
	parsed, err := url.Parse(dbURL)
	if err != nil {
		return dbURL
	}

	query := parsed.Query()
	if query.Get("sslmode") == "" {
		query.Set("sslmode", "disable")
		parsed.RawQuery = query.Encode()
	}

	return parsed.String()
}

func runDBMigrations(dbURL string) {
	migrationURL := buildMigrationDBURL(dbURL)

	m, err := migrate.New("file://migrations", migrationURL)
	if err != nil {
		log.Fatalf("[DATABASE] Could not initialize migrate instance: %v", err)
	}

	err = m.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("[DATABASE] Migrations: No new changes to apply.")
		} else {
			log.Fatalf("[DATABASE] Failed to apply migrations: %v", err)
		}
	} else {
		log.Println("[DATABASE] Migrations applied successfully!")
	}
}

func parseAllowedEmails(raw string) map[string]struct{} {
	result := make(map[string]struct{})
	for _, email := range strings.Split(raw, ",") {
		normalized := strings.ToLower(strings.TrimSpace(email))
		if normalized == "" {
			continue
		}
		result[normalized] = struct{}{}
	}
	return result
}

func main() {
	_ = godotenv.Load()

	// 1. Read environment variables
	dbURL := getEnv("DB_URL", "postgres://user:password@localhost:5432/vies_db")
	redisURL := getEnv("REDIS_URL", "redis://localhost:6379")
	port := getEnv("PORT", "8080")

	cacheTTLStr := getEnv("CACHE_TTL", "720h")
	cacheTTL, err := time.ParseDuration(cacheTTLStr)
	if err != nil {
		log.Printf("[SYSTEM] Invalid CACHE_TTL format, falling back to 720h: %v", err)
		cacheTTL = 720 * time.Hour
	}

	viesTimeoutStr := getEnv("VIES_API_TIMEOUT", "10s")
	viesTimeout, err := time.ParseDuration(viesTimeoutStr)
	if err != nil {
		log.Printf("[SYSTEM] Invalid VIES_API_TIMEOUT format, falling back to 10s: %v", err)
		viesTimeout = 10 * time.Second
	}
	asynqQueueName := getEnv("ASYNQ_QUEUE_NAME", queue.DefaultQueueName)
	asynqConcurrencyStr := getEnv("ASYNQ_CONCURRENCY", "10")
	asynqConcurrency, err := strconv.Atoi(asynqConcurrencyStr)
	if err != nil || asynqConcurrency < 1 {
		log.Printf("[SYSTEM] Invalid ASYNQ_CONCURRENCY, falling back to 10: %v", err)
		asynqConcurrency = 10
	}
	smtpHost := getEnv("SMTP_HOST", "")
	smtpPort := getEnv("SMTP_PORT", "")
	smtpUser := getEnv("SMTP_USER", "")
	smtpPass := getEnv("SMTP_PASS", "")
	smtpFrom := getEnv("SMTP_FROM", "")
	smtpFromName := getEnv("SMTP_FROM_NAME", "")
	frontendBaseURL := getEnv("FRONTEND_BASE_URL", "http://localhost")
	adminEmailsRaw := getEnv("ADMIN_EMAILS", "")
	appEnv := strings.ToLower(getEnv("APP_ENV", "dev"))
	adminAllowedEmails := parseAllowedEmails(adminEmailsRaw)
	isProduction := appEnv == "production"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 2. Initialize PostgreSQL
	dbPool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("[DATABASE] Error initializing database: %v\n", err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		log.Fatalf("[DATABASE] Cannot ping database: %v\n", err)
	}
	log.Println("[DATABASE] PostgreSQL connection established!")

	// 2.5 Run Migrations
	runDBMigrations(dbURL)

	// 3. Initialize Redis
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("[REDIS] Error parsing REDIS_URL: %v\n", err)
	}
	rdb := redis.NewClient(opt)
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("[REDIS] Error connecting to Redis: %v\n", err)
	}
	log.Println("[REDIS] Redis connection established!")

	// 4. Dependency Injection
	pgStore := storage.NewPostgresStore(dbPool)
	redisStore := storage.NewRedisStore(rdb, cacheTTL)
	analyticsCollector := analytics.NewCollector(rdb)
	viesClient := vies.NewClient(viesTimeout)
	validationService := service.NewValidationService(pgStore, redisStore, viesClient)
	emailSender := notify.EmailSender(notify.NewLoggerEmailSender())
	if smtpHost != "" && smtpPort != "" && smtpUser != "" && smtpPass != "" && smtpFrom != "" {
		emailSender = notify.NewSMTPEmailSender(smtpHost, smtpPort, smtpUser, smtpPass, smtpFrom, smtpFromName, frontendBaseURL)
		log.Println("[SMTP] Email sender enabled")
	} else {
		log.Println("[SMTP] Email sender not fully configured, using logger email sender")
	}

	asynqRedisOpt, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		log.Fatalf("[ASYNQ] Failed to parse redis url for asynq: %v", err)
	}
	asynqClient := asynq.NewClient(asynqRedisOpt)
	defer asynqClient.Close()

	failureHandler := worker.NewFailureHandler(rdb, emailSender)
	asynqServer := asynq.NewServer(asynqRedisOpt, asynq.Config{
		Concurrency: asynqConcurrency,
		Queues: map[string]int{
			asynqQueueName: 1,
		},
		ErrorHandler: failureHandler,
	})
	taskMux := asynq.NewServeMux()
	workerProcessor := worker.NewProcessor(validationService, emailSender, analyticsCollector)
	taskMux.HandleFunc(queue.TypeVATValidateTask, workerProcessor.ProcessVATValidationTask)
	taskMux.HandleFunc(queue.TypeAdminMagicLinkTask, workerProcessor.ProcessAdminMagicLinkTask)

	if err := asynqServer.Start(taskMux); err != nil {
		log.Fatalf("[ASYNQ] Asynq server failed to start: %v", err)
	}
	log.Println("[ASYNQ] Asynq worker started")

	vatHandler := handlers.NewHandler(redisStore, validationService, asynqClient, asynqQueueName, analyticsCollector)
	analyticsAggregator := analytics.NewAggregator(rdb)
	adminStatsHandler := handlers.NewAdminStatsHandler(analyticsAggregator)
	adminDataHandler := handlers.NewAdminDataHandler(pgStore)
	adminAuthHandler := handlers.NewAdminAuthHandler(redisStore, asynqClient, asynqQueueName, adminAllowedEmails, frontendBaseURL, isProduction)
	adminAuthMiddleware := middleware.NewAdminAuthMiddleware(redisStore, 60*time.Minute)
	rateLimiter := middleware.NewRateLimiter(rdb, 500, time.Minute)

	// 5. Router
	mux := http.NewServeMux()

	mux.HandleFunc("POST /validate", rateLimiter.Wrap(vatHandler.ValidateVAT))
	mux.HandleFunc("POST /vat/queue", rateLimiter.Wrap(vatHandler.QueueVATValidation))
	mux.HandleFunc("GET /history", vatHandler.GetSessionHistory)
	mux.HandleFunc("GET /debug/vies/offline", adminAuthMiddleware.Wrap(vatHandler.SetVIESOfflineDebug))
	mux.HandleFunc("POST /admin/auth/request", adminAuthHandler.RequestMagicLink)
	mux.HandleFunc("POST /admin/auth/verify", adminAuthHandler.VerifyMagicLink)
	mux.HandleFunc("GET /admin/me", adminAuthMiddleware.Wrap(adminAuthHandler.AdminMe))
	mux.HandleFunc("GET /admin/stats", adminAuthMiddleware.Wrap(adminStatsHandler.GetStats))
	mux.HandleFunc("GET /admin/companies/{vatNumber}", adminAuthMiddleware.Wrap(adminDataHandler.GetCompanyDetail))
	mux.HandleFunc("GET /admin/companies", adminAuthMiddleware.Wrap(adminDataHandler.ListCompanies))
	mux.HandleFunc("GET /admin/requests", adminAuthMiddleware.Wrap(adminDataHandler.ListRequests))

	// This endpoint will be available at http://localhost/api/health (through Nginx)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Check if databases are alive right now
		dbStatus := "ok"
		if err := dbPool.Ping(r.Context()); err != nil {
			dbStatus = "error"
		}

		redisStatus := "ok"
		if err := rdb.Ping(r.Context()).Err(); err != nil {
			redisStatus = "error"
		}

		// Send beautiful JSON
		json.NewEncoder(w).Encode(map[string]string{
			"server":   "Running",
			"postgres": dbStatus,
			"redis":    redisStatus,
			"message":  "VAT Validator is running!",
		})
	})

	// 6. Start server
	httpServer := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	serverErrCh := make(chan error, 1)
	go func() {
		serverErrCh <- httpServer.ListenAndServe()
	}()

	log.Printf("[SYSTEM] Backend successfully started on port %s...", port)

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-signalCh:
		log.Printf("[SYSTEM] Shutdown signal received: %s", sig)
	case err := <-serverErrCh:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[SYSTEM] Critical server error: %v", err)
		}
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	asynqServer.Shutdown()
	log.Println("[ASYNQ] Asynq worker stopped")

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("[SYSTEM] HTTP server shutdown error: %v", err)
	}

	log.Println("[SYSTEM] Backend shutdown completed")
}
