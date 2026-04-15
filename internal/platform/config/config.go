package config

import "os"

const (
	defaultAPIAddr       = "127.0.0.1:9424"
	defaultControlKey    = "control-token"
	defaultDataKey       = "data-token"
	defaultCollectionKey = "collection-token"
	defaultAdminKey      = "admin-token"
	defaultBlobDriver    = "memory"
)

type Config struct {
	APIAddr         string
	DatabaseURL     string
	ControlPlaneKey string
	DataPlaneKey    string
	CollectionKey   string
	AdminKey        string
	BlobDriver      string
	BlobS3Endpoint  string
	BlobS3Region    string
	BlobS3Bucket    string
	BlobS3AccessKey string
	BlobS3SecretKey string
	BlobS3UseSSL    bool
}

func MustLoad() Config {
	return Config{
		APIAddr:         envOrDefault("PLATFORM_API_ADDR", defaultAPIAddr),
		DatabaseURL:     os.Getenv("PLATFORM_DATABASE_URL"),
		ControlPlaneKey: envOrDefault("PLATFORM_CONTROL_TOKEN", defaultControlKey),
		DataPlaneKey:    envOrDefault("PLATFORM_DATA_TOKEN", defaultDataKey),
		CollectionKey:   envOrDefault("PLATFORM_COLLECTION_TOKEN", defaultCollectionKey),
		AdminKey:        envOrDefault("PLATFORM_ADMIN_TOKEN", defaultAdminKey),
		BlobDriver:      envOrDefault("PLATFORM_BLOB_DRIVER", defaultBlobDriver),
		BlobS3Endpoint:  os.Getenv("PLATFORM_BLOB_S3_ENDPOINT"),
		BlobS3Region:    os.Getenv("PLATFORM_BLOB_S3_REGION"),
		BlobS3Bucket:    os.Getenv("PLATFORM_BLOB_S3_BUCKET"),
		BlobS3AccessKey: os.Getenv("PLATFORM_BLOB_S3_ACCESS_KEY"),
		BlobS3SecretKey: os.Getenv("PLATFORM_BLOB_S3_SECRET_KEY"),
		BlobS3UseSSL:    envBool("PLATFORM_BLOB_S3_USE_SSL", false),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	switch value {
	case "1", "true", "TRUE", "True", "yes", "YES", "Yes", "on", "ON", "On":
		return true
	case "0", "false", "FALSE", "False", "no", "NO", "No", "off", "OFF", "Off":
		return false
	default:
		return fallback
	}
}