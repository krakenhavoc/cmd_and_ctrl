package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b876_test.go — Legends, S82 OLD batch 876 (#5639): each test plays the
// real catalog entry through the real cast, activation and trigger paths.
// (Glyph of Reincarnation is skipped, see the commit.)

const (
	oldB876Volcano   = "205ffa76-ff8e-4405-b21a-42358a9883c2"
	oldB876Rain      = "6ae3c3a2-bd17-4fea-ae27-9d2d1eaf8cc0"
	oldB876Gauntlets = "924ef69f-9977-439c-ace9-353b429e4be6"
	oldB876Villain   = "990c0359-c2d6-4a3c-aa0b-1904da805e15"
	oldB876Doom      = "a3b3e02f-c75d-4cd6-8c57-d85ce00975fb"
	oldB876Cleanse   = "a610c77c-fe31-4465-a1c1-392db4ce4ed1"
	oldB876Flood     = "c2b5d847-f52a-43e3-a5d2-d53cae3d8936"
	oldB876Hellfire  = "e7b1975d-9574-4333-8530-33167948078a"
	oldB876Remove    = "fa879d99-3d2b-4a9a-a17f-d5ac109f8f44"
	oldB876Tetsuo    = "ff132d04-c3a9-4949-83ba-d80bcbcd7b9b"
)

func TestOldB876EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB876Volcano: "Active Volcano", oldB876Rain: "Acid Rain", oldB876Gauntlets: "Gauntlets of Chaos",
		oldB876Villain: "Spinal Villain", oldB876Doom: "Glyph of Doom", oldB876Cleanse: "Cleanse",
		oldB876Flood: "Flash Flood", oldB876Hellfire: "Hellfire", oldB876Remove: "Remove Enchantments",
		oldB876Tetsuo: "Tetsuo Umezawa",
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

func oldB876OnBattlefield(g *game.Game, id uuid.UUID) bool { return g.Battlefield.Contains(id) }

func TestOldB876ColorAndLandInstantsDestroyOrBounce(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, typeLine, colour, land string
	}{
		{"Active Volcano", oldB876Volcano, "Instant", "U", "Island"},
		{"Flash Flood", oldB876Flood, "Instant", "R", "Mountain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			victim := effectstest.B16Creature(g, opp.ID, "Victim", "Creature — Test", 2, 2, tc.colour)
			bystander := effectstest.B16Creature(g, opp.ID, "Bystander", "Creature — Test", 2, 2, "G")
			island := effectstest.SeedLand(g, opp.ID, tc.land, "Basic Land — "+tc.land, "")
			effectstest.AdvanceToMain(t, g)
			bad := uuid.New()
			me.Hand.PushTop(game.Card{InstanceID: bad, Name: tc.name, TypeLine: tc.typeLine, OracleID: tc.oracle, Owner: me.ID, Controller: me.ID})
			if err := g.CastSpell(me.ID, bad, game.CastSpellParams{Strict: true, Modes: []int{0},
				Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bystander, Mode: 0}}}); err == nil {
				t.Fatal("a creature of another colour was accepted")
			}
			effectstest.Pr7bCastNow(t, g, tc.name, tc.typeLine, tc.oracle, game.CastSpellParams{Strict: true, Modes: []int{0},
				Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim, Mode: 0}}})
			if oldB876OnBattlefield(g, victim) {
				t.Error("the " + tc.colour + " permanent was not destroyed")
			}
			effectstest.Pr7bCastNow(t, g, tc.name, tc.typeLine, tc.oracle, game.CastSpellParams{Strict: true, Modes: []int{1},
				Targets: []game.TargetRef{{Kind: game.TargetCard, ID: island, Mode: 0}}})
			if oldB876OnBattlefield(g, island) {
				t.Error("the " + tc.land + " was not returned to its owner's hand")
			}
			if !oldB876OnBattlefield(g, bystander) {
				t.Error("an off-colour creature was destroyed")
			}
		})
	}
}

func TestOldB876AcidRainDestroysEveryForest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f1 := effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	f2 := effectstest.SeedLand(g, opp.ID, "Dryad Arbor", "Land Creature — Forest Dryad", "")
	swamp := effectstest.SeedLand(g, opp.ID, "Swamp", "Basic Land — Swamp", "")
	effectstest.AdvanceToMain(t, g)
	effectstest.Pr7bCastNow(t, g, "Acid Rain", "Sorcery", oldB876Rain, game.CastSpellParams{})
	if oldB876OnBattlefield(g, f1) || oldB876OnBattlefield(g, f2) {
		t.Error("a Forest survived")
	}
	if !oldB876OnBattlefield(g, swamp) {
		t.Error("a Swamp was destroyed")
	}
}

func TestOldB876CleanseDestroysOnlyBlackCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	black := effectstest.B16Creature(g, opp.ID, "Black", "Creature — Test", 2, 2, "B")
	mine := effectstest.B16Creature(g, me.ID, "My Black", "Creature — Test", 2, 2, "B")
	white := effectstest.B16Creature(g, opp.ID, "White", "Creature — Test", 2, 2, "W")
	effectstest.AdvanceToMain(t, g)
	effectstest.Pr7bCastNow(t, g, "Cleanse", "Sorcery", oldB876Cleanse, game.CastSpellParams{})
	if oldB876OnBattlefield(g, black) || oldB876OnBattlefield(g, mine) {
		t.Error("a black creature survived")
	}
	if !oldB876OnBattlefield(g, white) {
		t.Error("a white creature was destroyed")
	}
}

func TestOldB876HellfireDamagesYouForThreePlusTheCreaturesThatDied(t *testing.T) {
	for _, n := range []int{0, 2} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		black := effectstest.B16Creature(g, opp.ID, "Black", "Creature — Test", 2, 2, "B")
		for i := 0; i < n; i++ {
			effectstest.B16Creature(g, opp.ID, "Victim", "Creature — Test", 2, 2, "G")
		}
		life := me.Life
		effectstest.AdvanceToMain(t, g)
		effectstest.Pr7bCastNow(t, g, "Hellfire", "Sorcery", oldB876Hellfire, game.CastSpellParams{})
		if me.Life != life-3-n {
			t.Errorf("with %d victims life went %d -> %d, want a loss of %d", n, life, me.Life, 3+n)
		}
		if !oldB876OnBattlefield(g, black) {
			t.Error("a black creature was destroyed")
		}
	}
}

func TestOldB876SpinalVillainDestroysABlueCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	villain := effectstest.B12Push(g, me.ID, "Spinal Villain", "Creature — Beast", oldB876Villain, 1, 2)
	blue := effectstest.B16Creature(g, opp.ID, "Blue", "Creature — Test", 2, 2, "U")
	green := effectstest.B16Creature(g, opp.ID, "Green", "Creature — Test", 2, 2, "G")
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, villain, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(green)}); err == nil {
		t.Fatal("a green creature was accepted")
	}
	if err := g.ActivateCatalogAbility(me.ID, villain, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(blue)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if oldB876OnBattlefield(g, blue) || !oldB876OnBattlefield(g, green) {
		t.Error("the blue creature should be gone and the green one not")
	}
}

func TestOldB876TetsuoDestroysATappedOrBlockingCreatureAndBarsAuraSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tetsuo := effectstest.B12Push(g, me.ID, "Tetsuo Umezawa", "Legendary Creature — Human Archer", oldB876Tetsuo, 3, 3)
	idle := effectstest.B12Creature(g, opp.ID, "Idle", "Creature — Test", 2, 2)
	tapped := effectstest.B12Creature(g, opp.ID, "Tapped", "Creature — Test", 2, 2)
	effectstest.TapForTest(t, g, tapped)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.CrtActivateRaw(t, g, me.ID, tetsuo, 0, effectstest.CardTarget(idle), "U", "B", "B", "R"); err == nil {
		t.Fatal("an untapped, non-blocking creature was accepted")
	}
	g.PlayerByIDForEffect(me.ID).ManaPool = nil
	if err := effectstest.CrtActivateRaw(t, g, me.ID, tetsuo, 0, effectstest.CardTarget(tapped), "U", "B", "B", "R"); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if oldB876OnBattlefield(g, tapped) {
		t.Error("the tapped creature was not destroyed")
	}
	if spec, _ := effects.Lookup(oldB876Tetsuo); len(spec.Static) == 0 {
		t.Error("Tetsuo has no Aura-spell targeting bar")
	}
}

func TestOldB876GauntletsOfChaosExchangesAndDestroysTheAuras(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gauntlets := effectstest.B12Push(g, me.ID, "Gauntlets of Chaos", "Artifact", oldB876Gauntlets, 0, 0)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Wolf", "Creature — Wolf", 3, 3)
	rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	aura := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Aura", TypeLine: "Enchantment — Aura", Owner: me.ID, Controller: me.ID,
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: mine},
	})
	effectstest.AdvanceToMain(t, g)
	pick := func(a, b uuid.UUID) []game.TargetRef {
		return []game.TargetRef{{Kind: game.TargetCard, ID: a, Slot: 0}, {Kind: game.TargetCard, ID: b, Slot: 1}}
	}
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, gauntlets, 0, game.ActivateAbilityParams{Strict: true, Targets: pick(mine, rock)}); err == nil {
		t.Fatal("a creature and an artifact that share no one of those types were accepted")
	}
	if err := g.ActivateCatalogAbility(me.ID, gauntlets, 0, game.ActivateAbilityParams{Strict: true, Targets: pick(mine, theirs)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if oldB876OnBattlefield(g, gauntlets) {
		t.Error("the Gauntlets were not sacrificed")
	}
	m, _ := g.LookupCardForEffect(mine)
	w, _ := g.LookupCardForEffect(theirs)
	if m.Controller != opp.ID || w.Controller != me.ID {
		t.Errorf("control not exchanged: bear %v wolf %v", m.Controller == opp.ID, w.Controller == me.ID)
	}
	if oldB876OnBattlefield(g, aura) {
		t.Error("the Aura attached to an exchanged permanent was not destroyed")
	}
}

func TestOldB876GlyphOfDoomDestroysWhatTheWallBlockedAtEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	unblocked := effectstest.B12Creature(g, me.ID, "Unblocked", "Creature — Bear", 2, 2)
	wall := effectstest.B12Creature(g, opp.ID, "Test Wall", "Creature — Wall", 0, 9)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, attacker, unblocked)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, attacker); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.FinishBlockDeclarations(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	g.PlayerByIDForEffect(me.ID).Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Glyph of Doom", TypeLine: "Instant", OracleID: oldB876Doom, Owner: me.ID, Controller: me.ID})
	spell := me.Hand.Cards[len(me.Hand.Cards)-1].InstanceID
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(attacker)}); err == nil {
		t.Fatal("a non-Wall target was accepted")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(wall)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !oldB876OnBattlefield(g, attacker) {
		t.Fatal("the blocked creature died before the end of combat")
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if oldB876OnBattlefield(g, attacker) {
		t.Error("the creature the Wall blocked survived the end of combat")
	}
	if !oldB876OnBattlefield(g, unblocked) || !oldB876OnBattlefield(g, wall) {
		t.Error("an unblocked creature or the Wall was destroyed")
	}
}

func TestOldB876RemoveEnchantmentsReturnsYoursThenDestroysTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	own := effectstest.B12Permanent(g, me.ID, "My Enchantment", "Enchantment")
	stolen := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Stolen Enchantment", TypeLine: "Enchantment", Owner: opp.ID, Controller: me.ID})
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Enchantment", "Enchantment")
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	myAura := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "My Aura", TypeLine: "Enchantment — Aura", Owner: me.ID, Controller: opp.ID,
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: bear}})
	theirAura := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Aura", TypeLine: "Enchantment — Aura", Owner: opp.ID, Controller: opp.ID,
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: bear}})
	foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Bear", 2, 2)
	idleAura := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Idle Aura", TypeLine: "Enchantment — Aura", Owner: opp.ID, Controller: opp.ID,
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: foe}})
	effectstest.AdvanceToMain(t, g)
	effectstest.Pr7bCastNow(t, g, "Remove Enchantments", "Instant", oldB876Remove, game.CastSpellParams{})
	for _, id := range []uuid.UUID{own, myAura} {
		if oldB876OnBattlefield(g, id) || !effectstest.InHand(me, id) {
			t.Errorf("%v was not returned to my hand", id)
		}
	}
	for _, id := range []uuid.UUID{stolen, theirAura} {
		if oldB876OnBattlefield(g, id) || effectstest.InHand(me, id) {
			t.Errorf("%v was not destroyed", id)
		}
	}
	if !oldB876OnBattlefield(g, theirs) || !oldB876OnBattlefield(g, idleAura) {
		t.Error("an enchantment I don't control, or an Aura on a non-attacking opposing creature, was affected")
	}
}
