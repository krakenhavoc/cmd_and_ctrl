package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7579: Exhume and Crypt Champion declare the creature card each player
// returns, and Phyrexian Reclamation that its pick goes to the hand.
func TestGraveyardReturnsDeclareWhatTheyReturn(t *testing.T) {
	exhume := game.CardPurposeOf(game.Card{OracleID: "fbe61f74-1b3c-4e12-8758-7029872c9ff1"})
	if exhume.EachPlayerReanimates != 1 || exhume.EachPlayerReanimatesMaxMV != 0 {
		t.Errorf("Exhume returns %d a player (max mana value %d), want 1 with no limit", exhume.EachPlayerReanimates, exhume.EachPlayerReanimatesMaxMV)
	}
	champion := game.CardPurposeOf(game.Card{OracleID: "59135531-6189-4c44-9f6f-602f44f20422"})
	if champion.EachPlayerReanimates != 1 || champion.EachPlayerReanimatesMaxMV != 3 {
		t.Errorf("Crypt Champion returns %d a player (max mana value %d), want 1 of 3 or less", champion.EachPlayerReanimates, champion.EachPlayerReanimatesMaxMV)
	}
	spec, ok := effects.Lookup("647ca69e-cc01-4b2b-b376-bee2a98331e8")
	if !ok {
		t.Fatal("Phyrexian Reclamation is not registered")
	}
	ts := spec.Activated[0].Purpose.Targets
	if ts == nil || len(ts.List()) != 1 || ts.List()[0] != effects.ToHandTarget(0) {
		t.Errorf("Phyrexian Reclamation declares %+v, want its pick to the hand", ts)
	}
}

// The limit says nothing without the return, and the return is the card's.
func TestEachPlayerReanimatesIsRefusedWhereItSaysNothing(t *testing.T) {
	for name, p := range map[string]game.Purpose{
		"a limit alone": {EachPlayerReanimatesMaxMV: 3},
		"below zero":    {EachPlayerReanimates: -1},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v registered, want a panic", p)
				}
			}()
			effects.Register(effects.Spec{OracleID: "00000000-0000-4000-8000-000000757900", Name: "Test Exhume", Purpose: p})
		})
	}
}
