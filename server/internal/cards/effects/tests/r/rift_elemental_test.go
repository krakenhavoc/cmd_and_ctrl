package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rift_elemental_test.go — Rift Elemental (#5594): "{1}{R}, Remove a time
// counter from a permanent you control or suspended card you own: This
// creature gets +2/+0 until end of turn."

const (
	riftElementalOracle = "e9602731-2e8e-44ea-96a1-6b38e1efbbd9"
	riftBoltOracleForRE = "2b8afa9f-4236-4c02-a8d5-3c145caecfd6"
)

type riftTable struct {
	g       *game.Game
	me, opp *game.Player
	rift    uuid.UUID
}

func newRiftTable(t *testing.T) *riftTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	rift := effectstest.B12Push(g, me.ID, "Rift Elemental", "Creature — Elemental", riftElementalOracle, 1, 1)
	effectstest.AdvanceToMain(t, g)
	return &riftTable{g: g, me: me, opp: opp, rift: rift}
}

// suspended exiles a Rift Bolt (which prints suspend) owned by `owner` with
// `n` time counters on it.
func (tt *riftTable) suspended(owner uuid.UUID, n int) uuid.UUID {
	id := uuid.New()
	tt.g.WithWriteLock(func() {
		tt.g.Exile.PushTop(game.Card{InstanceID: id, Name: "Rift Bolt", TypeLine: "Sorcery", ManaCost: "{2}{R}",
			OracleID: riftBoltOracleForRE, Owner: owner, Controller: owner, Counters: map[string]int{game.CounterTime: n}})
	})
	return id
}

func (tt *riftTable) activate(t *testing.T, from uuid.UUID) error {
	t.Helper()
	effectstest.AddPool(t, tt.g, tt.me.ID, "{C}{R}")
	return tt.g.ActivateCatalogAbility(tt.me.ID, tt.rift, 0, game.ActivateAbilityParams{Strict: true, CounterSourceIDs: []uuid.UUID{from}})
}

func timeCountersOn(g *game.Game, id uuid.UUID) int {
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return -1
	}
	return c.Counters[game.CounterTime]
}

func TestRiftElementalIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(riftElementalOracle)
	if !ok {
		t.Fatal("Rift Elemental is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

func TestRiftElementalTakesATimeCounterOffASuspendedCardYouOwn(t *testing.T) {
	tt := newRiftTable(t)
	bolt := tt.suspended(tt.me.ID, 2)
	var offered bool
	tt.g.ReadSnapshot(func() {
		spec, _ := effects.Lookup(riftElementalOracle)
		for _, o := range tt.g.CounterCostOptionsForEffect(tt.me.ID, tt.rift, spec.Activated[0].Cost.RemoveCounters) {
			offered = offered || o.CardID == bolt
		}
	})
	if !offered {
		t.Fatal("the suspended card is not offered to pay the cost")
	}
	if err := tt.activate(t, bolt); err != nil {
		t.Fatalf("activate off the suspended card: %v", err)
	}
	if got := timeCountersOn(tt.g, bolt); got != 1 {
		t.Errorf("the suspended card has %d time counters, want 1", got)
	}
	effectstest.PassPriorityAroundTable(t, tt.g)
	if p := effectstest.EffectivePower(t, tt.g, tt.rift); p != 3 {
		t.Errorf("Rift Elemental has power %d, want 3", p)
	}
}

func TestRiftElementalTakesATimeCounterOffAPermanentYouControl(t *testing.T) {
	tt := newRiftTable(t)
	perm := effectstest.PushBattlefieldCardWithTimestamp(tt.g, game.Card{InstanceID: uuid.New(), Name: "Vanishing Thing", TypeLine: "Creature — Spirit",
		Power: 2, Toughness: 2, Owner: tt.me.ID, Controller: tt.me.ID, Counters: map[string]int{game.CounterTime: 3}})
	if err := tt.activate(t, perm); err != nil {
		t.Fatalf("activate off the permanent: %v", err)
	}
	if got := timeCountersOn(tt.g, perm); got != 2 {
		t.Errorf("the permanent has %d time counters, want 2", got)
	}
	effectstest.PassPriorityAroundTable(t, tt.g)
	if p := effectstest.EffectivePower(t, tt.g, tt.rift); p != 3 {
		t.Errorf("Rift Elemental has power %d, want 3", p)
	}
}

// Not an opponent's suspended card, not an exiled card without suspend, and
// not an opponent's permanent.
func TestRiftElementalRefusesCardsItCannotUse(t *testing.T) {
	tt := newRiftTable(t)
	theirs := tt.suspended(tt.opp.ID, 2)
	plain := uuid.New()
	tt.g.WithWriteLock(func() {
		tt.g.Exile.PushTop(game.Card{InstanceID: plain, Name: "Exiled Bear", TypeLine: "Creature — Bear",
			Owner: tt.me.ID, Controller: tt.me.ID, Counters: map[string]int{game.CounterTime: 2}})
	})
	theirPerm := effectstest.PushBattlefieldCardWithTimestamp(tt.g, game.Card{InstanceID: uuid.New(), Name: "Their Thing", TypeLine: "Artifact",
		Owner: tt.opp.ID, Controller: tt.opp.ID, Counters: map[string]int{game.CounterTime: 2}})
	for name, id := range map[string]uuid.UUID{
		"an opponent's suspended card": theirs, "an exiled card without suspend": plain, "an opponent's permanent": theirPerm,
	} {
		if err := tt.activate(t, id); err == nil {
			t.Errorf("paid with %s", name)
		}
		if got := timeCountersOn(tt.g, id); got != 2 {
			t.Errorf("%s lost a counter to a refused activation", name)
		}
	}
}

// The last time counter removed this way is suspend's trigger (CR
// 702.62a): the card's owner is offered the cast.
func TestRiftElementalRemovingTheLastCounterTriggersSuspend(t *testing.T) {
	tt := newRiftTable(t)
	bolt := tt.suspended(tt.me.ID, 1)
	if err := tt.activate(t, bolt); err != nil {
		t.Fatalf("activate off the suspended card: %v", err)
	}
	if got := timeCountersOn(tt.g, bolt); got != 0 {
		t.Fatalf("the suspended card has %d time counters, want 0", got)
	}
	for i := 0; i < 4 && effectstest.LatestChoiceOfKind(tt.g, game.PendingChoiceResolutionCast) == nil; i++ {
		effectstest.PassPriorityAroundTable(t, tt.g)
	}
	if effectstest.LatestChoiceOfKind(tt.g, game.PendingChoiceResolutionCast) == nil {
		t.Error("removing the last time counter offered no cast (CR 702.62a)")
	}
}
