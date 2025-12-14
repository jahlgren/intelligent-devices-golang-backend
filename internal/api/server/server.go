package server

import (
	"context"
	"goapi/internal/api/handlers"
	"goapi/internal/api/handlers/device"
	"goapi/internal/api/handlers/reading"
	"goapi/internal/api/middleware"
	"goapi/internal/api/service"
	"log"
	"net/http"
)

type Server struct {
	ctx        context.Context
	HTTPServer *http.Server
	logger     *log.Logger
}

func NewServer(ctx context.Context, sf *service.ServiceFactory, logger *log.Logger) *Server {

	mux := http.NewServeMux()

	mux.HandleFunc("OPTIONS /*", func(w http.ResponseWriter, r *http.Request) {
		handlers.OptionsHandler(w, r)
	})

	err := setupDeviceHandlers(mux, sf, logger)
	if err != nil {
		logger.Fatalf("Error setting up device handlers: %v", err)
	}
	
	err2 := setupReadingHandlers(mux, sf, logger)
	if err2 != nil {
		logger.Fatalf("Error setting up reading handlers: %v", err)
	}

	middlewares := []middleware.Middleware{
		middleware.BasicAuthenticationMiddleware,
		middleware.CommonMiddleware,
	}

	return &Server{
		ctx:    ctx,
		logger: logger,
		HTTPServer: &http.Server{
			Handler: middleware.ChainMiddleware(mux, middlewares...),
		},
	}
}

func (api *Server) Shutdown() error {
	api.logger.Println("Gracefully shutting down server...")
	return api.HTTPServer.Shutdown(api.ctx)
}

func (api *Server) ListenAndServe(addr string) error {
	api.HTTPServer.Addr = addr
	return api.HTTPServer.ListenAndServe()
}

func setupDeviceHandlers(mux *http.ServeMux, sf *service.ServiceFactory, logger *log.Logger) error {
	ds, err := sf.CreateDeviceService(service.SQLiteDeviceService)
	if err != nil {
		return err
	}

	mux.HandleFunc("POST /devices", func(w http.ResponseWriter, r *http.Request) {
		device.PostHandler(w, r, logger, ds)
	})
	mux.HandleFunc("GET /devices", func(w http.ResponseWriter, r *http.Request) {
		device.GetHandler(w, r, logger, ds)
	})

	return err
}

func setupReadingHandlers(mux *http.ServeMux, sf *service.ServiceFactory, logger *log.Logger) error {
	rs, err := sf.CreateReadingService(service.SQLiteReadingService)
	if err != nil {
		return err
	}

	mux.HandleFunc("POST /devices/{id}/readings", func(w http.ResponseWriter, r *http.Request) {
		reading.PostHandler(w, r, logger, rs)
	})
	mux.HandleFunc("GET /devices/{id}/readings", func(w http.ResponseWriter, r *http.Request) {
		reading.GetHandler(w, r, logger, rs)
	})

	return err
}
