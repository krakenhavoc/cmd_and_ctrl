package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// bounce_purpose_test.go — #9477: every catalog card that prints "return
// target … to its owner's hand" at a permanent an opponent may control
// declares RemovesByBounce where that clause is: on the spell, its mode, the
// activated or triggered row, or the row of an ability the card grants. Or it
// is listed here with the reason it does not. Without the flag the bot prices
// the return as destroying the permanent.
//
// A tuck, a return of the caster's own permanent, of a card in a graveyard or
// of a spell alone, and a return with no target match no clause.

// bounceLeftOut is a card that prints such a clause and declares no bounce,
// by reason.
var bounceLeftOut = map[string]string{
	// The target is a player, or the creature whose blockers go: a sweep
	// that picks no permanent to return.
	"c52cfb41-18f3-4e73-b5e7-d75baf74e578": "River's Rebuke",
	"a40bebe3-6f00-4754-9f70-351055e3b524": "Trial",
}

// bounceClause is a sentence that returns a target to its owner's hand.
var bounceClause = regexp.MustCompile(`(?i)\breturns? ([^.\n]*?\btarget\b[^.\n]*?) to (?:its|their) owners?['’]s? hands?`)

// notOpposingPermanent is a target that is no permanent an opponent may
// control: one of the caster's own, a card in a graveyard, or only a spell.
var notOpposingPermanent = regexp.MustCompile(`(?i)\byou (?:control|own)\b|\bcards? (?:from|in|exiled)\b|^target (?:\w+ )?spell$`)

// bouncesPrinted is each clause of a face's text that returns a target
// permanent an opponent may control to its owner's hand.
func bouncesPrinted(text string) []string {
	var out []string
	for _, m := range bounceClause.FindAllStringSubmatchIndex(text, -1) {
		if !notOpposingPermanent.MatchString(text[m[2]:m[3]]) {
			out = append(out, text[m[0]:m[1]])
		}
	}
	return out
}

// bounceDeclarations is each slot of spec that declares RemovesByBounce.
func bounceDeclarations(spec effects.Spec) []string {
	var out []string
	add := func(slot string, p game.Purpose) {
		if p.RemovesByBounce {
			out = append(out, slot)
		}
	}
	modes := func(slot string, m *game.ModeSpec) {
		if m == nil {
			return
		}
		for _, o := range m.Options {
			add(slot, o.Purpose)
		}
	}
	add("card", spec.Purpose)
	modes("mode", spec.Modes)
	for _, a := range spec.Activated {
		add("activated", a.Purpose)
		modes("activated", a.Modes)
	}
	for _, tr := range spec.Triggered {
		add("triggered", tr.Purpose)
		modes("triggered", tr.Modes)
	}
	for _, gr := range spec.Grants {
		for _, a := range gr.Activated {
			add("granted", a.Purpose)
		}
		for _, tr := range gr.Triggered {
			add("granted", tr.Purpose)
		}
	}
	return out
}

// bounceFaceText is the text of the face spec registers, or the whole card's
// when no face has its name (a Room, an Aftermath pair on one record).
func bounceFaceText(card OracleCard, spec effects.Spec) string {
	var all, own string
	for _, f := range card.AllFaces() {
		text := oracletext.StripReminder(f.Text) + "\n"
		all += text
		if f.Name == spec.Name {
			own += text
		}
	}
	if own != "" {
		return own
	}
	return all
}

func TestBouncesDeclareRemovesByBounce(t *testing.T) {
	fx := loadOracleFixture(t)
	stale := map[string]bool{}
	for id := range bounceLeftOut {
		stale[id] = true
	}
	for _, spec := range effects.All() {
		card, printed := fx[strings.Split(spec.OracleID, "#")[0]]
		if !printed {
			continue
		}
		clauses := bouncesPrinted(bounceFaceText(card, spec))
		got := bounceDeclarations(spec)
		_, left := bounceLeftOut[spec.OracleID]
		if left && len(clauses) > 0 && len(got) == 0 {
			delete(stale, spec.OracleID)
			continue
		}
		switch {
		case left:
		case len(got) > 0 && len(clauses) == 0:
			t.Errorf("%s (%s) declares RemovesByBounce (%s) and prints no return of a target permanent to its owner's hand",
				spec.Name, spec.OracleID, strings.Join(got, ", "))
		case len(got) == 0 && len(clauses) > 0:
			t.Errorf("%s (%s) prints %q: declare Purpose.RemovesByBounce on the statement that prints it, or list it with the reason",
				spec.Name, spec.OracleID, strings.Join(clauses, " | "))
		}
	}
	for id := range stale {
		t.Errorf("%s (%s) is left out and either prints no such return or declares the flag: the entry is stale", bounceLeftOut[id], id)
	}
}

// The clause reader keeps to what the flag means.
func TestBouncesPrinted(t *testing.T) {
	for text, want := range map[string]int{
		"Return target creature to its owner's hand.":                                               1,
		"Return up to two target creatures to their owners' hands.":                                 1,
		"Return target nonland permanent you don't control to its owner's hand.":                    1,
		"Return target spell or creature to its owner's hand.":                                      1,
		"Return target spell to its owner's hand.":                                                  0,
		"Return target creature you control to its owner's hand.":                                   0,
		"Return target creature card from a graveyard to its owner's hand.":                         0,
		"Return all creatures to their owners' hands.":                                              0,
		"Put target creature on top of its owner's library.":                                        0,
		"Return this creature to its owner's hand.":                                                 0,
		"Exile target creature. Return it to its owner's hand at the beginning of the next upkeep.": 0,
	} {
		if got := bouncesPrinted(text); len(got) != want {
			t.Errorf("%q reads as %q, want %d", text, got, want)
		}
	}
}
