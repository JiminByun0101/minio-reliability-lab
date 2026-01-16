// go-bench/warp-exporter/internal/config.go
package internal

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	// /metrics server
	ListenAddr string // ":8080"

	// Warp target
	Host      string // "minio.minio-lab.svc.cluster.local:9000"
	AccessKey string
	SecretKey string
	Bucket    string

	// Workload
	Duration   time.Duration // "60s"
	ObjSize    string        // "1MiB"
	Concurrent int           // 16

	// Schedule
	Interval time.Duration // "5m"

	// Warp binary path
	WarpPath string // "warp" or "/usr/local/bin/warp"

	// Optional behavior flags
	UseTLS  bool // add --tls
	NoClear bool // add --noclear (ONLY if your warp supports it)
}

func LoadConfig() Config {
	return Config{
		ListenAddr: getenv("LISTEN_ADDR", ":8080"),

		Host:     	getenv("WARP_HOST", "minio.minio-lab.svc.cluster.local:9000"),
		AccessKey:  getenv("WARP_ACCESS_KEY", "minioadmin"),
		SecretKey:  getenv("WARP_SECRET_KEY", "minioadmin123"),

		// MUST be dedicated: warp wipes bucket before/after each run.
		Bucket:		  getenv("WARP_BUCKET", "warp-exporter-bench"),

		ObjSize:    getenv("WARP_OBJ_SIZE", "1MiB"),
		Concurrent: getenvInt("WARP_CONCURRENT", 16),

		Interval: 	getenvDuration("WARP_INTERVAL", 5*time.Minute),
		Duration: 	getenvDuration("WARP_DURATION", 60*time.Second),

		WarpPath: 	getenv("WARP_PATH", "warp"),

		UseTLS:  		getenvBool("WARP_TLS", false),
		NoClear: 		getenvBool("WARP_NOCLEAR", false),
	}
}

func (c Config) Validate() error {
	if c.ListenAddr == "" || c.Host == "" || c.AccessKey == "" || c.SecretKey == "" || c.Bucket == "" {
		return ErrConfig("missing required string config")
	}
	if c.Duration <= 0 || c.Interval <= 0 || c.Concurrent <= 0 || c.ObjSize == "" {
		return ErrConfig("invalid duration/interval/concurrency/obj size")
	}
	if c.WarpPath == "" {
		return ErrConfig("missing warp path")
	}
	return nil
}

// --- helpers ---

type ErrConfig string
func (e ErrConfig) Error() string { return string(e) }

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getenvInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func getenvDuration(k string, def time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func getenvBool(k string, def bool) bool {
	if v := os.Getenv(k); v != "" {
		switch v {
		case "1", "true", "TRUE", "yes", "YES", "y", "Y":
			return true
		case "0", "false", "FALSE", "no", "NO", "n", "N":
			return false
		}
	}
	return def
}
