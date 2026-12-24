package app

import (
	"backend-go/internal/app/database"
	rediscache "backend-go/internal/app/redis"
	"backend-go/internal/config"
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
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
		log.Fatalf("failed to connect to database: %v", err)
	}
	log.Printf("Using database driver: %s", cfg.DBDriver)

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
		log.Println("Redis disabled")
		return nil
	}

	client := rediscache.NewRedisClient()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Redis enabled but unavailable at %s: %v", client.Options().Addr, err)
		return client
	}

	log.Printf("Redis connected at %s", client.Options().Addr)
	return client
}

func (a *AppBootstrap) Run() {
	c := chi.NewRouter()
	c.Use(middleware.Logger)
	c.Use(middleware.Recoverer)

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

	log.Printf("Starting server on %s", addr)
	log.Fatal(s.ListenAndServe())
}
