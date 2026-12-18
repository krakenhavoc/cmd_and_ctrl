package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// target_outcomes_test.go is #6763's Config.PriceTargetOutcomes: the pick
// of the bot's own trigger priced by what its label says happens to it.
// Each test is one of the round-10 judged windows cut down to the cards
// that decide it, and checks the old price still made the wrong pick.

func noTargetOutcomes() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceTargetOutcomes = false
	return heuristic.NewWithConfig(c)
}

// outcomeView is the bot's own trigger from src asking for one target,
// its label in the SharedTargetKey.
func outcomeView(src, label string, seats []protocol.PlayerView, bf ...protocol.CardView) protocol.GameView {
	return newView(seats,
		withBattlefield(bf...),
		withTurn(8, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target",
			Source: src, SharedTargetKey: src + "|triggered|0|" + label + "|step0",
			PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		}))
}

// judged-2031b6dd-487-s2: the 2/3 Voracious Hydra's fight kills the 2/2
// Veyran and survives; against the 2/4 Ledger Shredder it deals 2 and
// kills nothing.
func TestAFightGoesWhereTheBotsCreatureKills(t *testing.T) {
	hydra := creature(cardID(1), 0, "Voracious Hydra", 2, 3)
	shredder := creature(cardID(2), 1, "Ledger Shredder", 2, 4, func(c *protocol.CardView) {
		c.Abilities = []string{"flying"}
		c.ManaCost = "{1}{U}"
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Connive"}}
		c.Counters = map[string]int{"+1/+1": 1}
	})
	veyran := creature(cardID(3), 1, "Veyran, Voice of Duality", 2, 2, func(c *protocol.CardView) { c.ManaCost = "{1}{U}{R}" })
	in := input(0, outcomeView(hydra.InstanceID, "Voracious Hydra — double its +1/+1 counters, or fight a creature you don't control",
		[]protocol.PlayerView{newSeat(0), newSeat(1)}, hydra, shredder, veyran),
		choiceMove(t, 0, "pick", "fight Ledger Shredder", map[string]any{"target": cardTarget(shredder.InstanceID)}),
		choiceMove(t, 0, "pick", "fight Veyran", map[string]any{"target": cardTarget(veyran.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "fight Veyran" {
		t.Errorf("the heuristic chose %q, want Veyran, which the Hydra kills", got)
	}
	if got := chose(t, in, decide(t, noTargetOutcomes(), in)); got != "fight Ledger Shredder" {
		t.Errorf("with PriceTargetOutcomes off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// judged-011aba2d-2022-s2: Apex Altisaur fighting the 21/21 Drakuseth
// just dies; a 3/3 dies to it and the Altisaur lives.
func TestAFightDoesNotFeedTheBotsCreatureToABiggerOne(t *testing.T) {
	altisaur := creature(cardID(1), 0, "Apex Altisaur", 10, 10)
	drakuseth := creature(cardID(2), 1, "Drakuseth, Maw of Flames", 21, 21, func(c *protocol.CardView) {
		c.ManaCost = "{4}{R}{R}{R}"
		c.Abilities = []string{"flying", "trample"}
	})
	brass := creature(cardID(3), 1, "Admiral Brass, Unsinkable", 3, 3, func(c *protocol.CardView) { c.ManaCost = "{2}{U}{B}{R}" })
	in := input(0, outcomeView(altisaur.InstanceID, "Apex Altisaur — it fights up to one target creature you don't control",
		[]protocol.PlayerView{newSeat(0), newSeat(1)}, altisaur, drakuseth, brass),
		choiceMove(t, 0, "pick", "fight Drakuseth", map[string]any{"target": cardTarget(drakuseth.InstanceID)}),
		choiceMove(t, 0, "pick", "fight Admiral Brass", map[string]any{"target": cardTarget(brass.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "fight Admiral Brass" {
		t.Errorf("the heuristic chose %q, want Admiral Brass, a fight the Altisaur wins", got)
	}
	if got := chose(t, in, decide(t, noTargetOutcomes(), in)); got != "fight Drakuseth" {
		t.Errorf("with PriceTargetOutcomes off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// judged-82e0ed6c-2043-s0: Raging Regisaur's undeclared 1 damage does
// not kill a 4/3 with 1 damage marked, so it goes at the 5-life seat.
func TestAnUndeclaredPingGoesAtTheSeatNearDeath(t *testing.T) {
	regisaur := creature(cardID(1), 0, "Raging Regisaur", 4, 4, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to any target"}}
	})
	demon := creature(cardID(2), 1, "Vampire Demon", 4, 3, func(c *protocol.CardView) {
		c.IsToken = true
		c.DamageMarked = 1
		c.Abilities = []string{"flying"}
	})
	in := input(0, outcomeView(regisaur.InstanceID, "Raging Regisaur — 1 damage to any target",
		[]protocol.PlayerView{newSeat(0), newSeat(1, withLife(5))}, regisaur, demon),
		choiceMove(t, 0, "pick", "ping the Demon", map[string]any{"target": cardTarget(demon.InstanceID)}),
		choiceMove(t, 0, "pick", "ping Seat1", map[string]any{"target": playerTarget(1)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "ping Seat1" {
		t.Errorf("the heuristic chose %q, want the seat at 5 life", got)
	}
	if got := chose(t, in, decide(t, noTargetOutcomes(), in)); got != "ping the Demon" {
		t.Errorf("with PriceTargetOutcomes off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// judged-1b836a92-1493-s0: Niv-Mizzet's declared ping goes at the seat
// on 4, not the healthier leader on 17.
func TestADeclaredPingGoesAtTheSeatNearDeath(t *testing.T) {
	niv := creature(cardID(1), 0, "Niv-Mizzet, Parun", 5, 5, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to any target",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 1}}}}}
	})
	big := creature(cardID(2), 1, "Sun Titan", 6, 6)
	in := input(0, outcomeView(niv.InstanceID, "Niv-Mizzet, Parun — 1 damage to any target",
		[]protocol.PlayerView{newSeat(0), newSeat(1, withLife(17)), newSeat(2, withLife(4))}, niv, big),
		choiceMove(t, 0, "pick", "ping Seat1", map[string]any{"target": playerTarget(1)}),
		choiceMove(t, 0, "pick", "ping Seat2", map[string]any{"target": playerTarget(2)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "ping Seat2" {
		t.Errorf("the heuristic chose %q, want the seat at 4 life", got)
	}
	if got := chose(t, in, decide(t, noTargetOutcomes(), in)); got != "ping Seat1" {
		t.Errorf("with PriceTargetOutcomes off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// judged-d4ec7ff4-1053-s3: Terastodon's Elephant goes to the destroyed
// permanent's controller, so the bot breaks its own tapped Forest for a
// 3/3, not an opponent's Plains that hands them one.
func TestTerastodonsElephantGoesToItsController(t *testing.T) {
	tera := creature(cardID(1), 0, "Terastodon", 9, 9)
	forest := land(cardID(2), 0, tapped(), func(c *protocol.CardView) { c.Name = "Forest"; c.TypeLine = "Basic Land — Forest" })
	plains := land(cardID(3), 1, func(c *protocol.CardView) { c.Name = "Plains"; c.TypeLine = "Basic Land — Plains" })
	in := input(0, outcomeView(tera.InstanceID, "Terastodon — destroy up to three noncreature permanents, Elephants for their controllers",
		[]protocol.PlayerView{newSeat(0), newSeat(1)}, tera, forest, plains),
		choiceMove(t, 0, "pick", "destroy Plains", map[string]any{"target": cardTarget(plains.InstanceID)}),
		choiceMove(t, 0, "pick", "destroy Forest", map[string]any{"target": cardTarget(forest.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "destroy Forest" {
		t.Errorf("the heuristic chose %q, want its own Forest for the Elephant", got)
	}
	if got := chose(t, in, decide(t, noTargetOutcomes(), in)); got != "destroy Plains" {
		t.Errorf("with PriceTargetOutcomes off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// judged-12392e06-1919-s2: Druid Class animates an untapped land, which
// can attack this turn.
func TestAnAnimatedLandIsOneThatCanAttack(t *testing.T) {
	class := protocol.CardView{InstanceID: cardID(1), Name: "Druid Class", Owner: seatID(0).String(), Controller: seatID(0).String(), TypeLine: "Enchantment — Class", KnownByYou: true}
	marsh := land(cardID(2), 0, tapped(), func(c *protocol.CardView) { c.Name = "Smoldering Marsh" })
	path := land(cardID(3), 0, func(c *protocol.CardView) { c.Name = "Path of Ancestry"; c.TypeLine = "Land" })
	in := input(0, outcomeView(class.InstanceID, "Druid Class — level 3: target land you control becomes a creature with haste",
		[]protocol.PlayerView{newSeat(0), newSeat(1)}, class, marsh, path),
		choiceMove(t, 0, "pick", "animate Smoldering Marsh", map[string]any{"target": cardTarget(marsh.InstanceID)}),
		choiceMove(t, 0, "pick", "animate Path of Ancestry", map[string]any{"target": cardTarget(path.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "animate Path of Ancestry" {
		t.Errorf("the heuristic chose %q, want the untapped land", got)
	}
	if got := chose(t, in, decide(t, noTargetOutcomes(), in)); got != "animate Smoldering Marsh" {
		t.Errorf("with PriceTargetOutcomes off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// judged-a50cd815-534-s2: Bojuka Bog exiles the graveyard with three
// cards and a creature in it, not the leader's lone Cultivate.
func TestBojukaBogHitsTheGraveyardWorthExiling(t *testing.T) {
	bog := land(cardID(1), 0, func(c *protocol.CardView) { c.Name = "Bojuka Bog"; c.TypeLine = "Land" })
	cultivate := protocol.CardView{InstanceID: cardID(10), Name: "Cultivate", TypeLine: "Sorcery", Owner: seatID(1).String()}
	feeder := protocol.CardView{InstanceID: cardID(11), Name: "Carrion Feeder", TypeLine: "Creature — Zombie", Power: 1, Toughness: 1, Owner: seatID(2).String()}
	s1 := protocol.CardView{InstanceID: cardID(12), Name: "Island", TypeLine: "Basic Land — Island", Owner: seatID(2).String()}
	s2 := protocol.CardView{InstanceID: cardID(13), Name: "Opt", TypeLine: "Instant", Owner: seatID(2).String()}
	// Seat1 leads the table on board, so the old price aims there.
	angel := creature(cardID(4), 1, "Serra Angel", 4, 4, func(c *protocol.CardView) { c.ManaCost = "{3}{W}{W}" })
	in := input(0, outcomeView(bog.InstanceID, "Bojuka Bog — exile target player's graveyard",
		[]protocol.PlayerView{newSeat(0), newSeat(1, withGraveyard(cultivate)), newSeat(2, withGraveyard(feeder, s1, s2))}, bog, angel),
		choiceMove(t, 0, "pick", "exile Seat1's graveyard", map[string]any{"target": playerTarget(1)}),
		choiceMove(t, 0, "pick", "exile Seat2's graveyard", map[string]any{"target": playerTarget(2)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "exile Seat2's graveyard" {
		t.Errorf("the heuristic chose %q, want the fuller graveyard", got)
	}
	if got := chose(t, in, decide(t, noTargetOutcomes(), in)); got != "exile Seat1's graveyard" {
		t.Errorf("with PriceTargetOutcomes off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// judged-6a4f9843-2707-s2 (#6715's leftover): Liliana of the Dark Realms'
// −3 with three Swamps does not kill a 25/23, so it is not priced as
// removal of it; a 2/2 it does kill still is.
func TestLilianasShrinkIsRemovalOnlyWhereItKills(t *testing.T) {
	label := "−3: Target creature gets +X/+X or -X/-X until end of turn, where X is the number of Swamps you control."
	minusThree := -3
	lili := protocol.CardView{
		InstanceID: cardID(1), Name: "Liliana of the Dark Realms", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Liliana", ManaCost: "{2}{B}{B}", KnownByYou: true, Counters: map[string]int{"loyalty": 3},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Label: label, LoyaltyCost: &minusThree, SorcerySpeed: true, TargetMode: "creature"}},
		AbilityRows:        []protocol.AbilityRowView{{Kind: "activated", Label: label}},
	}
	swamp := func(i int) protocol.CardView {
		return land(cardID(10+i), 0, tapped(), func(c *protocol.CardView) { c.Name = "Swamp"; c.TypeLine = "Basic Land — Swamp" })
	}
	giant := creature(cardID(2), 1, "Swamp", 25, 23, func(c *protocol.CardView) { c.TypeLine = "Basic Land Creature — Swamp" })
	bear := creature(cardID(3), 1, "Grizzly Bears", 2, 2, func(c *protocol.CardView) { c.ManaCost = "{1}{G}" })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(lili, swamp(0), swamp(1), swamp(2), giant, bear),
		withTurn(9, 0, "precombat_main"))
	in := input(0, v,
		activateMove(t, 0, lili.InstanceID, "−3 at the 25/23", nil, cardTarget(giant.InstanceID)),
		activateMove(t, 0, lili.InstanceID, "−3 at the Bears", nil, cardTarget(bear.InstanceID)),
		passMove(0),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "−3 at the Bears" {
		t.Errorf("the heuristic chose %q, want the Bears, which -3/-3 kills", got)
	}
	if got := chose(t, in, decide(t, noTargetOutcomes(), in)); got != "−3 at the 25/23" {
		t.Errorf("with PriceTargetOutcomes off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
