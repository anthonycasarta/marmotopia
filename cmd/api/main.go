package main

import (
	"log"
	"net/http"
	"time"

	"github.com/anthonycasarta/marmotopia/internal/activity"
	"github.com/anthonycasarta/marmotopia/internal/colony"
	"github.com/anthonycasarta/marmotopia/internal/home"
	"github.com/anthonycasarta/marmotopia/internal/profile"
)

type api struct {
	addr       string
	mux        *http.ServeMux
	timeoutCfg timeoutConfig
}

type timeoutConfig struct {
	write time.Duration
	read  time.Duration
	idle  time.Duration
}

func main() {
	routes := map[string]http.HandlerFunc{
		//		"GET /v1/health": healthCheckHandler,
		"GET /{$}":      home.HomeHandler,
		"GET /colony":   colony.ColonyHandler,
		"GET /profile":  profile.ProfileHandler,
		"GET /activity": activity.ActivityHandler,
	}

	timeouts := timeoutConfig{
		write: time.Second * 30,
		read:  time.Second * 10,
		idle:  time.Minute,
	}

	api := initApi(":8080", timeouts, routes)
	log.Fatal(api.Run())
}

func initApi(addr string, timeouts timeoutConfig, routes map[string]http.HandlerFunc) *api {
	api := &api{
		addr:       addr,
		mux:        http.NewServeMux(),
		timeoutCfg: timeouts,
	} // 2. Serve CSS, JS, and images from web/static/
	fileServer := http.FileServer(http.Dir("./static"))
	api.mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	for pattern, handler := range routes {
		api.mux.HandleFunc(pattern, handler)
	}

	return api
}

func (api *api) Run() error {

	srv := &http.Server{
		Addr:         api.addr,
		Handler:      api.mux,
		WriteTimeout: api.timeoutCfg.write,
		ReadTimeout:  api.timeoutCfg.read,
		IdleTimeout:  api.timeoutCfg.idle,
	}

	log.Printf(
		"Server running on %s",
		api.addr,
	)

	return srv.ListenAndServe()
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
