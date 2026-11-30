package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b874_test.go — Legends, S82 OLD batch 874 (#5639): each test plays the
// real catalog entry through the real cast, activation and trigger paths.
// (Rasputin Dreamweaver is skipped, see the commit.)

const (
	oldB874Blue    = "79e91e8a-cee7-411b-b0a3-d3383c0d4a43"
	oldB874Red     = "8ceb295c-a611-4ac7-940b-557bf60f8a8b"
	oldB874Green   = "b953d19f-6ba7-4aee-b353-c60dc9572610"
	oldB874White   = "cf58682f-c305-4803-b54b-37f0841788e9"
	oldB874Delude  = "e23ba169-4eb5-4083-a199-ac7e3026e67f"
	oldB874Hallows = "ebed900f-6de3-4ae7-9795-fae34882298d"
)

func TestOldB874EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB874Blue: "Blue Mana Battery", oldB874Red: "Red Mana Battery", oldB874Green: "Green Mana Battery",
		oldB874White: "White Mana Battery", oldB874Delude: "Glyph of Delusion", oldB874Hallows: "All Hallow's Eve",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldB874ManaBatteriesBankAndPayOutTheirColor(t *testing.T) {
	for _, tc := range []struct{ name, oracle, color string }{
		{"Blue Mana Battery", oldB874Blue, "U"},
		{"Red Mana Battery", oldB874Red, "R"},
		{"Green Mana Battery", oldB874Green, "G"},
		{"White Mana Battery", oldB874White, "W"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			bat := effectstest.B12Push(g, me.ID, tc.name, "Artifact", tc.oracle, 0, 0)
			effectstest.AdvanceToMain(t, g)
			effectstest.B06AddMana(me, "C", "C")
			if err := g.ActivateCatalogAbility(me.ID, bat, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
				t.Fatalf("bank: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.CounterCount(g, bat, game.CounterCharge); got != 1 {
				t.Fatalf("%d charge counters, want 1", got)
			}
			effectstest.AddCountersForTest(g, bat, game.CounterCharge, 2)
			g.WithWriteLock(func() { effectstest.UntapForTest(g, bat) })
			me.ManaPool = nil
			effectstest.ActivateManaFor(t, g, me.ID, bat, 0, game.ManaAbilityParams{CounterCounts: []int{3}})
			if got := effectstest.PoolColours(me); got[tc.color] != 4 || me.ManaPool.Total() != 4 {
				t.Errorf("pool %v, want four {%s}", got, tc.color)
			}
			if got := effectstest.CounterCount(g, bat, game.CounterCharge); got != 0 {
				t.Errorf("%d charge counters left, want 0", got)
			}
		})
	}
}

func TestOldB874AllHallowsEveCountsDownThenReturnsEveryCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.GraveyardCardOf(g, me, "My Bear", "Creature — Bear", "", "")
	theirs := effectstest.GraveyardCardOf(g, opp, "Their Bear", "Creature — Bear", "", "")
	spell := effectstest.GraveyardCardOf(g, me, "A Sorcery", "Sorcery", "", "")
	id := effectstest.TdCastFromHand(t, g, game.Card{Name: "All Hallow's Eve", TypeLine: "Sorcery", OracleID: oldB874Hallows}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(id)
	if !ok || c.Counters["scream"] != 2 {
		t.Fatalf("exiled with %d scream counters (found %v), want 2", c.Counters["scream"], ok)
	}
	effectstest.BeginUpkeep(t, g, opp.ID)
	if c, _ = g.LookupCardForEffect(id); c.Counters["scream"] != 2 {
		t.Errorf("an opponent's upkeep removed a counter: %d", c.Counters["scream"])
	}
	effectstest.BeginUpkeep(t, g, me.ID)
	if c, _ = g.LookupCardForEffect(id); c.Counters["scream"] != 1 {
		t.Fatalf("%d scream counters after one upkeep, want 1", c.Counters["scream"])
	}
	if g.Battlefield.Contains(mine) {
		t.Fatal("creatures returned too early")
	}
	effectstest.BeginUpkeep(t, g, me.ID)
	if !g.Battlefield.Contains(mine) || !g.Battlefield.Contains(theirs) {
		t.Error("each player's creature card did not return to the battlefield")
	}
	if g.Battlefield.Contains(spell) {
		t.Error("a noncreature card returned")
	}
	if !effectstest.InGraveyard(me, id) {
		t.Error("All Hallow's Eve is not in its owner's graveyard")
	}
}

func TestOldB874GlyphOfDelusionTapsDownTheCreatureAWallBlocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wall := effectstest.B12Push(g, opp.ID, "Test Wall", "Creature — Wall", "", 0, 5)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 3, 3)
	other := effectstest.B12Creature(g, me.ID, "Bystander", "Creature — Bear", 2, 2)
	effectstest.CrtBlock(g, wall, attacker, opp.ID)
	g.WithWriteLock(func() {
		w, _ := g.LookupCardForEffect(wall)
		a, _ := g.LookupCardForEffect(attacker)
		g.TurnTally.CombatBlocks = append(g.TurnTally.CombatBlocks, game.CombatBlockRecord{
			Blocker:  game.ObjectRef{ID: wall, Epoch: w.ObjectEpoch},
			Attacker: game.ObjectRef{ID: attacker, Epoch: a.ObjectEpoch},
		})
	})
	effectstest.AdvanceToMain(t, g)
	g.PlayerByIDForEffect(me.ID).Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Glyph of Delusion", TypeLine: "Instant", OracleID: oldB874Delude, ManaCost: "{U}", Owner: me.ID, Controller: me.ID})
	spell := me.Hand.Cards[len(me.Hand.Cards)-1].InstanceID
	effectstest.B06AddMana(me, "U")
	bad := []game.TargetRef{{Kind: game.TargetCard, ID: wall, Slot: 0}, {Kind: game.TargetCard, ID: other, Slot: 1}}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: bad}); err == nil {
		t.Fatal("a creature the Wall never blocked was accepted")
	}
	good := []game.TargetRef{{Kind: game.TargetCard, ID: wall, Slot: 0}, {Kind: game.TargetCard, ID: attacker, Slot: 1}}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: good}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, attacker, "glyph"); got != 3 {
		t.Fatalf("%d glyph counters, want 3 (its power)", got)
	}
	effectstest.BeginUpkeep(t, g, me.ID)
	if got := effectstest.CounterCount(g, attacker, "glyph"); got != 2 {
		t.Errorf("%d glyph counters after an upkeep, want 2", got)
	}
}
