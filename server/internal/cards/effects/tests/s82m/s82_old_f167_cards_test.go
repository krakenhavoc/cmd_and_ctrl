package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f167_cards_test.go — gap7 batch f167 (#6479): Border Guardian,
// Druid of the Sacred Beaker, "Rumors of My Death . . .", and the two
// Everythingamajigs numbered 147b and 147e, on S7-10's printed facts, driven
// through the engine.

const (
	f167BorderGuardian = "3d19561e-521f-417e-bd6b-963fc261f6d1"
	f167Druid          = "d5f24480-9a73-4d08-bef7-a7c398a7c5e6"
	f167Rumors         = "38bcba8b-2838-4ac8-9976-f9ccaa94fdba"
	f167EverySilver    = "03d38eac-5240-4ca3-bfc7-0ba2fecc2c93"
	f167EveryWords     = "ee6abc45-daf8-4bb8-9788-0b08582e9ed7"
)

func TestF167CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f167BorderGuardian: "Border Guardian", f167Druid: "Druid of the Sacred Beaker",
		f167Rumors: "\"Rumors of My Death . . .\"", f167EverySilver: "Everythingamajig", f167EveryWords: "Everythingamajig",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func f167Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// f167Print gives the battlefield permanent `id` a printing.
func f167Print(g *game.Game, id uuid.UUID, p *game.PrintedFacts) {
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
			c.Printed = p
		}
	})
}

func f167Cast(t *testing.T, g *game.Game, printed *game.PrintedFacts) {
	t.Helper()
	effectstest.CastFromHand(t, g, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 1, Toughness: 1, Printed: printed}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF167BorderGuardianReadsEachSpellsBorder(t *testing.T) {
	for _, tc := range []struct {
		name    string
		printed *game.PrintedFacts
		counter int
		unblock bool
		double  bool
	}{
		{"silver", &game.PrintedFacts{BorderColor: "silver"}, 1, false, false},
		{"black", &game.PrintedFacts{BorderColor: "black"}, 0, true, false},
		{"white", &game.PrintedFacts{BorderColor: "white"}, 0, false, true},
		{"gold", &game.PrintedFacts{BorderColor: "gold"}, 0, false, false},
		{"no printing", nil, 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, _ := f167Table(t)
			id := effectstest.PushCatalogPermanent(g, me.ID, "Border Guardian", "Artifact Creature — Knight", f167BorderGuardian, false)
			f167Cast(t, g, tc.printed)
			if got := effectstest.PlusOneCounters(g, id); got != tc.counter {
				t.Errorf("%d +1/+1 counters, want %d", got, tc.counter)
			}
			if got := effectstest.AuraRestrictions(t, g, id)&game.CantBeBlocked != 0; got != tc.unblock {
				t.Errorf("can't be blocked: %v, want %v", got, tc.unblock)
			}
			if got := effectstest.P1g2HasKeyword(g, id, "double strike"); got != tc.double {
				t.Errorf("double strike: %v, want %v", got, tc.double)
			}
		})
	}
}

func TestF167BorderGuardianIgnoresAnOpponentsSpell(t *testing.T) {
	g, me, opp := f167Table(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Border Guardian", "Artifact Creature — Knight", f167BorderGuardian, false)
	effectstest.CastFor(t, g, opp, "Bear", "Instant", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PlusOneCounters(g, id) != 0 {
		t.Error("an opponent's spell triggered it")
	}
}

func TestF167DruidAddsOneGreenPerCrossbreedLabsWatermark(t *testing.T) {
	g, me, _ := f167Table(t)
	druid := effectstest.PushCatalogPermanent(g, me.ID, "Druid of the Sacred Beaker", "Creature — Deer Bird Ape Druid", f167Druid, false)
	f167Print(g, druid, &game.PrintedFacts{Watermark: "crossbreedlabs"})
	other := effectstest.B12Permanent(g, me.ID, "Other", "Artifact")
	f167Print(g, other, &game.PrintedFacts{Watermark: "CrossbreedLabs"})
	wrong := effectstest.B12Permanent(g, me.ID, "Wrong", "Artifact")
	f167Print(g, wrong, &game.PrintedFacts{Watermark: "orderofthewidget"})
	bare := effectstest.B12Permanent(g, me.ID, "Bare", "Artifact")
	f167Print(g, bare, nil)
	oppCard := effectstest.B12Permanent(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Theirs", "Artifact")
	f167Print(g, oppCard, &game.PrintedFacts{Watermark: "crossbreedlabs"})
	effectstest.ActivateManaFor(t, g, me.ID, druid, 0, game.ManaAbilityParams{})
	if got := effectstest.PoolSize(g, me.ID); got != 2 {
		t.Fatalf("pool %d, want 2 (the Druid and the other card)", got)
	}
}

func TestF167DruidAloneWithoutAPrintingAddsNothing(t *testing.T) {
	g, me, _ := f167Table(t)
	druid := effectstest.PushCatalogPermanent(g, me.ID, "Druid of the Sacred Beaker", "Creature — Deer Bird Ape Druid", f167Druid, false)
	effectstest.ActivateManaFor(t, g, me.ID, druid, 0, game.ManaAbilityParams{})
	if got := effectstest.PoolSize(g, me.ID); got != 0 {
		t.Fatalf("pool %d, want 0", got)
	}
}

func f167Doom() *game.PrintedFacts { return &game.PrintedFacts{Watermark: "leagueofdastardlydoom"} }

func TestF167RumorsExilesAWatermarkedPermanentAndReturnsAnother(t *testing.T) {
	g, me, _ := f167Table(t)
	rumors := effectstest.PushCatalogPermanent(g, me.ID, "\"Rumors of My Death . . .\"", "Enchantment", f167Rumors, false)
	fodder := effectstest.B12Permanent(g, me.ID, "Doomy Artifact", "Artifact")
	f167Print(g, fodder, f167Doom())
	plain := effectstest.B12Permanent(g, me.ID, "Plain Artifact", "Artifact")
	f167Print(g, plain, &game.PrintedFacts{Watermark: "orderofthewidget"})
	token := effectstest.B12Permanent(g, me.ID, "Token-ish", "Artifact")
	f167Print(g, token, nil)

	back := effectstest.PushGraveyardCardTyped(me, "Doomy Creature", "Creature — Villain")
	notBack := effectstest.PushGraveyardCardTyped(me, "Widget Creature", "Creature — Knight")
	instant := effectstest.PushGraveyardCardTyped(me, "Doomy Instant", "Instant")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			switch me.Graveyard.Cards[i].InstanceID {
			case back, instant:
				me.Graveyard.Cards[i].Printed = f167Doom()
			case notBack:
				me.Graveyard.Cards[i].Printed = &game.PrintedFacts{Watermark: "orderofthewidget"}
			}
		}
	})

	activate := func(exile uuid.UUID) error {
		effectstest.FloatForTest(g, me, "CCCB")
		return g.ActivateCatalogAbility(me.ID, rumors, 0, game.ActivateAbilityParams{Strict: true, ExilePermanentIDs: []uuid.UUID{exile}})
	}
	if err := activate(plain); err == nil {
		t.Fatal("exiled a permanent with another watermark")
	}
	if err := activate(token); err == nil {
		t.Fatal("exiled a permanent with no printing")
	}
	if err := activate(fodder); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if _, ok := effectstest.BattlefieldCard(g, fodder); ok {
		t.Error("the permanent was not exiled as a cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ChooseCardsPrompt(t, g)
	got := map[uuid.UUID]bool{}
	for _, id := range c.ChooseCards {
		got[id] = true
	}
	if len(got) != 1 || !got[back] {
		t.Fatalf("offered %v, want only the watermarked permanent card %v", c.ChooseCards, back)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, back)
	if _, ok := effectstest.BattlefieldCard(g, back); !ok {
		t.Error("the chosen card did not return to the battlefield")
	}
	if _, ok := effectstest.BattlefieldCard(g, instant); ok {
		t.Error("an instant came back")
	}
}

func TestF167RumorsReturnsNothingWhenNoWatermarkedCardIsInTheGraveyard(t *testing.T) {
	g, me, _ := f167Table(t)
	rumors := effectstest.PushCatalogPermanent(g, me.ID, "\"Rumors of My Death . . .\"", "Enchantment", f167Rumors, false)
	fodder := effectstest.B12Permanent(g, me.ID, "Doomy Artifact", "Artifact")
	f167Print(g, fodder, f167Doom())
	effectstest.FloatForTest(g, me, "CCCB")
	if err := g.ActivateCatalogAbility(me.ID, rumors, 0, game.ActivateAbilityParams{Strict: true, ExilePermanentIDs: []uuid.UUID{fodder}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Error("a prompt with nothing to choose")
	}
}

func TestF167EverythingamajigDrawsOnlyWithAnEmptyHandAndGains10(t *testing.T) {
	g, me, _ := f167Table(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Everythingamajig", "Artifact", f167EverySilver, false)
	effectstest.PushLibraryTyped(me, "Card", "Creature — Bear")
	effectstest.FloatForTest(g, me, "CC")
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Held", TypeLine: "Land", Owner: me.ID, Controller: me.ID})
	})
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("drew with a card in hand")
	}
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("draw: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 1 {
		t.Errorf("hand %d, want 1", me.Hand.Size())
	}
	effectstest.P1g3Untap(g, id)
	effectstest.FloatForTest(g, me, "CCCCCCCC")
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("gain: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+10 {
		t.Errorf("life %d, want %d", me.Life, life+10)
	}
}

func TestF167EverythingamajigPutsASilverOrAcornPermanentFromHand(t *testing.T) {
	g, me, _ := f167Table(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Everythingamajig", "Artifact", f167EverySilver, false)
	mk := func(name, typeLine string, p *game.PrintedFacts) uuid.UUID {
		cid := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: cid, Name: name, TypeLine: typeLine, Power: 1, Toughness: 1, Printed: p, Owner: me.ID, Controller: me.ID})
		})
		return cid
	}
	silver := mk("Silver Bear", "Creature — Bear", &game.PrintedFacts{BorderColor: "silver"})
	acorn := mk("Acorn Bear", "Creature — Bear", &game.PrintedFacts{BorderColor: "black", SecurityStamp: "acorn"})
	black := mk("Black Bear", "Creature — Bear", &game.PrintedFacts{BorderColor: "black"})
	silverSpell := mk("Silver Bolt", "Instant", &game.PrintedFacts{BorderColor: "silver"})
	effectstest.FloatForTest(g, me, "CCCC")
	if err := g.ActivateCatalogAbility(me.ID, id, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Error("the artifact was not sacrificed as a cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ChooseCardsPrompt(t, g)
	got := map[uuid.UUID]bool{}
	for _, cid := range c.ChooseCards {
		got[cid] = true
	}
	if len(got) != 2 || !got[silver] || !got[acorn] || got[black] || got[silverSpell] {
		t.Fatalf("offered %v, want the silver and the acorn permanent cards only", c.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, acorn)
	if _, ok := effectstest.BattlefieldCard(g, acorn); !ok {
		t.Error("the acorn card did not enter")
	}
}

func TestF167EverythingamajigSearchesForAWordInTheDiscardedName(t *testing.T) {
	g, me, _ := f167Table(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Everythingamajig", "Artifact", f167EveryWords, false)
	discard := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: discard, Name: "Fire-Breathing Dragon of Doom", TypeLine: "Creature — Dragon", Owner: me.ID, Controller: me.ID})
	})
	var want, partial, none uuid.UUID
	g.WithWriteLock(func() {
		for _, n := range []struct {
			name string
			dst  *uuid.UUID
		}{{"Doom Blade", &want}, {"Doomsday", &partial}, {"Giant Bear", &none}} {
			cid := uuid.New()
			*n.dst = cid
			me.Library.PushTop(game.Card{InstanceID: cid, Name: n.name, TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		}
	})
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchPromptFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	offered := map[uuid.UUID]bool{}
	for _, cid := range c.SearchCards {
		offered[cid] = true
	}
	if !offered[want] || offered[partial] || offered[none] {
		t.Fatalf("offered %v, want only %v (Doom is a complete word of the discarded name, Doomsday is not)", c.SearchCards, want)
	}
}

func TestF167EverythingamajigSacrificesALandForLifeAndACreatureForMana(t *testing.T) {
	g, me, _ := f167Table(t)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Everythingamajig", "Artifact", f167EveryWords, false)
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	creature := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{land}}); err != nil {
		t.Fatalf("sacrifice a land: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 {
		t.Errorf("life %d, want %d", me.Life, life+2)
	}
	effectstest.ActivateManaFor(t, g, me.ID, id, 0, game.ManaAbilityParams{SacrificeIDs: []uuid.UUID{creature}})
	if got := effectstest.PoolSize(g, me.ID); got != 2 {
		t.Errorf("pool %d, want 2", got)
	}
	if _, ok := effectstest.BattlefieldCard(g, creature); ok {
		t.Error("the creature was not sacrificed")
	}
}
