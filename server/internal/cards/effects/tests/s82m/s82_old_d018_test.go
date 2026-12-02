package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d018_test.go — Odyssey, gap batch d018 (#5613). Each test plays the
// real catalog entry.

const (
	d018Otarian  = "c19f79bb-a608-4455-98ef-aac129cea8c5"
	d018Overeag  = "3ea71eed-e1ae-4e28-a4f5-44ff115949f4"
	d018Pain     = "6ca49880-4e12-494b-b14e-e49385d0f7f5"
	d018Pardic   = "c6498ec5-fbbc-472a-9b40-5481e49efe79"
	d018Desire   = "23b518ab-561f-4551-8270-082cde99b993"
	d018Hound    = "115dabbd-1a09-4641-a428-92fcbfd82ae9"
	d018Pedantic = "194c0ace-4c5d-4698-a924-901bdef99a5f"
	d018Persuade = "a503d302-6b12-4d82-9ba6-73efbcb1b1a2"
	d018Phantat  = "edaff13c-1a07-4fcf-8b31-ed5acba207c5"
	d018Whelp    = "9b020aeb-7b27-43f2-9767-d93dae3d102a"
)

func TestOldD018EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d018Otarian: "Otarian Juggernaut", d018Overeag: "Overeager Apprentice", d018Pain: "Painbringer",
		d018Pardic: "Pardic Firecat", d018Desire: "Patriarch's Desire", d018Hound: "Patrol Hound",
		d018Pedantic: "Pedantic Learning", d018Persuade: "Persuasion", d018Phantat: "Phantatog",
		d018Whelp: "Phantom Whelp",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v; want Full with none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func d018Graveyard(g *game.Game, p *game.Player, n int) {
	effectstest.BlbMPFillGraveyard(g, p, n)
}

func d018HandCard(p *game.Player) uuid.UUID {
	return effectstest.HandCardFull(p, "Spare", "Instant", "{U}", "", []string{"U"})
}

func TestOldD018OtarianJuggernautHasThresholdPowerAndCantBeBlockedByWalls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	jug := effectstest.B12Push(g, me.ID, "Otarian Juggernaut", "Artifact Creature — Juggernaut", d018Otarian, 2, 3)
	if p, tough := effectstest.PtOf(t, g, jug); p != 2 || tough != 3 {
		t.Fatalf("below threshold it is %d/%d, want 2/3", p, tough)
	}
	d018Graveyard(g, me, 7)
	if p, tough := effectstest.PtOf(t, g, jug); p != 5 || tough != 3 {
		t.Errorf("at threshold it is %d/%d, want 5/3", p, tough)
	}
	wall := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4})
	effectstest.BrAttack(t, g, jug)
	effectstest.BrRefusal(t, g.DeclareBlockers([]game.BlockDeclaration{{Blocker: wall, Attacker: jug}}), game.BlockReasonCantBeBlockedBy)
}

func TestOldD018OvereagerApprenticeDiscardsAndSacrificesForBBB(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	app := effectstest.B12Push(g, me.ID, "Overeager Apprentice", "Creature — Human Minion", d018Overeag, 1, 2)
	spare := d018HandCard(me)
	hand := me.Hand.Size()
	if err := g.ActivateManaAbility(me.ID, app, 0, game.ManaAbilityParams{DiscardIDs: []uuid.UUID{spare}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	black := 0
	for _, m := range me.ManaPool {
		if m.Color != "B" {
			t.Errorf("mana %v, want black", m)
		}
		black += m.N()
	}
	if black != 3 {
		t.Errorf("pool %v holds %d black, want 3", me.ManaPool, black)
	}
	if g.Battlefield.Contains(app) {
		t.Error("the Apprentice was not sacrificed")
	}
	if me.Hand.Size() != hand-1 {
		t.Errorf("hand %d → %d, want one discarded", hand, me.Hand.Size())
	}
}

func TestOldD018PainbringerShrinksByTheNumberOfCardsExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pb := effectstest.B12Push(g, me.ID, "Painbringer", "Creature — Human Minion", d018Pain, 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 5, 5)
	var exiled []uuid.UUID
	for i := 0; i < 3; i++ {
		exiled = append(exiled, effectstest.PushGraveyardCardTyped(me, "Filler", "Sorcery"))
	}
	left := effectstest.PushGraveyardCardTyped(me, "Kept", "Sorcery")
	effectstest.Pr7Activate(t, g, me.ID, pb, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}, ExileIDs: exiled,
	})
	if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 2 {
		t.Errorf("the Bear is %d/%d, want 2/2", p, tough)
	}
	for _, id := range exiled {
		if !effectstest.InExile(g, id) {
			t.Error("a named card was not exiled")
		}
	}
	if effectstest.InExile(g, left) {
		t.Error("a card that was not named was exiled")
	}
}

func TestOldD018PardicFirecatCountsAsFlameBurstInAGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	jig := effectstest.B12Push(g, me.ID, "Pardic Firecat", "Creature — Elemental Cat", d018Pardic, 2, 3)
	effectstest.AssertKeywords(t, g, jig, "haste")
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), OracleID: d018Pardic, Name: "Pardic Firecat", TypeLine: "Creature — Elemental Cat", Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Flame Burst", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Other", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	if n := effects.S82OldB276NamedInGraveyard(g, me.ID, "Flame Burst"); n != 2 {
		t.Errorf("%d cards counted as Flame Burst, want 2 (the Firecat and the real one)", n)
	}
	if n := effects.S82OldB276NamedInGraveyard(g, me.ID, "Other"); n != 1 {
		t.Errorf("the Firecat counted as a card named Other (%d)", n)
	}
}

func TestOldD018PatriarchsDesireGivesPlusTwoMinusTwoAndMoreAtThreshold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 5)
	effectstest.ToMainForCost(t, g)
	effectstest.AuraCast(t, g, "Patriarch's Desire", d018Desire, bear)
	if p, tough := effectstest.PtOf(t, g, bear); p != 4 || tough != 3 {
		t.Fatalf("with the Aura the Bear is %d/%d, want 4/3", p, tough)
	}
	d018Graveyard(g, me, 7)
	if p, tough := effectstest.PtOf(t, g, bear); p != 6 || tough != 1 {
		t.Errorf("at threshold the Bear is %d/%d, want 6/1", p, tough)
	}
}

func TestOldD018PatrolHoundDiscardsForFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hound := effectstest.B12Push(g, me.ID, "Patrol Hound", "Creature — Dog", d018Hound, 2, 2)
	spare := d018HandCard(me)
	hand := me.Hand.Size()
	effectstest.Pr7Activate(t, g, me.ID, hound, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{spare}})
	if !effectstest.HasEffectiveKeyword(t, g, hound, "first strike") {
		t.Error("the Hound did not gain first strike")
	}
	if me.Hand.Size() != hand-1 {
		t.Errorf("hand %d → %d, want one discarded", hand, me.Hand.Size())
	}
}

func TestOldD018PedanticLearningDrawsForALandMilledIfYouPay(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Pedantic Learning", "Enchantment", d018Pedantic, 0, 0)
		for i := 0; i < 4; i++ {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Lib", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		}
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		hand := me.Hand.Size()
		g.WithWriteLock(func() { _ = g.MillNForEffect(me.ID, 1) })
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			effectstest.B06AddMana(me, "G")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		want := hand
		if pay {
			want = hand + 1
		}
		if me.Hand.Size() != want {
			t.Errorf("pay=%v: hand %d → %d, want %d", pay, hand, me.Hand.Size(), want)
		}
	}
}

func TestOldD018PedanticLearningIgnoresANonlandCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Pedantic Learning", "Enchantment", d018Pedantic, 0, 0)
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Lib", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { _ = g.MillNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Error("a nonland card offered the payment")
	}
}

func TestOldD018PersuasionStealsTheEnchantedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.ToMainForCost(t, g)
	effectstest.AuraCast(t, g, "Persuasion", d018Persuade, bear)
	if got := effectstest.ControllerOf(t, g, bear); got != me.ID {
		t.Errorf("the Bear is controlled by %s, want its enchanter", got)
	}
}

func TestOldD018PhantatogGrowsFromAnEnchantmentOrADiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tog := effectstest.B12Push(g, me.ID, "Phantatog", "Creature — Atog", d018Phantat, 1, 2)
	ench := effectstest.B12Push(g, me.ID, "Test Enchantment", "Enchantment", "", 0, 0)
	effectstest.Pr7Activate(t, g, me.ID, tog, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{ench}})
	if p, tough := effectstest.PtOf(t, g, tog); p != 2 || tough != 3 {
		t.Errorf("after eating an enchantment it is %d/%d, want 2/3", p, tough)
	}
	effectstest.Pr7Activate(t, g, me.ID, tog, 1, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{d018HandCard(me)}})
	if p, tough := effectstest.PtOf(t, g, tog); p != 3 || tough != 4 {
		t.Errorf("after a discard it is %d/%d, want 3/4", p, tough)
	}
	if g.Battlefield.Contains(ench) {
		t.Error("the enchantment was not sacrificed")
	}
}

func TestOldD018PhantomWhelpReturnsToHandAtEndOfCombatWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	whelp := effectstest.B12Push(g, me.ID, "Phantom Whelp", "Creature — Illusion Dog", d018Whelp, 2, 2)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, whelp)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(whelp) {
		t.Fatal("the Whelp left before the end of combat")
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(whelp) || !me.Hand.Contains(whelp) {
		t.Errorf("the Whelp is on the battlefield=%v, in hand=%v; want it back in hand", g.Battlefield.Contains(whelp), me.Hand.Contains(whelp))
	}
}
