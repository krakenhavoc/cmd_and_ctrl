package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReadGamesLoadsARejectedMove is the games.jsonl line a seat with a
// rejected move writes (aiseat.Rejection's Err as a string). Develop
// `86e0720c4`'s split-B pressure run had two (seeds 8030202 and 8030212),
// and `boteval pressure` refused the whole file: "cannot unmarshal string
// into Go struct field ... rejections.0.err of type error".
func TestReadGamesLoadsARejectedMove(t *testing.T) {
	line := `{"seed":8030202,"order":[0,1,2,3],"turns":9,"state":"ended","winner":1,` +
		`"seats":[{"position":0,"life":0},{"position":1,"life":12,"runner":{"decisions":3,"applied":2,"rejected":1,` +
		`"rejections":[{"type":"activate_ability","label":"Sphinx of the Revelation: for X=3","err":"Not enough energy (have 0, need 3)"}]}}]}` + "\n"
	path := filepath.Join(t.TempDir(), "games.jsonl")
	if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	gs, err := readGames(path)
	if err != nil {
		t.Fatalf("readGames: %v", err)
	}
	if len(gs) != 1 || len(gs[0].Seats) != 2 {
		t.Fatalf("got %d games, want 1 with 2 seats", len(gs))
	}
	rj := gs[0].Seats[1].Runner.Rejections
	if len(rj) != 1 || rj[0].Type != "activate_ability" || rj[0].Err == nil || rj[0].Err.Error() != "Not enough energy (have 0, need 3)" {
		t.Fatalf("rejections = %+v, want the one activate_ability with its error", rj)
	}
}
