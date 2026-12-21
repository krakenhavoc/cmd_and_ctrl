package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// class_level_casts_test.go pins #7080's third slice,
// Config.PriceClassLevelCasts (class_level_casts.go): a level whose row
// fires on each spell the bot casts is priced by the spells of that kind
// in its hand.

// classAt is a seat-0 Class at level lvl whose next level-up row costs
// cost and carries adds, as the view stamps it.
func classAt(id, name string, lvl int, label, cost string, adds protocol.PurposeView) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: name, Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment — Class", ManaCost: "{U}", KnownByYou: true, ClassLevel: lvl,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: label, ManaCost: cost, SorcerySpeed: true,
			LevelAdds: []protocol.PurposeView{adds},
		}},
	}
}

// spellInHand is a nonland, noncreature card of typeLine in the bot's
// hand.
func spellInHand(id, name, typeLine, cost string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: name, Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: typeLine, ManaCost: cost, KnownByYou: true}
}

func classCastPrices(t *testing.T, in aiseat.Input, label string) (on, off float64) {
	t.Helper()
	on = rankValue(t, heuristic.New(), in, label)
	cfg := heuristic.DefaultConfig()
	cfg.PriceClassLevelCasts = false
	off = rankValue(t, heuristic.NewWithConfig(cfg), in, label)
	return on, off
}

// TestStormchasersLevelThreeCountsTheSpellsInHand: six Islands, three
// instants and sorceries in hand. Level 3 makes an Otter for each, which
// the switch prices well over the flat level-up price; with only a
// creature in hand it adds nothing.
func TestStormchasersLevelThreeCountsTheSpellsInHand(t *testing.T) {
	src := cardID(1)
	otters := protocol.PurposeView{Fires: "you_cast", CastSpells: "instant_or_sorcery", Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1}
	class := classAt(src, "Stormchaser's Talent", 2, "{5}{U}: Level 3", "{5}{U}", otters)
	board := append(manaLands(6, 0, 90), class)
	hand := []protocol.CardView{
		spellInHand(cardID(2), "Opt", "Instant", "{U}"),
		spellInHand(cardID(3), "Preordain", "Sorcery", "{U}"),
		spellInHand(cardID(4), "Counterspell", "Instant", "{U}{U}"),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, src, "Stormchaser's Talent: Level 3", &legal.MoveCost{Mana: "{5}{U}"})}
	in := input(0, v, moves...)
	on, off := classCastPrices(t, in, moves[1].Label)
	if on <= off+1.0 {
		t.Errorf("level 3 priced %.2f with the switch on, %.2f off; want three Otters well over the flat price", on, off)
	}
	if d := decide(t, heuristic.New(), in); d.Index != 1 {
		t.Errorf("chose %q (%s), want the level-up", chose(t, in, d), d.Reason)
	}

	bear := greenCreature(cardID(5), "Grizzly Bears", "{1}{G}", 2, 2)
	v = newView([]protocol.PlayerView{newSeat(0, withHand(bear)), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	in = input(0, v, moves...)
	on, off = classCastPrices(t, in, moves[1].Label)
	if on != off {
		t.Errorf("level 3 with only a creature in hand priced %.2f on, %.2f off; want no change", on, off)
	}
}

// TestLeadersLevelThreeCountsTeamCountersPerSpell: Leader's Talent's
// level 3 puts a counter on each of the bot's three creatures for each
// spell it casts; two spells in hand price it above the flat price.
func TestLeadersLevelThreeCountsTeamCountersPerSpell(t *testing.T) {
	src := cardID(1)
	class := classAt(src, "Leader's Talent", 2, "{3}{W}: Level 3", "{3}{W}", protocol.PurposeView{Fires: "you_cast", TeamCounters: 1})
	board := append(manaLands(4, 0, 90), class,
		creature(cardID(3), 0, "Grizzly Bears", 2, 2), creature(cardID(4), 0, "Runeclaw Bear", 2, 2), creature(cardID(5), 0, "Bear Cub", 2, 2))
	hand := []protocol.CardView{
		spellInHand(cardID(6), "Swords to Plowshares", "Instant", "{W}"),
		spellInHand(cardID(7), "Sol Ring", "Artifact", "{1}"),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, src, "Leader's Talent: Level 3", &legal.MoveCost{Mana: "{3}{W}"})}
	in := input(0, v, moves...)
	on, off := classCastPrices(t, in, moves[1].Label)
	if on <= off+1.0 {
		t.Errorf("level 3 priced %.2f with the switch on, %.2f off; want six counters well over the flat price", on, off)
	}
}

// TestBardLevelThreeCountsOnlyLegendarySpells: Bard Class's level 3
// fires on a legendary spell only, so a hand of nonlegendary spells
// adds nothing and a legendary creature adds its impulse.
func TestBardLevelThreeCountsOnlyLegendarySpells(t *testing.T) {
	src := cardID(1)
	class := classAt(src, "Bard Class", 2, "{3}{R}{G}: Level 3", "{3}{R}{G}", protocol.PurposeView{Fires: "you_cast", CastSpells: "legendary", Impulse: 2})
	board := append(manaLands(5, 0, 90), class)
	moves := []legal.Move{passMove(0), activateMove(t, 0, src, "Bard Class: Level 3", &legal.MoveCost{Mana: "{3}{R}{G}"})}

	plain := greenCreature(cardID(2), "Grizzly Bears", "{1}{G}", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(plain)), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, moves...)
	if on, off := classCastPrices(t, in, moves[1].Label); on != off {
		t.Errorf("level 3 with no legendary spell priced %.2f on, %.2f off; want no change", on, off)
	}

	legend := greenCreature(cardID(3), "Kogla", "{4}{R}{G}", 6, 6)
	legend.TypeLine = "Legendary Creature — Ape"
	v = newView([]protocol.PlayerView{newSeat(0, withHand(legend)), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	in = input(0, v, moves...)
	if on, off := classCastPrices(t, in, moves[1].Label); on <= off {
		t.Errorf("level 3 with a legendary spell priced %.2f on, %.2f off; want its impulse counted", on, off)
	}
}
