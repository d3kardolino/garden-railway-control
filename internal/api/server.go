// Package api exposes the REST endpoints and the websocket that the browser
// clients use.
package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/d3kardolino/garden-railway-control/internal/app"
	"github.com/d3kardolino/garden-railway-control/internal/bus"
	"github.com/d3kardolino/garden-railway-control/internal/config"
	"github.com/d3kardolino/garden-railway-control/internal/hub"
)

// Server holds everything the handlers need.
type Server struct {
	Manager *app.Manager
	Hub     *hub.Hub
	Static  http.Handler

	// Addr ist die Adresse, auf der der Server hört — nötig, um den
	// Geräten im Heimnetz zu sagen, wie sie ihn erreichen.
	Addr string

	// Version ist die Version des Programms, etwa v1.0.0.
	Version string
}

// Routes builds the HTTP mux.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/ports", s.handlePorts)
	mux.HandleFunc("GET /api/connection", s.handleGetConnection)
	mux.HandleFunc("PUT /api/connection", s.handlePutConnection)
	mux.HandleFunc("GET /api/status", s.handleStatus)
	mux.HandleFunc("GET /api/snapshot", s.handleSnapshot)
	mux.HandleFunc("GET /api/buslog", s.handleBusLog)
	mux.HandleFunc("POST /api/command", s.handleCommand)
	mux.HandleFunc("/ws", s.handleWS)
	s.routesRoster(mux)
	s.routesTrackPlan(mux)
	s.routesBundle(mux)
	s.routesLogo(mux)
	mux.HandleFunc("GET /api/addresses", s.handleAddresses)
	mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"version": s.Version})
	})

	if s.Static != nil {
		mux.Handle("/", s.Static)
	}

	// The app has no password on purpose. Any web page opened by anyone on
	// the network could therefore send commands through that person's
	// browser; this turns such requests away. The websocket is a GET and
	// checks the origin itself, see handleWS.
	return http.NewCrossOriginProtection().Handler(mux)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

func (s *Server) handlePorts(w http.ResponseWriter, r *http.Request) {
	ports, err := bus.ListPorts()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	type portView struct {
		bus.PortInfo
		Label string `json:"label"`
	}
	out := make([]portView, 0, len(ports))
	for _, p := range ports {
		out = append(out, portView{PortInfo: p, Label: p.Label()})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetConnection(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Manager.Config())
}

func (s *Server) handlePutConnection(w http.ResponseWriter, r *http.Request) {
	var cfg config.Connection
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.Manager.Apply(cfg); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, s.Manager.Config())
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Manager.Status())
}

func (s *Server) handleBusLog(w http.ResponseWriter, r *http.Request) {
	limit := 300
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	writeJSON(w, http.StatusOK, s.Manager.Log.Tail(limit))
}

// snapshot is the full picture a client receives when it connects.
func (s *Server) snapshot() map[string]any {
	return map[string]any{
		"type":       "snapshot",
		"caps":       s.Manager.Capabilities(),
		"status":     s.Manager.Status(),
		"connection": s.Manager.Config(),
		"power":      s.Manager.Layout.Power(),
		"device":     s.Manager.Layout.Device(),
		"selections": s.Manager.Layout.Selections(),
		"locos":      s.Manager.Layout.Locos(),
		"turnouts":   s.Manager.Layout.Turnouts(),
		"routes":     s.Manager.Layout.Routes(),
		"log":        s.Manager.Log.Tail(300),
	}
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.snapshot())
}

func (s *Server) handleCommand(w http.ResponseWriter, r *http.Request) {
	var c app.Command
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	controller, _ := strconv.Atoi(r.URL.Query().Get("controller"))
	if err := s.Manager.Execute(controller, c); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
