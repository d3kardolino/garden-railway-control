package state

import (
	"sync/atomic"
	"time"
)

// Cell is one square of a track diagram.
type Cell struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// RouteStep is one solenoid to throw.
type RouteStep struct {
	Addr   int  `json:"addr"`
	Branch bool `json:"branch"`
}

// Route is a path through the diagram that somebody has set: the cells it
// lights up and what has to be switched back when it is released.
//
// There is no track detection on this layout, so nothing tells the app when
// a train has passed. A route therefore stays until somebody taps it away
// or another route is laid over the same track.
type Route struct {
	ID      int64       `json:"id"`
	PlanID  int64       `json:"planId"`
	Cells   []Cell      `json:"cells"`
	Release []RouteStep `json:"release"`
	Set     time.Time   `json:"set"`
}

var routeIDs atomic.Int64

// NextRouteID hands out identifiers for newly set routes.
func NextRouteID() int64 { return routeIDs.Add(1) }

// Routes returns every route currently set.
func (l *Layout) Routes() []Route {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Route, len(l.routes))
	copy(out, l.routes)
	return out
}

// AddRoute records a route and drops the ones it overlaps, returning those
// so their signals can be put back first.
func (l *Layout) AddRoute(r Route) []Route {
	l.mu.Lock()
	defer l.mu.Unlock()

	occupied := make(map[Cell]bool, len(r.Cells))
	for _, c := range r.Cells {
		occupied[c] = true
	}

	kept := l.routes[:0:0]
	var replaced []Route
	for _, old := range l.routes {
		if old.PlanID != r.PlanID {
			kept = append(kept, old)
			continue
		}
		clash := false
		for _, c := range old.Cells {
			if occupied[c] {
				clash = true
				break
			}
		}
		if clash {
			replaced = append(replaced, old)
		} else {
			kept = append(kept, old)
		}
	}
	l.routes = append(kept, r)
	return replaced
}

// RemoveRoute drops a route by id and reports what it was.
func (l *Layout) RemoveRoute(id int64) (Route, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, r := range l.routes {
		if r.ID == id {
			l.routes = append(l.routes[:i], l.routes[i+1:]...)
			return r, true
		}
	}
	return Route{}, false
}
