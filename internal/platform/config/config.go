package config

import "os"

const (
	defaultAPIAddr       = "127.0.0.1:8080"
	defaultControlKey    = "control-token"
	defaultDataKey       = "data-token"
	defaultCollectionKey = "collection-token"
	defaultAdminKey      = "admin-token"
)

type Config struct {
	APIAddr         string
	DatabaseURL     string
	ControlPlaneKey string
	DataPlaneKey    string
	CollectionKey   string
	AdminKey        string
}

func MustLoad() Config {
	return Config{
		APIAddr:         envOrDefault("PLATFORM_API_ADDR", defaultAPIAddr),
		DatabaseURL:     os.Getenv("PLATFORM_DATABASE_URL"),
		ControlPlaneKey: envOrDefault("PLATFORM_CONTROL_TOKEN", defaultControlKey),
		DataPlaneKey:    envOrDefault("PLATFORM_DATA_TOKEN", defaultDataKey),
		CollectionKey:   envOrDefault("PLATFORM_COLLECTION_TOKEN", defaultCollectionKey),
		AdminKey:        envOrDefault("PLATFORM_ADMIN_TOKEN", defaultAdminKey),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
