package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f187_cards_test.go — S82 GAP7 batch f187 (#6479): the cards
// built on seam S7-13, conjure a duplicate (the two that need no prismatic).

const (
	f187ProdigyOracle   = "78b2b8ef-912f-433b-9330-b65f11d9b009"
	f187LoamfrillOracle = "8a8c2b0b-3172-48d6-be6f-69410a552139"
)

func TestF187EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f187ProdigyOracle: "Dragonsoul Prodigy", f187LoamfrillOracle: "Pampered Loamfrill",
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

func f187Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 10; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func f187Conjured(z *game.Zone, name string) []game.Card {
	var out []game.Card
	if z == nil {
		return nil
	}
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

// --- Dragonsoul Prodigy --------------------------------------------------

// The first Omen spell each turn conjures a duplicate of its card onto the
// battlefield (the Dragon half) with haste; a second Omen spell, and a
// Dragon cast as a permanent, conjure nothing. At the next end step the
// duplicate is shuffled into its owner's library.
func TestF187DragonsoulProdigyConjuresADuplicateOfTheFirstOmenAndShufflesItAway(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Dragonsoul Prodigy", "Creature — Human Monk", f187ProdigyOracle, false)

	omen := effectstest.TdmOmenCards["Scavenger Regent"]
	omen.InstanceID, omen.Owner, omen.Controller = uuid.New(), me.ID, me.ID
	me.Hand.PushTop(omen)
	if err := g.CastSpell(me.ID, omen.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("cast the Omen: %v", err)
	}
	f187Settle(t, g, me.ID)
	dups := f187Conjured(g.Battlefield, "Scavenger Regent")
	if len(dups) != 1 {
		t.Fatalf("%d duplicates on the battlefield after the first Omen spell, want 1", len(dups))
	}
	dup := dups[0]
	if dup.Controller != me.ID || dup.Owner != me.ID || !dup.IsCreature() {
		t.Errorf("duplicate controller %v owner %v creature %v; want my Dragon", dup.Controller, dup.Owner, dup.IsCreature())
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, dup.InstanceID, "haste") {
		t.Error("the duplicate has no haste")
	}

	// A second Omen spell this turn: no second duplicate.
	omen2 := effectstest.TdmOmenCards["Scavenger Regent"]
	omen2.InstanceID, omen2.Owner, omen2.Controller = uuid.New(), me.ID, me.ID
	me.Hand.PushTop(omen2)
	if err := g.CastSpell(me.ID, omen2.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
		t.Fatalf("cast the second Omen: %v", err)
	}
	f187Settle(t, g, me.ID)
	if n := len(f187Conjured(g.Battlefield, "Scavenger Regent")); n != 1 {
		t.Errorf("%d duplicates after a second Omen spell, want still 1", n)
	}

	// At the next end step the duplicate is shuffled into my library.
	effectstest.AdvanceTo(t, g, game.StepEnd)
	f187Settle(t, g, me.ID)
	if g.Battlefield.Contains(dup.InstanceID) {
		t.Error("the duplicate was not removed from the battlefield at the end step")
	}
	if !me.Library.Contains(dup.InstanceID) {
		t.Error("the duplicate is not in its owner's library")
	}
}

func TestF187DragonsoulProdigyIgnoresADragonCastAsAPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Dragonsoul Prodigy", "Creature — Human Monk", f187ProdigyOracle, false)
	omen := effectstest.TdmOmenCards["Scavenger Regent"]
	omen.InstanceID, omen.Owner, omen.Controller = uuid.New(), me.ID, me.ID
	me.Hand.PushTop(omen)
	if err := g.CastSpell(me.ID, omen.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Dragon: %v", err)
	}
	f187Settle(t, g, me.ID)
	if n := len(f187Conjured(g.Battlefield, "Scavenger Regent")); n != 0 {
		t.Errorf("a Dragon cast as a creature spell was duplicated (%d)", n)
	}
}

// --- Pampered Loamfrill --------------------------------------------------

// Renew: exile the Loamfrill from the graveyard; the duplicate of the
// other creature card goes on top of my library with +1/+1 and deathtouch,
// and the original stays in the graveyard. A noncreature card and the
// Loamfrill itself are not legal targets.
func TestF187PamperedLoamfrillConjuresABoostedDuplicateOnTopOfTheLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	giant := effectstest.PushGraveyardPermanent(me, "Hill Giant", "Creature — Giant", "{3}{R}")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == giant {
				me.Graveyard.Cards[i].Power, me.Graveyard.Cards[i].Toughness = 3, 3
			}
		}
	})
	spell := effectstest.PushGraveyardTyped(me, "Old Spell", "Sorcery")
	loam := effectstest.PushCatalogGraveyardCard(me, "Pampered Loamfrill", "Creature — Lizard", f187LoamfrillOracle, 1, 1)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{G}{G}"); err != nil {
		t.Fatalf("mana: %v", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, loam, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: spell}}}); err == nil {
		t.Fatal("a noncreature card was accepted as the target")
	}
	if err := g.ActivateCatalogAbility(me.ID, loam, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: loam}}}); err == nil {
		t.Fatal("the Loamfrill itself was accepted as the target")
	}
	if err := g.ActivateCatalogAbility(me.ID, loam, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: giant}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if !g.Exile.Contains(loam) {
		t.Fatal("the cost did not exile the Loamfrill")
	}
	f187Settle(t, g, me.ID)
	if !me.Graveyard.Contains(giant) {
		t.Error("the original left the graveyard")
	}
	top := me.Library.Cards[len(me.Library.Cards)-1]
	if !top.Conjured || top.Name != "Hill Giant" {
		t.Fatalf("top of library is %q (conjured %v), want the Hill Giant duplicate", top.Name, top.Conjured)
	}
	c, _ := g.LookupCardForEffect(top.InstanceID)
	if c.CurrentPower() != 4 || c.CurrentToughness() != 4 || !slices.Contains(c.PerpetualKeywords, "deathtouch") {
		t.Errorf("duplicate is %d/%d, keywords %v; want 4/4 with deathtouch", c.CurrentPower(), c.CurrentToughness(), c.PerpetualKeywords)
	}
}
