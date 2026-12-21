package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// class_level_test.go pins #7080's Config.PriceClassLevels
// (class_level.go): a Class's level-up is priced by what the level
// adds, its level_adds read as an engine's yield.

// gourmandsTalent is a seat-0 Gourmand's Talent at level 1, its level-2
// row carrying the Raccoon trigger's purpose as the view stamps it.
func gourmandsTalent(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Gourmand's Talent", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment — Class", ManaCost: "{G}", KnownByYou: true, ClassLevel: 1,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{2}{G}: Level 2", ManaCost: "{2}{G}", SorcerySpeed: true,
			LevelAdds: []protocol.PurposeView{{
				Fires: "life_gain", OncePerTurn: true, Tokens: 1, CreatureTokens: 1,
				CreatureTokenPower: 3, CreatureTokenToughness: 3,
			}},
		}},
	}
}

func levelUpMove(t *testing.T, src string) legal.Move {
	return activateMove(t, 0, src, "Gourmand's Talent: Level 2", &legal.MoveCost{Mana: "{2}{G}"})
}

// TestClassLevelIsPricedByItsRaccoons: the bot's main phase, three
// Forests, a lifelink 2/2 that connects on half its turns. Level 2 makes
// a 3/3 on each turn's first life gain, so it is priced over the flat
// ActivateBase; with the switch off it is the flat 0.50.
func TestClassLevelIsPricedByItsRaccoons(t *testing.T) {
	src := cardID(1)
	board := append(manaLands(3, 0, 90), gourmandsTalent(src), lifelinker(cardID(3), 0, "Lifelink Cat", 2, 2))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), levelUpMove(t, src)}
	in := input(0, v, moves...)
	on := rankValue(t, heuristic.New(), in, moves[1].Label)
	cfg := heuristic.DefaultConfig()
	cfg.PriceClassLevels = false
	off := rankValue(t, heuristic.NewWithConfig(cfg), in, moves[1].Label)
	if on <= off+0.5 {
		t.Errorf("level 2 priced %.2f with the switch on, %.2f off; want the Raccoons well over the flat price", on, off)
	}
	if d := decide(t, heuristic.New(), in); d.Index != 1 {
		t.Errorf("chose %q (%s), want the level-up", chose(t, in, d), d.Reason)
	}
}

// TestClassLevelWithNoLifeGainKeepsTheFlatPrice: the same board without
// the lifelinker. Nothing the bot has gains life, so the level adds
// nothing yet and keeps the flat price it had: no worse than before.
func TestClassLevelWithNoLifeGainKeepsTheFlatPrice(t *testing.T) {
	src := cardID(1)
	board := append(manaLands(3, 0, 90), gourmandsTalent(src))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), levelUpMove(t, src)}
	in := input(0, v, moves...)
	on := rankValue(t, heuristic.New(), in, moves[1].Label)
	cfg := heuristic.DefaultConfig()
	cfg.PriceClassLevels = false
	off := rankValue(t, heuristic.NewWithConfig(cfg), in, moves[1].Label)
	if on != off {
		t.Errorf("level 2 priced %.2f on, %.2f off; with no life gain it keeps the flat price", on, off)
	}
}
