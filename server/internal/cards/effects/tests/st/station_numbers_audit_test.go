package testsst

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// station_numbers_audit_test.go — S11-14: a Spacecraft's highest station
// number is data read off its catalog rows (game.HighestStationNumber), and
// "fully station" (Pirk, Heroic Captain) reads it. Every registered card
// whose Oracle text prints a "{N+} |" station line must answer the highest
// N it prints, so no row's gate is missing from the rows the engine reads.

var stationLine = regexp.MustCompile(`(?m)^(\d+)\+ \|`)

func TestEveryStationCardsHighestNumberIsOnItsRows(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "coverage", "testdata", "oracle")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}
	checked := 0
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var f struct{ Name, Text string }
		if json.Unmarshal(raw, &f) != nil || !strings.Contains(f.Text, "Station") {
			continue
		}
		want := 0
		for _, m := range stationLine.FindAllStringSubmatch(f.Text, -1) {
			if n, _ := strconv.Atoi(m[1]); n > want {
				want = n
			}
		}
		if want == 0 {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		c := game.Card{Name: f.Name, OracleID: id}
		if got := game.HighestStationNumber(&c); got != want {
			t.Errorf("%s (%s): highest station number on its rows = %d, printed %d", f.Name, id, got, want)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no station card checked")
	}
}
