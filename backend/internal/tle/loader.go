package tle

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	db "github.com/Gerardo8943/moondune/backend/db/sqlc"
	"github.com/akhenakh/sgp4"
	"github.com/jackc/pgx/v5/pgtype"
)

// LoadedTLE pairs a parsed SGP4 TLE with its raw lines and inferred object type.
type LoadedTLE struct {
	TLE        *sgp4.TLE
	Line1      string
	Line2      string
	ObjectType string
}

// ParseCatalog parses 2-line or 3-line TLE blocks from raw text.
func ParseCatalog(raw, defaultType string) ([]LoadedTLE, error) {
	if defaultType == "" {
		defaultType = "PAYLOAD"
	}

	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}

	var items []LoadedTLE
	for i := 0; i < len(lines); {
		var name, line1, line2 string

		if strings.HasPrefix(lines[i], "1 ") {
			if i+1 >= len(lines) {
				return nil, fmt.Errorf("incomplete 2-line TLE at line %d", i+1)
			}
			line1 = lines[i]
			line2 = lines[i+1]
			i += 2
		} else {
			if i+2 >= len(lines) {
				return nil, fmt.Errorf("incomplete 3-line TLE starting at %q", lines[i])
			}
			name = lines[i]
			line1 = lines[i+1]
			line2 = lines[i+2]
			i += 3
		}

		block := line1 + "\n" + line2
		if name != "" {
			block = name + "\n" + block
		}

		parsed, err := sgp4.ParseTLE(block)
		if err != nil {
			return nil, fmt.Errorf("parse TLE (%q): %w", name, err)
		}

		if strings.TrimSpace(parsed.Name) == "" {
			parsed.Name = fmt.Sprintf("NORAD-%d", parsed.SatelliteNumber)
		} else {
			parsed.Name = strings.TrimSpace(parsed.Name)
		}

		items = append(items, LoadedTLE{
			TLE:        parsed,
			Line1:      line1,
			Line2:      line2,
			ObjectType: inferObjectType(parsed.Name, defaultType),
		})
	}

	return items, nil
}

func inferObjectType(name, fallback string) string {
	upper := strings.ToUpper(name)
	switch {
	case strings.Contains(upper, "DEB"):
		return "DEBRIS"
	case strings.Contains(upper, "R/B"):
		return "ROCKET_BODY"
	default:
		return fallback
	}
}

// LoadFromFile reads and parses a local TLE snapshot file.
func LoadFromFile(path, defaultType string) ([]LoadedTLE, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read seed TLE file %q: %w", path, err)
	}
	return ParseCatalog(string(data), defaultType)
}

// FetchOrFallback fetches TLE data from remoteURL and falls back to fallbackPath if offline or on error.
func FetchOrFallback(ctx context.Context, remoteURL, fallbackPath, defaultType string) ([]LoadedTLE, string, error) {
	if remoteURL != "" {
		reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, remoteURL, nil)
		if err == nil {
			resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
			if err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					body, readErr := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
					if readErr == nil {
						if items, parseErr := ParseCatalog(string(body), defaultType); parseErr == nil && len(items) > 0 {
							return items, "remote", nil
						}
					}
				}
			}
		}
	}

	items, err := LoadFromFile(fallbackPath, defaultType)
	if err != nil {
		return nil, "", err
	}
	return items, "seed_file", nil
}

// SyncToDB upserts parsed satellites into PostgreSQL using sqlc.
func SyncToDB(ctx context.Context, q *db.Queries, items []LoadedTLE) error {
	for _, item := range items {
		err := q.UpsertSatellite(ctx, db.UpsertSatelliteParams{
			NoradID:    int32(item.TLE.SatelliteNumber),
			Name:       item.TLE.Name,
			ObjectType: item.ObjectType,
			TleLine1:   item.Line1,
			TleLine2:   item.Line2,
			EpochUtc: pgtype.Timestamptz{
				Time:  item.TLE.EpochTime().UTC(),
				Valid: true,
			},
		})
		if err != nil {
			return fmt.Errorf("upsert satellite %d (%s): %w", item.TLE.SatelliteNumber, item.TLE.Name, err)
		}
	}
	return nil
}

// StartPeriodicRefresh runs a background loop to refresh the TLE catalog every interval.
func StartPeriodicRefresh(
	ctx context.Context,
	interval time.Duration,
	remoteURL, fallbackPath string,
	q *db.Queries,
	onUpdate func([]LoadedTLE, string, error),
) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				items, source, err := FetchOrFallback(ctx, remoteURL, fallbackPath, "PAYLOAD")
				if err != nil {
					if onUpdate != nil {
						onUpdate(nil, "", err)
					}
					continue
				}
				if err := SyncToDB(ctx, q, items); err != nil {
					if onUpdate != nil {
						onUpdate(nil, source, err)
					}
					continue
				}
				if onUpdate != nil {
					onUpdate(items, source, nil)
				}
			}
		}
	}()
}
