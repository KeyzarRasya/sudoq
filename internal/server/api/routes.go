package api

import (
	"net/http"

	"sudoq/internal/server/db"

	"github.com/gorilla/mux"
)

func NewRouter(store *db.Store) *mux.Router {
	router := mux.NewRouter()
	handler := NewHandler(store)

	// Public routes
	router.HandleFunc("/api/login", handler.Login).Methods("POST")

	// User-authenticated routes (developers, managers, and admins)
	userRouter := router.PathPrefix("/api").Subrouter()
	userRouter.Use(AuthMiddleware(store))
	userRouter.HandleFunc("/whoami", handler.WhoAmI).Methods("GET")
	userRouter.HandleFunc("/submit", handler.SubmitScript).Methods("POST")
	userRouter.HandleFunc("/status", handler.GetStatus).Methods("GET")
	userRouter.HandleFunc("/approve", handler.ApproveScript).Methods("POST")
	userRouter.HandleFunc("/reject", handler.RejectScript).Methods("POST")

	// Admin and Manager routes
	userRouter.HandleFunc("/vps", handler.ListVPS).Methods("GET")

	// Admin-only routes
	userRouter.HandleFunc("/users", handler.CreateUser).Methods("POST")
	userRouter.HandleFunc("/vps", handler.CreateVPS).Methods("POST")

	// Agent routes (authenticated with agent token)
	agentRouter := router.PathPrefix("/agent").Subrouter()
	agentRouter.Use(AgentAuthMiddleware(store))
	agentRouter.HandleFunc("/poll", handler.AgentPoll).Methods("GET")
	agentRouter.HandleFunc("/report", handler.AgentReport).Methods("POST")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	return router
}
