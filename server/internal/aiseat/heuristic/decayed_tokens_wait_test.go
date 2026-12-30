package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const crowdedCryptRow = "{4}{B}{B}, {T}, Sacrifice this artifact: Create a 2/2 black Zombie creature token with decayed for each corpse counter on this artifact."

// crowdedCryptTable is #10172's shape: the bot (seat 0) with Crowded
// Crypt on `corpses` corpse counters and seven Swamps untapped, at the
// window of `step` in seat `active`'s turn. The row's tokens are
// declared as the catalog declares them (crowded_crypt.go), with
// `keywords`.
func crowdedCryptTable(t *testing.T, active int, step string, corpses int, keywords string) aiseat.Input {
	t.Helper()
	crypt := protocol.CardView{InstanceID: cardID(1), Name: "Crowded Crypt", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{2}", KnownByYou: true, Counters: map[string]int{"corpse": corpses},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Label: crowdedCryptRow, ManaCost: "{4}{B}{B}", TapCost: true, SacrificeSelf: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}, TokensCounted: "source_counters",
				CreatureTokenPower: 2, CreatureTokenToughness: 2, CreatureTokenKeywords: keywords}}}}
	cards := []protocol.CardView{crypt}
	for i := range 7 {
		sw := land(cardID(100+i), 0)
		sw.Name, sw.TypeLine = "Swamp", "Basic Land — Swamp"
		sw.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{B}"}}
		cards = append(cards, sw)
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, active, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), activateMove(t, 0, cardID(1), "Crowded Crypt: "+crowdedCryptRow, &legal.MoveCost{Mana: "{4}{B}{B}"}))
}

func withoutDecayedTokensWait() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.DecayedTokensWait = false
	return heuristic.NewWithConfig(c)
}

// In its own precombat main the bot doesn't sacrifice the Crypt: the
// Zombies are summoning sick and, decayed, can never block. With the
// switch off it does.
func TestDecayedTokensWaitInTheBotsOwnMain(t *testing.T) {
	in := crowdedCryptTable(t, 0, "precombat_main", 4, "decayed")
	if d := decide(t, withoutDecayedTokensWait(), in); d.Index != 1 {
		t.Fatalf("switch off: chose %q (%s), want the Crypt: the test shows nothing", in.Moves[d.Index].Label, d.Reason)
	}
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
}

// In the end step before the bot's turn the Zombies attack next, so
// the Crypt is sacrificed there as before.
func TestDecayedTokensAreMadeInTheEndStepBeforeTheBotsTurn(t *testing.T) {
	in := crowdedCryptTable(t, 3, "end", 4, "decayed")
	if d := decide(t, heuristic.New(), in); d.Index != 1 {
		t.Errorf("chose %q (%s), want the Crypt", in.Moves[d.Index].Label, d.Reason)
	}
}

// Tokens that can block are a blocker now: the row is priced as before.
func TestTokensThatCanBlockDontWait(t *testing.T) {
	in := crowdedCryptTable(t, 0, "precombat_main", 4, "")
	if decide(t, heuristic.New(), in).Index != decide(t, withoutDecayedTokensWait(), in).Index {
		t.Error("a row of tokens without decayed decided differently with the switch on")
	}
}

func TestDecayedTokensWaitIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().DecayedTokensWait || !heuristic.DefaultConfig().DecayedTokensWait {
		t.Error("DecayedTokensWait: want on in DefaultConfig and off in BaselineConfig")
	}
}
