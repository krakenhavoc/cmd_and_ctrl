package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d005_cards_test.go — Torment, gap batch d005 (#5612, S82 OLD).
// Every test plays the real catalog entry through the engine.

const (
	oldD005Mortiphobia = "4fb8312c-058a-415c-93ab-59d37ebad270"
	oldD005Blightcut   = "c40bd057-d1be-45e2-9ebf-4ab176195f17"
	oldD005Narcissism  = "59cd56d2-42f3-44de-b1b8-a5f9105dcaa8"
	oldD005Nostalgic   = "fabbc474-682c-4565-861c-d41de05abb8f"
	oldD005Grinder     = "a9f279a5-c35f-4703-a583-050f2dffb28e"
	oldD005Parallel    = "963cfdbe-775c-4267-a617-66f10e9d7f4f"
	oldD005Arsonist    = "9ece4b78-9554-4e4e-8491-68a6091f9c6a"
	oldD005Petradon    = "ef2e711f-7362-4eed-8f91-f3d653e7f434"
	oldD005Pitchstone  = "da6a9a2e-7bed-46d7-b7dc-18d4a220b81e"
	oldD005Plagiarize  = "ba4f9450-d468-4686-9f48-00fa08c6ac52"
)

func TestOldD005CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD005Mortiphobia: "Mortiphobia", oldD005Blightcut: "Nantuko Blightcutter", oldD005Narcissism: "Narcissism",
		oldD005Nostalgic: "Nostalgic Dreams", oldD005Grinder: "Organ Grinder", oldD005Parallel: "Parallel Evolution",
		oldD005Arsonist: "Pardic Arsonist", oldD005Petradon: "Petradon", oldD005Pitchstone: "Pitchstone Wall", oldD005Plagiarize: "Plagiarize",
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

func oldD005Hand(p *game.Player) uuid.UUID { return effectstest.HandCard(p, "Spare", "Sorcery") }

func TestOldD005MortiphobiaExilesAGraveyardCardForADiscardOrTheSacrifice(t *testing.T) {
	for idx, viaDiscard := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, ench := effectstest.OdyB3Source(t, g, "Mortiphobia", "Enchantment", oldD005Mortiphobia, "B", "B")
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		victim := effectstest.PushGraveyardCardTyped(opp, "Victim", "Creature — Bear")
		params := game.ActivateAbilityParams{Targets: effectstest.CardTarget(victim)}
		if viaDiscard {
			if err := g.ActivateCatalogAbility(me.ID, ench, idx, params); err == nil {
				t.Fatal("paid the discard with no card")
			}
			params.DiscardIDs = []uuid.UUID{oldD005Hand(me)}
		}
		effectstest.B06AddMana(me, "B", "B")
		effectstest.B16Activate(t, g, me.ID, ench, idx, game.ActivateAbilityParams{Targets: params.Targets, DiscardIDs: params.DiscardIDs})
		if !g.Exile.Contains(victim) {
			t.Errorf("row %d: the graveyard card was not exiled", idx)
		}
		if gone := !g.Battlefield.Contains(ench); gone == viaDiscard {
			t.Errorf("row %d: Mortiphobia on the battlefield = %v", idx, !gone)
		}
	}
}

func TestOldD005NantukoBlightcutterCountsBlackPermanentsOnlyAtThreshold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	cutter := effectstest.BlbB1Push(g, me.ID, "Nantuko Blightcutter", "Creature — Insect Druid", oldD005Blightcut, 2, 2)
	effectstest.B21Push(g, opp.ID, "Black Bear", "Creature — Bear", "", 2, 2, "B")
	effectstest.B21Push(g, opp.ID, "Black Wall", "Creature — Wall", "", 0, 4, "B")
	effectstest.B21Push(g, opp.ID, "Green Bear", "Creature — Bear", "", 2, 2, "G")
	effectstest.B21Push(g, me.ID, "My Black Bear", "Creature — Bear", "", 2, 2, "B")
	effectstest.BlbMPFillGraveyard(g, me, 6)
	if p, tough := effectstest.PtOf(t, g, cutter); p != 2 || tough != 2 {
		t.Fatalf("below threshold %d/%d, want 2/2", p, tough)
	}
	effectstest.BlbMPFillGraveyard(g, me, 1)
	if p, tough := effectstest.PtOf(t, g, cutter); p != 4 || tough != 4 {
		t.Errorf("at threshold %d/%d, want 4/4 (two black permanents opponents control)", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, cutter, game.ProtectionFromColor("B")) {
		t.Error("no protection from black")
	}
}

func TestOldD005NarcissismPumpsForADiscardOrTheSacrifice(t *testing.T) {
	for idx, viaDiscard := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, ench := effectstest.OdyB3Source(t, g, "Narcissism", "Enchantment", oldD005Narcissism, "G")
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		params := game.ActivateAbilityParams{}
		if viaDiscard {
			params.DiscardIDs = []uuid.UUID{oldD005Hand(me)}
		}
		if err := g.ActivateCatalogAbility(me.ID, ench, idx, params); err == nil {
			t.Fatalf("row %d: activated with no target", idx)
		}
		params.Targets = effectstest.CardTarget(bear)
		effectstest.B16Activate(t, g, me.ID, ench, idx, params)
		if p := effectstest.EffectivePower(t, g, bear); p != 4 {
			t.Errorf("row %d: power %d, want 4", idx, p)
		}
		if gone := !g.Battlefield.Contains(ench); gone == viaDiscard {
			t.Errorf("row %d: Narcissism on the battlefield = %v", idx, !gone)
		}
	}
}

func TestOldD005NostalgicDreamsDiscardsXReturnsXAndExilesItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a := effectstest.PushGraveyardCardTyped(me, "Card A", "Creature — Bear")
	b := effectstest.PushGraveyardCardTyped(me, "Card B", "Creature — Bear")
	effectstest.PushGraveyardCardTyped(me, "Card C", "Creature — Bear")
	fodder := []uuid.UUID{effectstest.HandCard(me, "Fodder", "Sorcery"), effectstest.HandCard(me, "Fodder", "Sorcery")}
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Nostalgic Dreams", TypeLine: "Sorcery", ManaCost: "{G}{G}", OracleID: oldD005Nostalgic, Owner: me.ID, Controller: me.ID})
	})
	effectstest.B06AddMana(me, "G", "G")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2, DiscardIDs: fodder, Targets: effectstest.CardTargets(a)}); err == nil {
		t.Fatal("cast with X = 2 and one target")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2, DiscardIDs: fodder, Targets: effectstest.CardTargets(a, b)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !me.Hand.Contains(a) || !me.Hand.Contains(b) {
		t.Error("the two targets did not return to hand")
	}
	if !g.Exile.Contains(id) || me.Graveyard.Contains(id) {
		t.Error("Nostalgic Dreams did not exile itself")
	}
}

func TestOldD005OrganGrinderExilesThreeCardsForThreeLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, grinder := effectstest.OdyB3Source(t, g, "Organ Grinder", "Creature — Zombie", oldD005Grinder)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	one := effectstest.PushGraveyardCardTyped(me, "One", "Sorcery")
	two := effectstest.PushGraveyardCardTyped(me, "Two", "Sorcery")
	target := []game.TargetRef{effectstest.PlayerTarget(opp.ID)}
	if err := g.ActivateCatalogAbility(me.ID, grinder, 0, game.ActivateAbilityParams{Targets: target, ExileIDs: []uuid.UUID{one, two}}); err == nil {
		t.Fatal("paid three exiles with two cards")
	}
	three := effectstest.PushGraveyardCardTyped(me, "Three", "Sorcery")
	life := opp.Life
	effectstest.B16Activate(t, g, me.ID, grinder, 0, game.ActivateAbilityParams{Targets: target, ExileIDs: []uuid.UUID{one, two, three}})
	if opp.Life != life-3 {
		t.Errorf("life %d → %d, want -3", life, opp.Life)
	}
	if n := len(g.Exile.Cards); n != 3 {
		t.Errorf("%d cards exiled, want 3", n)
	}
}

func TestOldD005ParallelEvolutionCopiesEveryCreatureTokenForItsController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	tok := game.Card{Name: "Goblin", TypeLine: "Token Creature — Goblin", Power: 1, Toughness: 1}
	effectstest.PushToken(g, me.ID, tok)
	effectstest.PushToken(g, opp.ID, tok)
	effectstest.PushToken(g, opp.ID, tok)
	effectstest.B12Creature(g, me.ID, "Not A Token", "Creature — Bear", 2, 2)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Parallel Evolution", TypeLine: "Sorcery", ManaCost: "{0}", OracleID: oldD005Parallel, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if n := effectstest.NamedOnBattlefield(g, "Goblin", me.ID); n != 2 {
		t.Errorf("I control %d Goblins, want 2", n)
	}
	if n := effectstest.NamedOnBattlefield(g, "Goblin", opp.ID); n != 4 {
		t.Errorf("the opponent controls %d Goblins, want 4", n)
	}
	if n := effectstest.NamedOnBattlefield(g, "Not A Token", me.ID); n != 1 {
		t.Errorf("a nontoken creature was copied (%d)", n)
	}
}

func TestOldD005PardicArsonistShootsOnlyWithThreshold(t *testing.T) {
	for _, tc := range []struct {
		cards  int
		damage int
	}{{6, 0}, {7, 3}} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		for i := 0; i < tc.cards; i++ {
			effectstest.PushGraveyardCardTyped(me, "Old Card", "Sorcery")
		}
		life := opp.Life
		effectstest.CastHoldCreature(t, g, "Pardic Arsonist", "Creature — Human Barbarian", oldD005Arsonist, 3, 3)
		if tc.damage > 0 {
			effectstest.AssistCardSettle(t, g, me.ID, &game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}, true)
		} else {
			effectstest.PassPriorityAroundTable(t, g)
		}
		if opp.Life != life-tc.damage {
			t.Errorf("%d cards: life %d → %d, want -%d", tc.cards, life, opp.Life, tc.damage)
		}
	}
}

func TestOldD005PetradonExilesTwoLandsAndReturnsThemWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	l1 := effectstest.B12Creature(g, me.ID, "Mountain", "Basic Land — Mountain", 0, 0)
	l2 := effectstest.B12Creature(g, opp.ID, "Forest", "Basic Land — Forest", 0, 0)
	petradon := effectstest.CastHoldCreature(t, g, "Petradon", "Creature — Nightmare Beast", oldD005Petradon, 5, 6)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target prompt for the two lands")
	}
	if err := g.ResolvePickTargets(pick.ID, me.ID, effectstest.CardTargets(l1, l2)); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(l1) || g.Battlefield.Contains(l2) || !g.Exile.Contains(l1) || !g.Exile.Contains(l2) {
		t.Fatal("the two lands are not exiled")
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(petradon) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.NamedOnBattlefield(g, "Mountain", me.ID); n != 1 {
		t.Errorf("Mountain under its owner: %d, want 1", n)
	}
	if n := effectstest.NamedOnBattlefield(g, "Forest", opp.ID); n != 1 {
		t.Errorf("Forest under its owner: %d, want 1", n)
	}
}

func TestOldD005PitchstoneWallTradesItselfForTheDiscardedCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, wall := effectstest.OdyB3Source(t, g, "Pitchstone Wall", "Creature — Wall", oldD005Pitchstone)
	discarded := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: discarded, Name: "Discard Me", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	})
	effectstest.MayhemDiscard(t, g, me, discarded)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wall) {
		t.Error("the Wall was not sacrificed")
	}
	if !me.Hand.Contains(discarded) {
		t.Error("the discarded card did not return to hand")
	}
}

func TestOldD005PitchstoneWallMayDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, wall := effectstest.OdyB3Source(t, g, "Pitchstone Wall", "Creature — Wall", oldD005Pitchstone)
	discarded := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: discarded, Name: "Discard Me", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	})
	effectstest.MayhemDiscard(t, g, me, discarded)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(wall) || me.Hand.Contains(discarded) {
		t.Error("a declined trigger still acted")
	}
}

func TestOldD005PlagiarizeRedirectsEveryDrawOfTheTargetThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Plagiarize", TypeLine: "Instant", ManaCost: "{0}", OracleID: oldD005Plagiarize, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast without a target")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	mine, theirs := me.Hand.Size(), opp.Hand.Size()
	var err error
	g.WithWriteLock(func() { err = g.DrawNForEffect(opp.ID, 2) })
	if err != nil {
		t.Fatalf("draw: %v", err)
	}
	if opp.Hand.Size() != theirs {
		t.Errorf("the target drew: hand %d → %d", theirs, opp.Hand.Size())
	}
	if me.Hand.Size() != mine+2 {
		t.Errorf("I drew %d, want 2", me.Hand.Size()-mine)
	}
}
