package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_gap7_f195_test.go — the Unknown Event playtest planes and phenomena of
// GAP7 batch f195 (seam S7-02, #6479), on the real Planechase table.

var (
	f195Georgia = effectstest.PlaneFixture{Oracle: "470c07fa-ea5a-4385-b78a-8bbc12ab2923", Name: "Georgia Technical Institute", TypeLine: "Plane — Atlanta"}
	f195Orchard = effectstest.PlaneFixture{Oracle: "2c8f3a32-6dc7-42e4-9a14-2ff376e157d0", Name: "Forbidden Peach Orchard", TypeLine: "Plane — Atlanta"}
	f195Grachts = effectstest.PlaneFixture{Oracle: "41116c39-4be6-4b7d-a137-96efaa02a86f", Name: "Grachtengordel", TypeLine: "Plane — Amsterdam"}
	f195Capture = effectstest.PlaneFixture{Oracle: "a4a87c06-b53c-4563-8ded-b0eebdfd39c2", Name: "Gravitational Capture", TypeLine: "Phenomenon"}
)

func TestF195PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f195Georgia, f195Orchard, f195Grachts, f195Capture)
}

func f195Me(g *game.Game) *game.Player { return g.Seats[g.Turn.ActiveSeat] }

// f195Settle passes priority until nothing waits, picking `target` for a
// target prompt that is open.
func f195Settle(t *testing.T, g *game.Game, me, target uuid.UUID) {
	t.Helper()
	for i := 0; i < 14; i++ {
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

// --- Georgia Technical Institute -------------------------------------------

func TestF195GeorgiaCostsOneLessWithATAndGivesTrample(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f195Georgia)
	effectstest.AdvanceToMain(t, g)
	me := f195Me(g)
	price := func(name string) int {
		id := effectstest.HandCardFull(me, name, "Sorcery", "{3}{R}", "", nil)
		var card game.Card
		for _, c := range me.Hand.Cards {
			if c.InstanceID == id {
				card = c
			}
		}
		p, err := g.PriceCast(me.ID, card, game.CastSpellParams{})
		if err != nil {
			t.Fatalf("PriceCast(%s): %v", name, err)
		}
		return p.Total.Generic
	}
	if got := price("Fireball"); got != 3 {
		t.Errorf("a spell with no T costs %d generic, want 3", got)
	}
	if got := price("Lightning Strike"); got != 2 {
		t.Errorf("a spell with a T (any case) costs %d generic, want 2", got)
	}
	tee := effectstest.B12Creature(g, me.ID, "Tiger", "Creature — Cat", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%4].ID, "Mastodon", "Creature — Elephant", 2, 2)
	if !effectstest.HasEffectiveKeyword(t, g, tee, "trample") || !effectstest.HasEffectiveKeyword(t, g, theirs, "trample") {
		t.Error("a creature with a T in its name has no trample")
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Error("a creature with no T has trample")
	}
}

func TestF195GeorgiaChaosDealsAndGainsXForTsInNames(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f195Georgia)
	effectstest.AdvanceToMain(t, g)
	me := f195Me(g)
	// "Tiger Tamer Token" has four Ts (T, T, T, T: Tiger, Tamer, Token has one more).
	effectstest.B12Creature(g, me.ID, "Tatter", "Creature — Cat", 2, 2) // 3 Ts
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)  // 0
	victim := effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%4].ID, "Victim", "Creature — Bear", 5, 5)
	life := me.Life
	rollChaos(t, g, me.ID)
	f195Settle(t, g, me.ID, victim)
	if got := me.Life; got != life+3 {
		t.Errorf("life %d (was %d), want +3", got, life)
	}
	c := effectstest.LayeredCard(t, g, victim)
	if c.DamageMarked != 3 {
		t.Errorf("the target has %d damage, want 3", c.DamageMarked)
	}
	// With no target the life is still gained.
	rollChaos(t, g, me.ID)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		if err := g.ResolvePickTargets(p.ID, p.Chooser, nil); err != nil {
			t.Fatalf("ResolvePickTargets(none): %v", err)
		}
	}
	f195Settle(t, g, me.ID, uuid.Nil)
	if got := me.Life; got != life+6 {
		t.Errorf("life %d after a second chaos with no target, want %d", got, life+6)
	}
}

// --- Forbidden Peach Orchard -------------------------------------------------

func TestF195OrchardEachPlayerDrawsThenMayPutALand(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f195Orchard)
	effectstest.AdvanceToMain(t, g)
	me := f195Me(g)
	forests := map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats {
		forests[p.ID] = effectstest.HandCardFull(p, "Forest", "Basic Land — Forest", "", "", nil)
	}
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hands[p.ID] = p.Hand.Size()
	}
	planeswalkToPlane(t, g, f195Orchard.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	// Each player in turn answers a land prompt: the controller and the
	// second seat put theirs, the others decline.
	put := map[uuid.UUID]bool{me.ID: true, g.Seats[(g.Turn.ActiveSeat+1)%4].ID: true}
	for i := 0; i < 12; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind != game.PendingChoiceTriggerPrompt {
				open = c
			}
		}
		if open == nil {
			if c := effectstest.LatestTriggerPrompt(g, me.ID); c != nil {
				open = c
			} else {
				break
			}
		}
		t.Logf("prompt %s for %v", open.Kind, open.Chooser)
		if open.Kind == game.PendingChoiceChooseCards {
			picks := []uuid.UUID{}
			if put[open.Chooser] {
				picks = []uuid.UUID{forests[open.Chooser]}
			}
			if err := g.ResolveChooseCards(open.ID, open.Chooser, picks); err != nil {
				t.Fatalf("ResolveChooseCards: %v", err)
			}
		} else {
			t.Fatalf("unexpected prompt %s", open.Kind)
		}
	}
	for _, p := range g.Seats {
		want := hands[p.ID] + 1
		if put[p.ID] {
			want--
		}
		if p.Hand.Size() != want {
			t.Errorf("a player has %d cards in hand, want %d", p.Hand.Size(), want)
		}
	}
	if n := effectstest.CountOnBattlefield(g, "Forest", me.ID); n != 1 {
		t.Errorf("%d Forests under the controller, want 1", n)
	}
}

func TestF195OrchardNonbasicTapMakesOpponentsFood(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f195Orchard)
	effectstest.AdvanceToMain(t, g)
	me := f195Me(g)
	basic := effectstest.PushLand(g, me.ID, "Forest")
	den := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Ancient Den", TypeLine: "Artifact Land", OracleID: effectstest.B04AncientDenOracle,
		Owner: me.ID, Controller: me.ID,
	})
	foods := func() (mine, theirs int) {
		for _, p := range g.Seats {
			n := len(s702Tokens(g, p.ID, "Food"))
			if p.ID == me.ID {
				mine += n
			} else {
				theirs += n
			}
		}
		return
	}
	effectstest.TapForMana(t, g, me.ID, basic)
	f195Settle(t, g, me.ID, uuid.Nil)
	if mine, theirs := foods(); mine+theirs != 0 {
		t.Fatalf("a basic land made %d Food tokens", mine+theirs)
	}
	effectstest.TapForMana(t, g, me.ID, den)
	f195Settle(t, g, me.ID, uuid.Nil)
	if mine, theirs := foods(); mine != 0 || theirs != 3 {
		t.Errorf("a nonbasic land made %d Foods for me and %d for the opponents, want 0 and 3", mine, theirs)
	}
}

func TestF195OrchardChaosMakesAWormGrownByTheFoods(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f195Orchard)
	effectstest.AdvanceToMain(t, g)
	me := f195Me(g)
	for _, p := range g.Seats[:2] {
		g.WithWriteLock(func() { _ = g.CreateTokenForEffect(p.ID, effects.FoodToken(), 2) })
	}
	rollChaos(t, g, me.ID)
	f195Settle(t, g, me.ID, uuid.Nil)
	worms := s702Tokens(g, me.ID, "Worm")
	if len(worms) != 1 {
		t.Fatalf("%d Worm tokens, want 1", len(worms))
	}
	if p, tough := effectstest.PtOf(t, g, worms[0].InstanceID); p != 4 || tough != 4 {
		t.Errorf("the Worm is %d/%d, want 4/4 (four Foods)", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, worms[0].InstanceID, "trample") {
		t.Error("the Worm has no trample")
	}
}

// --- Grachtengordel ----------------------------------------------------------

func TestF195GrachtengordelEachPlayerGetsABoatAndVehiclesHaveIslandwalkAndDraw(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f195Grachts)
	effectstest.AdvanceToMain(t, g)
	me := f195Me(g)
	planeswalkToPlane(t, g, f195Grachts.Oracle)
	f195Settle(t, g, me.ID, uuid.Nil)
	var boats []game.Card
	for _, p := range g.Seats {
		b := s702Tokens(g, p.ID, "Rondvaartboot")
		if len(b) != 1 {
			t.Fatalf("a player has %d Rondvaartboot tokens, want 1", len(b))
		}
		boats = append(boats, b[0])
	}
	boat := boats[0]
	if !boat.HasSubtype("Vehicle") {
		t.Fatalf("the token is %q", boat.TypeLine)
	}
	if !effectstest.HasEffectiveKeyword(t, g, boat.InstanceID, "islandwalk") {
		t.Error("a Vehicle has no islandwalk")
	}
	// A crewed Vehicle that deals combat damage to a player draws.
	crew := effectstest.B12Creature(g, me.ID, "Crew", "Creature — Human", 1, 1)
	if err := g.ActivateCatalogAbility(me.ID, boat.InstanceID, 0, game.ActivateAbilityParams{CrewIDs: []uuid.UUID{crew}}); err != nil {
		t.Fatalf("crew 1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	hand := me.Hand.Size()
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.DealCombatDamageToPlayer(g, boat.InstanceID, opp.ID, 3)
	f195Settle(t, g, me.ID, uuid.Nil)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d (was %d): a Vehicle's combat damage to a player did not draw", got, hand)
	}
}

func TestF195GrachtengordelChaosFloodsALandAndDraws(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f195Grachts)
	effectstest.AdvanceToMain(t, g)
	me := f195Me(g)
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID,
	})
	other := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID,
	})
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(me.ID, other, effects.FloodCounter, 2) })
	hand := me.Hand.Size()
	rollChaos(t, g, me.ID)
	f195Settle(t, g, me.ID, land)
	if n := effectstest.CounterOnBattlefieldCard(g, land, effects.FloodCounter); n != 1 {
		t.Fatalf("%d flood counters on the target, want 1", n)
	}
	if c := effectstest.LayeredCard(t, g, land); !c.HasSubtype("Island") || !c.HasSubtype("Mountain") {
		t.Errorf("the land is %q, want an Island in addition to its other types", c.TypeLine)
	}
	if got := me.Hand.Size(); got != hand+3 {
		t.Errorf("hand %d (was %d), want three cards for three flood counters", got, hand)
	}
}

// --- Gravitational Capture ---------------------------------------------------

func TestF195GravitationalCaptureGivesEachPlayersHitToTheLeft(t *testing.T) {
	g, id := encounterPhenomenon(t, f195Capture)
	_ = id
	me := f195Me(g)
	// Every library is stacked: top is a land, then a spell, then a creature
	// of mana value 5, then a creature of mana value 6 beneath it.
	stack := func(p *game.Player) (hit uuid.UUID) {
		g.WithWriteLock(func() {
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Big", TypeLine: "Creature — Giant", ManaCost: "{4}{R}{R}", Power: 6, Toughness: 6, Owner: p.ID, Controller: p.ID})
			hit = uuid.New()
			p.Library.PushTop(game.Card{InstanceID: hit, Name: "Hit " + p.Name, TypeLine: "Creature — Bear", ManaCost: "{3}{G}{G}", Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: p.ID, Controller: p.ID})
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: p.ID, Controller: p.ID})
		})
		return
	}
	hits := map[uuid.UUID]uuid.UUID{}
	libs := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hits[p.ID] = stack(p)
		libs[p.ID] = p.Library.Size()
	}
	resolveEncounter(t, g, f195Capture)
	for i, p := range g.Seats {
		left := g.Seats[(i+3)%4] // the player on the left of seat i, by the attack direction
		_ = left
		c, ok := effectstest.LookupBattlefield(g, hits[p.ID])
		if !ok {
			t.Fatalf("%s's hit is not on the battlefield", p.Name)
		}
		if c.Owner != p.ID {
			t.Errorf("%s's hit is owned by %v", p.Name, c.Owner)
		}
		if c.Controller == p.ID {
			t.Errorf("%s's hit is still under its owner's control", p.Name)
		}
		if want := g.NearestOpponentForEffect(p.ID, game.AttackDirectionLeft); c.Controller != want {
			t.Errorf("%s's hit is controlled by %v, want the player on their left %v", p.Name, c.Controller, want)
		}
		// Three revealed cards went to the bottom, the hit left: library is
		// unchanged but for the hit (4 cards stacked, hit removed).
		if p.Library.Size() != libs[p.ID]-1 {
			t.Errorf("%s's library has %d cards, want %d", p.Name, p.Library.Size(), libs[p.ID]-1)
		}
	}
	_ = me
}
