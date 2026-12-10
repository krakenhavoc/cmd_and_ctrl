package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f223_test.go — the schemes of GAP7 batch f223 (Archenemy: Nicol
// Bolas; seam S7-19, ADR 0231, #6479). Each test plays the real entry: the
// archenemy's precombat main phase begins and the top scheme is set in motion
// (CR 904.9); its abilities work from the command zone.

var (
	f223Delight  = effectstest.SchemeFixture{Oracle: "33d3eb65-23a0-436d-96bb-37106a7a8e26", Name: "Delight in the Hunt"}
	f223Dream    = effectstest.SchemeFixture{Oracle: "05f34af0-cb22-45dc-9228-145c5427d6c6", Name: "Every Dream a Nightmare"}
	f223Gift     = effectstest.SchemeFixture{Oracle: "75c9b8f1-6818-430f-865b-0148d9b5bebb", Name: "For Each of You, a Gift"}
	f223Know     = effectstest.SchemeFixture{Oracle: "b7eff724-6dd6-4a9f-9e2b-e3a3d85c7d09", Name: "Know Evil"}
	f223Useful   = effectstest.SchemeFixture{Oracle: "1e502010-4cea-485b-ac89-abcbc725ba13", Name: "Make Yourself Useful"}
	f223Forces   = effectstest.SchemeFixture{Oracle: "a713aff7-149d-4a98-9fc3-c0df37f63929", Name: "My Forces Are Innumerable", Ongoing: true}
	f223Cries    = effectstest.SchemeFixture{Oracle: "acf4c0ab-be1a-4da0-b209-88825a8fd4f1", Name: "No One Will Hear Your Cries"}
	f223Tribute  = effectstest.SchemeFixture{Oracle: "28bb9ac8-400c-494a-be25-afb4b4bc8edd", Name: "Pay Tribute to Me"}
	f223Mighty   = effectstest.SchemeFixture{Oracle: "9f6c10bd-a1ae-4ec6-b7d4-a93535c3e6c1", Name: "The Mighty Will Fall"}
	f223NoRefuge = effectstest.SchemeFixture{Oracle: "e83b1178-0e1b-4140-82d9-85284340d7aa", Name: "There Is No Refuge"}
)

func TestF223SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f223Delight, f223Dream, f223Gift, f223Know, f223Useful, f223Forces,
		f223Cries, f223Tribute, f223Mighty, f223NoRefuge} {
		spec, ok := effects.Lookup(fx.Oracle)
		if !ok {
			t.Errorf("%s is not registered", fx.Name)
			continue
		}
		if spec.Name != fx.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", fx.Name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f223InMotion(t *testing.T, fx effectstest.SchemeFixture) (*game.Game, *game.Player) {
	t.Helper()
	g, arch := effectstest.NewSchemeGame(t, fx)
	effectstest.AdvanceToMain(t, g)
	if !effectstest.SchemeFaceUp(g, arch, fx.Oracle) {
		t.Fatalf("%s was not set in motion as the precombat main phase began", fx.Name)
	}
	return g, arch
}

func f223Settle(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
}

func f223Opponents(g *game.Game, arch *game.Player) []*game.Player {
	var out []*game.Player
	for _, p := range g.Seats {
		if p.ID != arch.ID {
			out = append(out, p)
		}
	}
	return out
}

func f223Tokens(g *game.Game, name string, controller uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == name && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

// f223AnswerTargets answers every target prompt the archenemy gets.
func f223AnswerTargets(t *testing.T, g *game.Game, who uuid.UUID, card, player uuid.UUID) {
	t.Helper()
	for i := 0; i < 8; i++ {
		var c *game.PendingChoice
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == game.PendingChoicePickTarget && pc.Chooser == who {
				c = pc
				break
			}
		}
		if c == nil {
			return
		}
		ref := game.TargetRef{Kind: game.TargetPlayer, ID: player}
		if len(c.PickTargetPlayers) == 0 {
			ref = game.TargetRef{Kind: game.TargetCard, ID: card}
		}
		if err := g.ResolvePickTarget(c.ID, who, ref); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
	}
}

// f223Hit deals `n` damage from `src` to the creature or player `target`.
func f223Hit(g *game.Game, src, target uuid.UUID, n int) {
	g.WithWriteLock(func() {
		if g.PlayerByIDForEffect(target) != nil {
			_ = g.DealDamageToPlayerForEffect(src, target, n)
		} else {
			_ = g.DealDamageToCreatureForEffect(src, target, n)
		}
	})
	g.RunStateChecksForTest()
}

// f223Hand replaces `p`'s hand with the given cards (name, type line) and
// returns their IDs.
func f223Hand(p *game.Player, cards ...[2]string) []uuid.UUID {
	p.Hand.Cards = nil
	var ids []uuid.UUID
	for _, c := range cards {
		ids = append(ids, effectstest.HandCardFull(p, c[0], c[1], "", "", nil))
	}
	return ids
}

// --- Delight in the Hunt -------------------------------------------------

func TestF223DelightInTheHuntHorrorAndAllDamageToYourCreaturesPrevented(t *testing.T) {
	g, arch := f223InMotion(t, f223Delight)
	f223Settle(t, g)
	horrors := f223Tokens(g, "Horror", arch.ID)
	if len(horrors) != 1 || horrors[0].Power != 3 || horrors[0].Toughness != 3 || !horrors[0].HasColor("B") {
		t.Fatalf("Horrors %v, want one 3/3 black", horrors)
	}
	opp := f223Opponents(g, arch)[0]
	src := effectstest.SeedBear(g, opp.ID)
	mine := effectstest.SeedBear(g, arch.ID)
	theirs := effectstest.SeedBear(g, opp.ID)
	f223Hit(g, src, horrors[0].InstanceID, 5)
	f223Hit(g, src, mine, 5)
	if !g.Battlefield.Contains(horrors[0].InstanceID) || !g.Battlefield.Contains(mine) {
		t.Error("damage dealt to your creatures was not prevented")
	}
	f223Hit(g, mine, theirs, 5)
	if g.Battlefield.Contains(theirs) {
		t.Error("damage to an opponent's creature was prevented")
	}
	life := arch.Life
	f223Hit(g, src, arch.ID, 3)
	if arch.Life != life-3 {
		t.Errorf("damage to you was changed: life %d → %d", life, arch.Life)
	}
	// "This turn" only: next turn the shield is gone.
	effectstest.AdvanceToDeclareAttackersOf(t, g, (arch.Seat+1)%len(g.Seats))
	f223Hit(g, src, mine, 5)
	if g.Battlefield.Contains(mine) {
		t.Error("the prevention outlived the turn")
	}
}

// --- Every Dream a Nightmare ---------------------------------------------

func TestF223EveryDreamANightmareDrawsForEachLandDiscarded(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223Dream)
	opps := f223Opponents(g, arch)
	land1 := f223Hand(opps[0], [2]string{"Hand Forest", "Basic Land — Forest"})[0]
	spell := f223Hand(opps[1], [2]string{"Hand Spell", "Sorcery"})[0]
	land2 := f223Hand(opps[2], [2]string{"Hand Island", "Basic Land — Island"})[0]
	hand := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	f223Settle(t, g)
	for i, id := range []uuid.UUID{land1, spell, land2} {
		o := opps[i]
		c := effectstest.DiscardChoiceFor(g, o.ID)
		if c == nil {
			t.Fatalf("no discard prompt for opponent %d", i)
		}
		if err := g.ResolveChooseCards(c.ID, o.ID, []uuid.UUID{id}); err != nil {
			t.Fatalf("discard: %v", err)
		}
	}
	f223Settle(t, g)
	if got := arch.Hand.Size() - hand; got != 2 {
		t.Errorf("drew %d, want 2 (two land cards discarded)", got)
	}
}

func TestF223EveryDreamANightmareNoLandsNoDraw(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223Dream)
	opps := f223Opponents(g, arch)
	var ids []uuid.UUID
	for _, o := range opps {
		ids = append(ids, f223Hand(o, [2]string{"Hand Spell", "Sorcery"})[0])
	}
	hand := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	f223Settle(t, g)
	for i, o := range opps {
		c := effectstest.DiscardChoiceFor(g, o.ID)
		if c == nil {
			t.Fatalf("no discard prompt for opponent %d", i)
		}
		if err := g.ResolveChooseCards(c.ID, o.ID, []uuid.UUID{ids[i]}); err != nil {
			t.Fatalf("discard: %v", err)
		}
	}
	f223Settle(t, g)
	if arch.Hand.Size() != hand {
		t.Errorf("drew %d with no land discarded", arch.Hand.Size()-hand)
	}
}

// --- For Each of You, a Gift ---------------------------------------------

// f223MustAttack is the player each requirement on the permanent `id` names.
func f223MustAttack(g *game.Game, id uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				for _, r := range c.Effective().AttackRequirements {
					if r.MustAttack != uuid.Nil {
						out = append(out, r.MustAttack)
					}
				}
			}
		}
	})
	return out
}

func TestF223ForEachOfYouAGiftHorrorForEachOpponentBoundToThem(t *testing.T) {
	g, arch := f223InMotion(t, f223Gift)
	f223Settle(t, g)
	horrors := f223Tokens(g, "Horror", arch.ID)
	if len(horrors) != 3 {
		t.Fatalf("%d Horrors, want 3 (one per opponent)", len(horrors))
	}
	bound := map[uuid.UUID]bool{}
	for _, h := range horrors {
		if h.Power != 3 || h.Toughness != 3 || !h.HasColor("B") {
			t.Errorf("Horror %d/%d colours %v", h.Power, h.Toughness, h.Colors)
		}
		who := f223MustAttack(g, h.InstanceID)
		if len(who) != 1 || who[0] == arch.ID {
			t.Fatalf("a Horror is bound to %v, want exactly one opponent", who)
		}
		bound[who[0]] = true
	}
	if len(bound) != 3 {
		t.Errorf("the Horrors are bound to %d distinct opponents, want 3", len(bound))
	}
	effectstest.AdvanceToDeclareAttackersOf(t, g, (arch.Seat+1)%len(g.Seats))
	effectstest.AdvanceToDeclareAttackersOf(t, g, arch.Seat)
	g.WithWriteLock(func() {
		if g.AttackRequirementsUnmetForEffect() == nil {
			t.Error("the Horrors owe an attack on the archenemy's next turn but nothing says so")
		}
	})
}

// --- Know Evil -----------------------------------------------------------

// f223Flash is a card with flash and no cost in `p`'s hand.
func f223Flash(p *game.Player, name, typeLine string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Keywords: []string{"flash"}, Owner: p.ID, Controller: p.ID})
	return id
}

func TestF223KnowEvilThreeDifferentOpponentsThreeRestrictions(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223Know)
	opps := f223Opponents(g, arch)
	bears := []uuid.UUID{effectstest.SeedBear(g, opps[0].ID), effectstest.SeedBear(g, opps[1].ID), effectstest.SeedBear(g, opps[2].ID)}
	effectstest.AdvanceToMain(t, g)
	// One prompt per clause, in order: opponent 0 (attack), 1 (creature
	// spells), 2 (noncreature spells).
	for i := 0; i < 3; i++ {
		pick := effectstest.LatestPickTarget(g, arch.ID)
		if pick == nil {
			t.Fatalf("no target prompt for clause %d", i)
		}
		if pick.PickTargetMin != 0 || pick.PickTargetMax != 1 {
			t.Errorf("clause %d count %d..%d, want 0..1", i, pick.PickTargetMin, pick.PickTargetMax)
		}
		for _, p := range pick.PickTargetPlayers {
			if p == arch.ID {
				t.Errorf("clause %d offers the archenemy", i)
			}
			for j := 0; j < i; j++ {
				if p == opps[j].ID {
					t.Errorf("clause %d offers opponent %d, already chosen", i, j)
				}
			}
		}
		if err := g.ResolvePickTargets(pick.ID, arch.ID, []game.TargetRef{{Kind: game.TargetPlayer, ID: opps[i].ID}}); err != nil {
			t.Fatalf("clause %d: %v", i, err)
		}
	}
	f223Settle(t, g)
	// Casting: opponent 1 can't cast creature spells but can cast an instant;
	// opponent 2 can't cast noncreature spells but can cast a flash creature.
	flashBear1 := f223Flash(opps[1], "Flash Bear", "Creature — Bear")
	instant1 := f223Flash(opps[1], "Test Instant", "Instant")
	flashBear2 := f223Flash(opps[2], "Flash Bear", "Creature — Bear")
	instant2 := f223Flash(opps[2], "Test Instant", "Instant")
	if err := g.CastSpell(opps[1].ID, flashBear1, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("opponent 1 cast a creature spell")
	}
	if err := g.CastSpell(opps[2].ID, instant2, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("opponent 2 cast a noncreature spell")
	}
	if err := g.CastSpell(opps[1].ID, instant1, game.CastSpellParams{Strict: true}); err != nil {
		t.Errorf("opponent 1 could not cast a noncreature spell: %v", err)
	}
	if err := g.CastSpell(opps[2].ID, flashBear2, game.CastSpellParams{Strict: true}); err != nil {
		t.Errorf("opponent 2 could not cast a creature spell: %v", err)
	}
	// Attacking: opponent 0 can't attack with creatures; opponent 1 can.
	effectstest.AdvanceToDeclareAttackersOf(t, g, opps[0].Seat)
	if err := g.DeclareAttacker(bears[0], arch.ID); err == nil {
		t.Error("opponent 0 attacked the archenemy")
	}
	if err := g.DeclareAttacker(bears[0], opps[1].ID); err == nil {
		t.Error("opponent 0 attacked another opponent")
	}
	effectstest.AdvanceToDeclareAttackersOf(t, g, opps[1].Seat)
	if err := g.DeclareAttacker(bears[1], arch.ID); err != nil {
		t.Errorf("opponent 1 could not attack: %v", err)
	}
}

func TestF223KnowEvilMayChooseNobody(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223Know)
	opps := f223Opponents(g, arch)
	bear := effectstest.SeedBear(g, opps[0].ID)
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 3; i++ {
		pick := effectstest.LatestPickTarget(g, arch.ID)
		if pick == nil {
			t.Fatalf("no target prompt for clause %d", i)
		}
		if err := g.ResolvePickTargets(pick.ID, arch.ID, nil); err != nil {
			t.Fatalf("declining clause %d: %v", i, err)
		}
	}
	f223Settle(t, g)
	effectstest.AdvanceToDeclareAttackersOf(t, g, opps[0].Seat)
	if err := g.DeclareAttacker(bear, arch.ID); err != nil {
		t.Errorf("an opponent was restricted although nobody was chosen: %v", err)
	}
}

// --- Make Yourself Useful ------------------------------------------------

func TestF223MakeYourselfUsefulDestroysAndGainsItsToughness(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223Useful)
	opp := f223Opponents(g, arch)[0]
	victim := effectstest.PushCatalogPermanent(g, opp.ID, "Big Wall", "Creature — Wall", "", false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == victim {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 0, 7
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	f223AnswerTargets(t, g, arch.ID, victim, uuid.Nil)
	life := arch.Life
	f223Settle(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the creature was not destroyed")
	}
	if got := arch.Life - life; got != 7 {
		t.Errorf("gained %d, want 7 (its toughness)", got)
	}
}

func TestF223MakeYourselfUsefulGainsNothingFromAnIndestructibleCreature(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223Useful)
	opp := f223Opponents(g, arch)[0]
	victim := effectstest.SeedBear(g, opp.ID)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == victim {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "indestructible")
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	f223AnswerTargets(t, g, arch.ID, victim, uuid.Nil)
	life := arch.Life
	f223Settle(t, g)
	if !g.Battlefield.Contains(victim) {
		t.Fatal("an indestructible creature was destroyed")
	}
	if arch.Life != life {
		t.Errorf("gained %d life from a creature that was not destroyed", arch.Life-life)
	}
}

// --- My Forces Are Innumerable -------------------------------------------

func TestF223MyForcesAreInnumerableHorrorEachEndStepAndOpponentsMayPayToAbandon(t *testing.T) {
	g, arch := f223InMotion(t, f223Forces)
	f223Settle(t, g)
	effectstest.AdvanceToEndStep(t, g)
	f223Settle(t, g)
	if got := len(f223Tokens(g, "Horror", arch.ID)); got != 1 {
		t.Fatalf("%d Horrors at your end step, want 1", got)
	}
	opps := f223Opponents(g, arch)
	// Opponent 0 has a single creature: not asked, nothing happens.
	effectstest.SeedBear(g, opps[0].ID)
	effectstest.AdvanceToEndStepOf(t, g, opps[0].Seat)
	f223Settle(t, g)
	if effectstest.PayUnlessFor(g, opps[0].ID) != nil {
		t.Fatal("an opponent with one creature was asked to sacrifice two")
	}
	if !effectstest.SchemeFaceUp(g, arch, f223Forces.Oracle) {
		t.Fatal("abandoned although nobody paid")
	}
	// Opponent 1 has two creatures and declines.
	b1, b2 := effectstest.SeedBear(g, opps[1].ID), effectstest.SeedBear(g, opps[1].ID)
	effectstest.AdvanceToEndStepOf(t, g, opps[1].Seat)
	effectstest.PassPriorityUntilChoice(t, g)
	pay := effectstest.PayUnlessFor(g, opps[1].ID)
	if pay == nil {
		t.Fatal("an opponent with two creatures was not offered the sacrifice")
	}
	if err := g.ResolvePayUnless(pay.ID, opps[1].ID, false); err != nil {
		t.Fatalf("decline: %v", err)
	}
	f223Settle(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f223Forces.Oracle) || !g.Battlefield.Contains(b1) || !g.Battlefield.Contains(b2) {
		t.Fatal("declining abandoned the scheme or cost creatures")
	}
	// Opponent 2 pays.
	c1, c2 := effectstest.SeedBear(g, opps[2].ID), effectstest.SeedBear(g, opps[2].ID)
	effectstest.AdvanceToEndStepOf(t, g, opps[2].Seat)
	effectstest.PassPriorityUntilChoice(t, g)
	pay = effectstest.PayUnlessFor(g, opps[2].ID)
	if pay == nil {
		t.Fatal("an opponent with two creatures was not offered the sacrifice")
	}
	if err := g.ResolvePayUnlessWithCards(pay.ID, opps[2].ID, true, []uuid.UUID{c1, c2}); err != nil {
		t.Fatalf("pay: %v", err)
	}
	f223Settle(t, g)
	if g.Battlefield.Contains(c1) || g.Battlefield.Contains(c2) {
		t.Error("the creatures were not sacrificed")
	}
	if effectstest.SchemeFaceUp(g, arch, f223Forces.Oracle) {
		t.Error("the scheme was not abandoned")
	}
}

// --- No One Will Hear Your Cries -----------------------------------------

func TestF223NoOneWillHearYourCriesEachOpponentKeepsOneCreature(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223Cries)
	opps := f223Opponents(g, arch)
	var keep []uuid.UUID
	var all [][]uuid.UUID
	for _, o := range opps[:2] {
		a, b, c := effectstest.SeedBear(g, o.ID), effectstest.SeedBear(g, o.ID), effectstest.SeedBear(g, o.ID)
		keep = append(keep, b)
		all = append(all, []uuid.UUID{a, b, c})
	}
	lone := effectstest.SeedBear(g, opps[2].ID)
	mine := effectstest.SeedBear(g, arch.ID)
	mine2 := effectstest.SeedBear(g, arch.ID)
	effectstest.AdvanceToMain(t, g)
	f223Settle(t, g)
	for i := 0; i < 2; i++ {
		found := false
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == game.PendingChoiceChooseCards && pc.Chooser == opps[i].ID {
				found = true
				if err := g.ResolveChooseCards(pc.ID, opps[i].ID, []uuid.UUID{keep[i]}); err != nil {
					t.Fatalf("opponent %d's choice: %v", i, err)
				}
			}
		}
		if !found {
			t.Fatalf("opponent %d was not asked to choose", i)
		}
	}
	f223Settle(t, g)
	for i := 0; i < 2; i++ {
		for _, id := range all[i] {
			if id == keep[i] != g.Battlefield.Contains(id) {
				t.Errorf("opponent %d: creature kept=%v on battlefield=%v", i, id == keep[i], g.Battlefield.Contains(id))
			}
		}
	}
	if !g.Battlefield.Contains(lone) {
		t.Error("an opponent with one creature lost it")
	}
	if !g.Battlefield.Contains(mine) || !g.Battlefield.Contains(mine2) {
		t.Error("the archenemy's own creatures were sacrificed")
	}
}

// --- Pay Tribute to Me ---------------------------------------------------

func f223RunTribute(t *testing.T, lands int) (survivors int) {
	t.Helper()
	g, arch := effectstest.NewSchemeGame(t, f223Tribute)
	for i := 0; i < lands; i++ {
		effectstest.PushCatalogPermanent(g, arch.ID, "Test Land", "Basic Land — Forest", "", false)
	}
	opps := f223Opponents(g, arch)
	var ids []uuid.UUID
	for _, o := range opps {
		for range 3 {
			ids = append(ids, effectstest.SeedBear(g, o.ID))
		}
	}
	effectstest.AdvanceToMain(t, g)
	f223Settle(t, g)
	// Answer every sacrifice prompt (first the edict, then a second one with
	// six lands) with the first creature offered.
	for round := 0; round < 3; round++ {
		answered := false
		for _, o := range opps {
			if c := effectstest.SacrificeChoiceFor(g, o.ID); c != nil {
				effectstest.AnswerSacrifice(t, g, o.ID, c.ChooseCards[0])
				answered = true
			}
		}
		f223Settle(t, g)
		if !answered && round > 0 {
			break
		}
	}
	for _, id := range ids {
		if g.Battlefield.Contains(id) {
			survivors++
		}
	}
	return survivors
}

func TestF223PayTributeToMeOneEdictBelowSixLands(t *testing.T) {
	if got := f223RunTribute(t, 5); got != 6 {
		t.Errorf("%d of 9 creatures survived, want 6 (each opponent sacrificed one)", got)
	}
}

func TestF223PayTributeToMeSecondEdictWithSixLands(t *testing.T) {
	if got := f223RunTribute(t, 6); got != 3 {
		t.Errorf("%d of 9 creatures survived, want 3 (each opponent sacrificed two)", got)
	}
}

// --- The Mighty Will Fall ------------------------------------------------

func TestF223TheMightyWillFallHighestLifeOpponentLosesSeven(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223Mighty)
	opps := f223Opponents(g, arch)
	opps[0].Life, opps[1].Life, opps[2].Life = 30, 38, 35
	effectstest.AdvanceToMain(t, g)
	f223Settle(t, g)
	if opps[1].Life != 31 || opps[0].Life != 30 || opps[2].Life != 35 {
		t.Errorf("lives %d %d %d, want 30 31 35", opps[0].Life, opps[1].Life, opps[2].Life)
	}
}

func TestF223TheMightyWillFallTieIsBrokenByTheArchenemy(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223Mighty)
	opps := f223Opponents(g, arch)
	opps[0].Life, opps[1].Life, opps[2].Life = 38, 38, 20
	effectstest.AdvanceToMain(t, g)
	f223Settle(t, g)
	effectstest.AnswerChoosePlayer(t, g, arch.ID, opps[1])
	f223Settle(t, g)
	if opps[1].Life != 31 || opps[0].Life != 38 || opps[2].Life != 20 {
		t.Errorf("lives %d %d %d, want 38 31 20", opps[0].Life, opps[1].Life, opps[2].Life)
	}
}

// --- There Is No Refuge --------------------------------------------------

func TestF223ThereIsNoRefugeDamagesTheCreatureAndMakesAHorror(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223NoRefuge)
	opp := f223Opponents(g, arch)[0]
	victim := effectstest.PushCatalogPermanent(g, opp.ID, "Mid Wall", "Creature — Wall", "", false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == victim {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 0, 3
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	f223AnswerTargets(t, g, arch.ID, victim, uuid.Nil)
	f223Settle(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the creature survived 3 damage")
	}
	if got := len(f223Tokens(g, "Horror", arch.ID)); got != 1 {
		t.Errorf("%d Horrors, want 1", got)
	}
}

func TestF223ThereIsNoRefugeWithNoTargetStillMakesAHorror(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f223NoRefuge)
	bear := effectstest.SeedBear(g, f223Opponents(g, arch)[0].ID)
	effectstest.AdvanceToMain(t, g)
	pick := effectstest.LatestPickTarget(g, arch.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTargets(pick.ID, arch.ID, nil); err != nil {
		t.Fatalf("declining: %v", err)
	}
	f223Settle(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Error("a creature was damaged with no target")
	}
	if got := len(f223Tokens(g, "Horror", arch.ID)); got != 1 {
		t.Errorf("%d Horrors, want 1", got)
	}
}
