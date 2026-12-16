// Command garden-railway-control runs Garden Railway Control: one binary that
// talks to the LGB 55060 interface and serves the UI to every device on the
// network.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/d3kardolino/garden-railway-control/internal/api"
	"github.com/d3kardolino/garden-railway-control/internal/app"
	"github.com/d3kardolino/garden-railway-control/internal/hub"
	"github.com/d3kardolino/garden-railway-control/internal/media"
	"github.com/d3kardolino/garden-railway-control/internal/state"
	"github.com/d3kardolino/garden-railway-control/internal/store"
	"github.com/d3kardolino/garden-railway-control/internal/web"
)

// version is the Git tag the binary was built from; the Makefile sets it.
var version = "dev"

func main() {
	// 8099 statt des üblichen 8080: Daran hängen Entwicklungsserver,
	// Proxies und manches mehr. Dieser Dienst läuft dauerhaft im
	// Hintergrund und soll sich nicht mit ihnen streiten.
	addr := flag.String("addr", ":8099", "Adresse, auf der die Web-App hört")
	dataDir := flag.String("data", defaultDataDir(), "Verzeichnis für Datenbank und Bilder")
	showVersion := flag.Bool("version", false, "Version anzeigen und beenden")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	if err := run(*addr, *dataDir); err != nil {
		log.Fatal(err)
	}
}

func run(addr, dataDir string) error {
	// Den Port zuerst belegen: Läuft schon eine Instanz, bricht der Start
	// hier ab, bevor ein Datenordner umbenannt wird, den sie noch benutzt.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("%s ist belegt, läuft die App schon? %w", addr, err)
	}
	defer ln.Close()

	if dataDir == defaultDataDir() {
		if err := moveLegacyDir(legacyDataDir(), dataDir); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	if err := moveLegacyDB(dataDir); err != nil {
		return err
	}
	st, err := store.Open(filepath.Join(dataDir, dbFile))
	if err != nil {
		return err
	}
	defer st.Close()

	pictures, err := media.New(filepath.Join(dataDir, "images"))
	if err != nil {
		return err
	}

	layout := state.New()
	manager, err := app.New(st, pictures, layout)
	if err != nil {
		return err
	}
	h := hub.New()
	manager.Publish = h.Broadcast

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	manager.Start(ctx)

	srv := &api.Server{Manager: manager, Hub: h, Static: web.Handler(), Addr: addr, Version: version}
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		manager.Stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	cfg := manager.Config()
	mode := cfg.Port.Name
	if cfg.Simulated {
		mode = "Simulator"
	}
	log.Printf("Garden Railway Control %s läuft auf http://localhost%s (Zentrale: %s)", version, addr, mode)
	for _, u := range api.LANURLs(addr) {
		log.Printf("  im Netzwerk erreichbar unter %s", u)
	}
	if !web.Built() {
		log.Printf("  Hinweis: Frontend ist noch nicht gebaut (cd web && npm install && npm run build)")
	}

	if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func defaultDataDir() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, appDir)
	}
	return "./data"
}
