package server

import (
	"net/http"

	"github.com/daniellsantiago/payments-gateway/payments-api/internal/web/handlers"
)

type Server struct {
	router         *http.ServeMux
	server         *http.Server
	accountHandler *handlers.AccountHandler
	port           string
}

func NewServer(accountHandler *handlers.AccountHandler, port string) *Server {
	return &Server{
		router:         http.NewServeMux(),
		port:           port,
		accountHandler: accountHandler,
	}
}

func (s *Server) ConfigureRoutes() {
	s.router.HandleFunc("POST /accounts", s.accountHandler.Create)
	s.router.HandleFunc("GET /accounts", s.accountHandler.Get)
}

func (s *Server) Start() error {
	s.server = &http.Server{
		Addr:    ":" + s.port,
		Handler: s.router,
	}

	return s.server.ListenAndServe()
}
