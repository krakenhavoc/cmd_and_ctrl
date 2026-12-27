package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
)

func TestParseStrength(t *testing.T) {
	o, err := parseStrength([]string{"--tables", "synthetic", "--seeds", "4"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.tables) != 1 || o.seeds != 4 || o.baseline.Contestant() != botarena.PinnedContestant {
		t.Errorf("parsed %+v", o)
	}
	if needsDump(o.tables) {
		t.Error("the synthetic table needs no dump")
	}
	o, err = parseStrength([]string{"--tables", "a,b,c,d;e,f,g,h", "--baseline", "heuristic-baseline"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.tables) != 2 || o.tables[1][3] != "h" || o.baseline.Variant != botarena.VariantBaseline {
		t.Errorf("parsed %+v", o)
	}
	if o.failElo != 0 {
		t.Errorf("--fail-elo defaults to %v, want 0", o.failElo)
	}
	if o, err = parseStrength([]string{"--fail-elo", "100"}, io.Discard); err != nil || o.failElo != 100 {
		t.Errorf("--fail-elo 100: %v, %v", o.failElo, err)
	}
	if !needsDump(o.tables) || !needsDump(botarena.DefaultStrengthTables) {
		t.Error("curated decks need a dump")
	}
	// The wide tables run apart from the curated ones, or after them;
	// the curated tables keep their order, so old numbers compare.
	if o, err = parseStrength([]string{"--tables", "wide"}, io.Discard); err != nil || len(o.tables) != len(botarena.WideStrengthTables) || !needsDump(o.tables) {
		t.Errorf("--tables wide: %v, %v", o.tables, err)
	}
	// The precon tables run on their own; "all" stays curated then wide.
	if o, err = parseStrength([]string{"--tables", "precon"}, io.Discard); err != nil || len(o.tables) != len(botarena.PreconStrengthTables) || !needsDump(o.tables) {
		t.Errorf("--tables precon: %v, %v", o.tables, err)
	}
	if o, err = parseStrength([]string{"--tables", "all"}, io.Discard); err != nil || len(o.tables) != len(botarena.DefaultStrengthTables)+len(botarena.WideStrengthTables) {
		t.Errorf("--tables all: %v, %v", o.tables, err)
	} else if strings.Join(o.tables[0], ",") != strings.Join(botarena.DefaultStrengthTables[0], ",") || strings.Join(o.tables[3], ",") != strings.Join(botarena.WideStrengthTables[0], ",") {
		t.Errorf("--tables all is not curated then wide: %v", o.tables)
	}
	// #6642: --current seats another heuristic arena contestant.
	if o, err = parseStrength([]string{"--current", "heuristic-lookahead", "--baseline", "heuristic"}, io.Discard); err != nil || o.current.Variant != botarena.VariantLookahead {
		t.Errorf("--current heuristic-lookahead: %+v, %v", o.current, err)
	}
	for _, bad := range [][]string{{"--seeds", "0"}, {"--current", "assisted"}, {"--current", "nope"}, {"--baseline", "assisted"}, {"--baseline", "nope"}, {"--no-games", "--no-suite"}, {"--fail-elo", "-5"}} {
		if _, err := parseStrength(bad, io.Discard); err == nil {
			t.Errorf("%v parsed", bad)
		}
	}
}

func TestStrengthSuiteReportsByArea(t *testing.T) {
	// The whole strength suite is about 2 GB live, and the default GC
	// lets the heap reach twice that before it collects. Under -race the
	// detector's shadow memory multiplies that: this one test peaked at
	// 11 GB RSS and, beside the rest of CI's `rest` shard, ran the 16 GB
	// runner out of memory (#7426; #7374 moved internal/aiseat/suite out
	// for the same reason). A soft limit near the live size makes the GC
	// collect sooner (5.8 GB RSS, same wall time) and grades exactly the
	// same positions.
	defer debug.SetMemoryLimit(debug.SetMemoryLimit(strengthSuiteMemoryLimit))
	rep, err := strengthSuite(context.Background(), "../../"+defaultStrengthSuiteDir, botarena.SeatSpec{Tier: tiers.Heuristic})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, a := range rep.Areas {
		if a.Area == "other" {
			t.Errorf("%d positions have no area tag", a.N)
		}
		n += a.N
	}
	if n != rep.Current.Labelled || n < 100 {
		t.Errorf("areas cover %d of %d positions", n, rep.Current.Labelled)
	}
	known := 0
	for _, a := range rep.Areas {
		known += a.Known
	}
	for _, m := range rep.Misses {
		if !m.Known {
			t.Errorf("%s is missed but not in known-misses/", m.ID)
		}
	}
	if known != len(rep.Misses) {
		t.Errorf("areas count %d known misses, the report lists %d misses", known, len(rep.Misses))
	}
	md := strengthMarkdown(strengthOutput{Suite: &rep})
	for _, want := range []string{"| area |", "combat", "targeting", "pinned", "known misses"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q", want)
		}
	}
}

// strengthSuiteMemoryLimit is TestStrengthSuiteReportsByArea's soft
// heap limit, 2.5 GiB: a little above the suite's live size, so the GC
// keeps the heap near it rather than doubling it. It is soft: as the
// suite grows past it the GC collects more often, it never fails.
const strengthSuiteMemoryLimit = 5 << 29

// TestStrengthSuiteAsksTheContestant (#9153): the suite half asks the
// contestant --current names, not today's heuristic under its name.
func TestStrengthSuiteAsksTheContestant(t *testing.T) {
	// A position only GraveyardExilePaysPayoffs passes (#8220).
	const pos = "judged-6e67dd6b-2169-s1.json.gz"
	raw, err := os.ReadFile(filepath.Join("../..", defaultStrengthSuiteDir, pos))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, pos), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{
		"heuristic": 1,
		"heuristic-without:GraveyardExilePaysPayoffs": 0,
		"heuristic-baseline":                          0,
	} {
		spec, err := botarena.ParseContestant(name)
		if err != nil {
			t.Fatal(err)
		}
		rep, err := strengthSuite(context.Background(), dir, spec)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if rep.Current.Labelled != 1 || rep.Current.Agree != want {
			t.Errorf("%s passes %d of %d, want %d of 1", name, rep.Current.Agree, rep.Current.Labelled, want)
		}
		if md := strengthMarkdown(strengthOutput{Suite: &rep}); !strings.Contains(md, "**current** ("+name+")") {
			t.Errorf("%s: the report does not name it:\n%s", name, md)
		}
	}
	// The pin answers as the report's own pinned column does.
	pin, err := strengthSuite(context.Background(), dir, botarena.SeatSpec{Tier: tiers.Heuristic, Variant: botarena.VariantPinned})
	if err != nil {
		t.Fatal(err)
	}
	if pin.Current.Agree != pin.Baseline.Agree {
		t.Errorf("heuristic-pinned passes %d, the pinned column %d", pin.Current.Agree, pin.Baseline.Agree)
	}
	for _, spec := range []botarena.SeatSpec{
		{},
		{Tier: tiers.Random},
		{Tier: tiers.Assisted},
		{Tier: tiers.Heuristic, Variant: "nosuch"},
		{Tier: tiers.Heuristic, Variant: "without:NoSuchSwitch"},
	} {
		if _, err := strengthSuite(context.Background(), dir, spec); err == nil {
			t.Errorf("%q ran the suite, want an error", spec.Contestant())
		}
	}
}
