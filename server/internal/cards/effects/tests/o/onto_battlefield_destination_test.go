package testso

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestOntoBattlefieldPromptsDeclareTheirDestination (#8329): a
// game.ChooseCardsPrompt whose Question puts the cards it names "onto
// the battlefield" declares where they go (Destination:
// game.ChooseOntoBattlefield, …Tapped, or a cast), so the bot prices the
// put rather than reading a pick over its own hand as a discard
// (puts.go's valuePutOntoBattlefield) or having no opinion on one from a
// graveyard, the exile or a library. It reads the card sources, so a new
// prompt that forgets is caught the day it is written.
//
// The prompts it leaves alone are named, with why.
var ontoBattlefieldUndeclared = map[string]string{
	// The chooser picks, but the card goes to its owner, who may be
	// another player.
	"g/glyph_of_reincarnation.go": "under its owner's control",
	// An opponent picks the card the caster gets.
	"s/scrounge.go": "an opponent picks for the caster",
	// #8324 (bot139) declares the two planar prompts.
	"r/reality_shaping.go":   "#8324",
	"th/the_command_zone.go": "#8324",
}

func TestOntoBattlefieldPromptsDeclareTheirDestination(t *testing.T) {
	_, self, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(self), "..", "..", "cards")
	question := regexp.MustCompile(`Question:[^\n]*onto the battlefield`)
	n := 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src := string(b)
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		for _, m := range question.FindAllStringIndex(src, -1) {
			open := enclosingBrace(src, m[0])
			if open < 0 || !strings.HasSuffix(strings.TrimSpace(src[:open]), "ChooseCardsPrompt") {
				continue
			}
			n++
			lit := src[open:closingBrace(src, open)]
			if strings.Contains(lit, "Destination:") {
				continue
			}
			if _, ok := ontoBattlefieldUndeclared[rel]; ok {
				continue
			}
			t.Errorf("%s: a choose_cards prompt asks %q and declares no Destination (#8329)",
				rel, strings.TrimSpace(src[m[0]:m[1]]))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n < 60 {
		t.Fatalf("read %d onto-the-battlefield prompts, want the 60 and more there are: is %s the card tree?", n, root)
	}
}

// enclosingBrace is the index of the '{' that opens the literal holding
// position i, or -1.
func enclosingBrace(s string, i int) int {
	depth := 0
	for j := i - 1; j >= 0; j-- {
		switch s[j] {
		case '}':
			depth++
		case '{':
			if depth == 0 {
				return j
			}
			depth--
		}
	}
	return -1
}

// closingBrace is the index just past the '}' that closes the '{' at
// open.
func closingBrace(s string, open int) int {
	depth := 0
	for j := open; j < len(s); j++ {
		switch s[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return j + 1
			}
		}
	}
	return len(s)
}
