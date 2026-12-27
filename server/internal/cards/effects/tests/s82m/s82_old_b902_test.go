package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b902_test.go — Limited Edition Alpha, card draw and library, batch
// 902 (#5642, S82 OLD). Every test plays the real catalog entry.

const (
	o902Sanctuary = "7d1769d0-d942-45b3-a31c-2bbe45e68661"
	o902Contract  = "9e0ed4b0-28b5-44be-ab83-f1e8eb07138d"
)

func TestS82OldB902RegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		o902Sanctuary: "Island Sanctuary", o902Contract: "Contract from Below",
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

func TestS82OldB902ContractFromBelowDiscardsTheHandAndDrawsSeven(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	var old []uuid.UUID
	for i := 0; i < 3; i++ {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Old Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		old = append(old, id)
	}
	before := me.Library.Size()
	effectstest.B06AddMana(me, "B")
	effectstest.CastCatalogSpell(t, g, "Contract from Below", "Sorcery", o902Contract, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range old {
		if me.Hand.Contains(id) || !me.Graveyard.Contains(id) {
			t.Error("a card from the old hand was not discarded")
		}
	}
	if me.Hand.Size() != 7 {
		t.Errorf("hand = %d cards, want 7", me.Hand.Size())
	}
	if me.Library.Size() != before-7 {
		t.Errorf("library %d → %d, want 7 fewer (the ante text is inert)", before, me.Library.Size())
	}
}

func o902SanctuaryTable(t *testing.T, skip bool) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.B12Push(g, me.ID, "Island Sanctuary", "Enchantment", o902Sanctuary, 0, 0)
	effectstest.AdvanceToUpkeepOfSeat(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
	hand := me.Hand.Size()
	for i := 0; i < 6 && g.Turn.Step != game.StepPrecombatMain; i++ {
		if c := effectstest.PendingOfKind(g, game.PendingChoiceOptionalReplacement); c != nil {
			if err := g.ResolveOptionalReplacement(c.ID, c.Chooser, skip); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	if skip && me.Hand.Size() != hand {
		t.Fatalf("skipped the draw but the hand went %d → %d", hand, me.Hand.Size())
	}
	if !skip && me.Hand.Size() != hand+1 {
		t.Fatalf("declined the skip but the hand went %d → %d", hand, me.Hand.Size())
	}
	return g, me
}

func o902Attacker(g *game.Game, owner uuid.UUID, name string, keywords ...string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Keywords: keywords,
		Power: 2, Toughness: 2, Owner: owner, Controller: owner,
	})
}

func TestS82OldB902IslandSanctuarySkippingTheDrawRestrictsWhoCanAttackYou(t *testing.T) {
	g, me := o902SanctuaryTable(t, true)
	seat := g.Turn.ActiveSeat
	opp := g.Seats[(seat+1)%len(g.Seats)]
	ground := o902Attacker(g, opp.ID, "Ground Bear")
	flyer := o902Attacker(g, opp.ID, "Flyer", "flying")
	walker := o902Attacker(g, opp.ID, "Islandwalker", "islandwalk")
	effectstest.AdvanceToUpkeepOfSeat(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(ground, me.ID); err == nil {
		t.Error("a creature with neither flying nor islandwalk attacked the Sanctuary's controller")
	}
	if err := g.DeclareAttacker(flyer, me.ID); err != nil {
		t.Errorf("a creature with flying could not attack: %v", err)
	}
	if err := g.DeclareAttacker(walker, me.ID); err != nil {
		t.Errorf("a creature with islandwalk could not attack: %v", err)
	}
}

func TestS82OldB902IslandSanctuaryDecliningLeavesYouOpenToAttack(t *testing.T) {
	g, me := o902SanctuaryTable(t, false)
	seat := g.Turn.ActiveSeat
	opp := g.Seats[(seat+1)%len(g.Seats)]
	ground := o902Attacker(g, opp.ID, "Ground Bear")
	effectstest.AdvanceToUpkeepOfSeat(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(ground, me.ID); err != nil {
		t.Errorf("the ground creature could not attack after the draw was not skipped: %v", err)
	}
}

const o902Lich = "5b7515f2-7a5a-4e2a-9784-6cbacd768172"

func o902LichTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	for i := 0; i < 10; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Lib", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	id := effectstest.CastCatalogSpell(t, g, "Lich", "Enchantment", o902Lich, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(id) {
		t.Fatal("Lich did not resolve onto the battlefield")
	}
	return g, me, id
}

func TestS82OldB902LichEntersAtZeroLifeAndYouStayInTheGame(t *testing.T) {
	g, me, _ := o902LichTable(t)
	g.RunStateChecksForTest()
	if me.Life != 0 || me.Eliminated {
		t.Errorf("life %d, eliminated %v; want 0 life and still in the game", me.Life, me.Eliminated)
	}
}

func TestS82OldB902LichTurnsLifeGainIntoCards(t *testing.T) {
	g, me, lich := o902LichTable(t)
	hand := me.Hand.Size()
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(lich, me.ID, 3); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	if me.Life != 0 || me.Hand.Size() != hand+3 {
		t.Errorf("life %d (want 0), hand %d → %d (want 3 more)", me.Life, hand, me.Hand.Size())
	}
}

func TestS82OldB902LichDamageSacrificesThatManyNontokenPermanents(t *testing.T) {
	g, me, lich := o902LichTable(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, me.ID, "Pet A", "Creature — Bear", 1, 1)
	b := effectstest.B12Creature(g, me.ID, "Pet B", "Creature — Bear", 1, 1)
	c := effectstest.B12Creature(g, me.ID, "Pet C", "Creature — Bear", 1, 1)
	tok := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Spirit", TypeLine: "Token Creature — Spirit",
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
	})
	src := effectstest.B12Creature(g, opp.ID, "Hitter", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(src, me.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, me.ID, a)
	effectstest.AnswerSacrifice(t, g, me.ID, b)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("the chosen permanents were not sacrificed")
	}
	if !g.Battlefield.Contains(c) || !g.Battlefield.Contains(tok) || !g.Battlefield.Contains(lich) {
		t.Error("more than two permanents were sacrificed")
	}
	if me.Eliminated {
		t.Error("the controller lost with enough nontoken permanents to sacrifice")
	}
}

func TestS82OldB902LichLosesTheGameWhenItCantSacrificeEnough(t *testing.T) {
	g, me, _ := o902LichTable(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	src := effectstest.B12Creature(g, opp.ID, "Hitter", "Creature — Bear", 2, 2)
	// Only Lich itself is a nontoken permanent here: it can pay one, not two.
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(src, me.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !me.Eliminated {
		t.Error("the controller survived damage they couldn't sacrifice enough permanents for")
	}
}

func TestS82OldB902LichPutIntoAGraveyardLosesTheGame(t *testing.T) {
	g, me, lich := o902LichTable(t)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, lich); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if !me.Eliminated {
		t.Error("the controller survived Lich going to the graveyard")
	}
}
