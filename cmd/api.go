package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	repo "github.com/harshdasila/ecom/internal/adapters/postgresql/sqlc"
	"github.com/harshdasila/ecom/internal/orders"
	"github.com/harshdasila/ecom/internal/products"
	"github.com/jackc/pgx/v5"
)

// mount
func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID) //for rate limitting
	r.Use(middleware.RealIP)    //for rate limitting and analytics
	r.Use(middleware.Logger)    //logging
	r.Use(middleware.Recoverer) //recover from crashes

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all good"))
	})
	productsService := products.NewService(repo.New(app.db))
	productHandler := products.NewHandler(productsService)
	orderService := orders.NewService(repo.New(app.db))
	orderHandler := orders.NewHandler(orderService)
	r.Get("/all-products", productHandler.ListProducts)
	r.Get("/product/{id}", productHandler.GetProductbyId)
	r.Post("/order", orderHandler.PlaceOrder)
	return r
}

// run
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 40,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute * 2,
	}
	log.Printf("Server started at port %s", app.config.addr)
	return srv.ListenAndServe()
}

type application struct {
	config config
	db     *pgx.Conn
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string //all details for db connection
}
