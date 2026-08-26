package api

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/wyw14/cry-148/internal/service"
)

func NewRouter(runtime *service.Runtime, webDirectory string) http.Handler {
	handlers := NewHandlers(runtime)
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(15 * time.Second))
	router.NotFound(notFound)
	router.MethodNotAllowed(methodNotAllowed)

	router.Get("/healthz", handlers.Health)
	router.Get("/api/status", handlers.Dashboard)
	router.Route("/api/operations", func(r chi.Router) {
		r.Get("/", handlers.Operations)
		r.Post("/start", handlers.Start)
		r.Post("/derate", handlers.Derate)
		r.Post("/stop", handlers.Stop)
		r.Get("/bypass", handlers.BypassRequests)
		r.Post("/bypass", handlers.Bypass)
	})
	router.Route("/api/equipment", func(r chi.Router) {
		r.Get("/", handlers.Equipment)
		r.Get("/{id}", handlers.EquipmentItem)
		r.Post("/baghouse/inspect", handlers.InspectBaghouse)
		r.Post("/baghouse/{id}/isolate", handlers.IsolateBaghouse)
		r.Post("/reagent/{id}/failure", handlers.ReagentFailure)
		r.Post("/reagent/{id}/recover", handlers.ReagentRecover)
	})
	router.Route("/api/interlocks", func(r chi.Router) {
		r.Get("/", handlers.Interlocks)
		r.Get("/{id}", handlers.InterlockItem)
	})
	router.Route("/api/incidents", func(r chi.Router) {
		r.Get("/", handlers.Incidents)
		r.Get("/{id}", handlers.IncidentItem)
		r.Post("/{id}/acknowledge", handlers.Acknowledge)
	})
	router.Route("/api/recovery", func(r chi.Router) {
		r.Get("/plan", handlers.RecoveryPlan)
		r.Post("/execute", handlers.RecoveryExecute)
	})

	pages := map[string]string{
		"/":                "/operations.html",
		"/operations.html": "/operations.html",
		"/equipment.html":  "/equipment.html",
		"/interlocks.html": "/interlocks.html",
		"/incidents.html":  "/incidents.html",
	}
	for route, target := range pages {
		page := filepath.Join(webDirectory, target)
		router.Get(route, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, page)
		})
	}
	router.Handle("/assets/*", http.StripPrefix("/assets/", http.FileServer(http.Dir(webDirectory))))
	return router
}
