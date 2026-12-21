package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// class_level_effects_test.go pins #7080's second slice,
// Config.PriceClassLevelEffects (class_level.go): a level's one-shot
// "becomes level N" trigger and a repeating row's team counters are in
// the level-up's price.

// wizardClass is a seat-0 Wizard Class at level 1 whose level-2 row
// carries "When this Class becomes level 2, draw two cards", as the
// view stamps it.
func wizardClass(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Wizard Class", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment — Class", ManaCost: "{U}", KnownByYou: true, ClassLevel: 1,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{2}{U}: Level 2", ManaCost: "{2}{U}", SorcerySpeed: true,
			LevelAdds: []protocol.PurposeView{{Fires: "becomes_level", Draws: 2}},
		}},
	}
}

// gourmandsTalentL2 is Gourmand's Talent at level 2, its level-3 row
// carrying the counters trigger's purpose.
func gourmandsTalentL2(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Gourmand's Talent", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment — Class", ManaCost: "{G}", KnownByYou: true, ClassLevel: 2,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{3}{G}: Level 3", ManaCost: "{3}{G}", SorcerySpeed: true,
			LevelAdds: []protocol.PurposeView{{Fires: "life_gain", OncePerTurn: true, TeamCounters: 1}},
		}},
	}
}

func levelPrices(t *testing.T, in aiseat.Input, label string) (on, off float64) {
	t.Helper()
	on = rankValue(t, heuristic.New(), in, label)
	cfg := heuristic.DefaultConfig()
	cfg.PriceClassLevelEffects = false
	off = rankValue(t, heuristic.NewWithConfig(cfg), in, label)
	return on, off
}

// TestWizardClassLevelTwoIsPricedByItsDraws: three Islands in the
// bot's main phase. Wizard Class's level 2 draws two cards once, which
// is well over the flat price it kept with the switch off; the bot
// takes it over passing.
func TestWizardClassLevelTwoIsPricedByItsDraws(t *testing.T) {
	src := cardID(1)
	board := append(manaLands(3, 0, 90), wizardClass(src))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, src, "Wizard Class: Level 2", &legal.MoveCost{Mana: "{2}{U}"})}
	in := input(0, v, moves...)
	on, off := levelPrices(t, in, moves[1].Label)
	if on <= off+1.0 {
		t.Errorf("level 2 priced %.2f with the switch on, %.2f off; want two draws well over the flat price", on, off)
	}
	if d := decide(t, heuristic.New(), in); d.Index != 1 {
		t.Errorf("chose %q (%s), want the level-up", chose(t, in, d), d.Reason)
	}
}

// TestGourmandsLevelThreeCountsItsTeamCounters: four Forests, a
// lifelink 2/2 and two more creatures. Level 3 puts a counter on each
// of the three on each turn's first life gain, which the switch adds
// to the level-up's price; with no creature it adds nothing.
func TestGourmandsLevelThreeCountsItsTeamCounters(t *testing.T) {
	src := cardID(1)
	board := append(manaLands(4, 0, 90), gourmandsTalentL2(src), lifelinker(cardID(3), 0, "Lifelink Cat", 2, 2),
		creature(cardID(4), 0, "Grizzly Bears", 2, 2), creature(cardID(5), 0, "Runeclaw Bear", 2, 2))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, src, "Gourmand's Talent: Level 3", &legal.MoveCost{Mana: "{3}{G}"})}
	in := input(0, v, moves...)
	on, off := levelPrices(t, in, moves[1].Label)
	if on <= off+0.5 {
		t.Errorf("level 3 priced %.2f with the switch on, %.2f off; want the counters on three creatures counted", on, off)
	}

	bare := append(manaLands(4, 0, 90), gourmandsTalentL2(src))
	v = newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(bare...), withTurn(9, 0, "precombat_main"))
	in = input(0, v, moves...)
	on, off = levelPrices(t, in, moves[1].Label)
	if on != off {
		t.Errorf("level 3 with no creature priced %.2f on, %.2f off; want no change", on, off)
	}
}

// TestAPricedLevelUpIsNotASink: Wizard Class's level 2 is gained once,
// so with Config.ClassLevelsNotSinks it competes with a cheap creature
// on its price (two draws) rather than waiting, as a repeatable mana
// sink does, until every cast has spent the mana (game 120200's windows
// 951 and 1275, where a 1.90 artifact and a 0.50 one went first).
func TestAPricedLevelUpIsNotASink(t *testing.T) {
	src := cardID(1)
	bear := greenCreature(cardID(2), "Grizzly Bears", "{1}{G}", 2, 2)
	board := append(manaLands(3, 0, 90), wizardClass(src))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bear)), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	level := activateMove(t, 0, src, "Wizard Class: Level 2", &legal.MoveCost{Mana: "{2}{U}"})
	in := input(0, v, passMove(0), castMove(t, 0, cardID(2), "Cast Grizzly Bears"), level)
	sink := heuristic.DefaultConfig()
	sink.ClassLevelsNotSinks = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(sink), in)); got == level.Label {
		t.Fatalf("with the level-up a sink the heuristic still chose it: the test shows nothing")
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != level.Label {
		t.Errorf("the heuristic chose %q (%s), want Wizard Class's level 2 over a 2/2", chose(t, in, d), d.Reason)
	}
}
