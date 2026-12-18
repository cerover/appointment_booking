//go:build wasm

package ui

import (
	"testing"

	"webtyp.com/time"
)

// El índice de días da la misma fecha que la zona para cada instante, también en el cambio de hora de verano.
func TestDayIndex_SameDateAsTheZoneAcrossDaylightChange(t *testing.T) {
	zone, err := time.LoadZone("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	days := dayIndex{zone: zone}
	start, _ := time.ParseDateUTC("2026-08-01")
	for u := start; u < start+120*24*time.Hour; u += 15 * time.Minute {
		if got, want := days.of(u), zone.Date(u); got != want {
			t.Fatalf("instant %d: index says %s, zone says %s", u, got, want)
		}
	}
}
