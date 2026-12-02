package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"proektUrl/internal/httpapi"
	"proektUrl/internal/link"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	addr := ":8080"
	host := "http://localhost" + addr

	// 3. ПОДКЛЮЧАЕМСЯ К БАЗЕ ВМЕСТО ПАМЯТИ
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		// Дефолтное значение для локального запуска (без Docker)
		dsn = "postgres://user:password@localhost:5432/shortener?sslmode=disable"
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Error("failed to open db", "err", err)
		os.Exit(1)
	}
	defer db.Close() // Закроем базу при выходе

	// Проверяем, что база реально отвечает (Ping)
	if err := db.Ping(); err != nil {
		logger.Error("db ping failed", "err", err)
		os.Exit(1)
	}
	logger.Info("connected to postgres")

	if err := ApplyMigrations(context.Background(), db); err != nil {
		logger.Error("migration falied", "err", err)
		os.Exit(1)
	}
	logger.Info("migrations applied")

	// 4. ИСПОЛЬЗУЕМ POSTGRES STORAGE
	storage := link.NewPostgresStorage(db)
	svc := link.NewService(storage)
	handler := httpapi.NewHandler(svc, host, logger)
	router := httpapi.NewRouter(handler)

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("starting server", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	logger.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("shutdown failed", "err", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}
