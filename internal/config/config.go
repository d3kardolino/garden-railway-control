// Package config holds the persisted application settings.
package config

import "github.com/d3kardolino/garden-railway-control/internal/bus"

// Connection describes how to reach the command station.
type Connection struct {
	// Driver selects the protocol implementation, e.g. "lgb-mzs2".
	Driver string `json:"driver"`

	// Simulated runs against the built-in virtual 55060 instead of a port.
	Simulated bool `json:"simulated"`

	Port bus.PortPreference `json:"port"`
	Baud int                `json:"baud"`

	// MinGapMs is the pause kept after every telegram.
	MinGapMs int `json:"minGapMs"`

	// RouteGapMs is the pause between two switching commands of one route.
	// A solenoid draws a lot while it moves, and a route that fired every
	// drive at once would brown out the supply. The handheld works through
	// them one at a time for the same reason.
	RouteGapMs int `json:"routeGapMs"`

	// StopRepeats is how often a stop telegram is repeated.
	StopRepeats int `json:"stopRepeats"`

	// FunctionsTransparent sends function pulses on the transparent address,
	// as the documented examples do.
	FunctionsTransparent bool `json:"functionsTransparent"`

	// ExclusiveByDefault locks a loco against the handhelds while a
	// controller drives it. Switched off, the app runs as a co-pilot and the
	// handhelds can take over at any time. The central lets one bus device
	// lock a single loco only, so exclusive mode cannot serve a double
	// header or two cabs at once; co-pilot is the default for that reason.
	ExclusiveByDefault bool `json:"exclusiveByDefault"`

	// SimHandyLocos are the addresses the simulator's virtual handheld plays
	// with, so the ownership logic can be exercised without hardware.
	SimHandyLocos []int `json:"simHandyLocos"`
}

// Default is the configuration a fresh installation starts with.
func Default() Connection {
	return Connection{
		Driver:               "lgb-mzs2",
		Simulated:            true,
		Baud:                 9600,
		MinGapMs:             30,
		RouteGapMs:           400,
		StopRepeats:          3,
		FunctionsTransparent: true,
		ExclusiveByDefault:   false,
		SimHandyLocos:        []int{3, 11},
	}
}

// Normalize repairs values that would break the bus layer.
func (c *Connection) Normalize() {
	if c.Driver == "" {
		c.Driver = "lgb-mzs2"
	}
	if c.Baud <= 0 {
		c.Baud = 9600
	}
	if c.MinGapMs < 5 {
		c.MinGapMs = 5
	}
	if c.MinGapMs > 500 {
		c.MinGapMs = 500
	}
	if c.StopRepeats < 1 {
		c.StopRepeats = 1
	}
	if c.StopRepeats > 5 {
		c.StopRepeats = 5
	}
}
