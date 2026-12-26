package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	DemoToken      string
	EnableDemoMode bool
	TLEURL         string
	TLESeedPath    string
}

func Load() Config {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	tleURL := os.Getenv("TLE_URL")
	if tleURL == "" {
		tleURL = "https://celestrak.org/NORAD/elements/gp.php?GROUP=stations&FORMAT=tle"
	}

	tleSeedPath := os.Getenv("TLE_SEED_PATH")
	if tleSeedPath == "" {
		tleSeedPath = "data/seed_tle.txt"
	}

	return Config{
		Port:           port,
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		DemoToken:      os.Getenv("DEMO_TOKEN"),
		EnableDemoMode: os.Getenv("ENABLE_DEMO_MODE") == "true",
		TLEURL:         tleURL,
		TLESeedPath:    tleSeedPath,
	}
}
