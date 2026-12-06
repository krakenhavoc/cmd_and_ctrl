package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_gap7_f194_test.go — the Unknown Event playtest planes of GAP7 batch
// f194 (seam S7-02, #6479), on the real Planechase table.

var (
	f194Alesha  = effectstest.PlaneFixture{Oracle: "7e511c6c-901a-4933-96c6-81e9d1e16e95", Name: "Alesha's Arena", TypeLine: "Plane — Tarkir"}
	f194Bagel   = effectstest.PlaneFixture{Oracle: "d19b95f0-830e-4b0b-8c84-f389c501af73", Name: "Bagel Valley", TypeLine: "Plane — Lorwyn"}
	f194CatCafe = effectstest.PlaneFixture{Oracle: "5a930dfc-0ab2-4b36-a11e-57f5e92e627e", Name: "Cat Café", TypeLine: "Plane — Amsterdam"}
	f194Cola    = effectstest.PlaneFixture{Oracle: "95c6b141-5c3b-401d-a7dd-2f1a5967a599", Name: "Cola Bottling Plant", TypeLine: "Plane — Atlanta"}
	f194Crime   = effectstest.PlaneFixture{Oracle: "a8eb8052-6be5-4b3f-8741-0e5dc4431db8", Name: "Crime Scene", TypeLine: "Plane — Ravnica"}
	f194Flamekn = effectstest.PlaneFixture{Oracle: "b9ae25b7-66ad-4db6-953b-462ae1d6544f", Name: "Flamekin Village Square", TypeLine: "Plane — Lorwyn"}
)

func TestF194PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f194Alesha, f194Bagel, f194CatCafe, f194Cola, f194Crime, f194Flamekn)
}

func f194Me(g *game.Game) *game.Player { return g.Seats[g.Turn.ActiveSeat] }

func f194Opp(g *game.Game) *game.Player { return g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)] }

// f194Settle passes priority until nothing is on the stack, answering a pick
// of `target` when one is open.
func f194Settle(t *testing.T, g *game.Game, me uuid.UUID, target uuid.UUID) {
	t.Helper()
	for i := 0; i < 12; i++ {
		if target != uuid.Nil && effectstest.LatestPickTarget(g, me) != nil {
			effectstest.PickCard(t, g, me, target)
		}
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

// --- Alesha's Arena --------------------------------------------------------

func TestF194AleshasArenaMillsOnPlaneswalkWhenYouAgree(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g, _ := effectstest.NewPlaneGame(t, f194Alesha)
		effectstest.AdvanceToMain(t, g)
		me := f194Me(g)
		lib, gy := me.Library.Size(), me.Graveyard.Size()
		planeswalkToPlane(t, g, f194Alesha.Oracle)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, yes)
		f194Settle(t, g, me.ID, uuid.Nil)
		want := 0
		if yes {
			want = 3
		}
		if got := gy; me.Library.Size() != lib-want || me.Graveyard.Size() != got+want {
			t.Errorf("yes=%v: library %d (was %d), graveyard %d (was %d), want %d milled", yes, me.Library.Size(), lib, me.Graveyard.Size(), gy, want)
		}
	}
}

func TestF194AleshasArenaReturnsASmallCreatureTappedAndAttackingWhenYouAttack(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Alesha)
	effectstest.AdvanceToMain(t, g)
	me, opp := f194Me(g), f194Opp(g)
	small := uuid.New()
	big := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: small, Name: "Small Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: big, Name: "Big Bear", TypeLine: "Creature — Bear", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	ch := effectstest.PickTargetPrompt(t, g)
	for _, id := range ch.PickTargetCards {
		if id == big {
			t.Fatal("a creature card with power 3 is a legal target")
		}
	}
	if err := g.ResolvePickTargets(ch.ID, ch.Chooser, effectstest.CardRefs(small)); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Kind == game.PendingChoiceOptionPick && pc.Chooser == me.ID {
			// "What does it attack?": the first opponent.
			if err := g.ResolveOptionPick(pc.ID, me.ID, 0); err != nil {
				t.Fatalf("ResolveOptionPick: %v", err)
			}
		}
	}
	f194Settle(t, g, me.ID, uuid.Nil)
	c, ok := effectstest.LookupBattlefield(g, small)
	if !ok {
		t.Fatal("the creature card did not return")
	}
	if !c.Tapped || c.AttackingTarget != opp.ID {
		t.Errorf("returned tapped=%v attacking=%v, want tapped and attacking %v", c.Tapped, c.AttackingTarget, opp.ID)
	}
}

func TestF194AleshasArenaChaosPutsThreeCountersAndFirstStrike(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Alesha)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	f194Settle(t, g, me.ID, bear)
	if p, _ := effectstest.PtOf(t, g, bear); p != 5 {
		t.Errorf("power %d after three counters, want 5", p)
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "first strike") {
		t.Error("no first strike")
	}
	rollBlank(t, g, me.ID)
	f194Settle(t, g, me.ID, bear)
	if p, _ := effectstest.PtOf(t, g, bear); p != 5 {
		t.Errorf("a blank roll changed the power to %d", p)
	}
}

// --- Bagel Valley ----------------------------------------------------------

func TestF194BagelValleyEverythingCountersDiscoverAndCopy(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Bagel)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	land := effectstest.PushLand(g, me.ID, "Forest")
	planeswalkToPlane(t, g, f194Bagel.Oracle)
	f194Settle(t, g, me.ID, bear)
	if n := effectstest.CounterOnBattlefieldCard(g, bear, "everything"); n != 1 {
		t.Fatalf("%d everything counters on the creature, want 1", n)
	}
	if c := effectstest.LayeredCard(t, g, bear); !c.HasSubtype("Elf") || !c.HasSubtype("Bear") {
		t.Error("the creature with an everything counter is not every creature type")
	}
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(me.ID, land, "everything", 1) })
	if c := effectstest.LayeredCard(t, g, land); !c.HasSubtype("Island") {
		t.Error("the land with an everything counter is not every land type")
	}
	// Chaos: a token copy of each permanent with an everything counter.
	rollChaos(t, g, me.ID)
	f194Settle(t, g, me.ID, uuid.Nil)
	if n := effectstest.CountOnBattlefield(g, "Grizzly Bears", me.ID); n != 2 {
		t.Errorf("%d Grizzly Bears after chaos, want 2", n)
	}
	if n := effectstest.CountOnBattlefield(g, "Forest", me.ID); n != 2 {
		t.Errorf("%d Forests after chaos, want 2", n)
	}
}

// --- Cat Café --------------------------------------------------------------

func TestF194CatCafeFoodLifeGainAndCat(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194CatCafe)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	planeswalkToPlane(t, g, f194CatCafe.Oracle)
	f194Settle(t, g, me.ID, uuid.Nil)
	if n := len(s702Tokens(g, me.ID, "Food")); n != 1 {
		t.Fatalf("%d Food tokens after the planeswalk, want 1", n)
	}
	// Gaining 3 life puts three counters on the target and gives it trample.
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3) })
	f194Settle(t, g, me.ID, bear)
	if got := effectstest.CounterOnBattlefieldCard(g, bear, game.CounterPlusOne); got != 3 {
		t.Errorf("%d +1/+1 counters, want 3", got)
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Error("no trample")
	}
	// Chaos: the greatest number of counters on a permanent is 3.
	rollChaos(t, g, me.ID)
	f194Settle(t, g, me.ID, uuid.Nil)
	cats := s702Tokens(g, me.ID, "Cat")
	if len(cats) != 1 {
		t.Fatalf("%d Cat tokens, want 1", len(cats))
	}
	if p, tough := effectstest.PtOf(t, g, cats[0].InstanceID); p != 3 || tough != 3 {
		t.Errorf("the Cat is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, cats[0].InstanceID, "haste") {
		t.Error("the Cat has no haste")
	}
}

// --- Flamekin Village Square -----------------------------------------------

func TestF194FlamekinVillageSquareChaosReturnsACreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Flamekn)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	dead := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	rollChaos(t, g, me.ID)
	f194Settle(t, g, me.ID, dead)
	if !effects.OnBattlefield(g, dead) {
		t.Fatal("the creature card did not return")
	}
}

func TestF194FlamekinVillageSquareOffersEvokeAtThreeLess(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Flamekn)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	id := effectstest.HandCardFull(me, "Big Ogre", "Creature — Ogre", "{4}{R}{R}", "", nil)
	var card game.Card
	for _, c := range me.Hand.Cards {
		if c.InstanceID == id {
			card = c
		}
	}
	var offers []*game.AlternativeCost
	g.WithWriteLock(func() { offers = g.CastOffersForLocked(me.ID, card, game.ZoneHand, nil) })
	found := false
	for _, o := range offers {
		if o != nil && o.Key == game.GrantedAltCostEvoke {
			found = true
			if o.ManaCost != "{1}{R}{R}" {
				t.Errorf("evoke cost %q, want {1}{R}{R}", o.ManaCost)
			}
			if !o.SacrificeOnEntry {
				t.Error("the offer does not sacrifice on entry")
			}
		}
	}
	if !found {
		t.Fatalf("no evoke offer for a creature spell: %+v", offers)
	}
	spell := effectstest.HandCardFull(me, "Big Bolt", "Instant", "{2}{R}", "", nil)
	var sp game.Card
	for _, c := range me.Hand.Cards {
		if c.InstanceID == spell {
			sp = c
		}
	}
	g.WithWriteLock(func() { offers = g.CastOffersForLocked(me.ID, sp, game.ZoneHand, nil) })
	for _, o := range offers {
		if o != nil && o.Key == game.GrantedAltCostEvoke {
			t.Error("a noncreature spell was offered evoke")
		}
	}
}

// --- Crime Scene -----------------------------------------------------------

func TestF194CrimeSceneVotesDestroyTheLeadersAndGrowTheRest(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Crime)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	a := effectstest.B12Creature(g, me.ID, "Creature A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Creature B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, me.ID, "Creature C", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	// Four players, one ballot each, plus the planar controller's extra one:
	// A gets 3, B gets 2, C none.
	votes := map[uuid.UUID][]uuid.UUID{
		g.Seats[0].ID: {a, b}, g.Seats[1].ID: {a}, g.Seats[2].ID: {b}, g.Seats[3].ID: {a},
	}
	f194CastVotes(t, g, votes)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, a) {
		t.Error("the creature with the most votes survived")
	}
	if !effects.OnBattlefield(g, b) || !effects.OnBattlefield(g, c) {
		t.Fatal("a creature that did not lead was destroyed")
	}
	if n := effectstest.CounterOnBattlefieldCard(g, b, game.CounterPlusOne); n != 2 {
		t.Errorf("the creature with one or more votes has %d counters, want 2", n)
	}
	if n := effectstest.CounterOnBattlefieldCard(g, c, game.CounterPlusOne); n != 0 {
		t.Errorf("the creature with no votes has %d counters", n)
	}
}

// f194CastVotes answers every open ballot: each voter's list of creatures in
// order, declining a further vote they have none left for.
func f194CastVotes(t *testing.T, g *game.Game, votes map[uuid.UUID][]uuid.UUID) {
	t.Helper()
	used := map[uuid.UUID]int{}
	for i := 0; i < 30; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick && c.CouncilVote != nil {
				open = c
				break
			}
		}
		if open == nil {
			return
		}
		list := votes[open.Chooser]
		n := used[open.Chooser]
		used[open.Chooser]++
		idx := -1
		if n < len(list) {
			for k, o := range open.PickOptions {
				for _, id := range o.Cards {
					if id == list[n] {
						idx = k
					}
				}
			}
			if idx < 0 {
				t.Fatalf("no option names the creature %v", list[n])
			}
		}
		if err := g.ResolveOptionPick(open.ID, open.Chooser, idx); err != nil {
			t.Fatalf("ResolveOptionPick(%d): %v", idx, err)
		}
	}
	t.Fatal("the vote never finished")
}

func TestF194CrimeSceneGivesTheControllerAnExtraBallot(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Crime)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	effectstest.B12Creature(g, me.ID, "Creature A", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	// The planar controller is asked first; after their ballot they are offered
	// one more, and no other player is.
	asked := map[uuid.UUID]int{}
	for i := 0; i < 30; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick && c.CouncilVote != nil {
				open = c
				break
			}
		}
		if open == nil {
			break
		}
		asked[open.Chooser]++
		if err := g.ResolveOptionPick(open.ID, open.Chooser, 0); err != nil {
			t.Fatalf("ResolveOptionPick: %v", err)
		}
	}
	if asked[me.ID] != 2 {
		t.Errorf("the planar controller was asked %d times, want 2", asked[me.ID])
	}
	for _, p := range g.Seats {
		if p.ID != me.ID && asked[p.ID] != 1 {
			t.Errorf("another player was asked %d times, want 1", asked[p.ID])
		}
	}
}

// --- Cola Bottling Plant ----------------------------------------------------

func TestF194ColaBottlingPlantBottlesThenPopsOnChaos(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Cola)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	lib := me.Library.Size()
	planeswalkToPlane(t, g, f194Cola.Oracle)
	f194Settle(t, g, me.ID, uuid.Nil)
	if me.Library.Size() != lib-1 {
		t.Fatalf("library %d (was %d): the top card was not bottled", me.Library.Size(), lib)
	}
	if g.Exile.Size() != 1 {
		t.Fatalf("%d cards in exile, want 1", g.Exile.Size())
	}
	// A land entering under my control bottles another.
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	f194Settle(t, g, me.ID, uuid.Nil)
	if g.Exile.Size() != 2 {
		t.Fatalf("%d cards in exile after a land entered, want 2", g.Exile.Size())
	}
	// Chaos: both bottled cards go to the graveyard and make two Plants.
	gy := me.Graveyard.Size()
	rollChaos(t, g, me.ID)
	f194Settle(t, g, me.ID, uuid.Nil)
	if g.Exile.Size() != 0 {
		t.Errorf("%d cards still in exile", g.Exile.Size())
	}
	if me.Graveyard.Size() != gy+2 {
		t.Errorf("graveyard %d (was %d), want 2 more", me.Graveyard.Size(), gy)
	}
	if n := len(s702Tokens(g, me.ID, "Plant")); n != 2 {
		t.Errorf("%d Plant tokens, want 2", n)
	}
}

func TestF194ColaBottlingPlantAPlayedCardIsNotBottledAnymore(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Cola)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	planeswalkToPlane(t, g, f194Cola.Oracle)
	f194Settle(t, g, me.ID, uuid.Nil)
	var bottled uuid.UUID
	for _, c := range g.Exile.Cards {
		bottled = c.InstanceID
	}
	if bottled == uuid.Nil {
		t.Fatal("nothing was bottled")
	}
	// The card is played (it is a basic-filler card): it leaves exile, so
	// chaos has nothing to pop.
	g.WithWriteLock(func() { _, _ = g.ReturnFromExileToBattlefieldForEffect(bottled, me.ID, false) })
	rollChaos(t, g, me.ID)
	f194Settle(t, g, me.ID, uuid.Nil)
	if n := len(s702Tokens(g, me.ID, "Plant")); n != 0 {
		t.Errorf("%d Plants from no bottled card", n)
	}
}

func TestF194ColaBottlingPlantPopsWhenYouPlaneswalkAway(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f194Cola)
	effectstest.AdvanceToMain(t, g)
	me := f194Me(g)
	planeswalkToPlane(t, g, f194Cola.Oracle)
	f194Settle(t, g, me.ID, uuid.Nil)
	if g.Exile.Size() != 1 {
		t.Fatalf("%d cards in exile, want 1 bottled", g.Exile.Size())
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	f194Settle(t, g, me.ID, uuid.Nil)
	if g.Exile.Size() != 0 {
		t.Errorf("%d cards still in exile after planeswalking away", g.Exile.Size())
	}
	if n := len(s702Tokens(g, me.ID, "Plant")); n != 1 {
		t.Errorf("%d Plant tokens, want 1", n)
	}
}
