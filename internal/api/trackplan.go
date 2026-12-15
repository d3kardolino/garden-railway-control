package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/d3kardolino/garden-railway-control/internal/store"
)

func (s *Server) routesTrackPlan(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/trackplans", s.handleTrackPlans)
	mux.HandleFunc("POST /api/trackplans", s.handleCreateTrackPlan)
	mux.HandleFunc("GET /api/trackplans/{id}", s.handleTrackPlan)
	mux.HandleFunc("PUT /api/trackplans/{id}", s.handleSaveTrackPlan)
	mux.HandleFunc("DELETE /api/trackplans/{id}", s.handleDeleteTrackPlan)
	mux.HandleFunc("PUT /api/areas", s.handlePutArea)
	mux.HandleFunc("DELETE /api/areas/{id}", s.handleDeleteArea)
	mux.HandleFunc("PUT /api/controllers/{id}/areas/{slot}", s.handlePutControllerArea)
}

func pathID(r *http.Request, key string) (int64, error) {
	return strconv.ParseInt(r.PathValue(key), 10, 64)
}

func (s *Server) handleTrackPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := s.Manager.Store().TrackPlans()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, plans)
}

func (s *Server) handleCreateTrackPlan(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
		Cols int    `json:"cols"`
		Rows int    `json:"rows"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	plan, err := s.Manager.Store().CreateTrackPlan(body.Name, body.Cols, body.Rows)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "trackPlansChanged"})
	writeJSON(w, http.StatusOK, plan)
}

func (s *Server) handleTrackPlan(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	plan, ok, err := s.Manager.Store().TrackPlan(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (s *Server) handleSaveTrackPlan(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var plan store.TrackPlan
	if err := json.NewDecoder(r.Body).Decode(&plan); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	plan.ID = id
	if err := s.Manager.Store().SaveTrackPlan(plan); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "trackPlansChanged"})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleDeleteTrackPlan(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.Manager.Store().DeleteTrackPlan(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "trackPlansChanged"})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handlePutArea(w http.ResponseWriter, r *http.Request) {
	var a store.Area
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.Manager.Store().PutArea(a)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "trackPlansChanged"})
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteArea(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.Manager.Store().DeleteArea(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "trackPlansChanged"})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handlePutControllerArea points one of a cab's three interlocking keys at
// an area. Area 0 clears the key again.
func (s *Server) handlePutControllerArea(w http.ResponseWriter, r *http.Request) {
	controller, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || controller < 1 || controller > ControllerCount {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("Steuerung %s gibt es nicht", r.PathValue("id")))
		return
	}
	slot, err := strconv.Atoi(r.PathValue("slot"))
	if err != nil || slot < 1 || slot > 3 {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("Taste %s gibt es nicht", r.PathValue("slot")))
		return
	}
	var body struct {
		AreaID   int64 `json:"areaId"`
		Rotation int   `json:"rotation"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	c := store.ControllerArea{
		Controller: controller, Slot: slot, AreaID: body.AreaID, Rotation: body.Rotation,
	}
	if err := s.Manager.Store().PutControllerArea(c); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "trackPlansChanged"})
	writeJSON(w, http.StatusOK, c)
}
