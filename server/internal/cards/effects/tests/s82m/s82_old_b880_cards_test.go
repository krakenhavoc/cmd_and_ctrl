package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b880_cards_test.go — Legends life gain and loss, S82 OLD batch 880
// (#5639), played through the real catalog entries.

const (
	o880LifeChisel      = "2493fe65-2ecb-418f-8e4e-797f83475c73"
	o880AlabasterPotion = "2fcca686-03c8-4407-9f9f-2b7462470044"
	o880MirrorUniverse  = "8d231d2f-5274-4b55-8262-9eb95654d183"
	o880Sanctuary       = "91edef61-2487-405c-a3ec-67a814dfeff2"
	o880Lifeblood       = "a205cbbf-b16f-44c0-9299-175c36cd86db"
	o880Rebirth         = "d17576b2-4a47-4848-8908-3152c8b4afe2"
	o880GlyphOfLife     = "ec450179-35e0-4d72-b42f-b507cbce03ad"
)

func o880Perm(g *game.Game, owner uuid.UUID, name, typeLine, oracle string, p, tough int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: p, Toughness: tough, Owner: owner, Controller: owner})
}

func TestS82OldB880CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		o880LifeChisel: "Life Chisel", o880AlabasterPotion: "Alabaster Potion", o880MirrorUniverse: "Mirror Universe",
		o880Sanctuary: "Spiritual Sanctuary", o880Lifeblood: "Lifeblood", o880Rebirth: "Rebirth", o880GlyphOfLife: "Glyph of Life",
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

func TestS82OldB880AlabasterPotionGainsXLifeOrPreventsTheNextXDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	effectstest.FloatForTest(g, me, "CCCCWW")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Alabaster Potion", TypeLine: "Instant", OracleID: o880AlabasterPotion, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 4, Modes: []int{0}, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("gain mode: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life+4 {
		t.Errorf("life %d, want %d", opp.Life, life+4)
	}
	// The shield mode.
	src := effectstest.B12Creature(g, opp.ID, "Source", "Creature — Ogre", 3, 3)
	victim := effectstest.B12Creature(g, me.ID, "Victim", "Creature — Bear", 4, 4)
	effectstest.FloatForTest(g, me, "CCWW")
	id = uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Alabaster Potion", TypeLine: "Instant", OracleID: o880AlabasterPotion, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2, Modes: []int{1}, Targets: effectstest.CardRefs(victim)}); err != nil {
		t.Fatalf("prevent mode: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Cmdr2B08Damage(g, src, victim, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.DamageMarkedOn(g, victim); n != 1 {
		t.Errorf("%d damage marked, want 1 (3 less the 2 prevented)", n)
	}
}

func TestS82OldB880LifeChiselSacrificesForToughnessOnlyInYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	chisel := o880Perm(g, me.ID, "Life Chisel", "Artifact", o880LifeChisel, 0, 0)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 5)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, chisel, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("Life Chisel activated outside the upkeep")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	life := me.Life
	effectstest.ApaActivate(t, g, me, chisel, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{fodder}})
	if g.Battlefield.Contains(fodder) {
		t.Error("the creature was not sacrificed")
	}
	if me.Life != life+5 {
		t.Errorf("life %d, want %d (the creature's toughness)", me.Life, life+5)
	}
}

func TestS82OldB880MirrorUniverseExchangesLifeTotalsInYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mu := o880Perm(g, me.ID, "Mirror Universe", "Artifact", o880MirrorUniverse, 0, 0)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, mu, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err == nil {
		t.Fatal("Mirror Universe activated outside the upkeep")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	g.WithWriteLock(func() { me.Life, opp.Life = 7, 31 })
	effectstest.ApaActivate(t, g, me, mu, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	if me.Life != 31 || opp.Life != 7 {
		t.Errorf("life totals %d and %d, want 31 and 7", me.Life, opp.Life)
	}
	if g.Battlefield.Contains(mu) {
		t.Error("Mirror Universe was not sacrificed")
	}
}

func TestS82OldB880LifebloodGainsWhenAnOpponentsMountainTaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	o880Perm(g, me.ID, "Lifeblood", "Enchantment", o880Lifeblood, 0, 0)
	mountain := o880Perm(g, opp.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	forest := o880Perm(g, opp.ID, "Forest", "Basic Land — Forest", "", 0, 0)
	mine := o880Perm(g, me.ID, "Mountain", "Basic Land — Mountain", "", 0, 0)
	effectstest.AdvanceToMain(t, g)
	life := me.Life
	for _, id := range []uuid.UUID{forest, mine} {
		g.WithWriteLock(func() { _ = g.TapTargetForEffect(id) })
		effectstest.PassPriorityAroundTable(t, g)
	}
	if me.Life != life {
		t.Fatalf("life %d after a Forest and my own Mountain tapped, want %d", me.Life, life)
	}
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(mountain) })
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d, want %d", me.Life, life+1)
	}
}

func TestS82OldB880SpiritualSanctuaryGainsForEachPlayerWithAPlains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	o880Perm(g, opp.ID, "Spiritual Sanctuary", "Enchantment", o880Sanctuary, 0, 0)
	o880Perm(g, me.ID, "Plains", "Basic Land — Plains", "", 0, 0)
	life := me.Life
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d, want %d: a player with a Plains gains in their own upkeep", me.Life, life+1)
	}
	// Seat 1 has no Plains: nothing in their upkeep.
	life = opp.Life
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("a player with no Plains gained life: %d, want %d", opp.Life, life)
	}
}

func TestS82OldB880RebirthResolvesAndDoesNothingWithTheAnteInert(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { me.Life, opp.Life = 3, 4 })
	library := me.Library.Size()
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCCGGG")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Rebirth", TypeLine: "Sorcery", OracleID: o880Rebirth, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("Rebirth: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 3 || opp.Life != 4 || me.Library.Size() != library {
		t.Errorf("life %d/%d and library %d/%d: nobody anted, so nothing changes", me.Life, opp.Life, me.Library.Size(), library)
	}
	if len(g.PendingChoices) != 0 {
		t.Error("an ante prompt was opened")
	}
}

func TestS82OldB880GlyphOfLifeGainsTheDamageAnAttackerDealsToTheWall(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 9)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Ogre", 3, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "W")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Glyph of Life", TypeLine: "Instant", OracleID: o880GlyphOfLife, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("Glyph of Life targeted a non-Wall creature")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(wall)}); err != nil {
		t.Fatalf("Glyph of Life: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	// Damage from a creature that is not attacking gains nothing.
	effectstest.Cmdr2B08Damage(g, bear, wall, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Fatalf("life %d after non-combat damage from a non-attacker, want %d", me.Life, life)
	}
	// An attacking creature blocked by the Wall.
	effectstest.Pr7bAttack(t, g, opp.ID, attacker)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{wall: attacker})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d (the attacker's 3 damage)", me.Life, life+3)
	}
}
