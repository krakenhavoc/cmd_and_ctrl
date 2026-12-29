package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6595: a drain that fires on every creature's death says so, and one
// that sees only its controller's creatures does not.
func TestDeathPayoffsSayWhoseCreaturesTheySee(t *testing.T) {
	cases := []struct {
		name, oracle string
		any          bool
	}{
		{"Blood Artist", "310f141c-7f37-4729-aed6-dd9c09db448d", true},
		{"Falkenrath Noble", "3739b179-bc81-4737-8376-66a57e16b942", true},
		{"Syr Konrad, the Grim", "14c3ff84-1e82-4606-a433-869fc52cc382", true},
		{"Zulaport Cutthroat", "76b003e0-15af-4f22-bdf2-1ade5430964a", false},
		{"Vindictive Vampire", "11ad664e-36d3-4d5b-8a87-59ea715877e0", false},
	}
	for _, c := range cases {
		found := false
		for _, r := range game.AbilityRowsOf(game.Card{OracleID: c.oracle}) {
			if r.Purpose.DeathPayoff {
				found = true
				if r.Purpose.DeathPayoffAnyCreature != c.any {
					t.Errorf("%s: death_payoff_any_creature = %v, want %v", c.name, r.Purpose.DeathPayoffAnyCreature, c.any)
				}
			}
		}
		if !found {
			t.Errorf("%s: no death_payoff row", c.name)
		}
	}
}

// #6918: a drain that fires only on another creature's death says so,
// and one that also sees its own death does not.
func TestDeathPayoffsSayWhetherTheySeeTheirOwnDeath(t *testing.T) {
	cases := []struct {
		name, oracle string
		othersOnly   bool
	}{
		{"Syr Konrad, the Grim", "14c3ff84-1e82-4606-a433-869fc52cc382", true},
		{"Vindictive Vampire", "11ad664e-36d3-4d5b-8a87-59ea715877e0", true},
		{"Blood Artist", "310f141c-7f37-4729-aed6-dd9c09db448d", false},
		{"Zulaport Cutthroat", "76b003e0-15af-4f22-bdf2-1ade5430964a", false},
	}
	for _, c := range cases {
		for _, r := range game.AbilityRowsOf(game.Card{OracleID: c.oracle}) {
			if r.Purpose.DeathPayoff && r.Purpose.DeathPayoffOthersOnly != c.othersOnly {
				t.Errorf("%s: death_payoff_others_only = %v, want %v", c.name, r.Purpose.DeathPayoffOthersOnly, c.othersOnly)
			}
		}
	}
}

// #7566: a drain that also fires on a creature card put into a graveyard
// from anywhere but the battlefield says so, so a search into the
// graveyard (Entomb) sees it pay; a death-only drain does not.
func TestDeathPayoffsSayWhetherCreatureCardsPayThem(t *testing.T) {
	cases := []struct {
		name, oracle string
		cards        bool
	}{
		{"Syr Konrad, the Grim", "14c3ff84-1e82-4606-a433-869fc52cc382", true},
		{"Blood Artist", "310f141c-7f37-4729-aed6-dd9c09db448d", false},
		{"Vindictive Vampire", "11ad664e-36d3-4d5b-8a87-59ea715877e0", false},
	}
	for _, c := range cases {
		for _, r := range game.AbilityRowsOf(game.Card{OracleID: c.oracle}) {
			if r.Purpose.DeathPayoff && r.Purpose.DeathPayoffCreatureCards != c.cards {
				t.Errorf("%s: death_payoff_creature_cards = %v, want %v", c.name, r.Purpose.DeathPayoffCreatureCards, c.cards)
			}
		}
	}
}

// #9480: a drain that only a token's leaving pays says so, so the bot
// does not count a nontoken creature's death for it; a drain any creature
// pays does not.
func TestDeathPayoffsSayWhetherOnlyTokensPayThem(t *testing.T) {
	cases := []struct {
		name, oracle string
		tokens       bool
	}{
		{"Nadier's Nightblade", "391978f6-0bbc-41e8-9246-f7d0e21c7900", true},
		{"Mirkwood Bats", "0636b6c3-0662-420a-b30d-f0a14e7c512d", true},
		{"Blood Artist", "310f141c-7f37-4729-aed6-dd9c09db448d", false},
		{"Syr Konrad, the Grim", "14c3ff84-1e82-4606-a433-869fc52cc382", false},
	}
	for _, c := range cases {
		seen := false
		for _, r := range game.AbilityRowsOf(game.Card{OracleID: c.oracle}) {
			if !r.Purpose.DeathPayoff {
				continue
			}
			seen = true
			if r.Purpose.DeathPayoffTokensOnly != c.tokens {
				t.Errorf("%s: death_payoff_tokens_only = %v, want %v", c.name, r.Purpose.DeathPayoffTokensOnly, c.tokens)
			}
		}
		if !seen {
			t.Errorf("%s: no death_payoff row", c.name)
		}
	}
}
