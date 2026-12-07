package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// waffle_hovel_test.go — Waffle Hovel (S82 GAP9 seam S9-02, batch h008,
// #6479): the first plane with an activated ability, on the real
// Planechase table.

var h008Waffle = effectstest.PlaneFixture{Oracle: "5ed0c26d-3801-497e-92aa-49627e0625a1", Name: "Waffle Hovel", TypeLine: "Plane — Atlanta"}

func h008Foods(g *game.Game, p uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.IsToken() && c.HasSubtype("Food") {
			n++
		}
	}
	return n
}

func h008Settle(t *testing.T, g *game.Game) {
	t.Helper()
	for range 12 {
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 {
			return
		}
	}
}

func TestWaffleHovelIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, h008Waffle)
}

func TestWaffleHovelActivatesFromTheCommandZoneAndTheFightMakesAFood(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, h008Waffle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "Big Bear", "Creature — Bear", 5, 5)
	theirs := effectstest.B12Creature(g, opp.ID, "Small Bear", "Creature — Bear", 2, 2)
	targets := []game.TargetRef{{Kind: game.TargetCard, ID: mine}, {Kind: game.TargetCard, ID: theirs}}

	// Only the planar controller may activate it (CR 901.6).
	effectstest.B06AddMana(opp, "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(opp.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, Targets: targets}); err == nil {
		t.Fatal("a player who is not the planar controller activated the plane")
	}
	// It needs {5}.
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, Targets: targets}); err == nil {
		t.Fatal("activated with four mana")
	}
	effectstest.B06AddMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, Targets: targets}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	h008Settle(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the opponent's creature survived the fight")
	}
	if !g.Battlefield.Contains(mine) {
		t.Error("your creature died")
	}
	// The fight is one by a creature you control: one Food.
	if n := h008Foods(g, me.ID); n != 1 {
		t.Errorf("you have %d Foods after the fight, want 1", n)
	}
}

func TestWaffleHovelIsOfferedToThePlanarControllerOnly(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, h008Waffle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Creature(g, me.ID, "Big Bear", "Creature — Bear", 5, 5)
	effectstest.B12Creature(g, opp.ID, "Small Bear", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C")
	effectstest.B06AddMana(opp, "C", "C", "C", "C", "C")
	offered := func(seat uuid.UUID) bool {
		for _, m := range legal.EnumerateFor(g, seat) {
			if m.Type == legal.TypeActivateAbility && m.Source == plane.InstanceID {
				return true
			}
		}
		return false
	}
	if !offered(me.ID) {
		t.Error("the enumerator does not offer the planar controller the plane's ability")
	}
	if offered(opp.ID) {
		t.Error("the enumerator offers the plane's ability to a player who is not the planar controller")
	}
	// The view carries the rows on the plane's card for the planar
	// controller alone. A plane turned face up is known to every seat;
	// the harness put this one there by hand.
	g.WithWriteLock(func() {
		var seats []uuid.UUID
		for _, p := range g.Seats {
			seats = append(seats, p.ID)
		}
		g.PlanarFaceUp.Cards[0].AddKnowersAll(seats)
	})
	raw := protocol.ViewOfGame(g)
	rows := func(viewer uuid.UUID) int {
		v := protocol.FilterViewFor(raw, viewer.String())
		if v.Planechase == nil || len(v.Planechase.FaceUp) != 1 {
			t.Fatalf("view has no face-up plane")
		}
		return len(v.Planechase.FaceUp[0].ZoneAbilities)
	}
	if n := rows(me.ID); n != 1 {
		t.Errorf("the planar controller's view has %d ability rows on the plane, want 1", n)
	}
	if n := rows(opp.ID); n != 0 {
		t.Errorf("an opponent's view has %d ability rows on the plane, want 0", n)
	}
}

func TestWaffleHovelMakesAFoodWheneverYouAttack(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, h008Waffle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, me.ID, "Attacker A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Attacker B", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	h008Settle(t, g)
	// One attack declaration is one trigger, however many attack.
	if n := h008Foods(g, me.ID); n != 1 {
		t.Errorf("you have %d Foods after attacking with two, want 1", n)
	}
}

func TestWaffleHovelPlaneswalkAwayDrawsForTheMostFood(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, h008Waffle)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushToken(g, opp.ID, effects.FoodToken())
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hands[p.ID] = p.Hand.Size()
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	h008Settle(t, g)
	for _, p := range g.Seats {
		want := hands[p.ID]
		if p.ID == opp.ID {
			want += 2
		}
		if p.Hand.Size() != want {
			t.Errorf("%s has %d cards, want %d", p.Name, p.Hand.Size(), want)
		}
	}
}

// --- Mysterious Planet ------------------------------------------------------

var h008Mysterious = effectstest.PlaneFixture{Oracle: "a6139356-cb6d-4e49-83d3-9688aaee8596", Name: "Mysterious Planet", TypeLine: "Plane — Sothera System"}

func h008PlaneCounters(g *game.Game, oracle string) int {
	up, ok := effectstest.FaceUpPlane(g, oracle)
	if !ok {
		return -1
	}
	return up.Counters[game.CounterCharge]
}

func h008Landers(g *game.Game, p uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.IsToken() && c.Name == "Lander" {
			n++
		}
	}
	return n
}

func TestMysteriousPlanetIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, h008Mysterious)
}

func TestMysteriousPlanetStationsFromTheCommandZoneAsASorcery(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, h008Mysterious)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := effectstest.B12Creature(g, me.ID, "Big Bear", "Creature — Bear", 4, 4)
	small := effectstest.B12Creature(g, me.ID, "Small Bear", "Creature — Bear", 2, 2)
	// The draw step is not a sorcery's time.
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{big}}); err == nil {
		t.Fatal("stationed during the draw step")
	}
	effectstest.AdvanceToMain(t, g)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 5, 5)
	if err := g.ActivateCatalogAbility(opp.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{theirs}}); err == nil {
		t.Fatal("a player who is not the planar controller stationed the plane")
	}
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{big}}); err != nil {
		t.Fatalf("station: %v", err)
	}
	h008Settle(t, g)
	if n := h008PlaneCounters(g, h008Mysterious.Oracle); n != 4 {
		t.Fatalf("the plane has %d charge counters after stationing with a 4-power creature, want 4", n)
	}
	if err := g.ActivateCatalogAbility(me.ID, plane.InstanceID, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{small}}); err != nil {
		t.Fatalf("station again: %v", err)
	}
	h008Settle(t, g)
	if n := h008PlaneCounters(g, h008Mysterious.Oracle); n != 6 {
		t.Fatalf("the plane has %d charge counters, want 6", n)
	}
}

func TestMysteriousPlanetMakesALanderOnlyFromSixCounters(t *testing.T) {
	for _, counters := range []int{5, 6} {
		g, plane := effectstest.NewPlaneGame(t, h008Mysterious)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		g.WithWriteLock(func() { g.PutCountersOnFaceUpPlanarCardForEffect(plane.InstanceID, game.CounterCharge, counters) })
		a := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
		effectstest.DeclareAttack(t, g, opp.ID, a)
		h008Settle(t, g)
		want := 0
		if counters >= 6 {
			want = 1
		}
		if n := h008Landers(g, me.ID); n != want {
			t.Errorf("%d charge counters: %d Landers after attacking a player, want %d", counters, n, want)
		}
	}
}

func TestMysteriousPlanetChaosPutsCountersAndUntaps(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, h008Mysterious)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			g.Battlefield.Cards[i].Tapped = true
		}
	})
	rollChaos(t, g, me.ID)
	h008Settle(t, g)
	for _, c := range g.Battlefield.Cards {
		switch c.InstanceID {
		case mine:
			if c.Counters[game.CounterPlusOne] != 1 || c.Tapped {
				t.Errorf("your creature: %d +1/+1 counters, tapped %v; want 1 and untapped", c.Counters[game.CounterPlusOne], c.Tapped)
			}
		case theirs:
			if c.Counters[game.CounterPlusOne] != 0 || !c.Tapped {
				t.Errorf("their creature: %d +1/+1 counters, tapped %v; want 0 and tapped", c.Counters[game.CounterPlusOne], c.Tapped)
			}
		}
	}
}

// --- Talon Gates ------------------------------------------------------------

var h008Talon = effectstest.PlaneFixture{Oracle: "c85d3740-8c8d-4fef-ad33-a6f446b883ac", Name: "Talon Gates", TypeLine: "Plane — Dominaria"}

func h008Exiled(g *game.Game, id uuid.UUID) (game.Card, bool) {
	for _, c := range g.Exile.Cards {
		if c.InstanceID == id {
			return c, true
		}
	}
	return game.Card{}, false
}

func TestTalonGatesIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, h008Talon)
}

func TestTalonGatesSuspendsANonlandCardAtSorceryTimingForItsManaValue(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, h008Talon)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	instant := effectstest.HandSpell(me, "Test Bolt", "Instant", "{1}{R}")
	sorcery := effectstest.HandSpell(me, "Test Rift", "Sorcery", "{2}{R}")
	free := effectstest.HandSpell(me, "Test Ornithopter", "Artifact Creature — Thopter", "{0}")
	land := effectstest.HandSpell(me, "Test Land", "Land", "")
	theirs := effectstest.HandSpell(opp, "Their Rift", "Sorcery", "{2}{R}")
	take := func(p uuid.UUID, id uuid.UUID) error {
		return g.PerformSpecialAction(p, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true, Cost: game.GrantedSuspendCost})
	}
	// The draw step is no sorcery's time, even for an instant.
	if err := take(me.ID, instant); err == nil {
		t.Fatal("exiled an instant with Talon Gates during the draw step")
	}
	effectstest.AdvanceToMain(t, g)
	if err := take(me.ID, land); err == nil {
		t.Fatal("exiled a land with Talon Gates")
	}
	if err := take(opp.ID, theirs); err == nil {
		t.Fatal("a player who is not the planar controller used Talon Gates")
	}
	for _, tc := range []struct {
		id       uuid.UUID
		counters int
	}{{sorcery, 3}, {instant, 2}, {free, 0}} {
		if err := take(me.ID, tc.id); err != nil {
			t.Fatalf("take: %v", err)
		}
		c, ok := h008Exiled(g, tc.id)
		if !ok {
			t.Fatalf("the card is not in exile")
		}
		if c.Counters[game.CounterTime] != tc.counters || !game.CardHasSuspend(c) {
			t.Errorf("%s: %d time counters, suspend %v; want %d and suspend", c.Name, c.Counters[game.CounterTime], game.CardHasSuspend(c), tc.counters)
		}
		if got := game.CardIsSuspended(c); got != (tc.counters > 0) {
			t.Errorf("%s: suspended %v", c.Name, got)
		}
	}
	// The enumerator offers the opponent nothing from Talon Gates.
	for _, m := range legal.EnumerateFor(g, opp.ID) {
		if m.Type == legal.TypeSpecialAction && m.Source == theirs {
			t.Error("the enumerator offers Talon Gates to a player who is not the planar controller")
		}
	}
}

func TestTalonGatesChaosRemovesTwoTimeCounters(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, h008Talon)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	rift := effectstest.HandSpell(me, "Test Rift", "Sorcery", "{3}{R}{R}")
	if err := g.PerformSpecialAction(me.ID, rift, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true, Cost: game.GrantedSuspendCost}); err != nil {
		t.Fatalf("take: %v", err)
	}
	rollChaos(t, g, me.ID)
	h008Settle(t, g)
	c, ok := h008Exiled(g, rift)
	if !ok || c.Counters[game.CounterTime] != 3 {
		t.Fatalf("after chaos the card has %d time counters (in exile %v), want 3", c.Counters[game.CounterTime], ok)
	}
}

// --- Mirrored Depths --------------------------------------------------------

var h008Mirrored = effectstest.PlaneFixture{Oracle: "b6329c2f-ea7f-4611-986c-f82bacf2a872", Name: "Mirrored Depths", TypeLine: "Plane — Karsus"}

func TestMirroredDepthsIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, h008Mirrored)
}

// The caster flips; a lost flip counters the spell, a won one lets it
// resolve. Fresh games until both outcomes are seen.
func TestMirroredDepthsCasterFlipsAndALostFlipCountersTheSpell(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, h008Mirrored)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	won, lost := 0, 0
	for i := 0; i < 24 && (won == 0 || lost == 0); i++ {
		// An opponent casts, so the flipper is not the planar controller.
		g.WithWriteLock(func() { g.Turn.PriorityHolder = (g.Turn.ActiveSeat + 1) % len(g.Seats) })
		bolt := effectstest.HandSpell(opp, "Test Shock", "Instant", "{R}")
		effectstest.B06AddMana(opp, "R")
		if err := g.CastSpell(opp.ID, bolt, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		var ask *game.PendingChoice
		for range 8 {
			if ask = effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall); ask != nil {
				break
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
		if ask == nil {
			t.Fatal("no coin call was asked")
		}
		if ask.Chooser != opp.ID {
			t.Fatalf("the coin is called by %v, want the caster %v (not the planar controller %v)", ask.Chooser, opp.ID, me.ID)
		}
		if err := g.ResolveCoinCall(ask.ID, opp.ID, "heads"); err != nil {
			t.Fatalf("ResolveCoinCall: %v", err)
		}
		evs := effectstest.RandomEvents(g, game.EventFlipCoin)
		if len(evs) == 0 {
			t.Fatal("no coin was flipped")
		}
		onStack := g.Stack.Contains(bolt)
		if evs[len(evs)-1].Won {
			won++
			if !onStack {
				t.Error("a won flip countered the spell")
			}
		} else {
			lost++
			if onStack || !opp.Graveyard.Contains(bolt) {
				t.Errorf("a lost flip left the spell on the stack %v / not in the graveyard", onStack)
			}
		}
		h008Settle(t, g)
	}
	if won == 0 || lost == 0 {
		t.Fatalf("saw %d won and %d lost flips; want both", won, lost)
	}
}

func TestMirroredDepthsChaosOffersAFreeCastOfTheTargetPlayersTopCard(t *testing.T) {
	for _, land := range []bool{false, true} {
		g, _ := effectstest.NewPlaneGame(t, h008Mirrored)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		top := game.Card{InstanceID: uuid.New(), Name: "Their Elk", TypeLine: "Creature — Elk", ManaCost: "{5}{G}", Power: 3, Toughness: 3, Owner: opp.ID, Controller: opp.ID}
		if land {
			top = game.Card{InstanceID: uuid.New(), Name: "Their Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID}
		}
		top.InstanceID = effectstest.P8LibraryTop(g, opp, top)
		rollChaos(t, g, me.ID)
		for range 6 {
			if effectstest.LatestPickTarget(g, me.ID) != nil {
				effectstest.PickPlayerTarget(t, g, me.ID, opp.ID)
			}
			if effectstest.ResolutionCastOfferFor(g, me.ID) != nil || len(g.StackMeta) == 0 && len(g.PendingTriggers) == 0 && len(g.PendingChoices) == 0 {
				break
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
		offer := effectstest.ResolutionCastOfferFor(g, me.ID)
		if land {
			if offer != nil {
				t.Error("a revealed land is offered as a cast")
			}
			if opp.Library.Cards[len(opp.Library.Cards)-1].InstanceID != top.InstanceID {
				t.Error("the revealed land left the top of the library")
			}
			continue
		}
		if offer == nil {
			t.Fatal("no free cast is offered for the revealed nonland card")
		}
		if err := effectstest.CastThroughResolutionCast(t, g, me.ID, top.InstanceID, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast it: %v", err)
		}
		// The cast itself triggers the plane's first ability: the caster
		// (the planar controller) flips.
		won := true
		for range 8 {
			if ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall); ask != nil {
				if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
					t.Fatalf("ResolveCoinCall: %v", err)
				}
				evs := effectstest.RandomEvents(g, game.EventFlipCoin)
				won = evs[len(evs)-1].Won
			}
			if len(g.StackMeta) == 0 && len(g.PendingChoices) == 0 {
				break
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
		found := false
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == top.InstanceID {
				found = true
				if c.Controller != me.ID {
					t.Errorf("the cast creature is controlled by %v, want the planar controller", c.Controller)
				}
			}
		}
		if won != found {
			t.Errorf("flip won %v, creature on the battlefield %v", won, found)
		}
		if !won && !opp.Graveyard.Contains(top.InstanceID) {
			t.Error("the countered creature is not in its owner's graveyard")
		}
	}
}
