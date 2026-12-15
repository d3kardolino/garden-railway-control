package state

import "time"

// Member is one loco inside a controller's current selection. Invert flips
// that loco's direction, for an engine coupled the other way round.
type Member struct {
	Addr   int  `json:"addr"`
	Invert bool `json:"invert"`
}

// Selection is what one of the five controllers currently has in its hand:
// a single loco, or several running as a double header.
type Selection struct {
	Controller int       `json:"controller"`
	Members    []Member  `json:"members"`
	Since      time.Time `json:"since"`
}

// Selection returns a controller's current selection.
func (l *Layout) Selection(controller int) []Member {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return append([]Member(nil), l.selections[controller]...)
}

// Selections returns every controller's selection.
func (l *Layout) Selections() []Selection {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Selection, 0, len(l.selections))
	for c, members := range l.selections {
		out = append(out, Selection{
			Controller: c,
			Members:    append([]Member(nil), members...),
		})
	}
	return out
}

// SetSelection records what a controller now holds.
func (l *Layout) SetSelection(controller int, members []Member) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(members) == 0 {
		delete(l.selections, controller)
	} else {
		l.selections[controller] = append([]Member(nil), members...)
	}
	sel := Selection{
		Controller: controller,
		Members:    append([]Member(nil), members...),
		Since:      time.Now(),
	}
	l.emit(Change{Selection: &sel})
}

// ClaimAll takes several locos at once, or none at all. A double header is
// only worth having if every engine in it answers to the same regulator, so
// a half-successful claim is no use.
func (l *Layout) ClaimAll(controller int, addrs []int) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	for _, addr := range addrs {
		lo := l.loco(addr)
		l.expireOwner(lo)
		switch {
		case lo.Owner.Kind == OwnerNone,
			lo.Owner.Kind == OwnerController && lo.Owner.Controller == controller:
		default:
			return ErrOccupied{Addr: addr, Owner: lo.Owner}
		}
	}
	now := time.Now()
	for _, addr := range addrs {
		lo := l.loco(addr)
		if lo.Owner.Kind == OwnerController && lo.Owner.Controller == controller {
			continue
		}
		lo.Owner = Owner{Kind: OwnerController, Controller: controller, Since: now}
		lo.LastSeen = now
		l.emit(Change{Loco: copyLoco(lo)})
	}
	return nil
}
