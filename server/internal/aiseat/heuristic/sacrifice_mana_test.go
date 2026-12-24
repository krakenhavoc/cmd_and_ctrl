package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_mana_test.go is #7629's Config.SacrificeKeepsMana, from
// judged-bdeb1f2f-556-s0: an edict over Llanowar Elves and a spent 1/1.

func TestAnEdictKeepsTheManaCreatureTheHandNeeds(t *testing.T) {
	elves := creature(cardID(1), 0, "Llanowar Elves", 1, 1)
	elves.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	hydra := creature(cardID(2), 0, "Genesis Hydra", 1, 1)
	giant := creature(cardID(3), 0, "Goldvein Hydra", 5, 5)
	off := heuristic.DefaultConfig()
	off.SacrificeKeepsMana = false

	in := edict(t, elves, hydra)
	omnath := creature(cardID(30), 0, "Omnath, Locus of Rage", 5, 5)
	omnath.ManaCost = "{3}{R}{R}{G}{G}"
	in.View.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Owner: in.View.Seats[0].ID, Count: 1, Cards: []protocol.CardView{omnath}}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice Genesis Hydra" {
		t.Errorf("chose %q, want the spent Hydra", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "sacrifice Llanowar Elves" {
		t.Errorf("SacrificeKeepsMana off chose %q; the test no longer shows the difference", got)
	}

	// With nothing left to cast the mana does not count.
	bare := edict(t, elves, hydra)
	if got := chose(t, bare, decide(t, heuristic.New(), bare)); got != "sacrifice Llanowar Elves" {
		t.Errorf("with an empty hand chose %q, want the old answer", got)
	}

	// Nor does it save the Elves over a real body.
	big := edict(t, elves, giant)
	big.View.Seats[0].Hand = in.View.Seats[0].Hand
	if got := chose(t, big, decide(t, heuristic.New(), big)); got != "sacrifice Llanowar Elves" {
		t.Errorf("chose %q, want the 5/5 kept", got)
	}
}
