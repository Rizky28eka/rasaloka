// Package config membaca konfigurasi layanan dari variabel lingkungan.
package config

import "os"

// Config berisi pengaturan yang dibutuhkan server.
type Config struct {
	HTTPAddr    string
	DatabaseURL string
}

// FromEnv membaca konfigurasi dari environment dengan nilai bawaan untuk pengembangan.
func FromEnv() Config {
	return Config{
		HTTPAddr:    get("HTTP_ADDR", ":8080"),
		DatabaseURL: get("DATABASE_URL", ""),
	}
}

func get(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
