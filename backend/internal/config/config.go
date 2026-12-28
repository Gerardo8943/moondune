package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

var defaultTLEURLs = []string{
	"https://celestrak.org/NORAD/elements/gp.php?GROUP=stations&FORMAT=tle",
	"https://celestrak.org/NORAD/elements/gp.php?GROUP=visual&FORMAT=tle",
	"https://celestrak.org/NORAD/elements/gp.php?GROUP=iridium-33-debris&FORMAT=tle",
	"https://celestrak.org/NORAD/elements/gp.php?GROUP=cosmos-2251-debris&FORMAT=tle",
}

type Config struct {
	Port           string
	DatabaseURL    string
	DemoToken      string
	EnableDemoMode bool
	TLEURLs        []string
	TLESeedPath    string
}

func Load() Config {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	tleURLs := parseTLEURLs(os.Getenv("TLE_URLS"), os.Getenv("TLE_URL"))

	tleSeedPath := os.Getenv("TLE_SEED_PATH")
	if tleSeedPath == "" {
		tleSeedPath = "data/seed_tle.txt"
	}

	return Config{
		Port:           port,
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		DemoToken:      os.Getenv("DEMO_TOKEN"),
		EnableDemoMode: os.Getenv("ENABLE_DEMO_MODE") == "true",
		TLEURLs:        tleURLs,
		TLESeedPath:    tleSeedPath,
	}
}

func parseTLEURLs(multi, single string) []string {
	if strings.TrimSpace(multi) != "" {
		var out []string
		for _, part := range strings.Split(multi, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	if strings.TrimSpace(single) != "" {
		return []string{strings.TrimSpace(single)}
	}
	return append([]string(nil), defaultTLEURLs...)
}
