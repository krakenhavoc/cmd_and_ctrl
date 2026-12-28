package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cycled_targets_test.go is #8753's half of Config.PriceCycledPayoffs: a
// cycle trigger that targets is priced by its best legal target, and one
// that pays its X as it resolves by the mana the cycling leaves.

// withCycleTrigger is hand card c with a cycling row of cost and the cycle
// trigger ct on it, as the server projects the two.
func withCycleTrigger(c protocol.CardView, cost string, ct protocol.CycleTriggerView) protocol.CardView {
	c = withHandRow(c, cost, &protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1})
	c.ZoneAbilities[len(c.ZoneAbilities)-1].CycleTrigger = &ct
	c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: ct.Label, Purpose: ct.Purpose})
	return c
}

func targetPurpose(e protocol.TargetPurposeView) *protocol.PurposeView {
	return &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{e}}
}

func costed(c protocol.CardView, typeLine, cost string) protocol.CardView {
	c.TypeLine, c.ManaCost = typeLine, cost
	return c
}

// webstrikeCycle is the bot's main phase with seven lands and Webstrike
// Elite in hand, cycled at X beside the artifact (or none) seat 1 controls.
func webstrikeCycle(t *testing.T, x int, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	targets := &protocol.LegalTargetsView{Max: 1, ManaValueEqualsX: true, ManaValues: map[string]int{}}
	for _, c := range theirs {
		targets.Cards = append(targets.Cards, c.InstanceID)
		targets.ManaValues[c.InstanceID] = 3
	}
	c := withCycleTrigger(costed(creature(cardID(20), 0, "Webstrike Elite", 3, 3), "Creature — Insect Archer", "{G}{G}"), "{X}{G}{G}",
		protocol.CycleTriggerView{Label: "Webstrike Elite — cycled: destroy up to one target artifact or enchantment with mana value X", Targets: targets})
	return handTable(c, theirs, withParam(t, rowMove(t, c.InstanceID, "Cycle"), "x_value", x), onStep("precombat_main"))
}

// The issue's two positions: X=3 with an opposing three-mana artifact beats
// passing, and without one it does not.
func TestWebstrikeEliteCyclesForAnArtifactOfThatManaValue(t *testing.T) {
	rock := costed(creature(cardID(60), 1, "Worn Powerstone", 0, 0), "Artifact", "{3}")
	with, without := webstrikeCycle(t, 3, rock), webstrikeCycle(t, 3)
	t.Logf("X=3 with the artifact %.2f (off %.2f), without %.2f", valueOfMove(t, heuristic.New(), with, 1),
		valueOfMove(t, noCycledPayoffs(), with, 1), valueOfMove(t, heuristic.New(), without, 1))
	if got := chose(t, with, decide(t, heuristic.New(), with)); got != "Cycle" {
		t.Errorf("with a three-mana artifact to destroy it chose %q, want the cycle", got)
	}
	if got := chose(t, without, decide(t, heuristic.New(), without)); got != passIt {
		t.Errorf("with nothing to destroy it chose %q, want to pass", got)
	}
	// Off, both are priced by the mana spent and not by what it destroys.
	if on, off := valueOfMove(t, noCycledPayoffs(), with, 1), valueOfMove(t, noCycledPayoffs(), without, 1); on != off {
		t.Errorf("with the switch off the artifact changes the price, %.2f and %.2f", on, off)
	}
	// A larger X is no reason to cycle either.
	if v := valueOfMove(t, heuristic.New(), webstrikeCycle(t, 5), 1); v >= 0 {
		t.Errorf("X=5 with nothing to destroy is %.2f, above passing", v)
	}
	// The wrong X destroys nothing: worth no more than an empty board.
	if at2, at3 := valueOfMove(t, heuristic.New(), webstrikeCycle(t, 2, rock), 1), valueOfMove(t, heuristic.New(), with, 1); at2 >= at3-1 {
		t.Errorf("X=2 is %.2f and X=3 %.2f: want only the artifact's own mana value to count", at2, at3)
	}
	// Its own artifact is not a reason to cycle: "up to one" takes none.
	own := costed(creature(cardID(61), 0, "Worn Powerstone", 0, 0), "Artifact", "{3}")
	if mine, none := valueOfMove(t, heuristic.New(), webstrikeCycle(t, 3, own), 1), valueOfMove(t, heuristic.New(), without, 1); mine != none {
		t.Errorf("with only its own artifact the cycle is %.2f, without any %.2f: want the same", mine, none)
	}
}

// deemWorthy is a cycle trigger that deals 2 damage to a target creature,
// optional or not.
func deemWorthy(t *testing.T, may bool, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	targets := &protocol.LegalTargetsView{Min: 1, Max: 1}
	for _, c := range board {
		targets.Cards = append(targets.Cards, c.InstanceID)
	}
	c := withCycleTrigger(costed(spell(cardID(20), 0, "Deem Worthy", "{4}{R}"), "Instant", "{4}{R}"), "{3}{R}",
		protocol.CycleTriggerView{Label: "Deem Worthy — cycled: 2 damage to target creature", May: may, Targets: targets,
			Purpose: targetPurpose(protocol.TargetPurposeView{Damage: 2})})
	return handTable(c, board, rowMove(t, c.InstanceID, "Cycle"), onStep("precombat_main"))
}

func TestACycleTriggerIsPricedByItsBestTarget(t *testing.T) {
	bot := heuristic.New()
	theirs, mine := creature(cardID(60), 1, "Grizzly Bears", 2, 2), creature(cardID(61), 0, "Grizzly Bears", 2, 2)
	none := valueOfMove(t, bot, deemWorthy(t, false), 1)
	if off := valueOfMove(t, noCycledPayoffs(), deemWorthy(t, false), 1); none != off {
		t.Errorf("no creature to target: %.2f, %.2f with the switch off: want the card alone", none, off)
	}
	kill := valueOfMove(t, bot, deemWorthy(t, false, theirs, mine), 1)
	if kill < none+1 {
		t.Errorf("with a 2/2 to kill the cycle is %.2f, %.2f with none: want the kill counted", kill, none)
	}
	// A target it must take and has only among its own counts against it.
	if own := valueOfMove(t, bot, deemWorthy(t, false, mine), 1); own >= none {
		t.Errorf("with only its own 2/2 to kill the cycle is %.2f, %.2f with no creature: want it lower", own, none)
	}
	// A "you may" it will decline costs nothing.
	if own := valueOfMove(t, bot, deemWorthy(t, true, mine), 1); own != none {
		t.Errorf("optional, with only its own 2/2: %.2f, want the card alone, %.2f", own, none)
	}
}

// decreeOfJustice is the bot's main phase with `lands` lands up and Decree
// of Justice in hand, its cycling row as the catalog declares it.
func decreeOfJustice(t *testing.T, lands int) aiseat.Input {
	t.Helper()
	c := withHandRow(costed(spell(cardID(20), 0, "Decree of Justice", "{X}{X}{2}{W}{W}"), "Sorcery", "{X}{X}{2}{W}{W}"), "{2}{W}",
		&protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1, CycledPayoff: true, TokensCounted: "paid_x", CreatureTokenPower: 1, CreatureTokenToughness: 1})
	v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(manaLandsAnyColour(lands)...), onStep("precombat_main"))
	return input(0, v, passMove(0), rowMove(t, c.InstanceID, "Cycle"))
}

func TestDecreeOfJusticeCyclesForTheSoldiersTheRestOfTheManaMakes(t *testing.T) {
	at := func(p *heuristic.Policy, lands int) float64 { return valueOfMove(t, p, decreeOfJustice(t, lands), 1) }
	three, five, seven := at(heuristic.New(), 3), at(heuristic.New(), 5), at(heuristic.New(), 7)
	t.Logf("lands 3: %.2f, 5: %.2f, 7: %.2f", three, five, seven)
	if off := at(noCycledPayoffs(), 3); three != off {
		t.Errorf("three lands leave nothing to pay: %.2f, %.2f with the switch off", three, off)
	}
	if !(three < five && five < seven) {
		t.Errorf("3, 5 and 7 lands: %.2f, %.2f, %.2f: want a Soldier more for each land past the cycling", three, five, seven)
	}
	if off3, off7 := at(noCycledPayoffs(), 3), at(noCycledPayoffs(), 7); off3 != off7 {
		t.Errorf("with the switch off 3 lands %.2f and 7 %.2f: want the draw alone", off3, off7)
	}
}
