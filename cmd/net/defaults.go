package net

import (
	"time"

	"github.com/arashrasoulzadeh/xli/internal/env"
)

// Defaults are overridable via environment variables (twelve-factor
// config), so operators can tune them per deploy without a rebuild.
var (
	defaultProbeTimeout = env.Duration("PROBE_TIMEOUT", 5*time.Second)
	defaultInterval     = env.Duration("WATCH_INTERVAL", time.Second)
)
