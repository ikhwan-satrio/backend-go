package app

import (
	"backend-go/internal/app/database"
	rediscache "backend-go/internal/app/redis"
	"backend-go/internal/config"
	"backend-go/internal/logging"
	appmiddleware "backend-go/internal/middleware"
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AppBootstrap struct {
	cfg   config.AppConfig
	db    *gorm.DB
	redis *goredis.Client
}

func NewAppBootstrap() *AppBootstrap {
	cfg := config.UseApp()

	db, err := database.InitDB(cfg)
	if err != nil {
		logging.App.Fatalf("failed to connect to database: %v", err)
	}
	logging.App.Infof("Using database driver: %s", cfg.DBDriver)

	redisClient := initRedis(cfg)

	return &AppBootstrap{
		cfg:   cfg,
		db:    db,
		redis: redisClient,
	}
}

func (a *AppBootstrap) Redis() *goredis.Client {
	return a.redis
}

func initRedis(cfg config.AppConfig) *goredis.Client {
	if !cfg.RedisEnabled {
		logging.Redis.Infof("disabled")
		return nil
	}

	client := rediscache.NewRedisClient()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		logging.Redis.Warnf("enabled but unavailable at %s: %v", client.Options().Addr, err)
		return client
	}

	logging.Redis.Successf("connected at %s", client.Options().Addr)
	return client
}

func (a *AppBootstrap) Run() {
	c := chi.NewRouter()
	c.Use(appmiddleware.RequestLogger())
	c.Use(chimiddleware.Recoverer)

	c.Mount("/api", a.CreateRouter())

	c.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("good"))
	})

	addr := a.cfg.Port
	if addr != "" && !strings.Contains(addr, ":") {
		addr = ":" + addr
	}

	s := &http.Server{
		Addr:           addr,
		Handler:        c,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	logging.App.Infof("Starting server on %s", addr)
	logging.App.Fatalf("%v", s.ListenAndServe())
}
