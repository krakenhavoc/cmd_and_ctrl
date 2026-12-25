package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// waitmain_graveyard_test.go is Config.WaitForMainFromGraveyard
// (waitmain_graveyard.go): an instant-speed activation of a card in the
// bot's own graveyard that costs mana waits for the bot's first main
// phase, as one off the battlefield or from hand does.

func graveyardPlaysInUpkeep() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.WaitForMainFromGraveyard = false
	return heuristic.NewWithConfig(c)
}

// skeletonCrew is a 5/5 in the bot's graveyard whose row returns it to
// the battlefield for {5}{B}, at instant speed unless the label says
// otherwise.
func skeletonCrew(label string, sorcery bool) protocol.CardView {
	c := creature(cardID(20), 0, "Skeleton Crew", 5, 5)
	c.ManaCost = "{4}{B}"
	c.ZoneAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, ManaCost: "{5}{B}", SorcerySpeed: sorcery, Label: label,
		Purpose: &protocol.PurposeView{ReturnsSource: "battlefield"},
	}}
	return c
}

// graveyardTable is a window with seven lands and crew in the bot's
// graveyard, the move being its row.
func graveyardTable(t *testing.T, crew protocol.CardView, opts ...func(*protocol.GameView)) aiseat.Input {
	t.Helper()
	v := newView(
		[]protocol.PlayerView{newSeat(0, withGraveyard(crew)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(manaLands(7, 0, 100)...),
	)
	for _, o := range opts {
		o(&v)
	}
	return input(0, v, passMove(0), withMana(rowMove(t, crew.InstanceID, "Return it"), "{5}{B}"))
}

func wantGraveyardPick(t *testing.T, name string, in aiseat.Input, on, off string) {
	t.Helper()
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != on {
		t.Errorf("%s: chose %q, want %q", name, got, on)
	}
	if got := chose(t, in, decide(t, graveyardPlaysInUpkeep(), in)); got != off {
		t.Errorf("%s: with WaitForMainFromGraveyard off chose %q, want %q", name, got, off)
	}
}

// data98, seed 9898102 round 13: Skeleton Crew's return in the bot's
// upkeep spent the mana a held Commit needed.
func TestAGraveyardActivationWaitsForTheMainPhase(t *testing.T) {
	const ret = "Return it"
	crew := skeletonCrew("{5}{B}: Return this card from your graveyard to the battlefield tapped.", false)
	for _, step := range []string{"upkeep", "draw"} {
		in := graveyardTable(t, crew, onStep(step))
		wantGraveyardPick(t, step, in, passIt, ret)
		if d := decide(t, heuristic.New(), in); !strings.HasPrefix(d.Reason, "wait for the main phase") {
			t.Errorf("%s: passed with reason %q, want it to say it waits for the main phase", step, d.Reason)
		}
	}
	wantGraveyardPick(t, "own main phase", graveyardTable(t, crew, onStep("precombat_main")), ret, ret)
	wantGraveyardPick(t, "the end step before its turn", graveyardTable(t, crew, withTurn(9, 3, "end")), ret, ret)
	wantGraveyardPick(t, "an added upkeep with no main phase left",
		graveyardTable(t, crew, onStep("upkeep"), withUpcoming("end", "cleanup")), ret, ret)
}

// A row the main phase would not offer is not held.
func TestAnUpkeepOnlyGraveyardActivationIsNotHeld(t *testing.T) {
	crew := skeletonCrew("{5}{B}: Return this card from your graveyard to the battlefield. Activate only during your upkeep.", false)
	wantGraveyardPick(t, "upkeep", graveyardTable(t, crew, onStep("upkeep")), "Return it", "Return it")
}

func TestBaselineActivatesItsGraveyardInItsUpkeep(t *testing.T) {
	if heuristic.BaselineConfig().WaitForMainFromGraveyard {
		t.Error("BaselineConfig holds graveyard activations for the main phase; it is the pre-S66 heuristic")
	}
}
