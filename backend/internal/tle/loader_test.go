package tle

import "testing"

func TestParseCatalog(t *testing.T) {
	sample := `ISS (ZARYA)
1 25544U 98067A   26359.70258256  .00006352  00000+0  11918-3 0  9998
2 25544  51.6324  72.1812 0006647 167.1757 192.9402 15.49996160601443
COSMOS 1408 DEB
1 36086U 09060A   26359.18679360  .00006108  00000+0  11495-3 0  9990
2 36086  51.6324  74.7365 0006737 165.0456 195.0733 15.49986500587339
`

	items, err := ParseCatalog(sample, "PAYLOAD")
	if err != nil {
		t.Fatalf("ParseCatalog failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	if items[0].TLE.SatelliteNumber != 25544 || items[0].ObjectType != "PAYLOAD" {
		t.Fatalf("unexpected first item: norad=%d type=%s", items[0].TLE.SatelliteNumber, items[0].ObjectType)
	}
	if items[1].TLE.SatelliteNumber != 36086 || items[1].ObjectType != "DEBRIS" {
		t.Fatalf("unexpected second item: norad=%d type=%s", items[1].TLE.SatelliteNumber, items[1].ObjectType)
	}
}

func TestLoadFromSeedFile(t *testing.T) {
	items, err := LoadFromFile("../../data/seed_tle.txt", "PAYLOAD")
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}
	if len(items) < 100 {
		t.Fatalf("expected combined seed catalog with debris (>100 objects), got %d", len(items))
	}

	var hasPayload, hasDebris bool
	for _, item := range items {
		if item.ObjectType == "PAYLOAD" {
			hasPayload = true
		}
		if item.ObjectType == "DEBRIS" {
			hasDebris = true
		}
	}
	if !hasPayload || !hasDebris {
		t.Fatalf("expected both PAYLOAD and DEBRIS in seed_tle.txt (payload=%v debris=%v)", hasPayload, hasDebris)
	}
}
