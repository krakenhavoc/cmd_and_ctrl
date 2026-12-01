package game

import (
	"testing"

	"github.com/google/uuid"
)

// counter_cap_test.go — the S82 counter-cap-and-turn-start-untapped seam
// (Rasputin Dreamweaver): CR 704.5r's counter cap and the per-permanent
// "started the turn untapped" stamp. The card is in cards/effects
// (rasputin_dreamweaver_test.go).

const testCounterCapOracle = "test-counter-cap"

func withCounterCapStatic(t *testing.T) {
	t.Helper()
	prev := CatalogStaticAbilities
	t.Cleanup(func() { CatalogStaticAbilities = prev })
	CatalogStaticAbilities = func(key string) []StaticAbility {
		if key == testCounterCapOracle {
			return []StaticAbility{{
				Layer:     Layer6Ability,
				AppliesTo: func(target *Card, _ *Game, source *Card) bool { return target.InstanceID == source.InstanceID },
				Apply: func(c *Characteristic, _ *Card, _ *Game, _ *Card) {
					c.CounterCapKind, c.CounterCap = "dream", 7
				},
			}}
		}
		if prev == nil {
			return nil
		}
		return prev(key)
	}
}

// pushCappedCreature puts a creature whose own ability caps dream counters
// at seven under `owner`, with `dreams` dream counters. Caller holds g.mu.
func pushCappedCreature(g *Game, owner uuid.UUID, oracle string, dreams int) uuid.UUID {
	id := uuid.New()
	pushPrintedKeywordCreature(g, id, owner, owner, 4, 1)
	c := findBattlefieldCard(g, id)
	c.OracleID = oracle
	c.Counters = map[string]int{"dream": dreams, CounterPlusOne: dreams}
	g.layerVersion.Add(1)
	g.RecomputeLayersIfStaleLocked()
	return id
}

// TestCounterCapRemovesAllButNAsAStateBasedAction pins CR 704.5r: "If a
// permanent with an ability that says it can't have more than N counters of
// a certain kind on it has more than N counters of that kind on it, all but
// N of those counters are removed from it." Only that kind is touched, and a
// permanent at or under the cap, or without the ability, keeps its counters.
func TestCounterCapRemovesAllButNAsAStateBasedAction(t *testing.T) {
	withCounterCapStatic(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	var over, at, uncapped uuid.UUID
	g.WithWriteLock(func() {
		over = pushCappedCreature(g, me.ID, testCounterCapOracle, 10)
		at = pushCappedCreature(g, me.ID, testCounterCapOracle, 7)
		uncapped = pushCappedCreature(g, me.ID, "", 10)
	})
	g.RunStateChecksForTest()
	{
		if got := countersOn(g, over, "dream"); got != 7 {
			t.Errorf("over the cap: %d dream counters after the check, want 7", got)
		}
		if got := countersOn(g, over, CounterPlusOne); got != 10 {
			t.Errorf("over the cap: %d +1/+1 counters, want 10 (another kind is not capped)", got)
		}
		if got := countersOn(g, at, "dream"); got != 7 {
			t.Errorf("at the cap: %d dream counters, want 7", got)
		}
		if got := countersOn(g, uncapped, "dream"); got != 10 {
			t.Errorf("no cap ability: %d dream counters, want 10", got)
		}
	}
}

// TestCounterCapLetsTheCounterOnThenRemovesIt: the cap is not a placement
// bar. A counter put on past N is put on, and the state-based action takes
// the excess off (CR 122.4).
func TestCounterCapLetsTheCounterOnThenRemovesIt(t *testing.T) {
	withCounterCapStatic(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	var id uuid.UUID
	g.WithWriteLock(func() {
		id = pushCappedCreature(g, me.ID, testCounterCapOracle, 7)
		if err := g.applyCounterLocked(id, "dream", 2); err != nil {
			t.Fatal(err)
		}
		if got := countersOn(g, id, "dream"); got != 9 {
			t.Fatalf("%d dream counters before the check, want 9 (placement is not refused)", got)
		}
	})
	g.RunStateChecksForTest()
	{
		if got := countersOn(g, id, "dream"); got != 7 {
			t.Fatalf("%d dream counters after two more were put on, want 7", got)
		}
	}
}

// TestStartedTurnUntappedIsStampedBeforeTheUntapStep pins "if <this>
// started the turn untapped": the stamp is taken as the turn begins, before
// the untap step (CR 502.3 untaps later), it is per permanent, it is this
// turn's only, a permanent that leaves and returns is a new object without
// it (CR 400.7), and a snapshot taken mid-turn keeps it.
func TestStartedTurnUntappedIsStampedBeforeTheUntapStep(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	var untapped, tapped uuid.UUID
	g.WithWriteLock(func() {
		untapped, tapped = uuid.New(), uuid.New()
		pushPrintedKeywordCreature(g, untapped, me.ID, me.ID, 1, 1)
		pushPrintedKeywordCreature(g, tapped, me.ID, me.ID, 1, 1)
		findBattlefieldCard(g, tapped).Tapped = true
		g.Turn.Seq++
		g.stampLifeAsTurnBeganLocked()
		for i := range g.Battlefield.Cards {
			g.Battlefield.Cards[i].Tapped = false
		}
	})
	if !g.StartedTurnUntappedForEffect(untapped) {
		t.Error("the permanent untapped as the turn began did not start the turn untapped")
	}
	if g.StartedTurnUntappedForEffect(tapped) {
		t.Error("the permanent tapped as the turn began (untapped since) started the turn untapped")
	}
	if g.StartedTurnUntappedForEffect(uuid.New()) {
		t.Error("a card not on the battlefield started the turn untapped")
	}

	_, restored := roundTrip(t, g)
	if !restored.StartedTurnUntappedForEffect(untapped) {
		t.Error("the snapshot dropped the turn-start stamp")
	}
	if restored.StartedTurnUntappedForEffect(tapped) {
		t.Error("the snapshot invented a turn-start stamp")
	}

	bf, gy := ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}
	if err := g.MoveCardByID(bf, gy, untapped); err != nil {
		t.Fatal(err)
	}
	if err := g.MoveCardByID(gy, bf, untapped); err != nil {
		t.Fatal(err)
	}
	if g.StartedTurnUntappedForEffect(untapped) {
		t.Error("a permanent that left and returned this turn started the turn untapped (CR 400.7)")
	}

	g.WithWriteLock(func() { g.Turn.Seq++ })
	if g.StartedTurnUntappedForEffect(tapped) {
		t.Error("a stamp from an earlier turn reads as this turn's")
	}
}
