package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// until_leaves_purpose_test.go — #9449: every catalog card that exiles a
// target "until this <permanent> leaves the battlefield" declares
// ExilesUntilLeaves on the row that exiles, and nothing else does. The older
// wording, a leaves trigger that returns the card (Oblivion Ring), is no such
// clause: its exile happens whether or not the source is still there.

// untilLeavesLeftOut is a card that prints such a clause and declares none,
// by reason.
var untilLeavesLeftOut = map[string]string{
	// The exile is a reflexive trigger, "when you do", which has no row.
	"14f36157-f55f-495d-9ffe-f38135a59750": "Shire Shirriff",
	"5e166b42-252e-4f34-9610-dcddc04a62ff": "Auron, Venerated Guardian",
}

// untilLeavesClause is a sentence that exiles a target until its own source
// leaves the battlefield.
var untilLeavesClause = regexp.MustCompile(`(?i)\bexile [^.\n]*?\btargets?\b[^.\n]*? until ([^.\n]*?) leaves the battlefield`)

// untilLeavesPrinted is each such clause of a face's text. An "until"
// about another object (Calix, Destiny's Hand) is none.
func untilLeavesPrinted(text, name string) []string {
	short, _, _ := strings.Cut(name, ",")
	var out []string
	for _, m := range untilLeavesClause.FindAllStringSubmatch(text, -1) {
		until := m[1]
		if strings.HasPrefix(strings.ToLower(until), "this ") || until == name || until == short {
			out = append(out, m[0])
		}
	}
	return out
}

// untilLeavesDeclarations is each slot of spec that declares
// ExilesUntilLeaves.
func untilLeavesDeclarations(spec effects.Spec) []string {
	var out []string
	add := func(slot string, p game.Purpose) {
		if p.ExilesUntilLeaves {
			out = append(out, slot)
		}
	}
	modes := func(slot string, m *game.ModeSpec) {
		if m != nil {
			for _, o := range m.Options {
				add(slot, o.Purpose)
			}
		}
	}
	add("card", spec.Purpose)
	modes("card mode", spec.Modes)
	for _, a := range spec.Activated {
		add("activated", a.Purpose)
		modes("activated mode", a.Modes)
	}
	for _, tr := range spec.Triggered {
		add("triggered", tr.Purpose)
		modes("triggered mode", tr.Modes)
	}
	for _, gr := range spec.Grants {
		for _, a := range gr.Activated {
			add("activated (granted)", a.Purpose)
		}
		for _, tr := range gr.Triggered {
			add("triggered (granted)", tr.Purpose)
		}
	}
	return out
}

func TestUntilExilesDeclareIt(t *testing.T) {
	fx := loadOracleFixture(t)
	stale := map[string]bool{}
	for id := range untilLeavesLeftOut {
		stale[id] = true
	}
	declared := 0
	for _, spec := range effects.All() {
		card, printed := fx[strings.Split(spec.OracleID, "#")[0]]
		if !printed {
			continue
		}
		clauses := untilLeavesPrinted(bounceFaceText(card, spec), spec.Name)
		got := untilLeavesDeclarations(spec)
		if _, left := untilLeavesLeftOut[spec.OracleID]; left && len(clauses) > 0 && len(got) == 0 {
			delete(stale, spec.OracleID)
			continue
		}
		for _, slot := range got {
			declared++
			if !strings.HasPrefix(slot, "triggered") && !strings.HasPrefix(slot, "activated") {
				t.Errorf("%s (%s) declares ExilesUntilLeaves on its %s; it belongs on the row that exiles", spec.Name, spec.OracleID, slot)
			}
		}
		switch {
		case len(got) > 0 && len(clauses) == 0:
			t.Errorf("%s (%s) declares ExilesUntilLeaves (%s) and prints no exile of a target until it leaves the battlefield",
				spec.Name, spec.OracleID, strings.Join(got, ", "))
		case len(got) == 0 && len(clauses) > 0:
			t.Errorf("%s (%s) prints %q: declare Purpose.ExilesUntilLeaves on the row that exiles, or list it with the reason",
				spec.Name, spec.OracleID, strings.Join(clauses, " | "))
		}
	}
	for id := range stale {
		t.Errorf("%s (%s) is left out and either prints no such exile or declares the flag: the entry is stale", untilLeavesLeftOut[id], id)
	}
	if declared < 60 {
		t.Errorf("only %d rows declare ExilesUntilLeaves; the fixture has stopped loading", declared)
	}
}

// The clause reader keeps to what the flag means.
func TestUntilLeavesPrinted(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       int
	}{
		{"Banisher Priest", "When this creature enters, exile target creature an opponent controls until this creature leaves the battlefield.", 1},
		{"Grasp of Fate", "When this enchantment enters, for each opponent, exile up to one target nonland permanent that player controls until this enchantment leaves the battlefield.", 1},
		{"Hostage Taker", "exile another target creature or artifact until Hostage Taker leaves the battlefield.", 1},
		{"Lagrella, the Magpie", "exile any number of other target creatures controlled by different players until Lagrella leaves the battlefield.", 1},
		{"Oblivion Ring", "When this enchantment enters, exile another target nonland permanent.\nWhen this enchantment leaves the battlefield, return the exiled card to the battlefield under its owner's control.", 0},
		{"Calix, Destiny's Hand", "Exile target creature or enchantment you don't control until target enchantment you control leaves the battlefield.", 0},
	} {
		if got := untilLeavesPrinted(tc.text, tc.name); len(got) != tc.want {
			t.Errorf("%s reads as %q, want %d", tc.name, got, tc.want)
		}
	}
}
