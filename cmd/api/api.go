package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mightyfzeus/go_template/internal/env"
	"github.com/mightyfzeus/go_template/internal/store"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

type application struct {
	config     config
	store      store.Storage
	logger     *zap.SugaredLogger
	middleWare middleWareConfig
	redis      *redis.Client
}

type config struct {
	addr       string
	apiUrl     string
	db         dbConfig
	env        string
	mailDomain string
	mailApiKey string
	redisDb    redisDbConfig
	payStackSK string
}

type dbConfig struct {
	dbAddr       string
	maxOpenConns int
	maxIdleTime  string
	maxIdleConns int
}
type redisDbConfig struct {
	username string
	password string
	dBAddr   string
}

type middleWareConfig struct {
	userLocks    sync.Map
	rateLimiters map[string]*rate.Limiter
	rlMu         sync.Mutex
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// Public middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	secret := env.GetString("SECRET_KEY", "jMdftY0vIiVLTXChDeMYsMo62Jk6XmUnquEfuslkD0xapZo6HWRtq2scWZlyY1cZck4wa5PNQXSnGNdTJs67hw=")

	r.Route("/v1", func(r chi.Router) {
		// Public

		// Protected
		r.Group(func(r chi.Router) {
			r.Use(app.AuthMiddleware(secret), app.ConcurrencyMiddleware(), app.RateLimitMiddleware())
			// Add more protected routes here

		})
	})

	return r
}

func (app *application) run(mux http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 10,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	return srv.ListenAndServe()
}
