package app

import (
	"backend-go/internal/app/database"
	"backend-go/internal/config"
	"backend-go/templates"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	inertia "github.com/petaki/inertia-go"
	vite "github.com/petaki/support-go/vite"
	"gorm.io/gorm"
)

type AppBootstrap struct {
	router  chi.Router
	cfg     config.AppConfig
	db      *gorm.DB
	inertia *inertia.Inertia
}

func NewAppBootstrap(dev bool) *AppBootstrap {
	cfg := config.UseApp()

	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	viteManager := vite.New("static", "build")

	if !dev {
		if err := os.Remove("static/hot"); err == nil {
			log.Println("Vite hot file removed; serving built frontend assets")
		}
	}

	version := cfg.AssetVersion
	if hash, err := viteManager.ManifestHash(); err != nil {
		if !dev {
			log.Fatalf("frontend build not found: %v (run `bun run build`)", err)
		}
	} else if hash != "" {
		version = hash
	}

	inertiaManager := inertia.New(cfg.AppURL, templates.Root, version, templates.FS)

	for name, helper := range viteManager.Helpers() {
		inertiaManager.ShareFunc(name, helper)
	}

	if cfg.SSREnabled {
		inertiaManager.EnableSsr(cfg.SSRURL)
	}

	return &AppBootstrap{
		router:  chi.NewRouter(),
		cfg:     cfg,
		db:      db,
		inertia: inertiaManager,
	}
}

func (a *AppBootstrap) Run() {
	c := chi.NewRouter()
	c.Use(middleware.Logger)
	c.Use(middleware.Recoverer)

	c.Mount("/api", a.CreateRouter())

	c.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("good"))
	})

	c.Get("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/build/favicon.svg", http.StatusMovedPermanently)
	})

	c.Handle("/build/*", http.StripPrefix("/build/", http.FileServer(http.Dir("static/build"))))

	c.Mount("/", a.CreateWebRouter())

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
