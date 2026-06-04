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
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	return &WebServer{
		Router:        router,
		WebServerPort: port,
	}
}

func (ws *WebServer) AddHandler(method, path string, handler http.HandlerFunc) {
	ws.Router.Method(method, path, handler)
}

func (ws *WebServer) Start() {
	http.ListenAndServe(":"+ws.WebServerPort, ws.Router)
}
