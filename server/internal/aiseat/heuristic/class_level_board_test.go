package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// class_level_board_test.go pins #7080's fourth slice,
// Config.PriceClassLevelBoard (class_level_board.go): a level whose worth
// is counted from the bot's board, hand and graveyard.

// boardLevelPrices is the price of the one level-up on offer with the
// switch on and off, and whether each policy takes it over passing.
func boardLevelPrices(t *testing.T, class protocol.CardView, board []protocol.CardView, seat ...seatOpt) (on, off float64) {
	t.Helper()
	row := class.ActivatedAbilities[0]
	v := newView([]protocol.PlayerView{newSeat(0, seat...), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(board, class)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, class.InstanceID, class.Name+": "+row.Label, &legal.MoveCost{Mana: row.ManaCost})}
	in := input(0, v, moves...)
	return rankValue(t, heuristic.New(), in, moves[1].Label), rankValue(t, noClassBoard(), in, moves[1].Label)
}

func noClassBoard() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceClassLevelBoard = false
	return heuristic.NewWithConfig(cfg)
}

// alchemistsTalentL2 is an Alchemist's Talent at level 2, its level-3 row
// carrying the damage trigger's purpose as the view stamps it.
func alchemistsTalentL2() protocol.CardView {
	return classAt(cardID(1), "Alchemist's Talent", 2, "{4}{R}: Level 3", "{4}{R}",
		protocol.PurposeView{Fires: "you_cast", CastSpells: "treasure_paid", DamageEachOpponentCastMV: true})
}

// doubledTreasure is a Treasure under Alchemist's Talent's level 2.
func doubledTreasure(id string) protocol.CardView {
	c := treasure(id, 0)
	c.ManaAbilities = append(c.ManaAbilities, protocol.ManaAbilityView{Index: 1, TapCost: true, SacrificeCost: true, Produced: "{W2|U2|B2|R2|G2}"})
	return c
}

// TestAlchemistsLevelThreeCountsTreasurePaidSpells: five lands, two
// Treasures that make two mana each and a seven-drop in hand. The lands
// cannot cast it alone, so a Treasure will pay for it and level 3 deals 7
// to each of three opponents: 0.30 a point is 6.30. With the switch off
// the level keeps the flat 0.50 it was never taken at.
func TestAlchemistsLevelThreeCountsTreasurePaidSpells(t *testing.T) {
	board := append(manaLands(5, 0, 90), doubledTreasure(cardID(10)), doubledTreasure(cardID(11)))
	big := greenCreature(cardID(20), "Craw Giant", "{6}{G}", 7, 7)
	on, off := boardLevelPrices(t, alchemistsTalentL2(), board, withHand(big))
	if d := on - off; d < 5.79 || d > 5.81 {
		t.Errorf("level 3 priced %.2f with the switch on, %.2f off; want the seven-drop's 7 to each of three opponents in place of the flat 0.50", on, off)
	}

	// It is taken with the switch on, ahead of a cheap creature.
	bear := greenCreature(cardID(21), "Grizzly Bears", "{1}{G}", 2, 2)
	class := alchemistsTalentL2()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(big, bear)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(board, class)...), withTurn(9, 0, "precombat_main"))
	level := activateMove(t, 0, class.InstanceID, "Alchemist's Talent: Level 3", &legal.MoveCost{Mana: "{4}{R}"})
	in := input(0, v, passMove(0), castMove(t, 0, cardID(21), "Cast Grizzly Bears"), level)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != level.Label {
		t.Errorf("the heuristic chose %q, want level 3", got)
	}
	if got := chose(t, in, decide(t, noClassBoard(), in)); got == level.Label {
		t.Errorf("with the switch off the heuristic chose level 3 too: the test shows nothing")
	}
}

// TestAlchemistsLevelThreeNeedsASpellTheTreasuresPayFor: the level keeps
// the flat price with no Treasure, with a hand the lands cast alone (the
// auto-tapper keeps the Treasures), and when the level itself would crack
// them all.
func TestAlchemistsLevelThreeNeedsASpellTheTreasuresPayFor(t *testing.T) {
	big := greenCreature(cardID(20), "Craw Giant", "{6}{G}", 7, 7)
	bear := greenCreature(cardID(21), "Grizzly Bears", "{1}{G}", 2, 2)
	two := []protocol.CardView{treasure(cardID(10), 0), treasure(cardID(11), 0)}
	for _, c := range []struct {
		name  string
		board []protocol.CardView
		hand  protocol.CardView
	}{
		{"no Treasure", manaLands(7, 0, 90), big},
		{"the lands cast it", append(manaLands(5, 0, 90), two...), bear},
		{"the level cracks them", append(manaLands(3, 0, 90), two...), big},
	} {
		if on, off := boardLevelPrices(t, alchemistsTalentL2(), c.board, withHand(c.hand)); on != off {
			t.Errorf("%s: level 3 priced %.2f on, %.2f off; want the flat price", c.name, on, off)
		}
	}
}

// TestClassLevelsCountedFromTheBoard: each other kind of level is worth
// more than the flat price with what feeds it, and exactly the flat price
// without.
func TestClassLevelsCountedFromTheBoard(t *testing.T) {
	bear := creature(cardID(30), 0, "Grizzly Bears", 2, 2)
	token := creature(cardID(31), 0, "Beast", 4, 4)
	token.IsToken, token.TypeLine = true, "Token Creature — Beast"
	theirs := creature(cardID(32), 1, "Runeclaw Bear", 2, 2)
	theirTreasure := treasure(cardID(33), 1)
	inGrave := func(typeLine string) seatOpt {
		c := spellInHand(cardID(40), "Buried", typeLine, "{3}{W}")
		c.Power, c.Toughness = 4, 4
		return withGraveyard(c)
	}
	forest := land(cardID(41), 0)
	level := func(pp protocol.PurposeView) protocol.CardView {
		return classAt(cardID(1), "Test Class", 1, "{2}{G}: Level 2", "{2}{G}", pp)
	}
	anthem := level(protocol.PurposeView{})
	anthem.ActivatedAbilities[0].LevelAdds = nil
	anthem.ActivatedAbilities[0].LevelAnthems = []protocol.AnthemView{{Power: 1, Toughness: 1, Creatures: []string{bear.InstanceID, token.InstanceID}}}
	noReach := level(protocol.PurposeView{})
	noReach.ActivatedAbilities[0].LevelAdds = nil
	noReach.ActivatedAbilities[0].LevelAnthems = []protocol.AnthemView{{Power: 1, Toughness: 1, Creatures: []string{}}}
	ret := func(kind string, n int, hand bool) protocol.CardView {
		return level(protocol.PurposeView{Fires: "becomes_level", GraveyardReturn: &protocol.GraveyardReturnView{Kind: kind, Cards: n, ToHand: hand}})
	}
	for _, c := range []struct {
		name         string
		class        protocol.CardView
		fed, starved []protocol.CardView
		fedSeat      []seatOpt
		starvedSeat  []seatOpt
	}{
		{"Wizard Class 3", level(protocol.PurposeView{Fires: "you_draw", TargetCounters: 1}), []protocol.CardView{bear}, []protocol.CardView{theirs}, nil, nil},
		{"Ranger Class 2", level(protocol.PurposeView{Fires: "you_attack", TargetCounters: 1}), []protocol.CardView{bear}, []protocol.CardView{theirs}, nil, nil},
		{"Cleric Class 2", level(protocol.PurposeView{LifeGainPayoff: &protocol.LifeGainPayoffView{Counters: 1}}), []protocol.CardView{lifelinker(cardID(34), 0, "Lifelink Cat", 2, 2)}, []protocol.CardView{bear}, nil, nil},
		{"Cool but Rude 2", level(protocol.PurposeView{DiscardPayoff: &protocol.DiscardPayoffView{Any: true, DamageEachOpponent: 2}}), []protocol.CardView{bear}, []protocol.CardView{theirs}, []seatOpt{withHand(forest)}, []seatOpt{withHand(forest)}},
		{"Party Dude 2", level(protocol.PurposeView{Fires: "opponent_artifact_dies", Draws: 1}), []protocol.CardView{theirTreasure}, []protocol.CardView{theirs, treasure(cardID(35), 0)}, nil, nil},
		{"Paladin Class 2", anthem, []protocol.CardView{bear, token}, nil, nil, nil},
		{"an anthem that reaches nothing", noReach, nil, nil, nil, nil},
		{"Caretaker's Talent 2", level(protocol.PurposeView{Fires: "becomes_level", CopiesToken: true}), []protocol.CardView{token}, []protocol.CardView{bear}, nil, nil},
		{"Cleric Class 3", ret("creature", 1, false), nil, nil, []seatOpt{inGrave("Creature — Angel")}, []seatOpt{inGrave("Sorcery")}},
		{"Builder's Talent 3", ret("noncreature_nonland_permanent", 1, false), nil, nil, []seatOpt{inGrave("Enchantment")}, []seatOpt{inGrave("Creature — Angel")}},
		{"Stormchaser's Talent 2", ret("instant_or_sorcery", 1, true), nil, nil, []seatOpt{inGrave("Sorcery")}, []seatOpt{inGrave("Land")}},
		{"Does Machines 2", ret("artifact", 2, true), nil, nil, []seatOpt{inGrave("Artifact")}, []seatOpt{inGrave("Sorcery")}},
		{"Druid Class 2", level(protocol.PurposeView{ExtraLandDrops: 1}), nil, manaLands(5, 0, 70), []seatOpt{withHand(forest, land(cardID(42), 0))}, nil},
		{"Alchemist's Talent 2", level(protocol.PurposeView{TreasureExtraMana: 1}), []protocol.CardView{treasure(cardID(36), 0), treasure(cardID(37), 0)}, nil, nil, nil},
	} {
		if c.name != "an anthem that reaches nothing" {
			if on, off := boardLevelPrices(t, c.class, append(manaLands(4, 0, 90), c.fed...), c.fedSeat...); on <= off {
				t.Errorf("%s: priced %.2f with the switch on, %.2f off; want what it adds counted", c.name, on, off)
			}
		}
		if on, off := boardLevelPrices(t, c.class, append(manaLands(4, 0, 90), c.starved...), c.starvedSeat...); on != off {
			t.Errorf("%s with nothing to feed it: priced %.2f on, %.2f off; want the flat price", c.name, on, off)
		}
	}
}

// TestALevelThatAddsNothingNowStaysASink: a level-up this slice can price
// but that yields nothing now still waits behind a cast, as with the
// switch off.
func TestALevelThatAddsNothingNowStaysASink(t *testing.T) {
	class := alchemistsTalentL2()
	board := append(manaLands(5, 0, 90), class)
	bear := greenCreature(cardID(2), "Grizzly Bears", "{1}{G}", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bear)), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(2), "Cast Grizzly Bears"), activateMove(t, 0, class.InstanceID, "Alchemist's Talent: Level 3", &legal.MoveCost{Mana: "{4}{R}"})}
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != moves[1].Label {
		t.Errorf("the heuristic chose %q, want the creature before a level that adds nothing", got)
	}
}
