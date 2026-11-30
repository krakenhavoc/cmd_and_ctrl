package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b888_cards_test.go — Antiquities, artifacts and their hosts, batch 888 (#5640, S82 OLD). Every test
// plays the real catalog entry through the engine.

const (
	oldB888Avenger  = "a4b60080-3f80-4aeb-8bd9-7953e77aaf75"
	oldB888Pixies   = "bbf183bc-d502-4432-8202-f29f60c08396"
	oldB888Treefolk = "f3aaef18-dc32-40d6-b48c-f957aa31247f"
	oldB888Drafna   = "24a78116-d5e0-4e30-b192-d8bffe347a0c"
	oldB888Recall   = "ed1e5d24-c8a8-48fe-a88f-1003ad432477"
	oldB888Damping  = "6b2184ce-d6b1-411e-80ac-05a6e5993a39"
	oldB888Shape    = "82a6d89d-9215-4540-b7d5-26cdd6afb05b"
	oldB888SuChi    = "9a28d53e-c789-47de-8f3e-a251843ac596"
	oldB888Crumble  = "8d6e39b0-a190-40a0-a8e1-ee82f477376f"
	oldB888Gate     = "bbb005de-bbba-458e-87c1-912a004e80da"
	oldB888Tetravus = "85255c26-4e74-4cf0-91a6-78ddba5abdc6"
)

func TestOldB888CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB888Avenger: "Gaea's Avenger", oldB888Pixies: "Argothian Pixies", oldB888Treefolk: "Argothian Treefolk",
		oldB888Drafna: "Drafna's Restoration", oldB888Recall: "Hurkyl's Recall", oldB888Damping: "Damping Field",
		oldB888Shape: "Shapeshifter", oldB888SuChi: "Su-Chi", oldB888Crumble: "Crumble", oldB888Gate: "Gate to Phyrexia",
		oldB888Tetravus: "Tetravus",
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

func oldB888Edit(g *game.Game, id uuid.UUID, edit func(c *game.Card)) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				edit(&g.Battlefield.Cards[i])
			}
		}
	})
}

// enter puts a catalog card onto the battlefield from the hand so its as-enters and enters-with
// replacements run; it is not summoning sick.
func oldB888Enter(t *testing.T, g *game.Game, owner *game.Player, name, typeLine, oracle string, p, tough int) uuid.UUID {
	t.Helper()
	c := game.NewCard(name, owner.ID)
	c.TypeLine, c.OracleID, c.Power, c.Toughness = typeLine, oracle, p, tough
	owner.Hand.PushTop(c)
	var id uuid.UUID
	g.WithWriteLock(func() {
		var err error
		id, err = g.PutFromHandOntoBattlefieldForEffect(c.InstanceID, game.HandEntryOptions{Controller: owner.ID})
		if err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.FindBattlefieldCardForTest(g, id).SummonedThisTurn = false
	return id
}

// Gaea's Avenger: 1 plus the artifacts its controller's opponents control.
func TestOldB888GaeasAvengerCountsOpponentsArtifacts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	av := effectstest.B12Push(g, me.ID, "Gaea's Avenger", "Creature — Treefolk", oldB888Avenger, 0, 0)
	if p, tough := effectstest.PtOf(t, g, av); p != 1 || tough != 1 {
		t.Fatalf("with no artifacts it is %d/%d, want 1/1", p, tough)
	}
	effectstest.B12Permanent(g, me.ID, "Mine", "Artifact")
	effectstest.B12Permanent(g, opp.ID, "Theirs A", "Artifact")
	effectstest.B12Permanent(g, g.Seats[2].ID, "Theirs B", "Artifact Creature — Golem")
	effectstest.B12Permanent(g, opp.ID, "Not Artifact", "Enchantment")
	if p, tough := effectstest.PtOf(t, g, av); p != 3 || tough != 3 {
		t.Errorf("with two opposing artifacts it is %d/%d, want 3/3", p, tough)
	}
}

// Argothian Pixies: artifact creatures can't block it, and damage from them is prevented; other damage isn't.
func TestOldB888ArgothianPixies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	pixies := effectstest.B12Push(g, me.ID, "Argothian Pixies", "Creature — Faerie", oldB888Pixies, 2, 1)
	golem := effectstest.B12Creature(g, opp.ID, "Golem", "Artifact Creature — Golem", 3, 3)
	rock := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Rock", "Artifact", "")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(golem, pixies, 3); err != nil {
			t.Fatal(err)
		}
	})
	if c, _ := g.LookupCardForEffect(pixies); c.DamageMarked != 0 {
		t.Errorf("artifact creature damage marked %d, want 0", c.DamageMarked)
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(rock, pixies, 1); err != nil {
			t.Fatal(err)
		}
	})
	if c, _ := g.LookupCardForEffect(pixies); c.DamageMarked != 1 {
		t.Errorf("a noncreature artifact's damage marked %d, want 1 (only artifact CREATURES are prevented)", c.DamageMarked)
	}
	_ = bear
}

func TestOldB888ArgothianPixiesCantBeBlockedByArtifactCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pixies := effectstest.B12Push(g, me.ID, "Argothian Pixies", "Creature — Faerie", oldB888Pixies, 2, 1)
	golem := effectstest.B12Creature(g, opp.ID, "Golem", "Artifact Creature — Golem", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 1, 1)
	effectstest.DeclareAttack(t, g, opp.ID, pixies)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(golem, pixies); err == nil {
		t.Error("an artifact creature blocked the Pixies")
	}
	if err := g.DeclareBlocker(bear, pixies); err != nil {
		t.Errorf("a plain creature could not block: %v", err)
	}
}

// Argothian Treefolk: damage from any artifact source is prevented.
func TestOldB888ArgothianTreefolk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	tree := effectstest.B12Push(g, me.ID, "Argothian Treefolk", "Creature — Treefolk", oldB888Treefolk, 3, 5)
	rock := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Rock", "Artifact", "")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(rock, tree, 2); err != nil {
			t.Fatal(err)
		}
	})
	if c, _ := g.LookupCardForEffect(tree); c.DamageMarked != 0 {
		t.Errorf("artifact damage marked %d, want 0", c.DamageMarked)
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(bear, tree, 2); err != nil {
			t.Fatal(err)
		}
	})
	if c, _ := g.LookupCardForEffect(tree); c.DamageMarked != 2 {
		t.Errorf("a plain creature's damage marked %d, want 2", c.DamageMarked)
	}
}

// Drafna's Restoration: any number of artifact cards from the target player's graveyard go on top of their library.
func TestOldB888DrafnasRestoration(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.GraveyardCardOf(g, opp, "Rock A", "Artifact", "", "")
	b := effectstest.GraveyardCardOf(g, opp, "Rock B", "Artifact", "", "")
	bear := effectstest.GraveyardCardOf(g, opp, "Bear", "Creature — Bear", "", "")
	mine := effectstest.GraveyardCardOf(g, me, "My Rock", "Artifact", "", "")
	spell := effectstest.HandCardFull(me, "Drafna's Restoration", "Sorcery", "{U}", oldB888Drafna, []string{"U"})
	effectstest.FloatForTest(g, me, "UUUU")
	refs := append(effectstest.PlayerRefs(opp.ID), effectstest.CardRefs(a, bear)...)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: refs}); err == nil {
		t.Fatal("a nonartifact card was accepted")
	}
	refs = append(effectstest.PlayerRefs(opp.ID), effectstest.CardRefs(a, mine)...)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: refs}); err == nil {
		t.Fatal("a card from another graveyard was accepted")
	}
	refs = append(effectstest.PlayerRefs(opp.ID), effectstest.CardRefs(a, b)...)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: refs}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	order := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePutInLibrary, me.ID)
	if order == nil {
		t.Fatalf("the caster was not asked for the order: %+v", g.PendingChoices)
	}
	if err := g.ResolvePutInLibrary(order.ID, me.ID, nil, []uuid.UUID{b, a}); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	if opp.Graveyard.Contains(a) || opp.Graveyard.Contains(b) || !opp.Graveyard.Contains(bear) {
		t.Error("exactly the two artifact cards should have left the graveyard")
	}
	if n := len(opp.Library.Cards); opp.Library.Cards[n-1].InstanceID != b {
		t.Errorf("the first card in the order is not on top")
	}
}

// Hurkyl's Recall: every artifact the target player owns returns to hand, whoever controls it.
func TestOldB888HurkylsRecall(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	theirs := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Theirs", "Artifact", "")
	stolen := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Stolen", "Artifact", "")
	oldB888Edit(g, stolen, func(c *game.Card) { c.Owner = opp.ID })
	mine := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Mine", "Artifact", "")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	spell := effectstest.HandCardFull(me, "Hurkyl's Recall", "Instant", "{1}{U}", oldB888Recall, []string{"U"})
	effectstest.FloatForTest(g, me, "UC")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) || g.Battlefield.Contains(stolen) {
		t.Error("an artifact the opponent owns stayed on the battlefield")
	}
	if !opp.Hand.Contains(theirs) || !opp.Hand.Contains(stolen) {
		t.Error("the owned artifacts did not reach their owner's hand")
	}
	if !g.Battlefield.Contains(mine) || !g.Battlefield.Contains(bear) {
		t.Error("something that is not an artifact the target owns was returned")
	}
}

// Damping Field: a player's untap step untaps one artifact, not two.
func TestOldB888DampingFieldCapsArtifacts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	owner := g.Seats[1]
	effectstest.PushPermanentForTest(g, owner.ID, "Damping Field", oldB888Damping, "Enchantment")
	a := effectstest.PushTappedForTest(g, owner.ID, "Rock A", "", "Artifact")
	b := effectstest.PushTappedForTest(g, owner.ID, "Rock B", "", "Artifact")
	forest := effectstest.PushTappedForTest(g, owner.ID, "Forest", "", "Basic Land — Forest")
	choice := effectstest.AdvanceToUntapChoiceOf(t, g, 1)
	if choice.ChooseMin != 1 || choice.ChooseMax != 1 || len(choice.ChooseCards) != 2 {
		t.Fatalf("bounds %d..%d over %d permanents, want 1..1 over the two artifacts", choice.ChooseMin, choice.ChooseMax, len(choice.ChooseCards))
	}
	if err := g.ResolveUntapChoice(choice.ID, owner.ID, []uuid.UUID{a, b}); err == nil {
		t.Fatal("two artifacts were accepted")
	}
	if err := g.ResolveUntapChoice(choice.ID, owner.ID, []uuid.UUID{b}); err != nil {
		t.Fatalf("one artifact was refused: %v", err)
	}
	if effectstest.TappedForTest(t, g, b) || !effectstest.TappedForTest(t, g, a) || effectstest.TappedForTest(t, g, forest) {
		t.Error("only the chosen artifact untaps; a land is not capped")
	}
}

// Shapeshifter: the number chosen as it enters is its power, and 7 less that its toughness; the upkeep may change it.
func TestOldB888Shapeshifter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	id := oldB888Enter(t, g, me, "Shapeshifter", "Artifact Creature — Shapeshifter", oldB888Shape, 0, 0)
	effectstest.AnswerNumber(t, g, me.ID, 5)
	g.RunStateChecksForTest()
	if p, tough := effectstest.PtOf(t, g, id); p != 5 || tough != 2 {
		t.Fatalf("after choosing 5 it is %d/%d, want 5/2", p, tough)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	pa := effectstest.AnswerNumber(t, g, me.ID, 1)
	if pa.Min != 0 || pa.Max != 7 {
		t.Errorf("the upkeep prompt allows %d..%d, want 0..7", pa.Min, pa.Max)
	}
	g.RunStateChecksForTest()
	if p, tough := effectstest.PtOf(t, g, id); p != 1 || tough != 6 {
		t.Errorf("after choosing 1 it is %d/%d, want 1/6", p, tough)
	}
}

// Su-Chi: when it dies, you add four colorless mana.
func TestOldB888SuChiAddsFourColorless(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	suchi := effectstest.B12Push(g, me.ID, "Su-Chi", "Artifact Creature — Construct", oldB888SuChi, 4, 4)
	before := effectstest.PoolSize(g, me.ID)
	g.WithWriteLock(func() { g.DestroyPermanentsForEffect([]uuid.UUID{suchi}) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PoolSize(g, me.ID) - before; got != 4 {
		t.Errorf("the pool gained %d mana, want 4", got)
	}
}

// Crumble: destroys the artifact, which can't regenerate, and its controller gains life equal to its mana value.
func TestOldB888Crumble(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	rock := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Rock", "Artifact", "")
	oldB888Edit(g, rock, func(c *game.Card) { c.ManaCost = "{4}" })
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	spell := effectstest.HandCardFull(me, "Crumble", "Instant", "{G}", oldB888Crumble, []string{"G"})
	effectstest.FloatForTest(g, me, "G")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("a nonartifact was accepted")
	}
	life, myLife := opp.Life, me.Life
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(rock)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Error("the artifact was not destroyed")
	}
	if opp.Life != life+4 || me.Life != myLife {
		t.Errorf("life: opponent %d (want %d), caster %d (want %d)", opp.Life, life+4, me.Life, myLife)
	}
}

// Gate to Phyrexia: sacrifice a creature to destroy an artifact, in your upkeep, once each turn.
func TestOldB888GateToPhyrexia(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[1], g.Seats[0]
	gate := effectstest.B12Push(g, me.ID, "Gate to Phyrexia", "Enchantment", oldB888Gate, 0, 0)
	rock1 := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Rock 1", "Artifact", "")
	rock2 := effectstest.PushArtifactToBattlefieldForTest(g, opp.ID, "Rock 2", "Artifact", "")
	fodder1 := effectstest.B12Creature(g, me.ID, "Fodder 1", "Creature — Rat", 1, 1)
	fodder2 := effectstest.B12Creature(g, me.ID, "Fodder 2", "Creature — Rat", 1, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	if err := g.ActivateCatalogAbility(me.ID, gate, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(rock1), SacrificeIDs: []uuid.UUID{fodder1}}); err == nil {
		t.Fatal("activated in another player's upkeep")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	if err := g.ActivateCatalogAbility(me.ID, gate, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(rock1), SacrificeIDs: []uuid.UUID{fodder1}}); err != nil {
		t.Fatalf("activate in your upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock1) || g.Battlefield.Contains(fodder1) {
		t.Error("the artifact and the sacrificed creature should both be gone")
	}
	if err := g.ActivateCatalogAbility(me.ID, gate, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(rock2), SacrificeIDs: []uuid.UUID{fodder2}}); err == nil {
		t.Error("activated twice in one turn")
	}
}

func oldB888OrderTriggers(t *testing.T, g *game.Game) {
	t.Helper()
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerOrder) != nil {
		effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
	}
}

// Tetravus: enters with three counters; the upkeep trades counters for flying Tetravite tokens that can't be
// enchanted, and exiling those tokens gives the counters back.
func TestOldB888Tetravus(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	tet := oldB888Enter(t, g, me, "Tetravus", "Artifact Creature — Construct", oldB888Tetravus, 1, 1)
	if n := effectstest.CounterCount(g, tet, game.CounterPlusOne); n != 3 {
		t.Fatalf("entered with %d +1/+1 counters, want 3", n)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	oldB888OrderTriggers(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	pa := effectstest.AnswerNumber(t, g, me.ID, 2)
	if pa.Max != 3 {
		t.Errorf("the prompt allows up to %d, want 3", pa.Max)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// The second trigger may already offer the two new tokens: take none.
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceChooseCards) != nil {
		effectstest.AnswerChooseCards(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := effectstest.CounterCount(g, tet, game.CounterPlusOne); n != 1 {
		t.Errorf("%d counters left, want 1", n)
	}
	var ids []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name != "Tetravite" {
			continue
		}
		ids = append(ids, c.InstanceID)
		if !c.IsToken() || !c.IsArtifact() || !c.IsCreature() || c.Power != 1 || c.Toughness != 1 {
			t.Errorf("Tetravite is %q %d/%d", c.TypeLine, c.Power, c.Toughness)
		}
		if !effectstest.HasKeywordOnBattlefield(t, g, c.InstanceID, "flying") {
			t.Error("a Tetravite has no flying")
		}
	}
	if len(ids) != 2 {
		t.Fatalf("%d Tetravite tokens, want 2", len(ids))
	}
	// Next upkeep: exile both, for two counters.
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	oldB888OrderTriggers(t, g)
	for i := 0; i < 4; i++ {
		switch {
		case effectstest.PayAmountPrompt(g, me.ID) != nil:
			effectstest.AnswerNumber(t, g, me.ID, 0)
		case effectstest.LatestChoiceOfKind(g, game.PendingChoiceChooseCards) != nil:
			effectstest.AnswerChooseCards(t, g, me.ID, ids...)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if n := effectstest.CounterCount(g, tet, game.CounterPlusOne); n != 3 {
		t.Errorf("%d counters after exiling two tokens, want 3", n)
	}
	for _, id := range ids {
		if g.Battlefield.Contains(id) {
			t.Error("a chosen token is still on the battlefield")
		}
	}
}
