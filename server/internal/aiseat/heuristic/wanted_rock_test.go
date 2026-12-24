package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wanted_rock_test.go is #7872's Config.WantedRockCostsMana
// (wanted_rock.go): a mana rock the bot still wants is not given up to an
// outlet for a card or a +1/+1 counter.

const (
	tradingPostDraw = "Trading Post: draw a card"
	bartGrows       = "Bartolomé del Presidio: put a +1/+1 counter"
)

// tradingPost draws a card for an artifact.
func tradingPost(id string) protocol.CardView {
	c := rock(id, 0, "Trading Post", "{4}")
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{1}, {T}, Sacrifice an artifact: Draw a card.", ManaCost: "{1}", TapCost: true,
		SacrificeLabel: "an artifact", Purpose: &protocol.PurposeView{Draws: 1},
	}}
	return c
}

// bartolome grows for each creature or artifact sacrificed to him.
func bartolome(id string) protocol.CardView {
	c := creature(id, 0, "Bartolomé del Presidio", 2, 1)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Sacrifice another creature or artifact: Put a +1/+1 counter on Bartolomé del Presidio.",
		SacrificeLabel: "another creature or artifact", Purpose: &protocol.PurposeView{SourceCounters: 1},
	}}
	return c
}

// wantedRockBoard is n lands, the outlet and a rock, tapped for mana this
// turn or not, in the bot's first main phase, with the rock's sacrifice on
// offer.
func wantedRockBoard(t *testing.T, lands int, outlet, fodder protocol.CardView, tapped bool, label string, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	fodder.Tapped = tapped
	bf := append(manaLands(lands, 0, 100), outlet, fodder)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(bf...), withTurn(4, 0, "precombat_main"))
	return input(0, v, passMove(0), sacMove(t, 0, outlet.InstanceID, label, fodder.InstanceID))
}

func wantedRockOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.WantedRockCostsMana = false
	return heuristic.NewWithConfig(cfg)
}

// Four lands, Mind Stone and a six-drop: the Stone is what casts it next
// turn. Tapped for mana it cost 0.55 and went for a card (1.20).
func TestMindStoneIsNotGivenUpForACardWhileWanted(t *testing.T) {
	six := creature(cardID(50), 0, "Six Drop", 6, 6)
	six.ManaCost = "{4}{B}{B}"
	in := wantedRockBoard(t, 4, tradingPost(cardID(1)), mindStone(cardID(2)), true, tradingPostDraw, six)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want Mind Stone kept for the six-drop", got)
	}
	if got := chose(t, in, decide(t, wantedRockOff(), in)); got != tradingPostDraw {
		t.Errorf("switch off: chose %q, want the old %q", got, tradingPostDraw)
	}
	// Seven lands cover the six-drop, so the Stone is spare again.
	in = wantedRockBoard(t, 7, tradingPost(cardID(1)), mindStone(cardID(2)), true, tradingPostDraw, six)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != tradingPostDraw {
		t.Errorf("seven lands: chose %q, want the spare Stone cashed in", got)
	}
}

// Bartolomé's counter (1.45) was worth more than any rock, tapped or not:
// the issue's seed 796300202, turn 4.
func TestASacrificeOutletIsNotFedAWantedRock(t *testing.T) {
	five := rampFiveDrop(cardID(50), 0)
	fellwar := rock(cardID(2), 0, "Fellwar Stone", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{W|U|B|R|G}"})
	for _, tapped := range []bool{true, false} {
		in := wantedRockBoard(t, 4, bartolome(cardID(1)), fellwar, tapped, bartGrows, five)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
			t.Errorf("tapped %v: chose %q, want Fellwar Stone kept for the five-drop", tapped, got)
		}
		if got := chose(t, in, decide(t, wantedRockOff(), in)); got != bartGrows {
			t.Errorf("tapped %v, switch off: chose %q, want the old %q", tapped, got, bartGrows)
		}
		in = wantedRockBoard(t, 7, bartolome(cardID(1)), fellwar, tapped, bartGrows, five)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != bartGrows {
			t.Errorf("tapped %v, seven lands: chose %q, want the spare Stone fed to him", tapped, got)
		}
	}
}

// A wanted rock an opponent's removal is already taking is still fed to
// the outlet in response.
func TestAWantedRockDyingAnywayIsGivenUp(t *testing.T) {
	five := rampFiveDrop(cardID(50), 0)
	in := wantedRockBoard(t, 4, bartolome(cardID(1)), arcaneSignet(cardID(2), 0), false, bartGrows, five)
	spell := protocol.CardView{InstanceID: cardID(60), Name: "Removal", Owner: seatID(1).String(), Controller: seatID(1).String(), TypeLine: "Instant", ManaCost: "{B}", KnownByYou: true}
	withStack(spell)(&in.View)
	withStackItems(protocol.StackItemView{
		Kind: "spell", Controller: seatID(1).String(), SourceCardID: spell.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(2)}},
	})(&in.View)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != bartGrows {
		t.Errorf("chose %q, want the dying Signet fed to him", got)
	}
}
