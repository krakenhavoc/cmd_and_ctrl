package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f222_test.go — the schemes of GAP7 batch f222 (Archenemy: Nicol
// Bolas; seam S7-19, ADR 0231, #6479). Each test plays the real entry: the
// archenemy's precombat main phase begins and the top scheme is set in motion
// (CR 904.9); its abilities work from the command zone.

var (
	f222Soil      = effectstest.SchemeFixture{Oracle: "5fab8178-4265-4b04-9298-0e199da20a93", Name: "The Very Soil Shall Shake", Ongoing: true}
	f222Tooth     = effectstest.SchemeFixture{Oracle: "ceede28d-57f0-415a-a8cf-bc5d97203cd2", Name: "Tooth, Claw, and Tail"}
	f222Burns     = effectstest.SchemeFixture{Oracle: "a83d525a-164a-43d9-94a2-084a961a4208", Name: "Which of You Burns Brightest?"}
	f222Thrice    = effectstest.SchemeFixture{Oracle: "ab39e291-a020-431b-b518-b6274acd14d5", Name: "Your Fate Is Thrice Sealed"}
	f222Puny      = effectstest.SchemeFixture{Oracle: "d218019c-b4e9-42d2-b060-a57ae4da7aa5", Name: "Your Puny Minds Cannot Fathom"}
	f222Will      = effectstest.SchemeFixture{Oracle: "09a32aff-13fc-4699-90ca-3c9e0271beec", Name: "Your Will Is Not Your Own"}
	f222Reckoning = effectstest.SchemeFixture{Oracle: "f8174641-3514-4811-9eb4-f0dc89ad79e1", Name: "A Reckoning Approaches"}
	f222Willed    = effectstest.SchemeFixture{Oracle: "125b1dc2-020e-474e-8d8d-355b574dbddc", Name: "Because I Have Willed It", Ongoing: true}
	f222Grandeur  = effectstest.SchemeFixture{Oracle: "e59e0318-85ef-4e58-92d8-c0be1d0b6072", Name: "Behold My Grandeur"}
)

func TestF222SchemesAreRegisteredFull(t *testing.T) {
	for _, fx := range []effectstest.SchemeFixture{f222Soil, f222Tooth, f222Burns, f222Thrice, f222Puny, f222Will,
		f222Reckoning, f222Willed, f222Grandeur} {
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

func f222InMotion(t *testing.T, fx effectstest.SchemeFixture) (*game.Game, *game.Player) {
	t.Helper()
	g, arch := effectstest.NewSchemeGame(t, fx)
	effectstest.AdvanceToMain(t, g)
	if !effectstest.SchemeFaceUp(g, arch, fx.Oracle) {
		t.Fatalf("%s was not set in motion as the precombat main phase began", fx.Name)
	}
	return g, arch
}

func f222Settle(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
}

func f222Opponents(g *game.Game, arch *game.Player) []*game.Player {
	var out []*game.Player
	for _, p := range g.Seats {
		if p.ID != arch.ID {
			out = append(out, p)
		}
	}
	return out
}

// f222AnswerTargets answers every target prompt the archenemy gets.
func f222AnswerTargets(t *testing.T, g *game.Game, who uuid.UUID, card, player uuid.UUID) {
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

// f222Top puts a new card on top of p's library and returns its ID.
func f222Top(p *game.Player, name, typeLine string) uuid.UUID {
	id := uuid.New()
	p.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
	return id
}

// f222Kill destroys the permanent `id` as a state-based action would.
func f222Kill(g *game.Game, id uuid.UUID) {
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(id) })
	g.RunStateChecksForTest()
}

// --- The Very Soil Shall Shake -------------------------------------------

func TestF222TheVerySoilShallShakeAnthemThenAbandonedWhenYourCreatureDies(t *testing.T) {
	g, arch := f222InMotion(t, f222Soil)
	f222Settle(t, g)
	id := effectstest.SchemeID(g, arch, f222Soil.Oracle)
	mine := effectstest.SeedBear(g, arch.ID)
	opp := f222Opponents(g, arch)[0]
	theirs := effectstest.SeedBear(g, opp.ID)
	if p := effectstest.PowerOf(t, g, mine); p != 4 || !effectstest.HasKeywordOf(g, mine, "trample") {
		t.Errorf("your creature: power %d, trample %v; want 4 and trample", p, effectstest.HasKeywordOf(g, mine, "trample"))
	}
	if p := effectstest.PowerOf(t, g, theirs); p != 2 || effectstest.HasKeywordOf(g, theirs, "trample") {
		t.Errorf("an opponent's creature was pumped (power %d)", p)
	}
	// An opponent's creature dying changes nothing.
	f222Kill(g, theirs)
	f222Settle(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f222Soil.Oracle) {
		t.Fatal("abandoned when an opponent's creature died")
	}
	f222Kill(g, mine)
	f222Settle(t, g)
	if effectstest.SchemeFaceUp(g, arch, f222Soil.Oracle) {
		t.Fatal("not abandoned when your creature died")
	}
	if bottom := arch.SchemeDeckCards(); len(bottom) == 0 || bottom[0].InstanceID != id {
		t.Error("the abandoned scheme is not on the bottom of the scheme deck")
	}
}

// --- Tooth, Claw, and Tail -----------------------------------------------

func TestF222ToothClawAndTailDestroysUpToThreeNonlandPermanents(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Tooth)
	opps := f222Opponents(g, arch)
	a := effectstest.SeedBear(g, opps[0].ID)
	b := effectstest.SeedBear(g, opps[1].ID)
	c := effectstest.SeedBear(g, opps[2].ID)
	spare := effectstest.SeedBear(g, opps[0].ID)
	land := effectstest.PushCatalogPermanent(g, opps[0].ID, "Test Plains", "Basic Land — Plains", "", false)
	effectstest.AdvanceToMain(t, g)
	pick := effectstest.LatestPickTarget(g, arch.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	if pick.PickTargetMax != 3 || pick.PickTargetMin != 0 {
		t.Errorf("target count %d..%d, want 0..3", pick.PickTargetMin, pick.PickTargetMax)
	}
	for _, id := range pick.PickTargetCards {
		if id == land {
			t.Error("a land was offered as a target")
		}
	}
	refs := []game.TargetRef{{Kind: game.TargetCard, ID: a}, {Kind: game.TargetCard, ID: b}, {Kind: game.TargetCard, ID: c}}
	if err := g.ResolvePickTargets(pick.ID, arch.ID, refs); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	f222Settle(t, g)
	for _, id := range []uuid.UUID{a, b, c} {
		if g.Battlefield.Contains(id) {
			t.Error("a target survived")
		}
	}
	if !g.Battlefield.Contains(spare) || !g.Battlefield.Contains(land) {
		t.Error("an untargeted permanent was destroyed")
	}
}

func TestF222ToothClawAndTailMayTargetNothing(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Tooth)
	bear := effectstest.SeedBear(g, f222Opponents(g, arch)[0].ID)
	effectstest.AdvanceToMain(t, g)
	pick := effectstest.LatestPickTarget(g, arch.ID)
	if pick == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTargets(pick.ID, arch.ID, nil); err != nil {
		t.Fatalf("declining every target: %v", err)
	}
	f222Settle(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Error("a permanent was destroyed with no target chosen")
	}
}

// --- Which of You Burns Brightest? ---------------------------------------

func TestF222WhichOfYouBurnsBrightestPaysXAtThePlayerAndTheirCreatures(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Burns)
	opps := f222Opponents(g, arch)
	hit := effectstest.SeedBear(g, opps[0].ID)
	hit2 := effectstest.SeedBear(g, opps[0].ID)
	other := effectstest.SeedBear(g, opps[1].ID)
	mine := effectstest.SeedBear(g, arch.ID)
	effectstest.AdvanceToMain(t, g)
	f222AnswerTargets(t, g, arch.ID, uuid.Nil, opps[0].ID)
	effectstest.FillPool(arch, 3)
	life := opps[0].Life
	f222Settle(t, g)
	c := effectstest.PayXPrompt(t, g, arch.ID)
	if c.PayAmount.Max != 3 {
		t.Fatalf("X may be 0..%d, want 0..3", c.PayAmount.Max)
	}
	if err := g.ResolvePayAmount(c.ID, arch.ID, 2); err != nil {
		t.Fatalf("answer X: %v", err)
	}
	pay := effectstest.PayUnlessFor(g, arch.ID)
	if pay == nil {
		t.Fatal("no payment prompt")
	}
	if err := g.ResolvePayUnless(pay.ID, arch.ID, true); err != nil {
		t.Fatalf("pay: %v", err)
	}
	f222Settle(t, g)
	if got := life - opps[0].Life; got != 2 {
		t.Errorf("the targeted opponent took %d, want 2", got)
	}
	if g.Battlefield.Contains(hit) || g.Battlefield.Contains(hit2) {
		t.Error("a creature of the targeted player survived 2 damage")
	}
	if !g.Battlefield.Contains(other) || !g.Battlefield.Contains(mine) {
		t.Error("a creature of another player was damaged")
	}
	if n := arch.ManaPool.Total(); n != 1 {
		t.Errorf("pool %d, want 1 left after paying {2}", n)
	}
}

func TestF222WhichOfYouBurnsBrightestDecliningDealsNothing(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Burns)
	opps := f222Opponents(g, arch)
	hit := effectstest.SeedBear(g, opps[0].ID)
	effectstest.AdvanceToMain(t, g)
	f222AnswerTargets(t, g, arch.ID, uuid.Nil, opps[0].ID)
	effectstest.FillPool(arch, 3)
	life := opps[0].Life
	f222Settle(t, g)
	c := effectstest.PayXPrompt(t, g, arch.ID)
	if err := g.ResolvePayAmount(c.ID, arch.ID, 0); err != nil {
		t.Fatalf("answer X: %v", err)
	}
	f222Settle(t, g)
	if opps[0].Life != life || !g.Battlefield.Contains(hit) {
		t.Error("damage was dealt although nothing was paid")
	}
}

// --- Your Fate Is Thrice Sealed ------------------------------------------

func TestF222YourFateIsThriceSealedLandsOutRestToHand(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Thrice)
	deep := f222Top(arch, "Deep Card", "Sorcery")
	l1 := f222Top(arch, "Top Forest", "Basic Land — Forest")
	spell := f222Top(arch, "Top Spell", "Sorcery")
	l2 := f222Top(arch, "Top Island", "Basic Land — Island")
	// The top three are now Island, Spell, Forest; Deep stays unrevealed.
	hand := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	f222Settle(t, g)
	for _, id := range []uuid.UUID{l1, l2} {
		if !g.Battlefield.Contains(id) {
			t.Error("a revealed land did not enter the battlefield")
		}
	}
	if !arch.Hand.Contains(spell) {
		t.Error("the revealed nonland card did not go into the hand")
	}
	if arch.Hand.Contains(deep) || g.Battlefield.Contains(deep) {
		t.Error("an unrevealed card left the library")
	}
	if got := arch.Hand.Size() - hand; got != 1 {
		t.Errorf("the hand grew by %d, want 1 (only the nonland card)", got)
	}
}

// --- Your Puny Minds Cannot Fathom ---------------------------------------

func TestF222YourPunyMindsCannotFathomDrawsFourAndLiftsTheHandLimit(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Puny)
	hand := arch.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	f222Settle(t, g)
	if got := arch.Hand.Size() - hand; got != 4 {
		t.Errorf("drew %d, want 4", got)
	}
	var none bool
	g.WithWriteLock(func() { none = g.EffectiveMaxHandSizeLocked(arch) == game.NoMaxHandSize })
	if !none {
		t.Error("the archenemy still has a maximum hand size")
	}
}

// --- Your Will Is Not Your Own -------------------------------------------

func TestF222YourWillIsNotYourOwnThreatenWithPump(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Will)
	opp := f222Opponents(g, arch)[0]
	bear := effectstest.SeedBear(g, opp.ID)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	f222AnswerTargets(t, g, arch.ID, bear, uuid.Nil)
	f222Settle(t, g)
	var c game.Card
	var ok bool
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked(); c, ok = g.LookupCardForEffect(bear) })
	if !ok || c.Controller != arch.ID {
		t.Fatalf("the creature is under %v's control, want the archenemy's", c.Controller)
	}
	if c.Tapped {
		t.Error("the creature was not untapped")
	}
	if p := effectstest.PowerOf(t, g, bear); p != 5 {
		t.Errorf("power %d, want 5 (2 + 3)", p)
	}
	if !effectstest.HasKeywordOf(g, bear, "trample") || !effectstest.HasKeywordOf(g, bear, "haste") {
		t.Error("the creature lacks trample or haste")
	}
	// At the next turn it is the opponent's again.
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AdvanceToDeclareAttackersOf(t, g, (arch.Seat+1)%len(g.Seats))
	g.WithWriteLock(func() { c, _ = g.LookupCardForEffect(bear) })
	if c.Controller != c.Owner {
		t.Error("control did not return at end of turn")
	}
}

// --- A Reckoning Approaches ----------------------------------------------

func TestF222AReckoningApproachesMayPutACreatureOntoTheBattlefield(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Reckoning)
	deep := f222Top(arch, "Seventh Card", "Creature — Wurm")
	var fillers []uuid.UUID
	for i := 0; i < 5; i++ {
		fillers = append(fillers, f222Top(arch, "Top Filler", "Sorcery"))
	}
	ogre := f222Top(arch, "Top Ogre", "Creature — Ogre")
	effectstest.AdvanceToMain(t, g)
	f222Settle(t, g)
	var pick *game.PendingChoice
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Chooser == arch.ID && pc.Kind == game.PendingChoiceChooseCards {
			pick = pc
		}
	}
	if pick == nil {
		t.Fatal("no choose-cards prompt for the archenemy")
	}
	if len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != ogre {
		t.Fatalf("offered %v, want only the Ogre (the seventh card is out of reach)", pick.ChooseCards)
	}
	if err := g.ResolveChooseCards(pick.ID, arch.ID, []uuid.UUID{ogre}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	order := effectstest.PutInLibraryChoiceFor(g, arch.ID)
	if order == nil {
		t.Fatal("no prompt to order the rest on the bottom")
	}
	if err := g.ResolvePutInLibrary(order.ID, arch.ID, fillers, nil); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	f222Settle(t, g)
	if !g.Battlefield.Contains(ogre) {
		t.Error("the creature card did not enter the battlefield")
	}
	if top := arch.Library.Cards[len(arch.Library.Cards)-1]; top.InstanceID != deep {
		t.Errorf("the unrevealed card is no longer on top of the library: top is %q", top.Name)
	}
	if n := len(arch.Library.Cards); n < 6 {
		t.Fatalf("library of %d", n)
	}
	for _, id := range fillers {
		found := false
		for _, c := range arch.Library.Cards[:5] {
			if c.InstanceID == id {
				found = true
			}
		}
		if !found {
			t.Error("a card of the rest is not in the bottom five of the library")
		}
	}
}

func TestF222AReckoningApproachesMayDeclineTheCreature(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Reckoning)
	ogre := f222Top(arch, "Top Ogre", "Creature — Ogre")
	effectstest.AdvanceToMain(t, g)
	f222Settle(t, g)
	var pick *game.PendingChoice
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Chooser == arch.ID && pc.Kind == game.PendingChoiceChooseCards {
			pick = pc
		}
	}
	if pick == nil {
		t.Fatal("no choose-cards prompt for the archenemy")
	}
	if err := g.ResolveChooseCards(pick.ID, arch.ID, nil); err != nil {
		t.Fatalf("declining: %v", err)
	}
	if order := effectstest.PutInLibraryChoiceFor(g, arch.ID); order != nil {
		var all []uuid.UUID
		all = append(all, order.ScryCards...)
		_ = g.ResolvePutInLibrary(order.ID, arch.ID, all, nil)
	}
	f222Settle(t, g)
	if g.Battlefield.Contains(ogre) {
		t.Error("the creature entered although the archenemy declined")
	}
}

// --- Because I Have Willed It --------------------------------------------

func TestF222BecauseIHaveWilledItCostsOneLessForYouOnly(t *testing.T) {
	g, arch := f222InMotion(t, f222Willed)
	f222Settle(t, g)
	if got := effectstest.PriceInHand(t, g, arch, "Test Spell", "Sorcery", "{3}"); got != 2 {
		t.Errorf("your spell costs %d, want 2", got)
	}
	opp := f222Opponents(g, arch)[0]
	if got := effectstest.PriceInHand(t, g, opp, "Their Spell", "Sorcery", "{3}"); got != 3 {
		t.Errorf("an opponent's spell costs %d, want 3", got)
	}
}

func TestF222BecauseIHaveWilledItAbandonedAfterAnOpponentCastsFour(t *testing.T) {
	g, arch := f222InMotion(t, f222Willed)
	f222Settle(t, g)
	opp := f222Opponents(g, arch)[0]
	// Three spells: not enough.
	effectstest.AdvanceToDeclareAttackersOf(t, g, opp.Seat)
	g.WithWriteLock(func() { g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{opp.ID: {Total: 3}} })
	effectstest.AdvanceToEndStep(t, g)
	f222Settle(t, g)
	if !effectstest.SchemeFaceUp(g, arch, f222Willed.Oracle) {
		t.Fatal("abandoned after only three spells")
	}
	// Next opponent: four.
	opp2 := f222Opponents(g, arch)[1]
	effectstest.AdvanceToDeclareAttackersOf(t, g, opp2.Seat)
	g.WithWriteLock(func() { g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{opp2.ID: {Total: 4}} })
	effectstest.AdvanceToEndStep(t, g)
	f222Settle(t, g)
	if effectstest.SchemeFaceUp(g, arch, f222Willed.Oracle) {
		t.Fatal("not abandoned after four spells")
	}
}

// --- Behold My Grandeur --------------------------------------------------

func TestF222BeholdMyGrandeurAddsManaAndSearchesWithSixLands(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Grandeur)
	for i := 0; i < 6; i++ {
		effectstest.PushCatalogPermanent(g, arch.ID, "Test Land", "Basic Land — Forest", "", false)
	}
	big := effectstest.StapleLibraryCard(arch, "Big Thing", "Creature — Dragon")
	g.WithWriteLock(func() {
		for i := range arch.Library.Cards {
			if arch.Library.Cards[i].InstanceID == big {
				arch.Library.Cards[i].ManaCost = "{4}{R}{R}"
			}
		}
	})
	effectstest.StapleLibraryCard(arch, "Small Thing", "Creature — Bear")
	effectstest.AdvanceToMain(t, g)
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, arch.ID)
	f222Settle(t, g)
	pool := effectstest.SortedPool(arch)
	if len(pool) < 3 {
		t.Errorf("pool %v, want {U}{B}{R}", pool)
	}
	if effectstest.SearchChoiceFor(g, arch.ID) == nil {
		t.Fatal("no search prompt although the archenemy controls six lands")
	}
	effectstest.AnswerSearchNamed(t, g, arch.ID, "Big Thing")
	f222Settle(t, g)
	if !arch.Hand.Contains(big) {
		t.Error("the mana value 6 card was not put into the hand")
	}
}

func TestF222BeholdMyGrandeurNoSearchWithFiveLands(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, f222Grandeur)
	for i := 0; i < 5; i++ {
		effectstest.PushCatalogPermanent(g, arch.ID, "Test Land", "Basic Land — Forest", "", false)
	}
	effectstest.AdvanceToMain(t, g)
	f222Settle(t, g)
	if effectstest.SearchChoiceFor(g, arch.ID) != nil {
		t.Error("searched with only five lands")
	}
	if len(effectstest.SortedPool(arch)) < 3 {
		t.Error("the mana was not added")
	}
}
