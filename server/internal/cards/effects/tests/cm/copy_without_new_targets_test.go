package testscm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 707.10c: only "some effects copy a spell or ability and state that its
// controller may choose new targets for the copy". Reflections of Littjara
// doesn't state it: "Whenever you cast a spell of the chosen type, copy that
// spell." The copy keeps the original's targets (CR 707.10).

const (
	copyNoNewTargetsReflections = "c3fdfb94-2d10-4743-864c-a59fdd57d8b7"
	copyNoNewTargetsChandra     = "53231b31-fb3c-4b30-bfe9-0ee8e754247b"
	copyNoNewTargetsTarfire     = "f07b821c-bbc1-4def-b009-6c03689478d0"
)

func TestReflectionsOfLittjaraDoesNotOfferNewTargets(t *testing.T) {
	for _, c := range []struct {
		name, typeLine, oracle string
		offers                 bool
	}{
		// Control, passes today: this one says "You may choose new targets".
		{"Chandra, Hope's Beacon", "Legendary Planeswalker — Chandra", copyNoNewTargetsChandra, true},
		{"Reflections of Littjara", "Enchantment", copyNoNewTargetsReflections, false},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
		id := effectstest.PushTestPermanent(g, me.ID, game.Card{
			Name: c.name, TypeLine: c.typeLine, OracleID: c.oracle, Counters: map[string]int{"loyalty": 5},
		})
		g.WithWriteLock(func() { g.SetNamedTribeForEffect(id, "Goblin") })
		life := opp.Life
		effectstest.CastCatalogSpell(t, g, "Tarfire", "Kindred Instant — Goblin", copyNoNewTargetsTarfire,
			[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CopyPromptFor(g, me.ID) != nil; got != c.offers {
			t.Errorf("%s: new targets offered for the copy %v, want %v", c.name, got, c.offers)
		}
		if !c.offers {
			if got := life - opp.Life; got != 4 {
				t.Errorf("%s: %d damage to the original's target, want 4 (Tarfire and its copy)", c.name, got)
			}
		}
	}
}

const (
	copyNoNewTargetsRiku      = "d5f626b2-162f-4388-8f0c-93aa33ce390c"
	copyNoNewTargetsDrafna    = "ed2e8718-4b20-4310-96ce-05a29a24ef32"
	copyNoNewTargetsLithoform = "0bf299da-1854-4153-baea-3cee2eb01ee8"
	copyNoNewTargetsAura      = "test-copy-no-new-targets-aura"
)

// Riku and Riku: "{U}{R}: Copy target instant or sorcery spell you control."
// The controls are Lithoform Engine's second ability, which goes on to say
// "You may choose new targets for the copy."
func TestRikuAndRikuDoesNotOfferNewTargets(t *testing.T) {
	for _, c := range []struct {
		name, typeLine, oracle string
		ability                int
		offers                 bool
	}{
		{"Lithoform Engine", "Legendary Artifact", copyNoNewTargetsLithoform, 1, true},
		{"Riku and Riku", "Legendary Creature — Human Wizard", copyNoNewTargetsRiku, 0, false},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
		id := effectstest.B12Push(g, me.ID, c.name, c.typeLine, c.oracle, 2, 2)
		life := opp.Life
		bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.PlayerRefs(opp.ID))
		effectstest.B10AddMana(me, "U", "R", "C")
		if err := effectstest.ActivateOn(t, g, me.ID, id, c.ability, bolt); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CopyPromptFor(g, me.ID) != nil; got != c.offers {
			t.Errorf("%s: new targets offered for the copy %v, want %v", c.name, got, c.offers)
		}
		if !c.offers {
			if got := life - opp.Life; got != 6 {
				t.Errorf("%s: %d damage, want 6 (the Bolt and its copy)", c.name, got)
			}
		}
	}
}

// Drafna: "{3}, {T}: Copy target artifact spell you control." Lithoform
// Engine's third ability is the same sentence over a permanent spell. The
// spell is an artifact Aura, the only artifact spells with a target.
func TestDrafnaAndLithoformDoNotOfferNewTargetsForAnAura(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: copyNoNewTargetsAura, Name: "Test Plating", Completeness: effects.CompletenessFull,
		Targets: effects.TargetCreature("target creature"),
	})
	for _, c := range []struct {
		name, typeLine, oracle string
		ability                int
	}{
		{"Drafna, Founder of Lat-Nam", "Legendary Creature — Human Artificer Advisor", copyNoNewTargetsDrafna, 1},
		{"Lithoform Engine", "Legendary Artifact", copyNoNewTargetsLithoform, 2},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		id := effectstest.B12Push(g, me.ID, c.name, c.typeLine, c.oracle, 2, 2)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 2)
		aura := effectstest.CastCatalogSpell(t, g, "Test Plating", "Artifact Enchantment — Aura", copyNoNewTargetsAura, effectstest.CardRefs(bear))
		effectstest.B10AddMana(me, "C", "C", "C", "C")
		if err := effectstest.ActivateOn(t, g, me.ID, id, c.ability, aura); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.CopyPromptFor(g, me.ID) != nil {
			t.Errorf("%s: new targets were offered for the copy", c.name)
		}
		on := 0
		for _, p := range g.Battlefield.Cards {
			if p.Name == "Test Plating" && p.AttachedTo.ID == bear {
				on++
			}
		}
		if on != 2 {
			t.Errorf("%s: %d Test Platings on the Bear, want 2 (the Aura and its copy)", c.name, on)
		}
	}
}
