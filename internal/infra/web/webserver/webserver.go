package webserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type WebServer struct {
	Router        chi.Router
	WebServerPort string
}

func NewWebServer(port string) *WebServer {
	return &WebServer{
		Router:        chi.NewRouter(),
		WebServerPort: port,
	}
}

func (ws *WebServer) AddHandler(method, path string, handler http.HandlerFunc) {
	ws.Router.Method(method, path, handler)
}

func (ws *WebServer) Start() {
	ws.Router.Use(middleware.Logger)
	ws.Router.Use(middleware.Recoverer)
	http.ListenAndServe(":"+ws.WebServerPort, ws.Router)
}
