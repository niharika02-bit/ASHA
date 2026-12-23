package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port                string
	DatabaseURL         string
	AIServiceURL        string
	AllowedOrigin       string
	DemoMode            bool
	UseMemoryStore      bool
	AllowMemoryFallback bool
	RequestTimeout      time.Duration
	MediaDir            string
	MaxUploadBytes      int64
}

func Load() Config {
	return Config{
		Port:                get("PORT", "8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		AIServiceURL:        get("AI_SERVICE_URL", "http://localhost:8000"),
		AllowedOrigin:       get("ALLOWED_ORIGIN", "http://localhost:3000"),
		DemoMode:            getBool("DEMO_MODE", true),
		UseMemoryStore:      getBool("USE_MEMORY_STORE", false),
		AllowMemoryFallback: getBool("ALLOW_MEMORY_FALLBACK", true),
		RequestTimeout:      getDuration("REQUEST_TIMEOUT", 5*time.Second),
		MediaDir:            get("MEDIA_DIR", "./data/uploads"),
		MaxUploadBytes:      getInt64("MAX_UPLOAD_BYTES", 10*1024*1024),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func getInt64(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
