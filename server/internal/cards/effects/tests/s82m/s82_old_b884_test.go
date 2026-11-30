package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b884_test.go — Antiquities, batch 884 (#5640): activated abilities.
// Each test plays the real catalog entry.

const (
	oldB884Rakalite   = "193c1671-328e-4f9c-836e-055f46c3aab0"
	oldB884Wand       = "2138533a-d33c-477a-9765-7369d1ec30b0"
	oldB884Obelisk    = "299ea6dd-79eb-4c25-a05d-ff6fcad663cf"
	oldB884Blacksmith = "80240b6b-d20d-4dfb-a2c5-c272c3b43a70"
	oldB884Amulet     = "8eca999e-f7f8-4354-b419-2df4249c4361"
	oldB884Sylex      = "95197f8f-c24e-4d13-a106-7186b3cc59e0"
	oldB884Candelabra = "c7c7bffa-442d-4ba5-b778-ad394c192f27"
	oldB884Priest     = "cb6465f9-dcf8-4258-aa18-661ad252b58b"
	oldB884Statue     = "cc1ba59c-bb70-4da9-bbd0-a466075f9053"
)

func TestOldB884EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB884Rakalite: "Rakalite", oldB884Wand: "Tawnos's Wand", oldB884Obelisk: "Obelisk of Undoing",
		oldB884Blacksmith: "Argivian Blacksmith", oldB884Amulet: "Amulet of Kroog", oldB884Sylex: "Golgothian Sylex",
		oldB884Candelabra: "Candelabra of Tawnos", oldB884Priest: "Priest of Yawgmoth", oldB884Statue: "Clay Statue",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v; want Full with none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func oldB884Damage(t *testing.T, g *game.Game, to uuid.UUID, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(uuid.New(), to, n); err != nil {
			t.Fatal(err)
		}
	})
}

func TestOldB884AmuletAndBlacksmithShieldTheirAmount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	amulet := effectstest.B12Push(g, me.ID, "Amulet of Kroog", "Artifact", oldB884Amulet, 0, 0)
	smith := effectstest.B12Push(g, me.ID, "Argivian Blacksmith", "Creature — Human Artificer", oldB884Blacksmith, 2, 2)
	golem := effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 3, 9)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 9)

	// The Blacksmith's ability targets an artifact creature only.
	if err := g.ActivateCatalogAbility(me.ID, smith, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("the Blacksmith shielded a creature that is not an artifact")
	}
	effectstest.Pr7Activate(t, g, me.ID, smith, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(golem)})
	oldB884Damage(t, g, golem, 5)
	if got := effectstest.DamageMarkedOn(g, golem); got != 3 {
		t.Errorf("5 damage into a 2-shield: marked %d, want 3", got)
	}

	// The Amulet shields one point of damage to any target: a creature, then a player.
	effectstest.AddPool(t, g, me.ID, "{C}{C}")
	effectstest.Pr7Activate(t, g, me.ID, amulet, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)})
	oldB884Damage(t, g, bear, 2)
	if got := effectstest.DamageMarkedOn(g, bear); got != 1 {
		t.Errorf("2 damage into a 1-shield: marked %d, want 1", got)
	}
	_ = opp
}

func TestOldB884AmuletShieldsAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	amulet := effectstest.B12Push(g, me.ID, "Amulet of Kroog", "Artifact", oldB884Amulet, 0, 0)
	effectstest.AddPool(t, g, me.ID, "{C}{C}")
	effectstest.Pr7Activate(t, g, me.ID, amulet, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)})
	before := opp.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(uuid.New(), opp.ID, 3) })
	if opp.Life != before-2 {
		t.Errorf("life %d, want %d", opp.Life, before-2)
	}
}

func TestOldB884RakaliteShieldsThenReturnsToHandAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rak := effectstest.B12Push(g, me.ID, "Rakalite", "Artifact", oldB884Rakalite, 0, 0)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 9)
	effectstest.AddPool(t, g, me.ID, "{C}{C}")
	effectstest.Pr7Activate(t, g, me.ID, rak, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)})
	oldB884Damage(t, g, bear, 3)
	if got := effectstest.DamageMarkedOn(g, bear); got != 2 {
		t.Errorf("3 damage into a 1-shield: marked %d, want 2", got)
	}
	if !g.Battlefield.Contains(rak) {
		t.Fatal("Rakalite returned before the end step")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rak) {
		t.Error("Rakalite is still on the battlefield after the end step began")
	}
	if !oldB884InZone(me.Hand, rak) {
		t.Error("Rakalite is not in its owner's hand")
	}
}

func TestOldB884TawnossWandNeedsPowerTwoOrLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	wand := effectstest.B12Push(g, me.ID, "Tawnos's Wand", "Artifact", oldB884Wand, 0, 0)
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 2, 2)
	big := effectstest.B12Creature(g, me.ID, "Big", "Creature — Bear", 3, 3)
	effectstest.AddPool(t, g, me.ID, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, wand, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(big)}); err == nil {
		t.Fatal("targeted a creature with power 3")
	}
	effectstest.Pr7Activate(t, g, me.ID, wand, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(small)})
	effectstest.AssertRestrictions(t, g, small, game.CantBeBlocked)
	effectstest.AssertRestrictions(t, g, big, 0)
}

func TestOldB884ObeliskReturnsOnlyAPermanentYouOwnAndControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	obelisk := effectstest.B12Push(g, me.ID, "Obelisk of Undoing", "Artifact", oldB884Obelisk, 0, 0)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	stolen := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Stolen Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: me.ID})
	effectstest.AddPool(t, g, me.ID, "{C}{C}{C}{C}{C}{C}")
	for _, bad := range []uuid.UUID{theirs, stolen} {
		if err := g.ActivateCatalogAbility(me.ID, obelisk, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bad)}); err == nil {
			t.Fatal("the Obelisk targeted a permanent its controller does not both own and control")
		}
	}
	effectstest.Pr7Activate(t, g, me.ID, obelisk, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(mine)})
	if g.Battlefield.Contains(mine) || !oldB884InZone(me.Hand, mine) {
		t.Error("my Bear did not return to my hand")
	}
}

func TestOldB884SylexSacrificesEveryNontokenAntiquitiesNamedPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	sylex := effectstest.B12Push(g, me.ID, "Golgothian Sylex", "Artifact", oldB884Sylex, 0, 0)
	mineA := effectstest.B12Push(g, me.ID, "Ornithopter", "Artifact Creature — Thopter", "", 0, 2)
	theirsA := effectstest.B12Push(g, opp.ID, "Mishra’s Factory", "Land", "", 0, 0)
	other := effectstest.B12Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	token := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ornithopter", TypeLine: "Token Artifact Creature — Thopter",
		Power: 0, Toughness: 2, Owner: me.ID, Controller: me.ID})
	effectstest.AddPool(t, g, me.ID, "{C}")
	effectstest.Pr7Activate(t, g, me.ID, sylex, 0, game.ActivateAbilityParams{Strict: true})
	for what, id := range map[string]uuid.UUID{"the Sylex": sylex, "my Ornithopter": mineA, "their Mishra's Factory": theirsA} {
		if g.Battlefield.Contains(id) {
			t.Errorf("%s was not sacrificed", what)
		}
	}
	if !g.Battlefield.Contains(other) {
		t.Error("a permanent with a name from another set was sacrificed")
	}
	if !g.Battlefield.Contains(token) {
		t.Error("a token named like an Antiquities card was sacrificed")
	}
}

func TestOldB884CandelabraUntapsExactlyXLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	cand := effectstest.B12Push(g, me.ID, "Candelabra of Tawnos", "Artifact", oldB884Candelabra, 0, 0)
	var lands []uuid.UUID
	for i := 0; i < 3; i++ {
		lands = append(lands, effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", Tapped: true}))
	}
	effectstest.AddPool(t, g, me.ID, "{C}{C}")
	effectstest.Pr7Activate(t, g, me.ID, cand, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, Targets: effectstest.CardRefs(lands[0], lands[1])})
	tapped := func(id uuid.UUID) bool { c, _ := g.LookupCardForEffect(id); return c.Tapped }
	if tapped(lands[0]) || tapped(lands[1]) || !tapped(lands[2]) {
		t.Errorf("tapped after Candelabra for X=2: %v %v %v, want false false true", tapped(lands[0]), tapped(lands[1]), tapped(lands[2]))
	}
}

func TestOldB884PriestAddsBlackEqualToTheSacrificedArtifactsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	priest := effectstest.B12Push(g, me.ID, "Priest of Yawgmoth", "Creature — Phyrexian Human Cleric", oldB884Priest, 1, 2)
	rock := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Big Rock", TypeLine: "Artifact", ManaCost: "{3}",
		Owner: me.ID, Controller: me.ID})
	effectstest.ActivateManaFor(t, g, me.ID, priest, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{rock}})
	if got := me.ManaPool.CountColor("B"); got != 3 {
		t.Errorf("%d black mana, want 3 (the artifact's mana value)", got)
	}
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact was not sacrificed")
	}
	// A creature that is not an artifact is no legal sacrifice.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	priest2 := effectstest.B12Push(g2, me2.ID, "Priest of Yawgmoth", "Creature — Phyrexian Human Cleric", oldB884Priest, 1, 2)
	bear := effectstest.B12Creature(g2, me2.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g2.ActivateManaAbility(me2.ID, priest2, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Error("the Priest sacrificed a creature that is not an artifact")
	}
}

func TestOldB884ClayStatueRegeneratesForTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	statue := effectstest.B12Push(g, me.ID, "Clay Statue", "Artifact Creature — Golem", oldB884Statue, 3, 1)
	effectstest.AddPool(t, g, me.ID, "{C}{C}")
	effectstest.Pr7Activate(t, g, me.ID, statue, 0, game.ActivateAbilityParams{Strict: true})
	oldB884Damage(t, g, statue, 1)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(statue) {
		t.Fatal("Clay Statue died despite the regeneration shield")
	}
	if c, _ := g.LookupCardForEffect(statue); !c.Tapped {
		t.Error("a regenerated Statue is not tapped")
	}
}

func oldB884InZone(z *game.Zone, id uuid.UUID) bool {
	for _, c := range z.Cards {
		if c.InstanceID == id {
			return true
		}
	}
	return false
}
