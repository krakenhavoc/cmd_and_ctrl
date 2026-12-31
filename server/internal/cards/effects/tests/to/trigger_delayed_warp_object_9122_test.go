package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_delayed_warp_object_9122_test.go — #9122: which object warp's end-step exile
// takes, and from which turn its owner may cast the card, played with real
// cards.

func w9122Card(p *game.Player, name, line, cost string, pow, tou int) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: line, ManaCost: cost, OracleID: effectstest.OracleByName(name),
		Power: pow, Toughness: tou, Owner: p.ID, Controller: p.ID}
}

// w9122Cast casts a card from me's hand for its mana cost and resolves it.
func w9122Cast(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, mana string, targets ...uuid.UUID) {
	t.Helper()
	effectstest.FloatForTest(g, me, mana)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(targets...)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func w9122Instant(t *testing.T, g *game.Game, me *game.Player, name, cost, mana string, target uuid.UUID) {
	t.Helper()
	c := w9122Card(me, name, "Instant", cost, 0, 0)
	me.Hand.PushTop(c)
	w9122Cast(t, g, me, c.InstanceID, mana, target)
}

// w9122Warp casts Weftstalker Ardent for its warp cost.
func w9122Warp(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	c := w9122Card(me, "Weftstalker Ardent", "Creature — Drix Artificer", "{2}{R}", 2, 3)
	me.Hand.PushTop(c)
	effectstest.FloatForTest(g, me, "R")
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Strict: true, AlternativeCost: "warp"}); err != nil {
		t.Fatalf("warp cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(c.InstanceID) {
		t.Fatal("the warped creature did not enter")
	}
	return c.InstanceID
}

var w9122Backs = map[string]func(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID){
	"Cloudshift": func(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
		w9122Instant(t, g, me, "Cloudshift", "{W}", "W", id)
	},
	"Undying Malice and Murder": func(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
		w9122Instant(t, g, me, "Undying Malice", "{B}", "B", id)
		w9122Instant(t, g, me, "Murder", "{1}{B}{B}", "BBB", id)
	},
	"Unsummon and a cast for its mana cost": func(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
		w9122Instant(t, g, me, "Unsummon", "{U}", "U", id)
		w9122Cast(t, g, me, id, "RRR")
	},
}

// CR 702.185a exiles "the permanent this spell becomes". One that left and
// came back is a new object (CR 400.7), and stays.
func TestAWarpedCreatureThatLeftAndCameBackStays(t *testing.T) {
	parallelUnlessRace(t)
	for name, back := range w9122Backs {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.AdvanceToMain(t, g)
			id := w9122Warp(t, g, me)
			before, _ := g.LookupCardForEffect(id)
			back(t, g, me, id)
			now := effectstest.BattlefieldIDsNamed(g, "Weftstalker Ardent")
			if len(now) != 1 {
				t.Fatalf("%d on the battlefield, want the returned one", len(now))
			}
			if after, _ := g.LookupCardForEffect(now[0]); now[0] == id && after.ObjectEpoch == before.ObjectEpoch {
				t.Fatal("it never left")
			}
			effectstest.AdvanceTo(t, g, game.StepEnd)
			effectstest.PassPriorityAroundTable(t, g)
			if !g.Battlefield.Contains(now[0]) {
				t.Errorf("the new object left at the end step (in exile %v), want it to stay", g.Exile.Contains(now[0]))
			}
		})
	}
}

// A restore point written before the pins names the card by ID alone, and its
// trigger resolves as it did then.
func TestAnUnpinnedWarpTriggerExilesByID(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	id := w9122Warp(t, g, me)
	w9122Unpinned(g)
	w9122Backs["Unsummon and a cast for its mana cost"](t, g, me, id)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(id) {
		t.Error("the unpinned trigger did not exile the card it lists")
	}
}

// CR 702.185a: the owner may cast the card "after the current turn has
// ended", the turn it was exiled on. Vedalken Orrery lets a creature be warped
// in an end step, whose exile is a turn later. An older restore point's
// trigger carries a floor one past the turn of the cast, which the exile's own
// floor is later than.
func TestACardWarpedInAnEndStepWaitsForTheTurnAfterItsExile(t *testing.T) {
	for name, unpinned := range map[string]bool{"a new trigger": false, "an older restore point's trigger": true} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			seat := g.Turn.ActiveSeat
			me := g.Seats[seat]
			effectstest.AdvanceToMain(t, g)
			effectstest.PushCatalogPermanent(g, me.ID, "Vedalken Orrery", "Artifact", effectstest.OracleByName("Vedalken Orrery"), false)
			effectstest.AdvanceTo(t, g, game.StepEnd)
			castOn := g.Turn.Seq
			id := w9122Warp(t, g, me)
			if unpinned {
				w9122Unpinned(g)
			}
			for i := 0; i < 80 && !g.Exile.Contains(id); i++ {
				if _, err := g.AdvanceStep(); err != nil {
					t.Fatalf("AdvanceStep: %v", err)
				}
				effectstest.PassPriorityAroundTable(t, g)
			}
			exiledOn := g.Turn.Seq
			if !g.Exile.Contains(id) || g.Turn.Step != game.StepEnd || exiledOn != castOn+1 {
				t.Fatalf("exiled %v on turn %d at %s, want turn %d's end step", g.Exile.Contains(id), exiledOn, g.Turn.Step, castOn+1)
			}
			if p := g.CastPermissionOnCardByIDForEffect(id); p == nil || p.NotBeforeSeq != exiledOn+1 {
				t.Fatalf("permission %+v, want one from turn %d on", p, exiledOn+1)
			}
			for i := 0; i < 4 && g.Turn.PriorityHolder != seat; i++ {
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
			}
			if g.Turn.Step != game.StepEnd || g.Turn.Seq != exiledOn {
				t.Fatalf("left the end step: turn %d %s", g.Turn.Seq, g.Turn.Step)
			}
			effectstest.FloatForTest(g, me, "RRR")
			if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
				t.Error("cast from exile on the turn it was exiled")
			}
			effectstest.AdvanceToUpkeepOf(t, g, (seat+2)%len(g.Seats))
			effectstest.FloatForTest(g, me, "RRR")
			for i := 0; i < 4 && g.Turn.PriorityHolder != seat; i++ {
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
			}
			if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, FromZone: "exile"}); err != nil {
				t.Errorf("cast from exile on the turn after its exile: %v", err)
			}
		})
	}
}
