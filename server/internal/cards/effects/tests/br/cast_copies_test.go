package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cast_copies_test.go — a copy of a card that was cast (CR 707.12) and a
// prepared spell (CR 722.3c) are copies that WERE cast. Only a copy put onto
// the stack was not (CR 707.10), and that stays true of a stack copy made from
// a cast copy.

const (
	castCopiesBarrageOracle = "c47caa45-e7fc-414a-8a5d-59b58f1751f3"
	castCopiesContactOracle = "81229e0a-8413-40cf-8087-9d580cbb21c3"
	castCopiesTempestOracle = "0623c51a-e829-413f-a3a0-817c0902821e"
	castCopiesSalvoOracle   = "d3ce7c83-986f-410a-ae00-6c1c1f918a2b"
	castCopiesSlickOracle   = "4ac8c118-3942-4c92-856c-20d764283650"
	castCopiesCodieOracle   = "a17e414c-8de0-47fd-bcbc-540c7fec7642"
	castCopiesSeekerOracle  = "df5e4100-8c83-42d6-af96-1a1ec84a9210"
	castCopiesThryxOracle   = "20004398-bd04-4583-8378-9df743246a32"
)

// castCopiesMastery resolves Mizzix's Mastery on a card in the caster's
// graveyard and returns the copy waiting in exile to be cast.
func castCopiesMastery(t *testing.T, g *game.Game, me *game.Player, name, typeLine, cost, oracle string) uuid.UUID {
	t.Helper()
	card := effectstest.GyCard(me, name, typeLine, cost, oracle)
	effectstest.CastMizzix(t, g, false, []game.TargetRef{{Kind: game.TargetCard, ID: card}})
	effectstest.PassPriorityAroundTable(t, g)
	return effectstest.CopyOf(t, g, name).InstanceID
}

// castCopiesCopyFromExile copies a card in exile the way Isochron Scepter
// does and returns the copy waiting to be cast. No spell has been cast.
func castCopiesCopyFromExile(t *testing.T, g *game.Game, me *game.Player, name, typeLine, cost, oracle string) uuid.UUID {
	t.Helper()
	source := effectstest.B12Creature(g, me.ID, "Source", "Creature — Bear", 2, 2)
	card := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: card, Name: name, TypeLine: typeLine, ManaCost: cost,
		OracleID: oracle, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: me.ID, SourceCardID: source})
		if err := (effects.CopyAndCast{Cards: []uuid.UUID{card}, Free: true}).Apply(ctx); err != nil {
			t.Fatalf("CopyAndCast: %v", err)
		}
	})
	return effectstest.CopyOf(t, g, name).InstanceID
}

func castCopiesCast(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, targets ...game.TargetRef) {
	t.Helper()
	if err := effectstest.CastCopy(g, me.ID, id, false, targets...); err != nil {
		t.Fatalf("casting the copy: %v", err)
	}
}

// castCopiesStackCopy copies the spell on the stack and returns the copy.
func castCopiesStackCopy(t *testing.T, g *game.Game, me *game.Player, spell uuid.UUID) uuid.UUID {
	t.Helper()
	before := map[uuid.UUID]bool{}
	for _, c := range g.Stack.Cards {
		before[c.InstanceID] = true
	}
	g.WithWriteLock(func() {
		if err := g.CopySpellForEffect(spell, me.ID, false, nil); err != nil {
			t.Fatalf("CopySpellForEffect: %v", err)
		}
	})
	for _, c := range g.Stack.Cards {
		if !before[c.InstanceID] {
			return c.InstanceID
		}
	}
	t.Fatal("no copy on the stack")
	return uuid.Nil
}

func castCopiesErrantTakesOnlyTheStackCopy(t *testing.T, g *game.Game, me *game.Player, errant, spell uuid.UUID) {
	t.Helper()
	copied := castCopiesStackCopy(t, g, me, spell)
	legal := func(id uuid.UUID) error {
		g2 := g.Clone()
		return g2.ActivateCatalogAbility(me.ID, errant, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(id)})
	}
	if err := legal(spell); err == nil {
		t.Error("Errant targeted a copy that was cast")
	}
	if err := legal(copied); err != nil {
		t.Errorf("Errant refused a copy put onto the stack, which wasn't cast: %v", err)
	}
}

func TestErrantRefusesACastCopyOfACardAndTakesItsStackCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	errant := effectstest.PushCatalogPermanent(g, me.ID, "Errant, Street Artist", "Legendary Creature — Human Rogue", "23e6df25-90db-42a4-8658-e592e67be15e", false)
	bolt := castCopiesMastery(t, g, me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle)
	castCopiesCast(t, g, me, bolt, effectstest.PlayerTarget(opp.ID))
	castCopiesErrantTakesOnlyTheStackCopy(t, g, me, errant, bolt)
}

func TestErrantRefusesAPreparedSpellAndTakesItsStackCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	errant := effectstest.PushCatalogPermanent(g, me.ID, "Errant, Street Artist", "Legendary Creature — Human Rogue", "23e6df25-90db-42a4-8658-e592e67be15e", false)
	effectstest.CastFromHandAndResolve(t, g, me, effectstest.PreparationCard(me.ID, castCopiesSeekerOracle, nil,
		game.Face{Name: "Spellbook Seeker", TypeLine: "Creature — Bird Wizard", ManaCost: "{3}{U}", Power: 3, Toughness: 3},
		game.Face{Name: "Careful Study", TypeLine: "Sorcery", ManaCost: "{U}"}))
	study, ok := effectstest.PrepareCopyOf(g, "Careful Study")
	if !ok {
		t.Fatal("no prepared spell")
	}
	castCopiesCast(t, g, me, study.InstanceID)
	castCopiesErrantTakesOnlyTheStackCopy(t, g, me, errant, study.InstanceID)
}

// "Whenever you cast a prepared spell": a cast copy of a card is not one.
func TestCodieIgnoresACastCopyOfACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bolt := castCopiesMastery(t, g, me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle)
	codie := effectstest.PushCatalogPermanent(g, me.ID, "Codie, Ravenous Codex", "Legendary Artifact Creature — Construct", castCopiesCodieOracle, false)
	castCopiesCast(t, g, me, bolt, effectstest.PlayerTarget(opp.ID))
	if n := effectstest.TriggersOnStackFrom(g, codie); n != 0 || effectstest.PendingTriggerFor(g, codie) != nil {
		t.Error("Codie triggered on a cast copy of a card, which is not a prepared spell")
	}
}

// "other spells you've cast this turn": the resolving copy was cast, so it is
// one of the spells cast and not an "other" one.
func TestThunderSalvoCastAsACopyDoesNotCountItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 9)
	salvo := castCopiesMastery(t, g, me, "Thunder Salvo", "Instant", "{1}{R}", castCopiesSalvoOracle)
	castCopiesCast(t, g, me, salvo, game.TargetRef{Kind: game.TargetCard, ID: wall})
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := effectstest.BattlefieldCard(g, wall)
	if c.DamageMarked != 3 {
		t.Errorf("Thunder Salvo dealt %d, want 3 (2 plus Mizzix's Mastery)", c.DamageMarked)
	}
}

// Isochron Scepter's ability casts the copy with no other spell cast.
func TestSlickSequenceCastAsACopyIsNotItsOwnOtherSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.SeedLibrary(me, "A", "B")
	slick := castCopiesCopyFromExile(t, g, me, "Slick Sequence", "Instant", "{U}{R}", castCopiesSlickOracle)
	castCopiesCast(t, g, me, slick, effectstest.PlayerTarget(opp.ID))
	hand, life := me.Hand.Size(), opp.Life
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Fatalf("Slick Sequence dealt %d, want 2", life-opp.Life)
	}
	if me.Hand.Size() != hand {
		t.Error("Slick Sequence drew a card with no other spell cast this turn")
	}
}

// "Spells you cast with mana value 5 or greater can't be countered."
func TestThryxProtectsACastCopyOfACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Thryx, the Sudden Storm", "Legendary Creature — Elemental Giant", castCopiesThryxOracle, false)
	big := castCopiesMastery(t, g, me, "Big Spell", "Sorcery", "{4}{U}", "")
	castCopiesCast(t, g, me, big)
	stackCopy := castCopiesStackCopy(t, g, me, big)
	g.WithWriteLock(func() {
		_ = g.CounterTargetForEffect(big)
		_ = g.CounterTargetForEffect(stackCopy)
	})
	if !g.Stack.Contains(big) {
		t.Error("the cast copy was countered: Thryx protects the spells you cast")
	}
	if g.Stack.Contains(stackCopy) {
		t.Error("the stack copy was not countered: it wasn't cast")
	}
}

// "The next instant or sorcery spell you cast": a cast copy is that spell.
func TestCastCopyOfACardSpendsTheNextSpellPromises(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bolt := castCopiesMastery(t, g, me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle)
	filter := game.PermissionFilter{InstantOrSorceryOnly: true}
	source := effectstest.B12Creature(g, me.ID, "Source", "Creature — Bear", 2, 2)
	statics := len(me.Statics)
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: me.ID, SourceCardID: source})
		if err := (effects.GrantNextSpellPromise{From: "Test", Promise: game.NextSpellPromise{Filter: filter, Reduce: 1, Text: "costs less"}}).Apply(ctx); err != nil {
			t.Fatal(err)
		}
		if err := (effects.GrantCounterShield{From: "Test", Grant: effects.NextSpellYouCastCantBeCountered("can't be countered", filter)}).Apply(ctx); err != nil {
			t.Fatal(err)
		}
	})
	if len(me.Statics) != statics+2 {
		t.Fatalf("%d promises, want 2", len(me.Statics)-statics)
	}
	castCopiesCast(t, g, me, bolt, effectstest.PlayerTarget(opp.ID))
	if len(me.Statics) != statics {
		t.Errorf("%d promises left after the next spell was cast, want 0", len(me.Statics)-statics)
	}
	g.WithWriteLock(func() { _ = g.CounterTargetForEffect(bolt) })
	if !g.Stack.Contains(bolt) {
		t.Error("the next spell cast was countered")
	}
}

// "another instant or sorcery spell": the resolving copy isn't another one.
func TestBurrogBarrageCastAsACopyIsNotAnotherSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	barrage := castCopiesCopyFromExile(t, g, me, "Burrog Barrage", "Instant", "{1}{G}", castCopiesBarrageOracle)
	castCopiesCast(t, g, me, barrage, game.TargetRef{Kind: game.TargetCard, ID: bear})
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Errorf("the Bear has %d power, want 2: no other instant or sorcery spell was cast", p)
	}
}

// "the first spell you've cast this game": a cast copy can be it.
func TestFirstContactCastAsACopyCanBeTheFirstSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.SeedLibrary(me, "A", "B", "C", "D", "E")
	contact := castCopiesCopyFromExile(t, g, me, "First Contact", "Instant", "{1}{G}", castCopiesContactOracle)
	life := me.Life
	castCopiesCast(t, g, me, contact)
	effectstest.PassPriorityAroundTable(t, g)
	for _, ch := range g.PendingChoices {
		if ch != nil {
			effectstest.AnswerChooseCards(t, g, me.ID)
			break
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 {
		t.Errorf("gained %d, want 2: the copy was the first spell cast this game", me.Life-life)
	}
}

// "the total mana value of other spells you've cast this turn".
func TestCallForthTheTempestCastAsACopyDoesNotCountItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 5)
	// Only lands to reveal, so neither cascade finds a card to cast.
	for i := range me.Library.Cards {
		me.Library.Cards[i].TypeLine = "Basic Land — Forest"
	}
	tempest := castCopiesCopyFromExile(t, g, me, "Call Forth the Tempest", "Sorcery", "{5}{R}{R}{R}", castCopiesTempestOracle)
	castCopiesCast(t, g, me, tempest)
	for i := 0; i < 8 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !effectstest.StackFullyEmpty(g) || g.CastTallyFor(me.ID).ManaValue != 8 {
		t.Fatalf("setup: the Tempest did not resolve (tally %d, prompts %+v)", g.CastTallyFor(me.ID).ManaValue, g.PendingChoices)
	}
	if !g.Battlefield.Contains(wall) {
		t.Error("the Tempest counted its own mana value: no other spell was cast")
	}
}
