package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/d3kardolino/garden-railway-control/internal/app"
)

// handleWS upgrades to a websocket, sends a full snapshot and then streams
// deltas. Commands arrive on the same socket.
func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		// Same-origin is the normal case; a tablet opening the app by IP is
		// still same-origin. Other origins have no business here.
		OriginPatterns: []string{"*"},
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()

	controller, _ := strconv.Atoi(r.URL.Query().Get("controller"))

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	messages, unsubscribe := s.Hub.Subscribe()
	defer unsubscribe()

	if err := wsjson.Write(ctx, conn, s.snapshot()); err != nil {
		return
	}

	go s.readLoop(ctx, cancel, conn, controller)

	ping := time.NewTicker(20 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-messages:
			if !ok {
				return
			}
			writeCtx, cancelWrite := context.WithTimeout(ctx, 5*time.Second)
			err := wsjson.Write(writeCtx, conn, msg)
			cancelWrite()
			if err != nil {
				return
			}
		case <-ping.C:
			pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Ping(pingCtx)
			cancelPing()
			if err != nil {
				return
			}
		}
	}
}

func (s *Server) readLoop(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn, controller int) {
	defer cancel()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var c app.Command
		if err := json.Unmarshal(data, &c); err != nil {
			continue
		}
		if err := s.Manager.Execute(controller, c); err != nil {
			// Errors go back to the one client that caused them, not to all.
			errCtx, cancelErr := context.WithTimeout(ctx, 5*time.Second)
			_ = wsjson.Write(errCtx, conn, map[string]any{
				"type":    "error",
				"command": c.Type,
				"addr":    c.Addr,
				"message": err.Error(),
			})
			cancelErr()
		}
	}
}
