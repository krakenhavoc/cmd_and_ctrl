package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_lends_test.go covers Config.PriceExileLends (#7588): Hazel's
// Brewmaster's "exile up to one target card from a graveyard" picks the
// card whose activated abilities its Foods gain. The board is
// judged-26a109ca-808-s0's, written by hand: the frozen position is on no
// branch.

const brewmasterRow = "Hazel's Brewmaster — exile up to one card from a graveyard, create a Food"

func brewmaster(id string) protocol.CardView {
	c := creature(id, 0, "Hazel's Brewmaster", 3, 4)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: brewmasterRow,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Exiles: true,
			ExileLends: &protocol.ExileLendsView{Cards: "creature", To: "foods", New: 1}}}}}}
	return c
}

func lendFood(id string) protocol.CardView {
	c := creature(id, 0, "Food", 0, 0)
	c.TypeLine, c.ManaCost, c.IsToken = "Token Artifact — Food", "", true
	return c
}

func kopala(id string, owner int) protocol.CardView {
	c := creature(id, owner, "Kopala", 2, 2)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Spells cost {2} more"}, {Kind: "static", Label: "Abilities cost {2} more"}}
	return c
}

func answersPump() *[]string { return &[]string{"pump"} }

func lendBallista(id string, owner int) protocol.CardView {
	c := creature(id, owner, "Walking Ballista", 0, 0)
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "activated", Label: "{4}: Put a +1/+1 counter on this creature.", Purpose: &protocol.PurposeView{Answers: answersPump(), SourceCounters: 1}},
		{Kind: "activated", Label: "Remove a +1/+1 counter: 1 damage to any target.", Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 1}}}},
	}
	return c
}

// firebreather only pumps itself, which does nothing on a Food.
func firebreather(id string, owner int) protocol.CardView {
	c := creature(id, owner, "Firebreather", 2, 2)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{R}: +1/+0", Purpose: &protocol.PurposeView{Answers: answersPump(), Pump: &protocol.PumpView{Power: 1}}}}
	return c
}

type lendBoard struct {
	battlefield, mine, theirs, exile, hand []protocol.CardView
}

// exilePick is the trigger's prompt over every graveyard card, the bot's
// own first, then "no target".
func exilePick(t *testing.T, b lendBoard) aiseat.Input {
	t.Helper()
	const choiceID = "choice-exile"
	var ids []string
	var moves []legal.Move
	for _, c := range append(append([]protocol.CardView(nil), b.mine...), b.theirs...) {
		ids = append(ids, c.InstanceID)
		moves = append(moves, choiceMove(t, 0, choiceID, c.Name, map[string]any{"target": map[string]any{"kind": "card", "id": c.InstanceID}}))
	}
	moves = append(moves, choiceMove(t, 0, choiceID, "none", map[string]any{}))
	src := cardID(1)
	v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(b.mine...), withHand(b.hand...)), newSeat(1, withGraveyard(b.theirs...))},
		withTurn(9, 0, "precombat_main"), withBattlefield(b.battlefield...),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(), Source: src,
			SharedTargetKey: "oracle|triggered|0|" + brewmasterRow + "|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 0, Max: 1, Cards: ids}}))
	v.Exile.Cards = b.exile
	return input(0, v, moves...)
}

func exilePicked(t *testing.T, on bool, b lendBoard) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.PriceExileLends = on
	in := exilePick(t, b)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func TestBrewmasterExilesTheCardWithActivatedAbilities(t *testing.T) {
	b := lendBoard{
		battlefield: []protocol.CardView{brewmaster(cardID(1)), lendFood(cardID(2))},
		mine:        []protocol.CardView{kopala(cardID(20), 0)},
		theirs:      []protocol.CardView{creature(cardID(30), 1, "Opposing Bear", 2, 2), lendBallista(cardID(31), 1)},
	}
	if got := exilePicked(t, true, b); got != "Walking Ballista" {
		t.Errorf("exiled %q, want the Ballista every Food gains", got)
	}
	if got := exilePicked(t, false, b); got != "Opposing Bear" {
		t.Errorf("PriceExileLends off exiled %q, want the first opposing creature card", got)
	}
}

// Its own card is worth exiling when it lends and nothing better is there.
func TestBrewmasterExilesItsOwnLenderOverNothing(t *testing.T) {
	b := lendBoard{
		battlefield: []protocol.CardView{brewmaster(cardID(1))},
		mine:        []protocol.CardView{kopala(cardID(20), 0), lendBallista(cardID(21), 0)},
	}
	if got := exilePicked(t, true, b); got != "Walking Ballista" {
		t.Errorf("exiled %q, want its own Ballista for the Food the trigger makes", got)
	}
}

func TestBrewmasterDeclinesWhenEveryPickHurts(t *testing.T) {
	titan := lendBallista(cardID(21), 0)
	titan.Name, titan.Power, titan.Toughness = "Own Titan", 7, 7
	reanimate := spell(cardID(40), 0, "Reanimate", "{B}")
	reanimate.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Reanimates: true}}}
	bf := []protocol.CardView{brewmaster(cardID(1)), lendFood(cardID(2))}
	for name, b := range map[string]lendBoard{
		"its reanimation target":   {battlefield: bf, mine: []protocol.CardView{titan}, hand: []protocol.CardView{reanimate}},
		"a card with no abilities": {battlefield: bf, mine: []protocol.CardView{kopala(cardID(20), 0)}},
		"a pump no Food can use":   {battlefield: bf, mine: []protocol.CardView{firebreather(cardID(22), 0)}},
	} {
		if got := exilePicked(t, true, b); got != "none" {
			t.Errorf("%s: exiled %q, want no pick", name, got)
		}
	}
}

// With nothing to gain the abilities, graveyard hate decides: the first of
// two equal opposing cards.
func TestExileLendsNothingFallsBackToGraveyardHate(t *testing.T) {
	theirs := []protocol.CardView{creature(cardID(30), 1, "Opposing Bear", 2, 2), lendBallista(cardID(31), 1)}
	noFood := brewmaster(cardID(1))
	(*noFood.AbilityRows[0].Purpose.Targets)[0].ExileLends.New = 0
	lent := lendBallista(cardID(50), 1)
	lent.ExiledWith = cardID(1)
	for name, b := range map[string]lendBoard{
		"no Food and none coming": {battlefield: []protocol.CardView{noFood}, theirs: theirs},
		"already lent":            {battlefield: []protocol.CardView{brewmaster(cardID(1)), lendFood(cardID(2))}, theirs: theirs, exile: []protocol.CardView{lent}},
	} {
		if got := exilePicked(t, true, b); got != "Opposing Bear" {
			t.Errorf("%s: exiled %q, want graveyard hate's pick", name, got)
		}
	}
}

func TestPriceExileLendsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PriceExileLends || heuristic.BaselineConfig().PriceExileLends {
		t.Error("PriceExileLends should be on in DefaultConfig and off in BaselineConfig")
	}
}
