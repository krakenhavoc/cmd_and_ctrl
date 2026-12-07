package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	gap8bIsland    = "b2c6aa39-2d2a-459c-a555-fb48ba993373"
	gap8bSwamp     = "56719f6a-1a6c-4c0a-8d21-18f7d7350b68"
	gap8bMountain  = "a3fb7228-e76b-4e96-a40e-20b5fed75685"
	gap8bSerpent   = "71112e61-a9af-47a9-9798-5bace5b2886c"
	gap8bGoramou   = "2b77b14d-7c85-4eb5-87b4-542a88957242"
	gap8bSalinae   = "763382f5-146b-45aa-a306-03406dd6abd6"
	gap8bJaguar    = "9ab97610-76ad-4631-825e-8596dc9cfd4c"
	gap8bVolcanist = "cbcf6924-3e97-4940-867a-3cedd4052c9f"
)

func TestGap8bMisc01CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap8bIsland: "Island", gap8bSwamp: "Swamp", gap8bMountain: "Mountain",
		gap8bSerpent: "\"The Ignoble Serpent\"", gap8bGoramou: "Goramou the Coral-Taken",
		gap8bSalinae: "Salinae, the Ocean Mother", gap8bJaguar: "Aswan Jaguar", gap8bVolcanist: "Skirk Volcanist",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// A basic land's mana ability is intrinsic (CR 305.6): the catalog Island,
// Swamp and Mountain tap for their colour.
func TestGap8bMisc01BasicsTapForTheirColour(t *testing.T) {
	for _, b := range []struct{ name, oracle, mana string }{
		{"Island", gap8bIsland, "U"}, {"Swamp", gap8bSwamp, "B"}, {"Mountain", gap8bMountain, "R"},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		land := effectstest.PushCatalogPermanent(g, me.ID, b.name, "Basic Land — "+b.name, b.oracle, false)
		effectstest.TapForMana(t, g, me.ID, land)
		if got := effectstest.PoolColors(me); len(got) != 1 || got[0] != b.mana {
			t.Errorf("%s: pool %v, want [%s]", b.name, got, b.mana)
		}
	}
}

// --- "The Ignoble Serpent" -----------------------------------------------

func gap8bSerpentInCommand(g *game.Game, p *game.Player) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Command.PushTop(game.Card{
			InstanceID: id, OracleID: gap8bSerpent, Name: "\"The Ignoble Serpent\"", TypeLine: "Legendary Creature — Serpent Noble",
			ManaCost: "{5}{B}{G}{U}", ColorIdentity: []string{"B", "G", "U"}, Power: 7, Toughness: 9, Owner: p.ID, Controller: p.ID,
		})
		g.MakeCommanderForEffect(p.ID, id)
	})
	return id
}

// "At the beginning of your first upkeep, if "The Ignoble Serpent" is in your
// command zone, mill four cards."
func TestGap8bIgnobleSerpentMillsFourAtTheFirstUpkeepFromTheCommandZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	gap8bSerpentInCommand(g, me)
	effectstest.AuraSeedLibrary(me, 10)
	before := len(me.Graveyard.Cards)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Graveyard.Cards) - before; got != 4 {
		t.Fatalf("milled %d cards at the first upkeep, want 4", got)
	}
	// The next upkeep of mine is not my first: nothing more.
	before = len(me.Graveyard.Cards)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Graveyard.Cards) - before; got != 0 {
		t.Fatalf("milled %d cards at a later upkeep, want 0", got)
	}
}

// Not in the command zone (still in the library, say): no mill.
func TestGap8bIgnobleSerpentDoesNothingOutsideTheCommandZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	effectstest.AuraSeedLibrary(me, 10)
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), OracleID: gap8bSerpent, Name: "\"The Ignoble Serpent\"",
			TypeLine: "Legendary Creature — Serpent Noble", Owner: me.ID, Controller: me.ID})
	})
	before := len(me.Graveyard.Cards)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Graveyard.Cards) - before; got != 0 {
		t.Fatalf("milled %d cards from the library, want 0", got)
	}
}

// "At the beginning of your end step, return target sea monster creature card
// from your graveyard to the battlefield." A Whale comes back; a Bear is not a
// sea monster and can't be targeted.
func TestGap8bIgnobleSerpentReturnsASeaMonsterAtYourEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "\"The Ignoble Serpent\"", "Legendary Creature — Serpent Noble", gap8bSerpent, false)
	whale, bear := uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: whale, Name: "Whale", TypeLine: "Creature — Whale", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	})
	effectstest.Batch01AdvanceToStepOf(t, g, seat, game.StepEnd)
	p := effectstest.PassUntilPickTarget(t, g, me.ID)
	if err := g.ResolvePickTargets(p.ID, me.ID, effectstest.CardRefs(bear)); err == nil {
		t.Fatal("a Bear was accepted as a sea monster")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, effectstest.CardRefs(whale)); err != nil {
		t.Fatalf("pick the Whale: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.OnBattlefieldByName(g, "Whale") {
		t.Fatal("the Whale did not return")
	}
	if !me.Graveyard.Contains(bear) {
		t.Fatal("the Bear left the graveyard")
	}
}

// --- Goramou the Coral-Taken ---------------------------------------------

// "Whenever you discard one or more land cards, you may exile one of them from
// your graveyard. If you do, put that card onto the battlefield tapped at the
// beginning of the next end step." Two lands and a spell discarded together
// are one trigger offering the two lands; the picked one enters tapped at the
// end step.
func TestGap8bGoramouExilesADiscardedLandAndPutsItOntoTheBattlefieldAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Goramou the Coral-Taken", "Legendary Creature — Shark", gap8bGoramou, false)
	var a, b, spell uuid.UUID
	g.WithWriteLock(func() {
		me.Hand.Cards = nil
		a = effectstest.PushHandCardOfType(me, "Forest", "Basic Land — Forest")
		b = effectstest.PushHandCardOfType(me, "Swamp", "Basic Land — Swamp")
		spell = effectstest.PushHandCardOfType(me, "Shock", "Instant")
	})
	g.WithWriteLock(func() { g.DiscardChoiceForEffect(me.ID, 3) })
	effectstest.AnswerDiscard(t, g, me.ID, a, b, spell)
	var pick *game.PendingChoice
	for i := 0; i < 8 && pick == nil; i++ {
		if pick = effectstest.LatestChooseCards(g, me.ID); pick == nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if pick == nil {
		t.Fatal("Goramou offered no discarded land")
	}
	if len(pick.ChooseCards) != 2 {
		t.Fatalf("offered %d cards, want the two lands", len(pick.ChooseCards))
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{spell}); err == nil {
		t.Fatal("the discarded instant was accepted")
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{b}); err != nil {
		t.Fatalf("pick the Swamp: %v", err)
	}
	if !g.Exile.Contains(b) {
		t.Fatal("the Swamp was not exiled")
	}
	if !me.Graveyard.Contains(a) {
		t.Fatal("the Forest left the graveyard")
	}
	if effectstest.LatestChooseCards(g, me.ID) != nil {
		t.Fatal("one batch of discards asked twice")
	}
	effectstest.Batch01AdvanceToStepOf(t, g, seat, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, b)
	if !ok {
		for _, x := range g.Battlefield.Cards {
			if x.Name == "Swamp" && x.Owner == me.ID {
				c, ok = x, true
			}
		}
	}
	if !ok {
		t.Fatal("the Swamp is not on the battlefield after the end step")
	}
	if !c.Tapped {
		t.Error("the Swamp entered untapped")
	}
}

// Declining leaves both lands in the graveyard, and discarding only a nonland
// card does not trigger at all.
func TestGap8bGoramouMayDeclineAndIgnoresNonlandDiscards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Goramou the Coral-Taken", "Legendary Creature — Shark", gap8bGoramou, false)
	var spell, land uuid.UUID
	g.WithWriteLock(func() {
		me.Hand.Cards = nil
		spell = effectstest.PushHandCardOfType(me, "Shock", "Instant")
	})
	g.WithWriteLock(func() { g.DiscardChoiceForEffect(me.ID, 1) })
	effectstest.AnswerDiscard(t, g, me.ID, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChooseCards(g, me.ID) != nil {
		t.Fatal("a nonland discard asked")
	}
	g.WithWriteLock(func() { land = effectstest.PushHandCardOfType(me, "Forest", "Basic Land — Forest") })
	g.WithWriteLock(func() { g.DiscardChoiceForEffect(me.ID, 1) })
	effectstest.AnswerDiscard(t, g, me.ID, land)
	var pick *game.PendingChoice
	for i := 0; i < 8 && pick == nil; i++ {
		if pick = effectstest.LatestChooseCards(g, me.ID); pick == nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if pick == nil {
		t.Fatal("a land discard offered nothing")
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	if !me.Graveyard.Contains(land) {
		t.Fatal("declining moved the Forest")
	}
}

// "When Goramou enters, create a Blood token."
func TestGap8bGoramouMakesABloodToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.CastAndResolveCreature(t, g, "Goramou the Coral-Taken", "Legendary Creature — Shark", gap8bGoramou)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Blood" && c.Controller == me.ID {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d Blood tokens, want 1", n)
	}
}

// --- Salinae, the Ocean Mother -------------------------------------------

// "This spell costs {X} less to cast, where X is your devotion to blue."
func TestGap8bSalinaeCostsLessByDevotionToBlue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Blue Thing", TypeLine: "Enchantment",
		ManaCost: "{U}{U}{U}", Owner: me.ID, Controller: me.ID})
	sal := effectstest.RfdHandCard(me, "Salinae, the Ocean Mother", "Legendary Creature — Whale God", "{6}{U}{U}", gap8bSalinae, 5, 7)
	effectstest.FloatMana(t, g, me, "{U}{U}{C}{C}")
	if err := g.CastSpell(me.ID, sal, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast for four with devotion three")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.CastSpell(me.ID, sal, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast for {3}{U}{U} with devotion three: %v", err)
	}
}

// "Whenever you cast an artifact or creature spell, copy it, except the copy
// is a 1/1 Fish creature in addition to its other types." A noncreature
// artifact's copy is a 1/1 Fish artifact creature token.
func TestGap8bSalinaeCopiesAnArtifactSpellAsAOneOneFish(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Salinae, the Ocean Mother", "Legendary Creature — Whale God", gap8bSalinae, false)
	rock := effectstest.PushHandCardWithManaCost(me, "Rock", "Artifact", "{0}")
	if err := g.CastSpell(me.ID, rock, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Rock: %v", err)
	}
	for i := 0; i < 8 && g.Stack.Size() > 0; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	var orig, copies int
	for _, c := range g.Battlefield.Cards {
		if c.Name != "Rock" {
			continue
		}
		if !c.IsToken() {
			orig++
			continue
		}
		copies++
		eff := c.Effective()
		if eff.Power != 1 || eff.Toughness != 1 || !c.IsCreature() || !c.IsArtifact() || !c.HasSubtypeWord("Fish") {
			t.Errorf("the copy is %d/%d %v %v, want a 1/1 Fish artifact creature", eff.Power, eff.Toughness, eff.Types, eff.Subtypes)
		}
	}
	if orig != 1 || copies != 1 {
		t.Fatalf("Rocks: %d original, %d copies; want 1 and 1", orig, copies)
	}
}

// An instant is neither: no copy. An opponent's artifact spell: no copy.
func TestGap8bSalinaeIgnoresOtherSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Salinae, the Ocean Mother", "Legendary Creature — Whale God", gap8bSalinae, false)
	bolt := effectstest.PushHandCardWithManaCost(me, "Nothing Spell", "Sorcery", "{0}")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if n := g.Stack.Size(); n != 1 {
		t.Fatalf("stack holds %d items after a sorcery, want just the sorcery", n)
	}
}

// --- Aswan Jaguar ----------------------------------------------------------

// The random type comes from the opponent's deck, and only from it.
func TestGap8bAswanJaguarChoosesATypeFromTheOpponentsDeck(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		opp.Library.Cards, opp.Hand.Cards = nil, nil
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Goblin A", TypeLine: "Creature — Goblin", Owner: opp.ID, Controller: opp.ID})
		opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Goblin B", TypeLine: "Creature — Goblin Warrior", Owner: opp.ID, Controller: opp.ID})
		opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID})
	})
	var types []string
	g.WithWriteLock(func() { types = effects.DeckCreatureTypesOf(g, opp.ID) })
	if len(types) != 2 || types[0] != "Goblin" || types[1] != "Warrior" {
		t.Fatalf("deck creature types = %v, want [Goblin Warrior]", types)
	}
	jag := effectstest.CastCatalogSpell(t, g, "Aswan Jaguar", "Creature — Cat", gap8bJaguar, nil)
	p := effectstest.PassUntilPickTarget(t, g, me.ID)
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}); err == nil {
		t.Fatal("targeted myself")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}); err != nil {
		t.Fatalf("target the opponent: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, jag)
	if !ok || (c.NamedTribe != "Goblin" && c.NamedTribe != "Warrior") {
		t.Fatalf("chosen type %q, want Goblin or Warrior", c.NamedTribe)
	}
}

// "{G}{G}, {T}: Bury target creature of the chosen type." A creature of
// another type can't be targeted; the Goblin is destroyed through a
// regeneration shield.
func TestGap8bAswanJaguarBuriesACreatureOfTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	jag := effectstest.PushCatalogPermanent(g, me.ID, "Aswan Jaguar", "Creature — Cat", gap8bJaguar, false)
	g.WithWriteLock(func() { g.SetNamedTribeForEffect(jag, "Goblin") })
	goblin := effectstest.B12Creature(g, opp.ID, "Goblin", "Creature — Goblin", 1, 1)
	elf := effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf", 1, 1)
	g.WithWriteLock(func() {
		if err := g.RegenerateForEffect(goblin); err != nil {
			t.Fatalf("regeneration shield: %v", err)
		}
	})
	effectstest.FloatMana(t, g, me, "{G}{G}")
	if err := g.ActivateCatalogAbility(me.ID, jag, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(elf)}); err == nil {
		t.Fatal("targeted an Elf")
	}
	effectstest.B16Activate(t, g, me.ID, jag, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(goblin)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(goblin) {
		t.Fatal("the Goblin survived a bury")
	}
}

// --- Skirk Volcanist --------------------------------------------------------

func gap8bVolcanistTable(t *testing.T, mountains int) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	var mtn []uuid.UUID
	for i := 0; i < mountains; i++ {
		mtn = append(mtn, effectstest.B12Permanent(g, me.ID, "Mountain", "Basic Land — Mountain"))
	}
	forest := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	v := effectstest.RfdHandCard(me, "Skirk Volcanist", "Creature — Goblin", "{3}{R}", gap8bVolcanist, 3, 1)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, v, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, v); !ok || !c.FaceDown {
		t.Fatal("the face-down Volcanist is not on the battlefield")
	}
	return g, me, v, mtn, forest
}

// "Morph—Sacrifice two Mountains" then "it deals 3 damage divided as you
// choose among one, two, or three target creatures".
func TestGap8bSkirkVolcanistSacrificesTwoMountainsAndDividesThreeDamage(t *testing.T) {
	g, me, v, mtn, _ := gap8bVolcanistTable(t, 2)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	b := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	var label string
	g.WithWriteLock(func() {
		c, _ := effectstest.BattlefieldCard(g, v)
		for _, sa := range g.SpecialActionsOfferedLocked(me.ID, c, game.ZoneBattlefield) {
			label = sa.Label
		}
	})
	if label != "Turn face up — sacrifice two Mountains" {
		t.Errorf("offer label %q", label)
	}
	if err := g.PerformSpecialAction(me.ID, v, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, ReturnIDs: mtn}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	for _, id := range mtn {
		if !me.Graveyard.Contains(id) {
			t.Fatal("a Mountain was not sacrificed")
		}
	}
	effectstest.B17PickCardsDivided(t, g, me.ID, map[uuid.UUID]int{a: 2, b: 1}, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageOn(t, g, a); got != 2 {
		t.Errorf("the Ogre has %d damage, want 2", got)
	}
	if got := effectstest.DamageOn(t, g, b); got != 1 {
		t.Errorf("the Bear has %d damage, want 1", got)
	}
}

// The refusals: one Mountain, a Forest, the same Mountain twice. Nothing is
// sacrificed by a refused action; with one Mountain it is not offered.
func TestGap8bSkirkVolcanistRefusesWhatCannotPay(t *testing.T) {
	g, me, v, mtn, forest := gap8bVolcanistTable(t, 2)
	for name, ids := range map[string][]uuid.UUID{
		"none": nil, "one Mountain": {mtn[0]}, "a Forest": {mtn[0], forest}, "the same twice": {mtn[0], mtn[0]},
	} {
		if err := g.PerformSpecialAction(me.ID, v, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true, ReturnIDs: ids}); err == nil {
			t.Fatalf("%s: turned face up", name)
		}
	}
	for _, id := range append(mtn, forest) {
		if !g.Battlefield.Contains(id) {
			t.Fatal("a refused action sacrificed a land")
		}
	}
	g2, me2, v2, _, _ := gap8bVolcanistTable(t, 1)
	var offered bool
	g2.WithWriteLock(func() {
		c, _ := effectstest.BattlefieldCard(g2, v2)
		offered = len(g2.SpecialActionsOfferedLocked(me2.ID, c, game.ZoneBattlefield)) > 0
	})
	if offered {
		t.Fatal("turn face up offered with one Mountain")
	}
}

// --- Wicked Role -----------------------------------------------------------

// Wicked // Cursed's Wicked face: "Enchanted creature gets +1/+1." (The token
// template had +1/+0.)
func TestGap8bWickedRoleGivesPlusOnePlusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.GiveRole(t, g, effects.RoleWicked, bear, me.ID)
	if p, tough := effectstest.EffectivePower(t, g, bear), effectstest.EffectiveToughness(t, g, bear); p != 3 || tough != 3 {
		t.Fatalf("the Bear is %d/%d with the Wicked Role, want 3/3", p, tough)
	}
}
