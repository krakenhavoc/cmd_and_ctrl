package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f184_cards_test.go — S82 GAP7 batch f184 (#6479): the cards built
// on seam S7-13, conjure a duplicate. The rest of the batch is skipped; see
// the commit message.

const (
	f184OracleFallaji  = "665b00cb-1dac-4b6b-8d5a-7af14275df93"
	f184OracleSergeant = "48481142-181d-4e46-8643-0775f03d6f94"
	f184OracleScatter  = "aae9c4e3-8816-4998-8f36-18f0c669f5cb"
	f184OracleTideMage = "45c55ddc-0aec-421c-9c72-75f968372b40"
	f184OracleTerror   = "87922216-84c0-4d34-babc-10fed82ed2d3"
)

func TestF184EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f184OracleSergeant: "Goblin Morale Sergeant",
		f184OracleScatter:  "Spellchain Scatter", f184OracleTideMage: "Vodalian Tide Mage",
		f184OracleTerror: "Replicating Terror",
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

func f184Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f184Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for range 8 {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func f184Conjured(z *game.Zone, name string) []game.Card {
	var out []game.Card
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

// --- Replicating Terror ---------------------------------------------------

// Each opponent sacrifices a nontoken creature: one with only a token has
// nothing to sacrifice. Each creature sacrificed gets a duplicate in MY
// graveyard.
func TestF184ReplicatingTerrorConjuresADuplicateForEachSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	b := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	c := g.Seats[(g.Turn.ActiveSeat+3)%len(g.Seats)]
	aBear := effectstest.B12Creature(g, a.ID, "A Bear", "Creature — Bear", 2, 2)
	bElk := effectstest.B12Creature(g, b.ID, "B Elk", "Creature — Elk", 3, 3)
	// c has only a token.
	token := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "C Spirit", TypeLine: "Token Creature — Spirit",
		Power: 1, Toughness: 1, Owner: c.ID, Controller: c.ID, TokenKey: "spirit"})
	effectstest.CastCatalogSpell(t, g, "Replicating Terror", "Instant", f184OracleTerror, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, a.ID, aBear)
	effectstest.AnswerSacrifice(t, g, b.ID, bElk)
	f184Settle(t, g, me.ID)
	if g.Battlefield.Contains(aBear) || g.Battlefield.Contains(bElk) {
		t.Fatal("an opponent kept the creature they had to sacrifice")
	}
	if !g.Battlefield.Contains(token) {
		t.Error("the token was sacrificed")
	}
	for _, name := range []string{"A Bear", "B Elk"} {
		dups := f184Conjured(me.Graveyard, name)
		if len(dups) != 1 || dups[0].Owner != me.ID {
			t.Errorf("duplicates of %s in my graveyard: %d, want 1 owned by me", name, len(dups))
		}
	}
	if len(f184Conjured(me.Graveyard, "C Spirit")) != 0 {
		t.Error("a duplicate of a token was conjured")
	}
}

// --- Vodalian Tide Mage ---------------------------------------------------

func f184TideMage(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mage := effectstest.B12Push(g, me.ID, "Vodalian Tide Mage", "Creature — Merfolk Wizard", f184OracleTideMage, 3, 3)
	x := effectstest.B12Creature(g, me.ID, "Grizzly X", "Creature — Bear", 2, 2)
	y := effectstest.B12Creature(g, me.ID, "Hill Y", "Creature — Giant", 3, 3)
	return g, me, opp, mage, x, y
}

// Two nontoken creatures connect in one step: one trigger, choose one of
// them, and a duplicate of it goes into my hand.
func TestF184VodalianTideMageDuplicatesTheChosenDamager(t *testing.T) {
	g, me, opp, _, x, y := f184TideMage(t)
	g.WithWriteLock(func() {
		for _, src := range []uuid.UUID{x, y} {
			g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: src, Target: opp.ID, Amount: 2, Combat: true})
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChooseCards(g, me.ID)
	if prompt == nil {
		t.Fatalf("no choose-cards prompt: %+v", g.PendingChoices)
	}
	if len(prompt.ChooseCards) != 2 {
		t.Fatalf("%d candidates, want the two damagers", len(prompt.ChooseCards))
	}
	if err := g.ResolveChooseCards(prompt.ID, me.ID, []uuid.UUID{y}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	f184Settle(t, g, me.ID)
	if got := len(f184Conjured(me.Hand, "Hill Y")); got != 1 {
		t.Errorf("%d duplicates of the chosen creature in hand, want 1", got)
	}
	if got := len(f184Conjured(me.Hand, "Grizzly X")); got != 0 {
		t.Errorf("%d duplicates of the other creature, want 0", got)
	}
}

// A lone damager needs no choice; the Tide Mage itself and a token do not
// count.
func TestF184VodalianTideMageIgnoresItselfAndTokens(t *testing.T) {
	g, me, opp, mage, x, _ := f184TideMage(t)
	token := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Spirit Token", TypeLine: "Token Creature — Spirit",
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID, TokenKey: "spirit"})
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: mage, Target: opp.ID, Amount: 3, Combat: true})
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: token, Target: opp.ID, Amount: 1, Combat: true})
	})
	g.RunStateChecksForTest()
	f184Settle(t, g, me.ID)
	if me.Hand.Size() != 0 && len(f184Conjured(me.Hand, "Vodalian Tide Mage")) != 0 {
		t.Fatal("the Mage's own damage, or a token's, triggered it")
	}
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: x, Target: opp.ID, Amount: 2, Combat: true})
	})
	g.RunStateChecksForTest()
	f184Settle(t, g, me.ID)
	if got := len(f184Conjured(me.Hand, "Grizzly X")); got != 1 {
		t.Errorf("%d duplicates of the lone damager, want 1 with no choice", got)
	}
}

// --- Goblin Morale Sergeant -----------------------------------------------

// Enlisting a nontoken creature: you may conjure a duplicate of it among the
// top five cards of your library; it perpetually gets +1/+0 and gains haste.
func TestF184GoblinMoraleSergeantDuplicatesTheEnlistedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	sergeant := effectstest.B12Push(g, me.ID, "Goblin Morale Sergeant", "Creature — Goblin Soldier", f184OracleSergeant, 2, 1)
	elk := effectstest.B12Creature(g, me.ID, "Elk", "Creature — Elk", 3, 3)
	before := me.Library.Size()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttackerDeclWith(game.AttackDeclaration{Attacker: sergeant, Target: g.Seats[1].ID, Enlist: elk}, game.DeclareAttackersParams{}); err != nil {
		t.Fatalf("declare with enlist: %v", err)
	}
	g.RunStateChecksForTest()
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	f184Settle(t, g, me.ID)
	if me.Library.Size() != before+1 {
		t.Fatalf("library %d → %d, want one conjured card", before, me.Library.Size())
	}
	idx := -1
	for i, c := range me.Library.Cards {
		if c.Conjured && c.Name == "Elk" {
			idx = i
		}
	}
	// The top of the library is the end of the slice.
	if depth := len(me.Library.Cards) - 1 - idx; idx < 0 || depth > 4 {
		t.Fatalf("the duplicate is %d cards from the top, want among the top five", depth)
	}
	d := f184Card(g, me.Library.Cards[idx].InstanceID)
	if !slices.Contains(d.PerpetualKeywords, "haste") || len(d.Perpetual) == 0 {
		t.Errorf("duplicate perpetual keywords %v, mods %v; want haste and +1/+0", d.PerpetualKeywords, d.Perpetual)
	}
	if d.CurrentPower() != 4 {
		t.Errorf("the duplicate is %d/%d, want 4/3", d.CurrentPower(), d.CurrentToughness())
	}
}

// --- Spellchain Scatter ---------------------------------------------------

func f184Scatter(t *testing.T, kicked bool) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.FillPoolColored(me, "R", 1)
	params := game.CastSpellParams{}
	if kicked {
		effectstest.FillPoolColored(me, "U", 1)
		params.OptionalCosts = []int{0}
	}
	effectstest.CastFromHandForTest(t, g, me, "Spellchain Scatter", "Instant", "{R}", f184OracleScatter, params)
	f184Settle(t, g, me.ID)
	return g, me
}

// The next instant or sorcery cast this turn gets a duplicate in hand; an
// unkicked Scatter has it discarded at the beginning of my next end step.
func TestF184SpellchainScatterUnkickedDiscardsTheDuplicateAtTheEndStep(t *testing.T) {
	g, me := f184Scatter(t, false)
	effectstest.CastCatalogSpell(t, g, "Plain Bolt", "Instant", "", nil)
	f184Settle(t, g, me.ID)
	if got := len(f184Conjured(me.Hand, "Plain Bolt")); got != 1 {
		t.Fatalf("%d duplicates in hand, want 1", got)
	}
	// Only the next spell: a second one gets nothing.
	effectstest.CastCatalogSpell(t, g, "Other Bolt", "Instant", "", nil)
	f184Settle(t, g, me.ID)
	if len(f184Conjured(me.Hand, "Other Bolt")) != 0 {
		t.Error("a second spell was duplicated")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	f184Settle(t, g, me.ID)
	if got := len(f184Conjured(me.Hand, "Plain Bolt")); got != 0 {
		t.Errorf("the duplicate is still in hand after the end step (%d)", got)
	}
	if len(f184Conjured(me.Graveyard, "Plain Bolt")) != 1 {
		t.Error("the duplicate was not discarded")
	}
}

// Kicked: the duplicate stays.
func TestF184SpellchainScatterKickedKeepsTheDuplicate(t *testing.T) {
	g, me := f184Scatter(t, true)
	effectstest.CastCatalogSpell(t, g, "Plain Bolt", "Sorcery", "", nil)
	f184Settle(t, g, me.ID)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	f184Settle(t, g, me.ID)
	if got := len(f184Conjured(me.Hand, "Plain Bolt")); got != 1 {
		t.Errorf("%d duplicates in hand after the end step, want the kicked Scatter's duplicate kept", got)
	}
}
