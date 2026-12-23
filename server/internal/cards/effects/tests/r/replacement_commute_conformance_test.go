package testsr

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// replacement_commute_conformance_test.go — #7549. A replacement that
// declares ReplacementEffect.Commutes lets the engine skip the CR 616
// ordering prompt when every applicable effect declares the same one
// (game/replacement_commute.go). That is only sound if its Replace does
// exactly what the declaration says. This test runs the Replace of every
// declaration in the catalog against a probe event, twice with different
// starting numbers, and fails on any other change to the event or to the
// game.

// commuteProbe runs one Replace on a fresh event and reports the event
// before and after, and whether the game's snapshot changed.
func commuteProbe(t *testing.T, spec effects.Spec, slot int, ev game.ReplacementEvent) (before, after game.ReplacementEvent, gameChanged bool) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	src := effectstest.SeedPermanentWithOracle(g, me.ID, spec.Name, "Artifact Creature", spec.OracleID)
	srcCard, ok := effectstest.BattlefieldCard(g, src)
	if !ok {
		t.Fatalf("%s: source not seeded", spec.Name)
	}
	snap := func() string {
		s := g.CaptureSnapshot()
		s.TakenAt = time.Time{}
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatalf("snapshot: %v", err)
		}
		return string(b)
	}
	was := snap()
	before = ev
	after = ev
	if err := spec.Replacements[slot].Replace(&after, g, &srcCard); err != nil {
		t.Fatalf("%s slot %d: Replace: %v", spec.Name, slot, err)
	}
	return before, after, snap() != was
}

func TestDeclaredCommutingReplacementsDoOnlyThat(t *testing.T) {
	declared := map[game.ReplacementCommute]int{}
	for _, spec := range effects.All() {
		for slot, rep := range spec.Replacements {
			if rep.Commutes == game.CommuteNone {
				continue
			}
			declared[rep.Commutes]++
			if rep.SelfReplacement || rep.Optional || rep.CopySelector != nil || rep.EntryController != nil {
				t.Errorf("%s slot %d (%q): declares Commutes and asks a question or is a self-replacement", spec.Name, slot, rep.Label)
			}
			checkCommuteDeclaration(t, spec, slot, rep)
		}
	}
	t.Logf("declarations by family: %v", declared)
	// The families the issue's audit met, so the test is not vacuous.
	for c, min := range map[game.ReplacementCommute]int{
		game.CommuteEntersTapped:    10,
		game.CommuteToExile:         10,
		game.CommuteCounterAdd:      10,
		game.CommuteCounterMultiply: 8,
		game.CommuteDamageAdd:       8,
		game.CommuteDamageMultiply:  10,
	} {
		if declared[c] < min {
			t.Errorf("family %d: %d declarations, want at least %d", c, declared[c], min)
		}
	}
}

func checkCommuteDeclaration(t *testing.T, spec effects.Spec, slot int, rep game.ReplacementEffect) {
	t.Helper()
	moving := uuid.New()
	other := uuid.New()
	name := spec.Name
	switch rep.Commutes {
	case game.CommuteEntersTapped:
		ev := game.ReplacementEvent{Kind: game.RepEventMove, CardID: moving, OldZone: game.ZoneHand, NewZone: game.ZoneBattlefield, NewZoneOwner: other}
		before, after, changed := commuteProbe(t, spec, slot, ev)
		before.EntersTapped = true
		if changed || !reflect.DeepEqual(before, after) {
			t.Errorf("%s slot %d (%q): CommuteEntersTapped did more than set EntersTapped (game changed %v)\n got %+v", name, slot, rep.Label, changed, after)
		}
	case game.CommuteToExile:
		ev := game.ReplacementEvent{Kind: game.RepEventMove, CardID: moving, OldZone: game.ZoneBattlefield, NewZone: game.ZoneGraveyard, NewZoneOwner: other}
		before, after, changed := commuteProbe(t, spec, slot, ev)
		before.NewZone = game.ZoneExile
		before.NewZoneOwner = uuid.Nil
		if changed || !reflect.DeepEqual(before, after) {
			t.Errorf("%s slot %d (%q): CommuteToExile did more than make the destination exile (game changed %v)\n got %+v", name, slot, rep.Label, changed, after)
		}
	case game.CommuteCounterAdd, game.CommuteCounterMultiply:
		var step []int
		for _, start := range []int{1, 3} {
			ev := game.ReplacementEvent{Kind: game.RepEventCounter, CounterTarget: moving, CounterName: game.CounterPlusOne, CounterDelta: start}
			before, after, changed := commuteProbe(t, spec, slot, ev)
			got := after.CounterDelta
			before.CounterDelta = got
			if changed || !reflect.DeepEqual(before, after) {
				t.Errorf("%s slot %d (%q): did more than change CounterDelta (game changed %v)", name, slot, rep.Label, changed)
			}
			if rep.Commutes == game.CommuteCounterAdd {
				step = append(step, got-start)
			} else if got%start != 0 {
				step = append(step, -1)
			} else {
				step = append(step, got/start)
			}
		}
		if step[0] != step[1] || (rep.Commutes == game.CommuteCounterAdd && step[0] < 1) || (rep.Commutes == game.CommuteCounterMultiply && step[0] < 2) {
			t.Errorf("%s slot %d (%q): family %d, steps %v from 1 and 3: not one fixed amount", name, slot, rep.Label, rep.Commutes, step)
		}
	case game.CommuteDamageAdd, game.CommuteDamageMultiply:
		var step []int
		for _, start := range []int{1, 3} {
			ev := game.ReplacementEvent{Kind: game.RepEventDamage, DamageSource: moving, DamageTarget: other, DamageAmount: start}
			before, after, changed := commuteProbe(t, spec, slot, ev)
			got := after.DamageAmount
			before.DamageAmount = got
			if changed || !reflect.DeepEqual(before, after) {
				t.Errorf("%s slot %d (%q): did more than change DamageAmount (game changed %v)", name, slot, rep.Label, changed)
			}
			if rep.Commutes == game.CommuteDamageAdd {
				step = append(step, got-start)
			} else if got%start != 0 {
				step = append(step, -1)
			} else {
				step = append(step, got/start)
			}
		}
		if step[0] != step[1] || (rep.Commutes == game.CommuteDamageAdd && step[0] < 1) || (rep.Commutes == game.CommuteDamageMultiply && step[0] < 2) {
			t.Errorf("%s slot %d (%q): family %d, steps %v from 1 and 3: not one fixed amount", name, slot, rep.Label, rep.Commutes, step)
		}
	default:
		t.Errorf("%s slot %d (%q): unknown family %d", name, slot, rep.Label, rep.Commutes)
	}
}

// Named cards from the issue: each declares its family, and the pairs
// the audit met do not.
func TestCommutingReplacementsOfTheIssueAreDeclared(t *testing.T) {
	want := map[string]game.ReplacementCommute{
		"Authority of the Consuls":     game.CommuteEntersTapped,
		"Blind Obedience":              game.CommuteEntersTapped,
		"Thalia, Heretic Cathar":       game.CommuteEntersTapped,
		"Imposing Sovereign":           game.CommuteEntersTapped,
		"Kismet":                       game.CommuteEntersTapped,
		"Urabrask the Hidden":          game.CommuteEntersTapped,
		"Rest in Peace":                game.CommuteToExile,
		"Leyline of the Void":          game.CommuteToExile,
		"Hardened Scales":              game.CommuteCounterAdd,
		"Benevolent Hydra":             game.CommuteCounterAdd,
		"Ozolith, the Shattered Spire": game.CommuteCounterAdd,
		"Branching Evolution":          game.CommuteCounterMultiply,
		"Furnace of Rath":              game.CommuteDamageMultiply,
		"Dictate of the Twin Gods":     game.CommuteDamageMultiply,
		"Gisela, Blade of Goldnight":   game.CommuteDamageMultiply,
		"Fiery Emancipation":           game.CommuteDamageMultiply,
		"Torbran, Thane of Red Fell":   game.CommuteDamageAdd,
	}
	byName := map[string]effects.Spec{}
	for _, s := range effects.All() {
		byName[s.Name] = s
	}
	for name, fam := range want {
		s, ok := byName[name]
		if !ok {
			t.Errorf("%s: not in the catalog", name)
			continue
		}
		found := false
		for _, r := range s.Replacements {
			if r.Commutes == fam {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no replacement declares family %d", name, fam)
		}
	}
	// Dauthi Voidwalker's exile puts a void counter on the card, and
	// The Darkness Crystal gains life: their order beside Rest in Peace
	// shows, so neither declares.
	for _, name := range []string{"Dauthi Voidwalker", "The Darkness Crystal", "Kalitas, Traitor of Ghet"} {
		for _, r := range byName[name].Replacements {
			if r.Commutes != game.CommuteNone {
				t.Errorf("%s (%q) declares family %d, but its Replace does more", name, r.Label, r.Commutes)
			}
		}
	}
}
