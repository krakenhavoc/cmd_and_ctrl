package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_search_test.go — #6610: a kill this turn that takes two or more
// cards, or a card and the attack, is found and its first piece cast.

func noLethalSearch() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SearchLethal = false
	return heuristic.NewWithConfig(cfg)
}

func mountains(n, from int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < n; i++ {
		out = append(out, manaLand(cardID(from+i), 0, "Mountain", "Basic Land — Mountain", "{R}"))
	}
	return out
}

func swamps(n, from int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < n; i++ {
		out = append(out, manaLand(cardID(from+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	return out
}

// castPayer is a creature card whose "whenever you cast" row pays n
// damage to each opponent for a spell of kind spells.
func castPayer(id string, name, spells string, n int) protocol.CardView {
	c := creature(id, 0, name, 1, 3)
	c.ManaCost = "{1}{R}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent",
		Purpose: &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: spells, DamageEachOpponent: n}}}}
	return c
}

func lightningStrike(id string) protocol.CardView {
	c := spell(id, 0, "Lightning Strike", "{1}{R}")
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}}
	return c
}

// The judged window (judged-703686f5-1872-s0): Veyran doubles the cast
// triggers of an instant, so Kessig Flamebreather and Firebrand Archer
// and then Lightning Strike deal 2 + 2 + 3 = 7 to a seat at 6. The bot
// cast Talrand, a value creature priced higher than either payoff.
func TestCastTriggersAndBurnMakeTheKill(t *testing.T) {
	veyran := creature(cardID(30), 0, "Veyran, Voice of Duality", 2, 2, sick())
	veyran.Purpose = &protocol.PurposeView{InstantSorceryExtraTriggers: 1}
	flame := castPayer(cardID(1), "Kessig Flamebreather", "noncreature", 1)
	archer := castPayer(cardID(2), "Firebrand Archer", "noncreature", 1)
	strike := lightningStrike(cardID(3))
	talrand := creature(cardID(4), 0, "Talrand, Sky Summoner", 2, 2)
	talrand.ManaCost = "{2}{U}{U}"
	board := append(mountains(6, 40), veyran)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(flame, archer, strike, talrand)), newSeat(1, withLife(6)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(4), "Cast Talrand, Sky Summoner"),
		castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat1", playerTarget(1)),
		castMove(t, 0, cardID(1), "Cast Kessig Flamebreather"),
		castMove(t, 0, cardID(2), "Cast Firebrand Archer"),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 3 && i != 4 {
		t.Fatalf("cast %q (%s), want a cast-trigger creature first for the kill", moves[i].Label, why)
	}
	if !strings.Contains(why, "lethal line") {
		t.Errorf("reason %q does not name the line", why)
	}
	if _, why := decideOn(t, noLethalSearch(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("SearchLethal off still searched: %s", why)
	}

	// Without Veyran it is 1 + 1 + 3 = 5, one short: no line.
	v.Battlefield.Cards = mountains(6, 40)
	v.Battlefield.Count = len(v.Battlefield.Cards)
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("five damage into a seat at 6 is no kill: %s", why)
	}
}

// Five lands pay for two of the three pieces, not all three: the line is
// out of reach, so nothing is cast for it.
func TestLethalLineMustBePayable(t *testing.T) {
	veyran := creature(cardID(30), 0, "Veyran, Voice of Duality", 2, 2, sick())
	veyran.Purpose = &protocol.PurposeView{InstantSorceryExtraTriggers: 1}
	flame := castPayer(cardID(1), "Kessig Flamebreather", "noncreature", 1)
	archer := castPayer(cardID(2), "Firebrand Archer", "noncreature", 1)
	strike := lightningStrike(cardID(3))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(flame, archer, strike)), newSeat(1, withLife(6))},
		withBattlefield(append(mountains(5, 40), veyran)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat1", playerTarget(1)),
		castMove(t, 0, cardID(1), "Cast Kessig Flamebreather"),
		castMove(t, 0, cardID(2), "Cast Firebrand Archer"),
	}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("six mana of pieces on five lands is no line: %s", why)
	}
}

// The judged window judged-b0392f5b-1613-s0: Exsanguinate for 8 and
// Y'shtola's 2 put a seat at 22 on 12, and 12 power swings into its
// empty board. The X drain alone kills nobody, so #6594's price did not
// see it, and the bot bounced its own Sun Titan.
func TestDrainAndCastTriggerThenTheAttack(t *testing.T) {
	ex := spell(cardID(1), 0, "Exsanguinate", "{X}{B}{B}")
	ex.TypeLine = "Sorcery"
	ex.Purpose = &protocol.PurposeView{LoseLifeEachOpponentX: true}
	draw := spell(cardID(2), 0, "Concentrate", "{2}{U}{U}")
	draw.Purpose = &protocol.PurposeView{Draws: 3}
	yshtola := creature(cardID(20), 0, "Y'shtola, Night's Blessed", 2, 4)
	yshtola.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: "noncreature", MinManaValue: 3, DamageEachOpponent: 2}}}}
	board := append(swamps(10, 40), yshtola, creature(cardID(21), 0, "Sun Titan", 6, 6), creature(cardID(22), 0, "Consecrated Sphinx", 4, 6, keywords("flying")))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(ex, draw)), newSeat(1, withLife(22))},
		withBattlefield(board...), withTurn(10, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(2), "Cast Concentrate"), exsanguinateCast(t, cardID(1), 8)}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "lethal line") {
		t.Fatalf("cast %q (%s), want Exsanguinate for the kill", moves[i].Label, why)
	}

	// A blocker that holds the Titan leaves 6 through: 10 + 6 < 22.
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(60), 1, "Wall", 0, 8))
	v.Battlefield.Count = len(v.Battlefield.Cards)
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("the Wall holds the Titan; there is no kill: %s", why)
	}
}

func akromasWill(id string) protocol.CardView {
	c := spell(id, 0, "Akroma's Will", "{3}{W}")
	c.Modes = &protocol.ModeSpecView{Prompt: "Choose one", Min: 1, Max: 2, Options: []protocol.ModeOptionView{
		{Label: "Creatures you control gain flying, vigilance, and double strike until end of turn.",
			Purpose: &protocol.PurposeView{TeamPump: &protocol.PumpView{Keywords: []string{"flying", "vigilance", "double strike"}}}},
		{Label: "Creatures you control gain lifelink, indestructible, and protection from each color until end of turn.",
			Purpose: &protocol.PurposeView{TeamPump: &protocol.PumpView{Keywords: []string{"lifelink", "indestructible",
				"protection from white", "protection from blue", "protection from black", "protection from red", "protection from green"}}}},
	}}
	return c
}

func willCast(t *testing.T, id, label string, modes ...int) legal.Move {
	m := castMove(t, 0, id, label)
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": modes})
	return m
}

// The judged window judged-74184ca2-1332-s0: three angels into a seat
// at 13 with one flying blocker connect for 11. Double strike makes it
// 22 through the block, and protection from each colour lets nothing
// block at all: both modes are the line with the most to spare.
func TestDoubleStrikeAndProtectionMakeTheKill(t *testing.T) {
	will := akromasWill(cardID(1))
	glitters := spell(cardID(2), 0, "All That Glitters", "{1}{W}")
	glitters.TypeLine = "Enchantment — Aura"
	plains := make([]protocol.CardView, 0, 8)
	for i := 0; i < 8; i++ {
		plains = append(plains, manaLand(cardID(40+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	blocker := creature(cardID(60), 1, "Beledros Witherbloom", 4, 4, keywords("flying"))
	blocker.Colors = []string{"B", "G"}
	board := append(plains, creature(cardID(20), 0, "Lyra", 6, 6, keywords("flying")), creature(cardID(21), 0, "Aurelia", 6, 6, keywords("flying")),
		creature(cardID(22), 0, "Angel of Invention", 5, 4, keywords("flying")), blocker)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(will, glitters)), newSeat(1, withLife(13))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(2), "Cast All That Glitters targeting Lyra", cardTarget(cardID(20))),
		willCast(t, cardID(1), "Cast Akroma's Will (double strike)", 0),
		willCast(t, cardID(1), "Cast Akroma's Will (both)", 0, 1),
		willCast(t, cardID(1), "Cast Akroma's Will (protection)", 1),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 3 {
		t.Fatalf("cast %q (%s), want Akroma's Will with both modes", moves[i].Label, why)
	}
}

// A seat the attack alone already kills is left to the attack: no spell
// is cast for a line.
func TestNoLineWhenTheAttackAloneKills(t *testing.T) {
	strike := lightningStrike(cardID(3))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(strike)), newSeat(1, withLife(4))},
		withBattlefield(append(mountains(2, 40), creature(cardID(20), 0, "Giant", 5, 5))...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat1", playerTarget(1))}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("the Giant alone kills the seat on 4: %s", why)
	}
}

// After combat only the burn counts: a Strike into a seat at 3 is the
// kill, the creatures already tapped from the attack.
func TestBurnAloneAfterCombat(t *testing.T) {
	strike := lightningStrike(cardID(3))
	flame := castPayer(cardID(1), "Kessig Flamebreather", "noncreature", 1)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(strike, flame)), newSeat(1, withLife(4)), newSeat(2, withLife(20))},
		withBattlefield(mountains(4, 40)...), withTurn(9, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat2", playerTarget(2)),
		castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat1", playerTarget(1)),
		castMove(t, 0, cardID(1), "Cast Kessig Flamebreather"),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 3 || !strings.Contains(why, "lethal line") {
		t.Fatalf("cast %q (%s), want Flamebreather first: 1 + 3 kills the seat on 4", moves[i].Label, why)
	}
}

// The judged window judged-df04bd5c-1180-s3: the attackers already
// declared kill both opponents left, exactly. The swing wins the game,
// so a spare 1/1 that adds damage through the one blocker joins it.
func TestWinningSwingSendsTheSpares(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(2)), newSeat(2, withLife(3))},
		withBattlefield(
			creature(cardID(10), 0, "Knight", 2, 2, tapped(), attacking(1)),
			creature(cardID(11), 0, "Soldier", 1, 1, tapped(), attacking(2)),
			creature(cardID(12), 0, "Soldier", 1, 1, tapped(), attacking(2)),
			creature(cardID(13), 0, "Soldier", 1, 1, tapped(), attacking(2)),
			creature(cardID(14), 0, "Soldier", 1, 1, tapped(), attacking(2)),
			creature(cardID(15), 0, "Spare", 1, 1),
			creature(cardID(60), 2, "Hart", 4, 4),
		), withTurn(8, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0), attackMove(t, 0, cardID(15), 1), attackMove(t, 0, cardID(15), 2)}
	in := input(0, v, moves...)
	ok, got := attacksIn(t, heuristic.New(), in)
	if !ok || !strings.Contains(got, "wins the game") || !strings.Contains(got, "Seat2") {
		t.Fatalf("want the spare at Seat2, the thinner kill: %v %s", ok, got)
	}
	if ok, got := attacksIn(t, noLethalSearch(), in); ok && strings.Contains(got, "wins the game") {
		t.Errorf("SearchLethal off: %s", got)
	}
}

// A sweep is fodder for Y'shtola's trigger, but it destroys the
// attackers the line counted on: Damnation's 2 and 5 power into a seat
// at 6 is no kill, since the 5 power is in the graveyard. Found in the
// first games with the search.
func TestASweepIsNoLineWithTheAttack(t *testing.T) {
	damnation := spell(cardID(1), 0, "Damnation", "{2}{B}{B}")
	damnation.TypeLine = "Sorcery"
	damnation.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	yshtola := creature(cardID(20), 0, "Y'shtola, Night's Blessed", 2, 4)
	yshtola.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: "noncreature", MinManaValue: 3, DamageEachOpponent: 2}}}}
	board := append(swamps(5, 40), yshtola, creature(cardID(21), 0, "Ogre", 3, 3))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(damnation)), newSeat(1, withLife(6))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Damnation")}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("Damnation kills the attackers the line counts: %s", why)
	}
}

// A line paid for by tapping a mana creature does not count that
// creature in the attack. Found in the first games with the search: a
// Craterhoof was "lethal by 1" counting the Halfling and the
// Ornithopter that paid for it.
func TestTheManaCreaturesThatPayDoNotAttack(t *testing.T) {
	over := overrunCard(cardID(1))
	elf := creature(cardID(21), 0, "Llanowar Elves", 1, 1)
	elf.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}
	board := func(lands int) []protocol.CardView {
		return append(finisherForests(lands, 40), creature(cardID(20), 0, "Bear", 2, 2), elf)
	}
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Overrun")}
	// Four Forests and the Elf pay for Overrun: the Bear's 5 is not 7.
	v := newView([]protocol.PlayerView{newSeat(0, withHand(over)), newSeat(1, withLife(7))},
		withBattlefield(board(4)...), withTurn(9, 0, "precombat_main"))
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("the Elf pays for Overrun and cannot swing too: %s", why)
	}
	// Five Forests pay for it alone: 5 + 4 is the kill.
	v = newView([]protocol.PlayerView{newSeat(0, withHand(over)), newSeat(1, withLife(7))},
		withBattlefield(board(5)...), withTurn(9, 0, "precombat_main"))
	if _, why := decideOn(t, heuristic.New(), v, moves...); !strings.Contains(why, "lethal line") {
		t.Errorf("five Forests pay and both swing for 9: %s", why)
	}
}

// Infect deals poison, not damage: a Phyrexian Hydra's power is no life
// toward a kill.
func TestInfectIsNoLifeTowardTheKill(t *testing.T) {
	over := overrunCard(cardID(1))
	board := append(finisherForests(5, 40), creature(cardID(20), 0, "Phyrexian Hydra", 5, 5, keywords("infect")), creature(cardID(21), 0, "Bear", 2, 2))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(over)), newSeat(1, withLife(7))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Overrun")}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("the Hydra's 8 is poison; the Bear's 5 is not 7: %s", why)
	}
}

// Mystic Confluence bouncing the bot's own creatures is no piece of a
// kill, though it would trigger Y'shtola.
func TestOwnBounceIsNoPiece(t *testing.T) {
	conf := spell(cardID(1), 0, "Mystic Confluence", "{3}{U}{U}")
	conf.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0}}}
	yshtola := creature(cardID(20), 0, "Y'shtola, Night's Blessed", 2, 4)
	yshtola.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: "noncreature", MinManaValue: 3, DamageEachOpponent: 2}}}}
	islands := make([]protocol.CardView, 0, 5)
	for i := 0; i < 5; i++ {
		islands = append(islands, manaLand(cardID(40+i), 0, "Island", "Basic Land — Island", "{U}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(conf)), newSeat(1, withLife(9))},
		withBattlefield(append(islands, yshtola, creature(cardID(21), 0, "Titan", 6, 6))...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Mystic Confluence targeting Titan", cardTarget(cardID(21)))}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("bouncing the Titan is no kill: %s", why)
	}
}

// closeout1's seed 124402 round 15: "Damnation, then Austere Command
// kills heuristic#33 (1 to spare)". Both spells trigger Y'shtola's 2 at
// the seat on 3, but cast first Damnation killed Y'shtola and Austere
// Command paid nothing. With Config.KillWipeLast the sweep goes last, so
// both casts trigger and the line opens with the other spell; two sweeps
// of the bot's own creatures are no line, since the second is cast with
// Y'shtola gone (with the switch off they still count as one).
func TestAKillLinesOwnWipeGoesLast(t *testing.T) {
	yshtola := creature(cardID(20), 0, "Y'shtola, Night's Blessed", 2, 4)
	yshtola.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{Spells: "noncreature", MinManaValue: 3, DamageEachOpponent: 2}}}}
	wipe := func(id, name string) protocol.CardView {
		c := spell(id, 0, name, "{2}{B}{B}")
		c.TypeLine = "Sorcery"
		c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
		return c
	}
	damnation := wipe(cardID(1), "Damnation")
	plunder := spell(cardID(2), 0, "Ransack the Vaults", "{2}{B}{B}")
	plunder.TypeLine = "Sorcery"
	plunder.Purpose = &protocol.PurposeView{Draws: 1}
	board := append(swamps(10, 40), yshtola,
		creature(cardID(80), 2, "Titan", 6, 6), creature(cardID(81), 2, "Wurm", 7, 7), creature(cardID(82), 2, "Hydra", 5, 5))
	window := func(hand ...protocol.CardView) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withLife(3)), newSeat(2, withLife(30))},
			withBattlefield(board...), withTurn(15, 0, "precombat_main"))
	}
	off := heuristic.DefaultConfig()
	off.KillWipeLast = false

	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Damnation"), castMove(t, 0, cardID(2), "Cast Ransack the Vaults")}
	if i, why := decideOn(t, heuristic.New(), window(damnation, plunder), moves...); i != 2 || !strings.Contains(why, "lethal line") {
		t.Errorf("chose %q (%s), want Ransack the Vaults first in the lethal line", moves[i].Label, why)
	}

	twice := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Damnation"), castMove(t, 0, cardID(3), "Cast Austere Command")}
	hand := []protocol.CardView{damnation, wipe(cardID(3), "Austere Command")}
	if _, why := decideOn(t, heuristic.New(), window(hand...), twice...); strings.Contains(why, "lethal line") {
		t.Errorf("the second wipe is cast with Y'shtola gone; there is no kill: %s", why)
	}
	if _, why := decideOn(t, heuristic.NewWithConfig(off), window(hand...), twice...); !strings.Contains(why, "lethal line") {
		t.Errorf("switch off: want the old double count to call it lethal: %s", why)
	}
}

// #9047 and #9045: a spell a Chalice of the Void counters, or one whose
// target's trigger kills the bot first, is no piece of the kill.
func TestNoLineThroughACounteredOrDeadlyCast(t *testing.T) {
	line := func(p *heuristic.Policy, life int, foe ...protocol.CardView) bool {
		veyran := creature(cardID(30), 0, "Veyran, Voice of Duality", 2, 2, sick())
		veyran.Purpose = &protocol.PurposeView{InstantSorceryExtraTriggers: 1}
		flame := castPayer(cardID(1), "Kessig Flamebreather", "noncreature", 1)
		strike := lightningStrike(cardID(3))
		v := newView([]protocol.PlayerView{newSeat(0, withHand(flame, strike), withLife(life)), newSeat(1, withLife(5)), newSeat(2, withLife(30))},
			withBattlefield(append(append(mountains(6, 40), veyran), foe...)...), withTurn(9, 0, "precombat_main"))
		_, why := decideOn(t, p, v, passMove(0),
			castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat1", playerTarget(1)),
			castMove(t, 0, cardID(1), "Cast Kessig Flamebreather"))
		return strings.Contains(why, "lethal line")
	}
	ley := punisher(cardID(31), 1, "Leyline of Combustion", 0, protocol.TargetPunishView{Damage: 2, Hits: "targeter", Watches: "you_or_your_permanents", OpponentsOnly: true})
	for _, tc := range []struct {
		name string
		life int
		foe  protocol.CardView
		off  *heuristic.Policy
	}{
		{"Chalice on 2", 20, chalice(cardID(31), 1, 2), blindToChalice()},
		{"Leyline at 2 life", 2, ley, freeTargetPunishers()},
	} {
		if !line(tc.off, tc.life, tc.foe) {
			t.Errorf("%s: no line with the switch off; the test shows no difference", tc.name)
		}
		if line(heuristic.New(), tc.life, tc.foe) {
			t.Errorf("%s: the line runs through a spell that never resolves", tc.name)
		}
	}
	if !line(heuristic.New(), 20, chalice(cardID(31), 1, 3)) || !line(heuristic.New(), 20, ley) {
		t.Error("a Chalice on 3, or a Leyline at 20 life, stops no kill")
	}
}
