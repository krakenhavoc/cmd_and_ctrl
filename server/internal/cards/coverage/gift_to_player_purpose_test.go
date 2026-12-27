package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gift_to_player_purpose_test.go — #9157: what a card gives the player it
// targets or enchants is held to the printed words, both ways for the kinds
// of gift the issue added.

var countedGifts = []struct {
	name  string
	text  *regexp.Regexp
	entry game.TargetPurpose
}{
	{"X life", regexp.MustCompile(`(?:^|• )Target player gains X life\.$`), game.TargetPurpose{LifeGainPerX: 1}},
	{"twice X life", regexp.MustCompile(`(?:^|• )Target player gains twice X life\.$`), game.TargetPurpose{LifeGainPerX: 2}},
	{"life for each creature", regexp.MustCompile(`^Target player gains 2 life for each creature on the battlefield\.$`), game.TargetPurpose{LifeGainPerCreature: 2}},
	{"untapped basics", regexp.MustCompile(`^Target player untaps all basic lands they control\.$`), game.TargetPurpose{UntapsBasics: true}},
}

func TestCountedGiftsMatchTheOracleText(t *testing.T) {
	fx := loadOracleFixture(t)
	printed, declared := map[string]map[string]bool{}, map[string]map[string]bool{}
	mark := func(m map[string]map[string]bool, kind, id string) {
		if m[kind] == nil {
			m[kind] = map[string]bool{}
		}
		m[kind][id] = true
	}
	for _, spec := range effects.All() {
		id := strings.Split(spec.OracleID, "#")[0]
		card, ok := fx[id]
		if !ok {
			continue
		}
		for _, f := range card.AllFaces() {
			for _, line := range strings.Split(f.Text, "\n") {
				line = strings.TrimSpace(oracletext.StripReminder(line))
				for _, g := range countedGifts {
					if g.text.MatchString(line) {
						mark(printed, g.name, id)
					}
				}
			}
		}
		entries := spec.Purpose.Targets.List()
		if spec.Modes != nil {
			for _, o := range spec.Modes.Options {
				entries = append(entries[:len(entries):len(entries)], o.Purpose.Targets.List()...)
			}
		}
		for _, e := range entries {
			for _, g := range countedGifts {
				if e == g.entry {
					mark(declared, g.name, id)
				}
			}
		}
	}
	for _, g := range countedGifts {
		if len(printed[g.name]) == 0 {
			t.Errorf("no card prints %s: the pattern is stale", g.name)
		}
		for id := range printed[g.name] {
			if !declared[g.name][id] {
				t.Errorf("%s prints %s and does not declare it", fx[id].Name, g.name)
			}
		}
		for id := range declared[g.name] {
			if !printed[g.name][id] {
				t.Errorf("%s declares %s and does not print it", fx[id].Name, g.name)
			}
		}
	}
}

// The cards declared with fields that were there already, each beside the
// words that say so, and the two Auras.
func TestPlayerGiftDeclarations(t *testing.T) {
	fx := loadOracleFixture(t)
	for id, tc := range map[string]struct {
		text string
		want func(effects.Spec) bool
	}{
		"779d3e58-de06-44be-98f8-f05f7711ecb2": {"Target player gains 7 life and draws two cards.", cardEntry(game.TargetPurpose{Draws: 2, LifeGain: 7})},
		"5afbd367-19c7-418f-994d-a7958fb1c4ae": {"Target player takes an extra turn after this one.", cardEntry(game.TargetPurpose{ExtraTurns: 1})},
		"17b1c870-ef94-49af-8f9b-a8765f1b54db": {"Target player gains 3 life.", rowEntry(game.TargetPurpose{LifeGain: 3})},
		"da103316-2a85-4de9-8531-ac2cd2859d6f": {"You draw a card and target opponent gains 3 life.", rowEntry(game.TargetPurpose{LifeGain: 3})},
		"aaf6d66b-67b1-43f1-a8bf-db83644f7d04": {"target player gains 4 life", rowEntry(game.TargetPurpose{LifeGain: 4})},
		irulanOracle:                           {"You and target opponent each draw two cards.", rowEntry(game.TargetPurpose{Draws: 2})},
		"1f789fcf-3df6-45a6-a732-9f43e33718d6": {"target opponent creates four 1/1 blue Faerie", rowEntry(game.TargetPurpose{Tokens: 4})},
		"39a4416f-9b40-432e-aeb6-cc7bf519b37a": {"target opponent creates three 2/2 white Knight", rowEntry(game.TargetPurpose{Tokens: 3})},
		"ef4b334b-8407-4147-b434-602e59806906": {"target opponent creates five 1/1 red Goblin", rowEntry(game.TargetPurpose{Tokens: 5})},
		"a76667b5-2144-4395-a5c1-57cb3c29a99e": {"target opponent creates a 4/4 black Horror", rowEntry(game.TargetPurpose{Tokens: 1})},
		"3469463e-ed4d-44bb-81f3-42bbe09d34ad": {"target opponent creates two 3/3 green Centaur", rowEntry(game.TargetPurpose{Tokens: 2})},
		"72b10cba-0f46-4b99-9634-e7173ac4c259": {"you and target opponent each draw a card", rowEntry(game.TargetPurpose{Draws: 1})},
		"a56b8c20-c9cc-498a-884f-9f7c1a4cee44": {"you and target opponent each draw a card", rowEntry(game.TargetPurpose{Draws: 1})},
		"78d710ea-fbf5-4855-b874-b53478bf4a87": {"you and target opponent each create a tapped Powerstone token", rowEntry(game.TargetPurpose{Tokens: 1})},
		"09ecb8df-2a17-4e5a-814c-474bce54794d": {"you and target opponent each create a Treasure token", rowEntry(game.TargetPurpose{Tokens: 1})},
		"228fe7f0-54ad-411b-bedb-65a1bc2a099b": {"You and target opponent each create a Food token", rowEntry(game.TargetPurpose{Tokens: 1})},
		"b0efb6fb-f2d1-4027-90b5-44fb3f5dd538": {"You and target opponent each draw two cards", rowEntry(game.TargetPurpose{Draws: 2})},
		"daff0e7b-08f2-435f-97b9-9b000e94ffa8": {"that player gets an additional upkeep step", func(s effects.Spec) bool {
			return s.Purpose == game.Purpose{Aura: game.AuraBenefit, EnchantedPlayerUpkeeps: 1}
		}},
		"2ee9d018-02c7-43e7-ba2e-95e36d8ac0e8": {"there is an additional beginning phase after this phase", func(s effects.Spec) bool {
			return s.Purpose == game.Purpose{Aura: game.AuraBenefit, EnchantedPlayerUpkeeps: 1, EnchantedPlayerDraws: 1}
		}},
	} {
		card, ok := fx[id]
		if !ok || !strings.Contains(card.Text, tc.text) {
			t.Errorf("%s (%s): the printed text is %q, want it to hold %q", card.Name, id, card.Text, tc.text)
		}
		spec, ok := effects.Lookup(id)
		if !ok || !tc.want(spec) {
			t.Errorf("%s (%s) does not declare what it gives", card.Name, id)
		}
	}
}

const irulanOracle = "85f20d9d-588a-4b18-8cc3-3796150630ba"

func cardEntry(want game.TargetPurpose) func(effects.Spec) bool {
	return func(s effects.Spec) bool {
		es := s.Purpose.Targets.List()
		return len(es) == 1 && es[0] == want
	}
}

func rowEntry(want game.TargetPurpose) func(effects.Spec) bool {
	return func(s effects.Spec) bool {
		for _, a := range s.Activated {
			if es := a.Purpose.Targets.List(); len(es) == 1 && es[0] == want {
				return true
			}
		}
		for _, tr := range s.Triggered {
			if es := tr.Purpose.Targets.List(); len(es) == 1 && es[0] == want {
				return true
			}
		}
		return false
	}
}
