package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_combat_test.go — #8300, Config.LandfallCombatPayoffFirst
// (landfall_combat.go): judged117's seed 11710103, round 9, played two
// lands before Moraug, Fury of Akoum, and lost both landfall combats.

// moraug is Moraug's shape: a {4}{R}{R} 6/6 whose landfall row adds a
// combat phase that untaps every creature its controller controls.
func moraug(id string, controller int, landfall bool) protocol.CardView {
	c := creature(id, controller, "Moraug, Fury of Akoum", 6, 6)
	c.TypeLine, c.ManaCost = "Legendary Creature — Minotaur Warrior", "{4}{R}{R}"
	c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{
		Kind: "triggered", Label: "Moraug, Fury of Akoum — additional combat phase, untap all creatures you control",
		Landfall: landfall,
		Purpose:  &protocol.PurposeView{ExtraCombat: 1, ExtraCombatAttackers: "untapped"},
	})
	return c
}

func TestLandfallCombatPayoffIsCastBeforeTheLand(t *testing.T) {
	for _, step := range []string{"precombat_main", "postcombat_main"} {
		t.Run(step, func(t *testing.T) {
			in := payoffBeforeLand(t, 6, moraug(cardID(22), 0, true))
			in.View.Turn.Step = step
			off := withConfig(func(c *heuristic.Config) { c.LandfallCombatPayoffFirst = false })
			if d := decide(t, off, in); in.Moves[d.Index].Kind != legal.KindLand {
				t.Fatalf("back-out chose %q (%s); want it to reproduce the land before Moraug", chose(t, in, d), d.Reason)
			}
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Cast Moraug, Fury of Akoum" {
				t.Errorf("chose %q (%s); want Moraug cast before the land", got, d.Reason)
			}
		})
	}
}

// A row the server does not mark as landfall (an attack trigger that adds
// a combat, Hellkite Charger's shape) is no landfall payoff.
func TestExtraCombatRowThatIsNotLandfallKeepsTheLandFirst(t *testing.T) {
	in := payoffBeforeLand(t, 6, moraug(cardID(22), 0, false))
	d := decide(t, heuristic.New(), in)
	if in.Moves[d.Index].Kind != legal.KindLand {
		t.Errorf("chose %q (%s); want the land first, the row is no landfall row", chose(t, in, d), d.Reason)
	}
}

// The usual guard still holds: Moraug first must not leave the turn's
// biggest other cast unpaid.
func TestLandfallCombatPayoffKeepsTheBiggestCast(t *testing.T) {
	big := creature(cardID(23), 0, "Seven Drop", 7, 7)
	big.TypeLine, big.ManaCost = "Creature — Giant", "{6}{R}"
	in := payoffBeforeLand(t, 7, moraug(cardID(22), 0, true), big)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == "Cast Moraug, Fury of Akoum" {
		t.Errorf("chose %q (%s); want the land or the seven-drop, Moraug first leaves two of eight mana", got, d.Reason)
	}
}

// moraugOut is seat 0's `step` with Moraug and `team` on its battlefield,
// four Mountains, and a Mountain in hand; each opponent is at `life`.
func moraugOut(t *testing.T, step string, life int, team ...protocol.CardView) aiseat.Input {
	t.Helper()
	mountain := land(cardID(30), 0)
	bf := append(manaLands(4, 0, 100), moraug(cardID(22), 0, true))
	bf = append(bf, team...)
	opp := func(i int) protocol.PlayerView {
		s := newSeat(i, withHandCount(4))
		s.Life = life
		return s
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(mountain)), opp(1), opp(2), opp(3)},
		withBattlefield(bf...),
		withTurn(9, 0, step),
	)
	return input(0, v, passMove(0), landMove(t, 0, mountain.InstanceID))
}

func TestLandfallCombatHoldsTheLandForAfterCombat(t *testing.T) {
	team := []protocol.CardView{creature(cardID(40), 0, "Grizzly Bears", 2, 2), creature(cardID(41), 0, "Hill Giant", 3, 3)}
	in := moraugOut(t, "precombat_main", 20, team...)
	off := withConfig(func(c *heuristic.Config) { c.LandfallCombatHoldsLand = false })
	if d := decide(t, off, in); in.Moves[d.Index].Kind != legal.KindLand {
		t.Fatalf("back-out chose %q (%s); want it to reproduce the land in the precombat main", chose(t, in, d), d.Reason)
	}
	d := decide(t, heuristic.New(), in)
	if in.Moves[d.Index].Kind != legal.KindPass {
		t.Errorf("chose %q (%s); want the land held for the postcombat main", chose(t, in, d), d.Reason)
	}
	// After combat the land is played: its combat untaps the team.
	post := moraugOut(t, "postcombat_main", 20, team...)
	if d := decide(t, heuristic.New(), post); post.Moves[d.Index].Kind != legal.KindLand {
		t.Errorf("postcombat chose %q (%s); want the land drop", chose(t, post, d), d.Reason)
	}
}

// With nothing that can attack (Moraug itself is summoning sick, the
// Wall has defender) the land goes down at once.
func TestLandfallCombatWithNoAttackersPlaysTheLand(t *testing.T) {
	wall := creature(cardID(40), 0, "Wall of Stone", 0, 8, keywords("defender"))
	in := moraugOut(t, "precombat_main", 20, wall)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Moraug, Fury of Akoum" {
			c.SummoningSick = true
		}
	}
	d := decide(t, heuristic.New(), in)
	if in.Moves[d.Index].Kind != legal.KindLand {
		t.Errorf("chose %q (%s); want the land, nothing can attack in the added combat", chose(t, in, d), d.Reason)
	}
}

// After combat, a spell that puts two lands onto the battlefield is two
// combats with the team untapped (Config.LandfallCombatPricesLands).
func TestLandfallCombatPricesALandPut(t *testing.T) {
	team := []protocol.CardView{creature(cardID(40), 0, "Grizzly Bears", 2, 2), creature(cardID(41), 0, "Hill Giant", 3, 3)}
	in := moraugOut(t, "postcombat_main", 20, team...)
	harrow := creature(cardID(50), 0, "Harrow", 0, 0)
	harrow.TypeLine, harrow.ManaCost, harrow.Power, harrow.Toughness = "Instant", "{2}{G}", 0, 0
	harrow.Purpose = &protocol.PurposeView{Lands: 2}
	ogre := creature(cardID(51), 0, "Gray Ogre", 3, 3)
	ogre.TypeLine, ogre.ManaCost = "Creature — Ogre", "{2}{R}"
	in.View.Seats[0].Hand.Cards = []protocol.CardView{harrow, ogre}
	in.View.Seats[0].Hand.Count = 2
	cast := func(c protocol.CardView) legal.Move {
		m := castMove(t, 0, c.InstanceID, "Cast "+c.Name)
		m.Cost = &legal.MoveCost{Mana: c.ManaCost}
		return m
	}
	in.Moves = []legal.Move{passMove(0), cast(harrow), cast(ogre)}
	off := withConfig(func(c *heuristic.Config) { c.LandfallCombatPricesLands = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Gray Ogre" {
		t.Fatalf("back-out chose %q; want it to reproduce the Ogre over the land put", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Harrow" {
		t.Errorf("chose %q (%s); want Harrow, its two lands are two combats", got, d.Reason)
	}
}
