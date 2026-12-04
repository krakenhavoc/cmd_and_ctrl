package game

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
)

// snapshot_test.go is the round-trip proof for game persistence.
//
// The central test is a PROPERTY, not a field checklist:
//
//	capture(restore(decode(encode(capture(g))))) == capture(g)
//
// i.e. a game, snapshotted, serialised to JSON, parsed back, restored
// into a fresh *Game, and snapshotted again, produces a snapshot
// identical to the first. Phrasing it that way means a field added to
// the snapshot is covered the moment it is added, with no test edit —
// and a field dropped in ONE DIRECTION fails immediately, because the
// second capture will not contain it.
//
// What the property cannot see is a field dropped from BOTH sides, and
// #1005 is the report that it had been claiming otherwise. Two things
// close that, and it takes both:
//
//   - snapshot_drift_test.go makes every field on every domain type say
//     what happens to it — carried, rebuilt or dropped. That catches a
//     field nobody thought about. It reads no values.
//   - snapshot_carried_test.go writes a distinctive value into every
//     field classified `carried`, runs the real capture → JSON →
//     restore, and reads it back OFF THE RESTORED GAME. That catches a
//     field that says it is carried and is not, in either direction.
//
// The other half of the old claim was the fixture: `enrich` below is
// what this property measures, so a field it does not set is invisible
// here even in the one-directional case. The enforcement test sets its
// own values and does not depend on this fixture growing.

// newRestorableGame returns a started 2-player game whose RNG key is
// deterministic (read from a fixed PCG seed). Since ADR 0054 every
// game's randomness is persistable, including newActiveGame's, which
// starts from a *rand.Rand; this helper keeps StartWithSource covered.
func newRestorableGame(t *testing.T) *Game {
	t.Helper()
	g := NewGame()
	for i := 0; i < 2; i++ {
		name := "P1"
		cmdr := "Commander 1"
		if i == 1 {
			name, cmdr = "P2", "Commander 2"
		}
		if _, err := g.AddPlayer(name, buildTestDeck(cmdr)); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.StartWithSource(rand.NewPCG(7, 11)); err != nil {
		t.Fatalf("StartWithSource: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	return g
}

// enrich drives the game into a state that touches as much of the
// snapshot surface as a continuation-free board can: permanents with
// counters / damage / tap state, a spell on the stack, a queued
// delayed trigger, exile with a play permission, a paused choice, a
// vote, promises, mana in pools, per-turn tallies and an event log.
//
// Everything here is deliberately closure-FREE. A board carrying live
// continuations is not a restore point (see ContinuationCensus), and
// asserting an exact round-trip on one would be asserting the wrong
// thing.
func enrich(t *testing.T, g *Game) {
	t.Helper()
	p0, p1 := g.Seats[0], g.Seats[1]

	g.WithWriteLock(func() {
		// --- battlefield: two permanents, one per seat ------------
		for i, p := range g.Seats {
			c := Card{
				InstanceID:           uuid.New(),
				Name:                 "Test Permanent",
				OracleID:             "oracle-permanent",
				TypeLine:             "Creature — Test",
				Power:                2,
				Toughness:            3,
				ManaCost:             "{1}{G}",
				Colors:               []string{"G"},
				ColorIdentity:        []string{"G"},
				ProducedMana:         []string{"G"},
				Keywords:             []string{"trample", "vigilance"},
				Owner:                p.ID,
				Controller:           p.ID,
				Tapped:               i == 0,
				BattleX:              float64(i) * 1.5,
				BattleY:              2.25,
				Counters:             map[string]int{"+1/+1": 2, "loyalty": 0},
				DamageMarked:         1,
				EnteredBattlefieldAt: int64(100 + i),
				SummonedThisTurn:     i == 1,
				LostLastCounter:      i == 1,
				VariableToughness:    i == 0,
				KnownBy:              map[uuid.UUID]bool{p0.ID: true, p1.ID: true},
				// The three CR 614.12-family stored answers. Nothing in
				// the catalog can re-derive any of them — a player made
				// the choice — so a projection that dropped one would
				// restore a Cavern of Souls naming no tribe, a Coldsteel
				// Heart producing nothing, or a True-Name Nemesis
				// protected from nobody. The drift test says they must be
				// `carried`; this is what proves they ARE, and none of
				// the three was in this fixture before #980.
				NamedTribe:   "Elf",
				ChosenColor:  "G",
				ChosenPlayer: p1.ID,
			}
			g.Battlefield.PushTop(c)
		}

		// --- exile, carrying a play permission --------------------
		exiledID := uuid.New()
		g.Exile.PushTop(Card{
			InstanceID: exiledID,
			Name:       "Exiled Card",
			OracleID:   "oracle-exiled",
			Owner:      p1.ID,
			Controller: p0.ID,
			KnownBy:    map[uuid.UUID]bool{p0.ID: true},
		})
		// ADR 0066: the permission is the PLAYER's, pinned to the
		// card's CR 400.7 object epoch, so it has to be granted
		// through the one write path rather than stamped on the card.
		g.GrantCastPermissionOverCardForEffect(exiledID, CastPermission{Player: p0.ID})

		// --- exile, face down and known to its owner (ADR 0069) ---
		// Foretell's shape. Here so the exact round-trip covers
		// FaceDownKind: a card carried back with FaceDown set and no
		// kind would read as a Necropotence exile that nobody may
		// look at, which is a different game.
		g.Exile.PushTop(Card{
			InstanceID:   uuid.New(),
			Name:         "Foretold Card",
			OracleID:     "oracle-foretold",
			Owner:        p1.ID,
			Controller:   p1.ID,
			FaceDown:     true,
			FaceDownKind: FaceDownForetold,
			KnownBy:      map[uuid.UUID]bool{p1.ID: true},
		})

		// --- a spell on the stack, plus its StackMeta -------------
		// Kind spell with a nil Effect: spells dispatch through
		// EffectResolver by oracle ID at resolution, so a spell item
		// carries no closure and keeps the board a restore point.
		spellID := uuid.New()
		g.Stack.PushTop(Card{
			InstanceID: spellID,
			Name:       "Test Instant",
			OracleID:   "oracle-instant",
			TypeLine:   "Instant",
			Owner:      p0.ID,
			Controller: p0.ID,
		})
		g.StackMeta = map[uuid.UUID]*StackItem{
			spellID: {
				ID:           spellID,
				Kind:         StackItemSpell,
				Controller:   p0.ID,
				Owner:        p0.ID,
				SourceCardID: spellID,
				Label:        "Test Instant",
				Targets:      []TargetRef{{Kind: TargetPlayer, ID: p1.ID}},
				Modes:        []int{0, 2},
				XValue:       3,
				Distribution: map[uuid.UUID]int{p1.ID: 3},
				CastFromZone: ZoneHand,
				AltCost:      "flashback",
				Seq:          42,
			},
		}

		// --- a delayed trigger with no closure --------------------
		// Constructed directly rather than through
		// ScheduleDelayedTriggerForEffect, which (correctly) drops a
		// trigger with no Effect. The data half is what the snapshot
		// carries; the Effect half is exactly what phase 3 has to
		// make data-driven.
		g.DelayedTriggers = []*DelayedTrigger{{
			ID:                 uuid.New(),
			Controller:         p0.ID,
			SourceCardID:       spellID,
			Label:              "return the exiled creature",
			At:                 StepEnd,
			ControllerTurnOnly: true,
			TurnOf:             p1.ID, // #1538
			CreatedSeq:         1,
			Cards:              []uuid.UUID{uuid.New()},
		}}

		// --- a data-backed scoped effect (ADR 0041 phase 3) -------
		// The first battlefield permanent stolen by seat 1 for the
		// rest of the game, animated a little. Pure data, so the game
		// stays a restore point and the exact round trip covers it.
		stolen := g.Battlefield.Cards[0]
		g.ScopedEffects = []ScopedEffect{{
			Affected: []AffectedObject{{ID: stolen.InstanceID, EnteredAt: stolen.EnteredBattlefieldAt}},
			Mods: []Mod{
				SetControllerMod(p1.ID),
				AddKeywordsMod("haste"),
				ModifyPTMod(1, 0),
			},
			Source:     ObjectRef{ID: spellID, Epoch: 1},
			SourceName: "Test Theft",
			Controller: p1.ID,
			Timestamp:  4242,
			Duration: Duration{
				Kind:            Indefinite,
				Pinned:          stolen.InstanceID,
				PinnedEnteredAt: stolen.EnteredBattlefieldAt,
			},
			Label: "test theft",
		}}

		// --- a paused choice carrying data but no continuation ----
		g.PendingChoices = []*PendingChoice{{
			ID:                   uuid.New(),
			Kind:                 PendingChoiceDiscardFromHand,
			Chooser:              p1.ID,
			FromPlayer:           p0.ID,
			Count:                2,
			Source:               spellID,
			Reason:               "discard two cards",
			ColorOptions:         []string{"W", "U"},
			PickTargetPlayers:    []uuid.UUID{p0.ID},
			PickTargetCards:      []uuid.UUID{spellID},
			PickTargetMin:        1,
			PickTargetMax:        2,
			SacrificeOptions:     []uuid.UUID{spellID},
			ScryCards:            []uuid.UUID{spellID},
			TriggerOrderIDs:      []uuid.UUID{spellID},
			TriggerOrderWhy:      "Test Permanent watches life totals.",
			PayCost:              "{2}",
			SearchCards:          []uuid.UUID{spellID},
			SearchGraveyardCards: []uuid.UUID{spellID},
			SearchMax:            1,
			NoLegalTarget:        true,
			DamageAssignment: &DamageAssignmentFrame{
				AttackerID:       spellID,
				BlockerIDs:       []uuid.UUID{spellID},
				AttackerPower:    4,
				AllowTrample:     true,
				HasDeathtouch:    true,
				CombatStep:       CombatStepRegular,
				SourceController: p0.ID,
			},
		}}

		// --- politics --------------------------------------------
		g.Promises = map[PromiseKey]int{
			{From: p0.ID, To: p1.ID}: 2,
			{From: p1.ID, To: p0.ID}: 1,
		}
		g.Vote = &Vote{
			ID:        uuid.New(),
			Topic:     "who takes the initiative",
			Options:   []string{"P1", "P2"},
			Initiator: p0.ID,
			Ballots:   map[uuid.UUID]int{p0.ID: 0, p1.ID: 1},
		}
		g.Monarch = p0.ID
		p1.CitysBlessing = true  // CR 702.131c, #2696
		p0.EnduringStory = true  // CR 702.195b, #4475
		p1.TokensAreCards = true // Claire D'Loon, S82 GAP7 f177, #6479
		g.Initiative = p1.ID
		g.DayNight = DayNightState{Designation: DesignationNight, PrevTurnSpells: 2, PrevTurnKnown: true,
			PrevTurnAllSpells: 3, PrevTurnMostSpells: 2, PrevTurnAllKnown: true} // #4071

		// --- per-turn bookkeeping --------------------------------
		g.LoyaltyActivatedThisTurn = map[uuid.UUID]bool{spellID: true}
		g.SpellsCastThisTurn = map[uuid.UUID]CastTally{p0.ID: {Total: 3, Noncreature: 2}}
		g.LandsPlayedThisTurn = map[uuid.UUID]int{p0.ID: 1}
		g.DiscardPending = map[uuid.UUID]int{p1.ID: 2}
		g.SplitSecondActive = true
		g.StartingSeat = 1

		// --- CR 603.10 LKI ---------------------------------------
		g.lastKnownBattlefield = map[uuid.UUID]Characteristic{
			spellID: {
				Power: 2, Toughness: 2,
				Types:    []string{"Creature"},
				Subtypes: []string{"Test"},
				Colors:   []string{"G"},
				Name:     "Test Permanent",
			},
		}

		// --- player-scoped state ----------------------------------
		p0.Life = 34
		p0.Poison = 3
		p0.Energy = 2
		p0.Counters = map[string]int{"experience": 1}
		p0.MaxHandSize = 9
		p0.MaxHandSizeAt = 1700000000000000042
		p0.CommanderDamage = map[uuid.UUID]int{p1.ID: 7}
		p0.CommanderCasts = map[uuid.UUID]int{p0.ID: 2}
		p0.LifeHistory = []LifeChange{
			{Delta: -6, NewTotal: 34, At: time.Unix(1700000000, 0).UTC()},
		}
		p0.ManaPool = ManaPool{
			{Color: "G", Source: spellID, Restrictions: []string{"spend only on creature spells"}},
			{Color: "C"},
		}
		p1.Eliminated = false
		p1.AttemptedEmptyDraw = true
		p1.DisplayName = "Player Two"
		p1.DiscordID = "1234567890"
		p1.DiscordAvatarHash = "abcdef"

		// --- event log -------------------------------------------
		g.EmitEvent(Event{Kind: EventDrawCard, Actor: p0.ID, Amount: 1})
		g.EmitEvent(Event{Kind: EventCast, Actor: p0.ID, Source: spellID, Label: "Test Instant"})
		// #187: a tagged combat damage event, so the round trip proves
		// Event.CombatStep is carried.
		g.EmitEvent(Event{
			Kind: EventDealDamage, Actor: p0.ID, Source: spellID, Target: p1.ID,
			Amount: 2, Combat: true, CombatStep: CombatStepFirstStrike,
		})
	})
}

// roundTrip runs a snapshot through JSON and back into a *Game.
func roundTrip(t *testing.T, g *Game) (*GameSnapshot, *Game) {
	t.Helper()
	snap := g.CaptureSnapshot()

	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	var decoded GameSnapshot
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal snapshot: %v", err)
	}

	restored, err := decoded.Restore()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	return snap, restored
}

// TestSnapshotRoundTripIsExact is the headline property. A rich but
// continuation-free game, put through capture → JSON → restore →
// capture, must produce an identical snapshot.
func TestSnapshotRoundTripIsExact(t *testing.T) {
	g := newRestorableGame(t)
	enrich(t, g)

	before, restored := roundTrip(t, g)
	after := restored.CaptureSnapshot()

	// Two fields are expected to differ, both deliberately:
	//
	//  - TakenAt is wall-clock metadata about the capture, not game
	//    state.
	//  - LayerVersion is advanced by one on restore, exactly as
	//    RestoreFrom does after an undo, because every restored Card
	//    dropped its `effective` characteristic cache and the next
	//    read must recompute instead of serving a stale one. Assert
	//    the bump rather than ignoring it, then normalise.
	if after.LayerVersion != before.LayerVersion+1 {
		t.Errorf("restored layerVersion = %d, want %d (one past the captured value, to force a recompute)",
			after.LayerVersion, before.LayerVersion+1)
	}
	before.TakenAt, after.TakenAt = time.Time{}, time.Time{}
	after.LayerVersion = before.LayerVersion

	if !reflect.DeepEqual(before, after) {
		t.Errorf("snapshot did not survive the round trip.\nbefore: %s\nafter:  %s",
			mustJSON(t, before), mustJSON(t, after))
	}
}

// TestSnapshotRoundTripKeepsGameUsable proves the restored game is a
// working *Game and not just a matching blob: it has the listeners
// and built-in replacements a fresh NewGame installs (they are
// process-lifetime singletons the new BINARY owns, so they are
// rebuilt rather than deserialised), and it accepts a mutation.
func TestSnapshotRoundTripKeepsGameUsable(t *testing.T) {
	g := newRestorableGame(t)
	enrich(t, g)
	_, restored := roundTrip(t, g)

	if n := len(restored.Listeners); n != len(g.Listeners) {
		t.Errorf("restored game has %d listeners, want %d — they are rebuilt by NewGame, not serialised", n, len(g.Listeners))
	}
	if n := len(restored.BuiltinReplacements); n != len(g.BuiltinReplacements) {
		t.Errorf("restored game has %d built-in replacements, want %d — they are registered by NewGame, not serialised", n, len(g.BuiltinReplacements))
	}
	// The layer engine must be stale so the first read recomputes
	// against the restored board rather than serving a cache that
	// was never carried over.
	if lv, rv := restored.layerVersion.Load(), restored.lastResolvedVersion.Load(); lv <= rv {
		t.Errorf("restored layerVersion=%d lastResolvedVersion=%d; want stale", lv, rv)
	}
	before := restored.LayerRecomputeCountForTest()
	restored.ReadSnapshot(func() {})
	if restored.LayerRecomputeCountForTest() == before {
		t.Error("first read of a restored game did not recompute layers")
	}
	// And it still mutates.
	if err := restored.DrawCard(restored.Seats[0].ID); err != nil {
		t.Errorf("restored game rejected DrawCard: %v", err)
	}
}

// rngDraws takes one Uint64 from each of several streams, in order.
// Two games at the same point in the same streams return the same
// values; a restored game that lost its key or its counters does not.
func rngDraws(g *Game) []uint64 {
	var out []uint64
	g.WithWriteLock(func() {
		p0, p1 := g.Seats[0].ID, g.Seats[1].ID
		src := uuid.MustParse("00000000-0000-4000-8000-00000000abcd")
		for _, s := range []rngStream{
			{kind: rngStreamShuffle, player: p0},
			{kind: rngStreamShuffle, player: p0},
			{kind: rngStreamShuffle, player: p1},
			{kind: rngStreamPick, player: p1},
			{kind: rngStreamRandomOrder, player: p0},
			{kind: "roll", player: p0, source: src},
		} {
			out = append(out, g.randForLocked(s).Uint64())
		}
	})
	return out
}

// TestSnapshotResumesTheRandomStream is the fairness assertion behind
// rngSnapshot. A restored game must continue every stream it was in,
// not start new ones — otherwise a deploy silently re-deals a library
// from a different sequence. The game has drawn before the capture
// (the opening shuffle, and a mid-turn shuffle), so the counters are
// non-trivial and must survive too.
func TestSnapshotResumesTheRandomStream(t *testing.T) {
	g := newRestorableGame(t)
	if err := g.ShuffleLibrary(g.Seats[0].ID); err != nil {
		t.Fatalf("ShuffleLibrary: %v", err)
	}
	snap, restored := roundTrip(t, g)
	if snap.RNG.Kind != rngKindKeyed {
		t.Fatalf("rng kind = %q, want %q", snap.RNG.Kind, rngKindKeyed)
	}
	if len(snap.RNG.Counters) == 0 {
		t.Fatal("snapshot carries no stream counters after a shuffle")
	}
	live, back := rngDraws(g), rngDraws(restored)
	if !reflect.DeepEqual(live, back) {
		t.Errorf("restored game draws differently:\nlive:     %v\nrestored: %v", live, back)
	}
}

// TestSnapshotRNGIsNotReproducibleAcrossGames guards the other half
// of fairness: two games started the production way must not share a
// key. A constant or clock-derived key would make library orders
// predictable from the outside.
func TestSnapshotRNGIsNotReproducibleAcrossGames(t *testing.T) {
	mk := func() []uint64 {
		g := NewGame()
		for i := 0; i < 2; i++ {
			if _, err := g.AddPlayer("P", buildTestDeck("C")); err != nil {
				t.Fatalf("AddPlayer: %v", err)
			}
		}
		if err := g.Start(nil); err != nil {
			t.Fatalf("Start: %v", err)
		}
		return rngDraws(g)
	}
	if a, b := mk(), mk(); reflect.DeepEqual(a, b) {
		t.Errorf("two production-started games share a random stream: %v", a)
	}
}

// TestSeededRNGIsPersistable is the case that used to be censused as
// lost: a game started from a caller-built *rand.Rand. With keyed
// streams its key is read from that source, so the game is an
// ordinary restore point and continues its streams exactly.
func TestSeededRNGIsPersistable(t *testing.T) {
	g := newActiveGame(t) // starts from rand.New(...)
	snap := g.CaptureSnapshot()

	if snap.RNG.Kind != rngKindKeyed {
		t.Errorf("rng kind = %q, want %q", snap.RNG.Kind, rngKindKeyed)
	}
	if len(snap.RNG.Key) != 32 {
		t.Errorf("rng key is %d bytes, want 32", len(snap.RNG.Key))
	}
	if snap.Continuations.UnpersistableRNG {
		t.Error("census flagged a seeded game's RNG as unpersistable")
	}
	if !snap.Restorable() {
		t.Errorf("a seeded game with no continuations must be a restore point; census: %+v", snap.Continuations)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("strict restore: %v", err)
	}
	if live, back := rngDraws(g), rngDraws(restored); !reflect.DeepEqual(live, back) {
		t.Errorf("restored seeded game draws differently:\nlive:     %v\nrestored: %v", live, back)
	}
}

// TestLegacyRNGSnapshotsRestoreKeyed covers files written before
// ADR 0054: a "pcg" position and an "external" marker both restore
// to a keyed game with a fresh key and empty counters, which then
// draws and captures as "keyed". A damaged "keyed" record gets the
// same treatment rather than a game that cannot shuffle.
func TestLegacyRNGSnapshotsRestoreKeyed(t *testing.T) {
	for _, tc := range []struct {
		name string
		rng  rngSnapshot
	}{
		{"pcg", rngSnapshot{Kind: rngKindPCG, State: []byte("pcg:X\x0f\x8a}\xe5\xe9\x16\x16-I\x06U\xfe\xd0\xad\xf1")}},
		{"external", rngSnapshot{Kind: rngKindExternal}},
		{"keyed with a short key", rngSnapshot{Kind: rngKindKeyed, Key: []byte{1, 2, 3}}},
		{"keyed with a zero key", rngSnapshot{Kind: rngKindKeyed, Key: make([]byte, 32)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snap := newRestorableGame(t).CaptureSnapshot()
			snap.RNG = tc.rng
			if !snap.Restorable() {
				t.Fatalf("an old RNG record must not make a clean game unrestorable; census: %+v", snap.Continuations)
			}
			restored, err := snap.RestoreStrict()
			if err != nil {
				t.Fatalf("strict restore: %v", err)
			}
			if restored.rngKey == ([32]byte{}) {
				t.Fatal("restored game has no key")
			}
			if len(restored.rngCounters) != 0 {
				t.Errorf("restored counters = %v, want empty", restored.rngCounters)
			}
			if err := restored.ShuffleLibrary(restored.Seats[0].ID); err != nil {
				t.Fatalf("restored game cannot shuffle: %v", err)
			}
			if got := restored.CaptureSnapshot().RNG.Kind; got != rngKindKeyed {
				t.Errorf("recaptured rng kind = %q, want %q", got, rngKindKeyed)
			}
		})
	}
}

// TestRNGNoneRoundTrips: a lobby game that has drawn nothing records
// "none", and restores without a key, so Start still mints one.
func TestRNGNoneRoundTrips(t *testing.T) {
	g := NewGame()
	if _, err := g.AddPlayer("P1", buildTestDeck("C1")); err != nil {
		t.Fatalf("AddPlayer: %v", err)
	}
	snap, restored := roundTrip(t, g)
	if snap.RNG.Kind != rngKindNone {
		t.Fatalf("lobby rng kind = %q, want %q", snap.RNG.Kind, rngKindNone)
	}
	if restored.rngKey != ([32]byte{}) {
		t.Error("a \"none\" record restored with a key")
	}
	if restored.Turn.Seq != 0 || restored.Turn.Round != 0 {
		t.Errorf("current lobby turn was mistaken for a legacy active turn: %+v", restored.Turn)
	}
}

// TestCensusCountsEveryContinuationKind walks each closure-bearing
// slot and proves the census notices it. This is the test that keeps
// "we'll roll back to a clean boundary" honest: if a future change
// adds a continuation the census does not count, a snapshot holding
// it would wrongly pass as a restore point.
func TestCensusCountsEveryContinuationKind(t *testing.T) {
	noop := func(g *Game, item *StackItem) error { return nil }

	cases := []struct {
		name   string
		set    func(g *Game)
		expect func(c ContinuationCensus) int
	}{
		{
			name: "stack item effect",
			set: func(g *Game) {
				g.StackMeta = map[uuid.UUID]*StackItem{
					{}: {ID: uuid.New(), Kind: StackItemActivated, Label: "ability", Effect: noop},
				}
			},
			expect: func(c ContinuationCensus) int { return c.IntrinsicAbilityCards },
		},
		{
			name: "pending trigger effect",
			set: func(g *Game) {
				g.PendingTriggers = []*StackItem{
					{ID: uuid.New(), Kind: StackItemTriggered, Label: "trigger", Effect: noop},
				}
			},
			expect: func(c ContinuationCensus) int { return c.IntrinsicAbilityCards },
		},
		{
			// ADR 0041 P9 (#1497): the census fold. An ability's clause
			// with no catalog ref to rebuild it from is counted once;
			// StackTargetSpecs is retired, and since tier 4-final so is
			// StackEffects — the item is counted in IntrinsicAbilityCards.
			name: "ability target spec with no catalog ref",
			set: func(g *Game) {
				g.StackMeta = map[uuid.UUID]*StackItem{
					{}: {ID: uuid.New(), Kind: StackItemActivated, targetSpec: &TargetSpec{}},
				}
			},
			expect: func(c ContinuationCensus) int { return c.IntrinsicAbilityCards },
		},
		{
			// Tier 2 (#1497) retired this counter for every real path:
			// ScheduleDelayedTriggerForEffect refuses a trigger with no
			// body. A hand-built one with nothing to do still counts.
			name: "delayed trigger with no body",
			set: func(g *Game) {
				g.DelayedTriggers = []*DelayedTrigger{
					{ID: uuid.New(), Label: "at end step", At: StepEnd},
				}
			},
			expect: func(c ContinuationCensus) int { return c.DelayedTriggerEffects },
		},
		{
			name: "pending choice resume frame",
			set: func(g *Game) {
				g.PendingChoices = []*PendingChoice{
					{ID: uuid.New(), Kind: PendingChoiceScry, replacementResume: &replacementResumeFrame{}},
				}
			},
			expect: func(c ContinuationCensus) int { return c.ChoiceResumeFrames },
		},
		{
			// #521 changed what this counter means, not whether it
			// exists. It used to fire on "has an instance ability and
			// no oracle ID", which caught every Treasure on every
			// board; it now fires on "has an instance ability the
			// catalog cannot hand back", which is the thing restore
			// would actually lose. The fixture is a card with NO
			// catalog identity of either kind — no oracle ID and no
			// token key — carrying a closure-bearing ability that
			// nothing can look up. That is still a continuation and
			// must still be counted.
			name: "instance ability the catalog cannot re-derive",
			set: func(g *Game) {
				g.Battlefield.PushTop(Card{
					InstanceID:    uuid.New(),
					Name:          "Unregistered Contraption",
					TypeLine:      "Artifact",
					ManaAbilities: []ManaAbilityShape{{TapCost: true, Produced: "{C}"}},
				})
			},
			expect: func(c ContinuationCensus) int { return c.IntrinsicAbilityCards },
		},
		{
			// The other half of the same counter, and the one #521
			// could most easily have made unreachable: an ability
			// stamped onto ONE instance at runtime, on a card that
			// does have an oracle ID. The catalog answers for the
			// key and does not know about this ability, so restore
			// would bring the card back without it — censused.
			name: "instance ability the card's catalog entry does not declare",
			set: func(g *Game) {
				g.Battlefield.PushTop(Card{
					InstanceID: uuid.New(),
					Name:       "Catalogued Card With An Extra Ability",
					TypeLine:   "Artifact",
					OracleID:   "oracle-with-no-abilities",
					ActivatedAbilities: []ActivatedAbilityShape{{
						Label:  "{T}: do something the catalog never heard of",
						Effect: func(*Game, *StackItem) error { return nil },
					}},
				})
			},
			expect: func(c ContinuationCensus) int { return c.IntrinsicAbilityCards },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newRestorableGame(t)
			if !g.CaptureSnapshot().Restorable() {
				t.Fatal("setup: baseline game is already not a restore point")
			}
			g.WithWriteLock(func() { tc.set(g) })

			snap := g.CaptureSnapshot()
			if n := tc.expect(snap.Continuations); n != 1 {
				t.Errorf("census counted %d, want 1; census = %+v", n, snap.Continuations)
			}
			if snap.Restorable() {
				t.Error("snapshot with a live continuation must not be a restore point")
			}
			if len(snap.Continuations.Labels) == 0 {
				t.Error("census gave the operator no label to act on")
			}
			if _, err := snap.RestoreStrict(); !errors.Is(err, ErrSnapshotNotRestorable) {
				t.Errorf("RestoreStrict error = %v, want ErrSnapshotNotRestorable", err)
			}
			// The lenient path still works — a diagnostic tool wants
			// the game even when a production restore would refuse.
			if _, err := snap.Restore(); err != nil {
				t.Errorf("lenient Restore refused a censused snapshot: %v", err)
			}
		})
	}
}

// TestSpellTargetSpecIsRederived proves the half of the closure
// problem that DOES have an answer. A spell's target clause was
// looked up from the catalog by oracle ID when it was cast, so the
// new binary can look it up again — no census entry, and the restored
// item gets its spec back.
func TestSpellTargetSpecIsRederived(t *testing.T) {
	spec := &TargetSpec{Mode: "creature"}
	prev := CatalogTargetSpec
	CatalogTargetSpec = func(oracleID string) *TargetSpec {
		if oracleID == "oracle-bolt" {
			return spec
		}
		return nil
	}
	t.Cleanup(func() { CatalogTargetSpec = prev })

	g := newRestorableGame(t)
	spellID := uuid.New()
	g.WithWriteLock(func() {
		g.Stack.PushTop(Card{
			InstanceID: spellID,
			Name:       "Lightning Bolt",
			OracleID:   "oracle-bolt",
			TypeLine:   "Instant",
			Owner:      g.Seats[0].ID,
			Controller: g.Seats[0].ID,
		})
		g.StackMeta = map[uuid.UUID]*StackItem{spellID: {
			ID:           spellID,
			Kind:         StackItemSpell,
			Controller:   g.Seats[0].ID,
			SourceCardID: spellID,
			Label:        "Lightning Bolt",
			targetSpec:   spec,
		}}
	})

	snap := g.CaptureSnapshot()
	if !snap.Continuations.Empty() {
		t.Errorf("a spell's catalog-owned target spec was censused: %+v", snap.Continuations)
	}
	if !snap.Restorable() {
		t.Fatalf("spell on the stack should still be a restore point: %+v", snap.Continuations)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	if got := restored.StackMeta[spellID].targetSpec; got == nil {
		t.Error("restore did not re-derive the spell's target spec from the catalog")
	} else if got.Mode != "creature" {
		t.Errorf("re-derived spec = %+v, want Mode=creature", got)
	}
}

// TestTokenCopyAbilitiesAreRederived covers CR 707.2: a token COPY
// carries the copied card's oracle ID, so its ability closures come
// back from the catalog and it does not block a restore — unlike a
// true token (Treasure, Food), which has no printing to look up.
func TestTokenCopyAbilitiesAreRederived(t *testing.T) {
	prev := CatalogActivatedAbilities
	CatalogActivatedAbilities = func(oracleID string) []ActivatedAbilityShape {
		if oracleID != "oracle-copied" {
			return nil
		}
		return []ActivatedAbilityShape{{
			Label:  "{T}: draw a card",
			Effect: func(*Game, *StackItem) error { return nil },
		}}
	}
	t.Cleanup(func() { CatalogActivatedAbilities = prev })

	g := newRestorableGame(t)
	tokenID := uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(Card{
			InstanceID: tokenID,
			Name:       "Copied Creature",
			OracleID:   "oracle-copied",
			TypeLine:   "Token Creature — Test",
			Owner:      g.Seats[0].ID,
			Controller: g.Seats[0].ID,
			ActivatedAbilities: []ActivatedAbilityShape{{
				Label:  "{T}: draw a card",
				Effect: func(*Game, *StackItem) error { return nil },
			}},
		})
	})

	snap := g.CaptureSnapshot()
	if snap.Continuations.IntrinsicAbilityCards != 0 {
		t.Errorf("token copy with an oracle id was censused: %+v", snap.Continuations)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	c := findCardInZone(restored.Battlefield, tokenID)
	if c == nil {
		t.Fatal("restored battlefield lost the token copy")
	}
	if len(c.ActivatedAbilities) != 1 {
		t.Fatalf("token copy has %d activated abilities, want 1", len(c.ActivatedAbilities))
	}
	if c.ActivatedAbilities[0].Effect == nil {
		t.Error("re-derived ability has no effect closure")
	}
}

// TestSchemaSkewIsRefusedNotGuessed is the version-skew policy in
// test form. A file from a newer server, or one older than any
// migration we still carry, is refused — never partially applied.
func TestSchemaSkewIsRefusedNotGuessed(t *testing.T) {
	g := newRestorableGame(t)
	snap := g.CaptureSnapshot()

	t.Run("too new", func(t *testing.T) {
		s := *snap
		s.Schema = SnapshotSchemaVersion + 1
		if _, err := s.Restore(); !errors.Is(err, ErrSchemaTooNew) {
			t.Errorf("err = %v, want ErrSchemaTooNew", err)
		}
		if _, err := s.RestoreStrict(); !errors.Is(err, ErrSchemaTooNew) {
			t.Errorf("strict err = %v, want ErrSchemaTooNew", err)
		}
	})
	t.Run("too old", func(t *testing.T) {
		s := *snap
		s.Schema = minRestorableSchema - 1
		if _, err := s.Restore(); !errors.Is(err, ErrSchemaUnsupported) {
			t.Errorf("err = %v, want ErrSchemaUnsupported", err)
		}
	})
	t.Run("current", func(t *testing.T) {
		if snap.Schema != SnapshotSchemaVersion {
			t.Fatalf("capture stamped schema %d, want %d", snap.Schema, SnapshotSchemaVersion)
		}
		if _, err := snap.Restore(); err != nil {
			t.Errorf("current schema refused: %v", err)
		}
	})
}

// TestSnapshotIsByteStable proves two captures of one unchanged game
// serialise identically. Map iteration order is unspecified in Go, so
// without the sorts in captureSnapshotLocked a restore point would
// churn on disk and be undiffable.
func TestSnapshotIsByteStable(t *testing.T) {
	g := newRestorableGame(t)
	enrich(t, g)

	first := mustJSON(t, zeroTakenAt(g.CaptureSnapshot()))
	for i := 0; i < 20; i++ {
		if got := mustJSON(t, zeroTakenAt(g.CaptureSnapshot())); got != first {
			t.Fatalf("capture %d differs from the first:\n%s\n%s", i, first, got)
		}
	}
}

// TestSnapshotDoesNotAliasTheLiveGame is the clone.go lesson applied
// to the snapshot: mutating the game after a capture must not reach
// the captured copy.
func TestSnapshotDoesNotAliasTheLiveGame(t *testing.T) {
	g := newRestorableGame(t)
	enrich(t, g)
	snap := g.CaptureSnapshot()

	before := mustJSON(t, zeroTakenAt(snap))

	g.WithWriteLock(func() {
		g.Seats[0].Life = 1
		g.Seats[0].ManaPool = nil
		g.Seats[0].Counters["experience"] = 99
		g.Battlefield.Cards[0].Counters["+1/+1"] = 99
		g.Battlefield.Cards[0].KnownBy = nil
		g.Promises = nil
		g.Vote = nil
		g.Events = nil
		g.lastKnownBattlefield = nil
		g.StackMeta = nil
	})

	if after := mustJSON(t, zeroTakenAt(snap)); after != before {
		t.Error("post-capture mutation leaked into the snapshot (aliased state)")
	}
}

func zeroTakenAt(s *GameSnapshot) *GameSnapshot {
	s.TakenAt = time.Time{}
	return s
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}
