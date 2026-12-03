package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f138_test.go — S82 GAP7 batch f138 (#6479): the Specialize
// seam (S7-07) through real specialize families.

const (
	f138GutPriestess = "5d65ba1a-3943-4462-9874-62a1afd45bcd"
	f138GutBestial   = "94f849a3-39c8-4e9a-b359-cdeea1bf7ee2"
	f138GutBrutal    = "8754f970-30a6-416a-917e-ee61e2e3616d"
	f138GutDevious   = "3ed78e19-d512-4fca-83e9-ae68c5a28c07"
	f138GutFurious   = "726f5183-70f4-48d1-b34b-bd0b98ce4233"
	f138GutZealous   = "7e6630bc-5859-417c-b469-816c57d360ee"
)

func TestF138EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f138GutPriestess: "Gut, Fanatical Priestess", f138GutBestial: "Gut, Bestial Fanatic",
		f138GutBrutal: "Gut, Brutal Fanatic", f138GutDevious: "Gut, Devious Fanatic",
		f138GutFurious: "Gut, Furious Fanatic", f138GutZealous: "Gut, Zealous Fanatic",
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

// --- helpers -------------------------------------------------------------

func f138Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

func f138Mana(p *game.Player, colors ...string) {
	for _, c := range colors {
		p.ManaPool.AddMana(game.ManaToken{Color: c})
	}
}

// f138CastGut casts Gut, Fanatical Priestess from the active player's hand
// and resolves it; its enters trigger waits for targets.
func f138CastGut(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Gut, Fanatical Priestess", OracleID: f138GutPriestess,
		TypeLine: "Legendary Creature — Goblin Shaman", ManaCost: "{4}{R}{R}", Colors: []string{"R"},
		Power: 4, Toughness: 3, Owner: me.ID, Controller: me.ID})
	f138Mana(me, "R", "R", "C", "C", "C", "C")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Gut: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// f138GutExiles casts Gut and has it fight an opponent's 2/2, which dies
// and is exiled with Gut. It returns Gut and the exiled card.
func f138GutExiles(t *testing.T, g *game.Game) (uuid.UUID, uuid.UUID) {
	t.Helper()
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, opp.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	gut := f138CastGut(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f138PickTargets(t, g, me.ID, game.TargetRef{Kind: game.TargetCard, ID: gut, Slot: 0},
		game.TargetRef{Kind: game.TargetCard, ID: bear, Slot: 1})
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !slices.ContainsFunc(g.Exile.Cards, func(c game.Card) bool { return c.InstanceID == bear }) {
		t.Fatal("the Bears were not exiled instead of dying")
	}
	return gut, bear
}

func f138PickTargets(t *testing.T, g *game.Game, chooser uuid.UUID, refs ...game.TargetRef) {
	t.Helper()
	for _, ref := range refs {
		p := effectstest.LatestPickTarget(g, chooser)
		if p == nil {
			t.Fatalf("no pick_target prompt for slot %d", ref.Slot)
		}
		if err := g.ResolvePickTargets(p.ID, chooser, []game.TargetRef{ref}); err != nil {
			t.Fatalf("ResolvePickTargets slot %d: %v", ref.Slot, err)
		}
	}
}

// f138Specialize discards `discard` from the active player's hand to
// Gut's Specialize {5} and resolves it.
func f138Specialize(t *testing.T, g *game.Game, gut, discard uuid.UUID) error {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	f138Mana(me, "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, gut, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{discard}}); err != nil {
		return err
	}
	effectstest.PassPriorityAroundTable(t, g)
	return nil
}

func f138HandCard(p *game.Player, name, typeLine, cost string, colors []string, identity ...string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Colors: colors,
		ColorIdentity: identity, Owner: p.ID, Controller: p.ID})
	return id
}

func f138Tokens(g *game.Game, controller uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

func f138HasKeyword(t *testing.T, g *game.Game, id uuid.UUID, kw string) bool {
	t.Helper()
	c, _ := f138Card(g, id)
	return game.HasKeyword(&c, kw)
}

// --- Gut, Fanatical Priestess -------------------------------------------

// Gut fights a creature it does not control, and the creature that would
// die is exiled instead, exiled with Gut. Specializing by a blue card makes
// it Gut, Devious Fanatic — the same object, 5/4 — and its trigger makes a
// 3/3 flying, hasty token copy of the exiled card, sacrificed at the
// beginning of its controller's next end step.
func TestF138GutSpecializesAndCopiesTheExiledCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	gut, bear := f138GutExiles(t, g)
	if c, _ := f138Card(g, gut); c.DamageMarked != 2 {
		t.Errorf("Gut has %d damage after the fight, want 2", c.DamageMarked)
	}
	blue := f138HandCard(me, "Opt", "Instant", "{U}", []string{"U"})
	if err := f138Specialize(t, g, gut, blue); err != nil {
		t.Fatalf("specialize: %v", err)
	}
	c, _ := f138Card(g, gut)
	if c.Name != "Gut, Devious Fanatic" || c.OracleID != f138GutDevious || c.CurrentPower() != 5 || c.CurrentToughness() != 4 {
		t.Fatalf("Gut is %q %d/%d, want Gut, Devious Fanatic 5/4", c.Name, c.CurrentPower(), c.CurrentToughness())
	}
	if c.DamageMarked != 2 {
		t.Errorf("specializing cleared Gut's damage (%d)", c.DamageMarked)
	}
	if !slices.ContainsFunc(me.Graveyard.Cards, func(c game.Card) bool { return c.InstanceID == blue }) {
		t.Error("the discarded card is not in the graveyard")
	}
	toks := f138Tokens(g, me.ID)
	if len(toks) != 1 {
		t.Fatalf("%d tokens, want one copy of the Bears", len(toks))
	}
	tok := toks[0]
	if tok.Name != "Grizzly Bears" || tok.CurrentPower() != 3 || tok.CurrentToughness() != 3 {
		t.Errorf("token %q %d/%d, want a 3/3 Grizzly Bears", tok.Name, tok.CurrentPower(), tok.CurrentToughness())
	}
	for _, kw := range []string{"flying", "haste"} {
		if !f138HasKeyword(t, g, tok.InstanceID, kw) {
			t.Errorf("the token lacks %s", kw)
		}
	}
	if !slices.ContainsFunc(g.Exile.Cards, func(c game.Card) bool { return c.InstanceID == bear }) {
		t.Error("copying moved the exiled card")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if len(f138Tokens(g, me.ID)) != 0 {
		t.Error("the token copy was not sacrificed at the beginning of the end step")
	}
	if c, _ := f138Card(g, gut); c.Name != "Gut, Devious Fanatic" {
		t.Errorf("Gut is %q at the end step", c.Name)
	}
}

// Each color names its Gut and its exception: a Forest is green (its color
// identity) and makes Gut, Bestial Fanatic's 5/5 trampler; red keeps the
// copy's own size with double strike; white makes two 2/2s; black a 4/4
// with menace.
func TestF138EachColorNamesItsGut(t *testing.T) {
	for _, tc := range []struct {
		discard         game.Card
		name            string
		n, power, tough int
		keywords        []string
	}{
		{game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", ColorIdentity: []string{"G"}}, "Gut, Bestial Fanatic", 1, 5, 5, []string{"trample", "haste"}},
		{game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}}, "Gut, Furious Fanatic", 1, 2, 2, []string{"double strike", "haste"}},
		{game.Card{Name: "Swords", TypeLine: "Instant", ManaCost: "{W}", Colors: []string{"W"}}, "Gut, Zealous Fanatic", 2, 2, 2, []string{"haste"}},
		{game.Card{Name: "Duress", TypeLine: "Sorcery", ManaCost: "{B}", Colors: []string{"B"}}, "Gut, Brutal Fanatic", 1, 4, 4, []string{"menace", "haste"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			gut, _ := f138GutExiles(t, g)
			d := tc.discard
			d.InstanceID, d.Owner, d.Controller = uuid.New(), me.ID, me.ID
			me.Hand.PushTop(d)
			if err := f138Specialize(t, g, gut, d.InstanceID); err != nil {
				t.Fatalf("specialize: %v", err)
			}
			if c, _ := f138Card(g, gut); c.Name != tc.name {
				t.Fatalf("Gut is %q, want %s", c.Name, tc.name)
			}
			toks := f138Tokens(g, me.ID)
			if len(toks) != tc.n {
				t.Fatalf("%d tokens, want %d", len(toks), tc.n)
			}
			for _, tok := range toks {
				if tok.CurrentPower() != tc.power || tok.CurrentToughness() != tc.tough {
					t.Errorf("token %d/%d, want %d/%d", tok.CurrentPower(), tok.CurrentToughness(), tc.power, tc.tough)
				}
				for _, kw := range tc.keywords {
					if !f138HasKeyword(t, g, tok.InstanceID, kw) {
						t.Errorf("token lacks %s", kw)
					}
				}
			}
		})
	}
}

// A multicolored discard asks which of its colors; a colorless nonland
// card is still discarded and the mana spent, but Gut does not
// specialize and may specialize later.
func TestF138MulticoloredAndColorlessDiscards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	gut, _ := f138GutExiles(t, g)
	ring := f138HandCard(me, "Sol Ring", "Artifact", "{1}", nil)
	if err := f138Specialize(t, g, gut, ring); err != nil {
		t.Fatalf("specialize: %v", err)
	}
	if c, _ := f138Card(g, gut); c.Name != "Gut, Fanatical Priestess" || c.Specialized() {
		t.Fatalf("a colorless discard specialized Gut into %q", c.Name)
	}
	if me.ManaPool.Total() != 0 || !slices.ContainsFunc(me.Graveyard.Cards, func(c game.Card) bool { return c.InstanceID == ring }) {
		t.Error("the cost was not paid")
	}

	decay := f138HandCard(me, "Abrupt Decay", "Instant", "{B}{G}", []string{"B", "G"})
	if err := f138Specialize(t, g, gut, decay); err != nil {
		t.Fatalf("specialize: %v", err)
	}
	p := effectstest.PendingOfKind(g, game.PendingChoiceColor)
	if p == nil {
		t.Fatal("no color choice for a black-green discard")
	}
	if !slices.Equal(p.ColorOptions, []string{"B", "G"}) {
		t.Errorf("offered %v, want [B G]", p.ColorOptions)
	}
	if err := g.ResolveColorChoice(p.ID, me.ID, "B"); err != nil {
		t.Fatalf("ResolveColorChoice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := f138Card(g, gut); c.Name != "Gut, Brutal Fanatic" {
		t.Errorf("Gut is %q, want Gut, Brutal Fanatic", c.Name)
	}
	// A specialized card has no Specialize.
	f138Mana(me, "C", "C", "C", "C", "C")
	other := f138HandCard(me, "Opt", "Instant", "{U}", []string{"U"})
	if err := g.ActivateCatalogAbility(me.ID, gut, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{other}}); err == nil {
		t.Error("a specialized Gut activated Specialize")
	}
}

// Specialize is a sorcery-speed ability that needs a card to discard and
// {5}; with no exiled card the specialized Gut makes nothing.
func TestF138SpecializeTimingCostAndNothingExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	gut := effectstest.ApcB1Push(g, me.ID, "Gut, Fanatical Priestess", "Legendary Creature — Goblin Shaman", f138GutPriestess, "{4}{R}{R}", 4, 3)
	opt := f138HandCard(me, "Opt", "Instant", "{U}", []string{"U"})
	f138Mana(me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, gut, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{opt}}); err == nil {
		t.Error("Specialize was activated for {4}")
	}
	f138Mana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, gut, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("Specialize was activated without discarding a card")
	}
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if err := g.ActivateCatalogAbility(me.ID, gut, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{opt}}); err == nil {
		t.Error("Specialize was activated outside a main phase")
	}
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	f138Mana(me, "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, gut, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{opt}}); err != nil {
		t.Fatalf("specialize: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := f138Card(g, gut); c.Name != "Gut, Devious Fanatic" {
		t.Fatalf("Gut is %q", c.Name)
	}
	if n := len(f138Tokens(g, me.ID)); n != 0 {
		t.Errorf("%d tokens with nothing exiled with Gut", n)
	}
}

// With two creature cards exiled with Gut, its controller chooses which
// one the token copies.
func TestF138TwoExiledCardsAskWhichToCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	gut, bear := f138GutExiles(t, g)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	g.WithWriteLock(func() {
		ref := game.ObjectRef{ID: gut, Epoch: lookupEpoch(g, gut)}
		g.ExileIfItWouldDieThisTurnLinkedForEffect(ref, ogre, me.ID, "test")
		if err := g.DestroyPermanentForEffect(ogre); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	opt := f138HandCard(me, "Opt", "Instant", "{U}", []string{"U"})
	if err := f138Specialize(t, g, gut, opt); err != nil {
		t.Fatalf("specialize: %v", err)
	}
	p := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if p == nil {
		t.Fatal("no choice between the two exiled cards")
	}
	if !slices.Contains(p.ChooseCards, bear) || !slices.Contains(p.ChooseCards, ogre) {
		t.Fatalf("offered %v, want the Bears and the Ogre", p.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	toks := f138Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Ogre" {
		t.Fatalf("tokens %v, want one Ogre copy", toks)
	}
}

func lookupEpoch(g *game.Game, id uuid.UUID) int {
	c, _ := g.LookupCardForEffect(id)
	return c.ObjectEpoch
}
