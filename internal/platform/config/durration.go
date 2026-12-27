package config

import (
	"time"
)

func parseDuration(value string) time.Duration {
	duration, _ := time.ParseDuration(value)
	return duration
}

func (c HTTPConfig) ReadTimeoutDuration() time.Duration {
	return parseDuration(c.ReadTimeout)
}

func (c HTTPConfig) WriteTimeoutDuration() time.Duration {
	return parseDuration(c.WriteTimeout)
}

func (c HTTPConfig) IdleTimeoutDuration() time.Duration {
	return parseDuration(c.IdleTimeout)
}

func (c HTTPConfig) ShutdownTimeoutDuration() time.Duration {
	return parseDuration(c.ShutdownTimeout)
}

func (c DatabaseConfig) MaxConnLifetimeDuration() time.Duration {
	return parseDuration(c.MaxConnLifetime)
}

func (c DatabaseConfig) MaxConnIdleTimeDuration() time.Duration {
	return parseDuration(c.MaxConnIdleTime)
}
