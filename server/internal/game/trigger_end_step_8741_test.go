package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_end_step_8741_test.go — #8741: the reads of the end-step steps:
// an untap of every permanent with a counter, a token for each nontoken
// creature that died, a manifest, and counters for the life gained.

// push8741 puts a 2/2 of p's on the battlefield.
func (f condFixture) push8741(p *Player, counter string, tapped bool) uuid.UUID {
	id := uuid.New()
	c := Card{InstanceID: id, Name: "Probe", TypeLine: "Creature — Test", Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID, Tapped: tapped}
	if counter != "" {
		c.Counters = map[string]int{counter: 1}
	}
	f.g.Battlefield.PushTop(c)
	return id
}

func (f condFixture) targeting(t *testing.T, s FootprintStep, ids ...uuid.UUID) triggerAccess {
	t.Helper()
	it := f.item()
	a := newTriggerAccess(it.Controller)
	a.source = it.SourceCardID
	for _, id := range ids {
		a.reads[id] = true
	}
	if !f.g.addFootprintStepLocked(&a, it, s, ids) {
		t.Fatalf("the check refused %+v", s)
	}
	f.g.markRulesLocked(&a)
	a.steps = []FootprintStep{s}
	return a
}

func TestUntapCounteredReadsItsSetAndWritesTheTappedOnes(t *testing.T) {
	f := newCondFixture(t)
	tapped := f.push8741(f.me, "flood", true)
	upright := f.push8741(f.me, "flood", false)
	bare := f.push8741(f.me, "", true)
	theirs := f.push8741(f.opp, "flood", true)
	untap := f.targeting(t, FootprintStep{Kind: FootprintUntapCounteredYouControl})
	for _, c := range []struct {
		name          string
		id            uuid.UUID
		reads, writes bool
	}{
		{"tapped with a counter", tapped, true, true},
		{"untapped with a counter", upright, true, false},
		{"tapped with none", bare, false, false},
		{"an opponent's", theirs, false, false},
	} {
		if untap.reads[c.id] != c.reads || untap.writes[c.id] != c.writes {
			t.Errorf("%s: reads %v, writes %v, want %v and %v", c.name, untap.reads[c.id], untap.writes[c.id], c.reads, c.writes)
		}
	}
	counter := FootprintStep{Kind: FootprintCounterOnTargets, N: 1, Counter: CounterPlusOne}
	untapped := FootprintStep{Kind: FootprintCreateToken, N: 1, TokenTypeLine: "Token Artifact — Treasure", TokenNonland: true, TokenUntapped: true}
	mayBeTapped := untapped
	mayBeTapped.TokenUntapped = false
	for _, c := range []struct {
		name string
		with triggerAccess
		want TriggerOrderReason
	}{
		{"a counter on another of mine", f.targeting(t, counter, bare), TriggerOrderReasonReactor},
		{"a counter on an opponent's", f.targeting(t, counter, theirs), ""},
		{"a tap of the untapped one", f.targeting(t, FootprintStep{Kind: FootprintTapTargets}, upright), TriggerOrderReasonObjectTie},
		{"a tap of the one with none", f.targeting(t, FootprintStep{Kind: FootprintTapTargets}, bare), ""},
		{"an untapped token", f.targeting(t, untapped), ""},
		{"a token that may be tapped", f.targeting(t, mayBeTapped), TriggerOrderReasonReactor},
		{"a draw", f.targeting(t, drawOne), ""},
	} {
		if r := f.conflict(untap, c.with); r != c.want {
			t.Errorf("beside %s: %q, want %q", c.name, r, c.want)
		}
	}
}

// Two untaps of one permanent untap it once either way (CR 701.26b).
func TestTwoUntapsOfOnePermanentCommute(t *testing.T) {
	f := newCondFixture(t)
	land := uuid.New()
	f.g.Battlefield.PushTop(Card{InstanceID: land, Name: "Forest", TypeLine: "Basic Land — Forest", Tapped: true,
		Counters: map[string]int{"flood": 1}, Owner: f.me.ID, Controller: f.me.ID})
	lands := f.targeting(t, FootprintStep{Kind: FootprintUntapLandsYouControl})
	countered := f.targeting(t, FootprintStep{Kind: FootprintUntapCounteredYouControl})
	if !lands.writes[land] || !countered.writes[land] {
		t.Fatal("one of the two untaps doesn't write the land: this test proves nothing")
	}
	if r := f.conflict(lands, countered); r != "" {
		t.Errorf("two untaps of one land: %q, want none", r)
	}
	if r := f.conflict(countered, f.targeting(t, FootprintStep{Kind: FootprintTapTargets}, land)); r != TriggerOrderReasonObjectTie {
		t.Errorf("an untap and a tap of one land: %q, want %q", r, TriggerOrderReasonObjectTie)
	}
	both := countered
	both.steps = append([]FootprintStep{drawOne}, countered.steps...)
	if untapsOnly(&both) {
		t.Error("an item that also draws was read as only untapping")
	}
}

func TestACountOfTheDeadReadsWhatLeaves(t *testing.T) {
	for _, died := range []int{0, 2} {
		f := newCondFixture(t)
		f.g.TurnTally.NontokenCreaturesDied = died
		theirs := f.push8741(f.opp, "", false)
		count := f.targeting(t, FootprintStep{Kind: FootprintCreateToken, AmountFromNontokenDeaths: true,
			TokenTypeLine: "Token Artifact — Treasure", TokenNonland: true, TokenUntapped: true})
		if got := count.emits[EventTokenCreated]; got != (died > 0) {
			t.Errorf("%d died: creates a token %v", died, got)
		}
		if r := f.conflict(count, f.targeting(t, FootprintStep{Kind: FootprintDestroyTargets}, theirs)); r != TriggerOrderReasonReactor {
			t.Errorf("%d died, beside a destroy: %q, want %q", died, r, TriggerOrderReasonReactor)
		}
		if r := f.conflict(count, f.targeting(t, drawOne)); r != "" {
			t.Errorf("%d died, beside a draw: %q, want none", died, r)
		}
		if r := f.conflict(count, f.targeting(t, FootprintStep{Kind: FootprintManifest, N: 1})); r != "" {
			t.Errorf("%d died, beside a manifest: %q, want none", died, r)
		}
	}
}

func TestAManifestTouchesTheLibraryAndEntersAFaceDownCreature(t *testing.T) {
	f := newCondFixture(t)
	manifest := f.targeting(t, FootprintStep{Kind: FootprintManifest, N: 1})
	if r := f.conflict(manifest, f.targeting(t, drawOne)); r != TriggerOrderReasonLibrary {
		t.Errorf("beside a draw: %q, want %q", r, TriggerOrderReasonLibrary)
	}
	if r := f.conflict(manifest, f.targeting(t, FootprintStep{Kind: FootprintCounterOnEachCreature, N: 1, Counter: CounterPlusOne})); r != TriggerOrderReasonReactor {
		t.Errorf("beside a counter on each creature: %q, want %q", r, TriggerOrderReasonReactor)
	}
	if r := f.conflict(manifest, f.targeting(t, FootprintStep{Kind: FootprintUntapLandsYouControl})); r != "" {
		t.Errorf("beside an untap of lands: %q, want none", r)
	}
	if !footprintReveals(manifest.steps) || footprintDecides(manifest.steps) {
		t.Error("a manifest shows its controller a card and decides nothing")
	}
}

func TestCountersForLifeGainedReadTheGains(t *testing.T) {
	for _, gained := range []int{0, 3} {
		f := newCondFixture(t)
		f.g.TurnTally.Players = map[uuid.UUID]PlayerTurnTally{f.me.ID: {LifeGained: gained}}
		mine := f.push8741(f.me, "", false)
		step := FootprintStep{Kind: FootprintCounterOnTargets, Counter: CounterPlusOne, AmountFromLifeGained: true}
		a := f.targeting(t, step, mine)
		if a.writes[mine] != (gained > 0) {
			t.Errorf("%d gained: writes the target %v", gained, a.writes[mine])
		}
		if r := f.conflict(a, f.targeting(t, gainOne)); r != TriggerOrderReasonCondition {
			t.Errorf("%d gained, beside a gain: %q, want %q", gained, r, TriggerOrderReasonCondition)
		}
		if r := f.conflict(a, f.targeting(t, drawOne)); r != "" {
			t.Errorf("%d gained, beside a draw: %q, want none", gained, r)
		}
	}
}
