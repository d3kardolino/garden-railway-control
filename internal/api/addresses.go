package api

import (
	"fmt"
	"net"
	"net/http"
	"strings"
)

// handleAddresses tells the browser under which addresses this server can
// be reached from other devices. Das Telefon steht am anderen Ende der
// Anlage, und niemand tippt gern eine IP-Adresse ab — die Startseite zeigt
// sie an und macht einen QR-Code daraus.
func (s *Server) handleAddresses(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"urls": lanURLs(s.Addr),
		"port": portOf(s.Addr),
	})
}

func portOf(addr string) string {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	return port
}

// LANURLs ist lanURLs für den Programmstart, der dieselben Adressen ins
// Protokoll schreibt.
func LANURLs(addr string) []string { return lanURLs(addr) }

// lanURLs lists the http addresses of every network interface that is up
// and not loopback. Link-local addresses are left out: they work, but as a
// printed address they help nobody.
func lanURLs(addr string) []string {
	port := portOf(addr)
	if port == "" {
		return []string{}
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return []string{}
	}
	out := []string{}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP.To4()
			if ip == nil || ip.IsLinkLocalUnicast() {
				continue
			}
			url := fmt.Sprintf("http://%s:%s", ip.String(), port)
			if !contains(out, url) {
				out = append(out, url)
			}
		}
	}
	return out
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if strings.EqualFold(s, want) {
			return true
		}
	}
	return false
}
