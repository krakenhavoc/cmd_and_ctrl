package suite

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7631_test.go pins #7631's judged windows to the switch each one
// needs, and shows what the Fog window's frozen view lacks.

func TestInstantsSpentForNothing(t *testing.T) {
	for _, tc := range []struct {
		id  string
		off func(*heuristic.Config)
	}{
		{"judged-e96a7ee1-1370-s0", func(c *heuristic.Config) { c.KillKeepsSpareInstants = false }},
		{"judged-94db6771-1170-s0", func(c *heuristic.Config) { c.OpensAttackBarExact = false }},
	} {
		ps := loadIDs(t, tc.id)
		if r := Run(context.Background(), ps, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
			t.Errorf("%s: chose %q", tc.id, r.Label)
		}
		cfg := heuristic.DefaultConfig()
		tc.off(&cfg)
		if r := Run(context.Background(), ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
			t.Errorf("%s: chose %q with the switch off; the test no longer shows the difference", tc.id, r.Label)
		}
	}
}

// Commit is no longer cast at sorcery speed. The bot casts Merrow Reejerey
// where the judge cast Cultivate first, so the position is still a miss.
func TestCommitIsNotCastThroughItsOwnSignet(t *testing.T) {
	ps := loadIDs(t, "judged-854d4654-624-s1")
	if r := Run(context.Background(), ps, heuristic.New(), RunOptions{}).Results[0]; r.Label != "Cast Merrow Reejerey" {
		t.Errorf("chose %q, want Merrow Reejerey, not Commit", r.Label)
	}
	// PriceCombatCounterCasts (#7671) and SplitHalfCasts (#7879, Commit
	// priced and held as four mana, not ten) also keep Commit from being cast
	// here, so they are off while this reads the one switch.
	cfg := heuristic.DefaultConfig()
	cfg.PriceCombatCounterCasts = false
	cfg.SplitHalfCasts = false
	if r := Run(context.Background(), ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Label != "Pass priority" {
		t.Errorf("with OwnRemovalKeepsNoProxy alone it chose %q, want Commit held", r.Label)
	}
	cfg.OwnRemovalKeepsNoProxy = false
	if r := Run(context.Background(), ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Label != "Cast Commit targeting Twilight Prophet" {
		t.Errorf("with OwnRemovalKeepsNoProxy off it chose %q; the test no longer shows the difference", r.Label)
	}
}

// The Fog window was recorded before Fog declared `prevent` (#7133). On a
// copy of its view with today's declaration, the bot keeps Fog.
func TestADeclaredFogWaitsAtTheEndStep(t *testing.T) {
	p := loadIDs(t, "judged-f5d4d719-2594-s0")[0]
	p.Input.View.Seats = slices.Clone(p.Input.View.Seats)
	declared := false
	for i := range p.Input.View.Seats {
		hand := slices.Clone(p.Input.View.Seats[i].Hand.Cards)
		for j := range hand {
			if hand[j].Name == "Fog" && hand[j].Purpose == nil {
				hand[j].Purpose = &protocol.PurposeView{Answers: &[]string{"prevent"}}
				declared = true
			}
		}
		p.Input.View.Seats[i].Hand.Cards = hand
	}
	if !declared {
		t.Fatal("the frozen view's Fog already declares a purpose")
	}
	if r := Run(context.Background(), []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("chose %q, want Fog kept", r.Label)
	}
}

// Morbid Bloom's window was recorded before Black Widow, Daring Operative
// declared what her drain counts. On a copy of its view with today's
// declaration, the bot attacks before it exiles a card she counts.
func TestADeclaredGraveyardDrainGoesFirst(t *testing.T) {
	p := loadIDs(t, "judged-83f374c6-1536-s0")[0]
	board := slices.Clone(p.Input.View.Battlefield.Cards)
	declared := false
	for i := range board {
		if board[i].Name != "Black Widow, Daring Operative" {
			continue
		}
		rows := slices.Clone(board[i].AbilityRows)
		for j := range rows {
			if rows[j].Purpose == nil && strings.HasPrefix(rows[j].Label, "Each opponent loses life") {
				rows[j].Purpose = &protocol.PurposeView{Fires: "combat_damage_to_player", LoseLifeEachOpponentCounted: "creature_cards_in_your_graveyard"}
				declared = true
			}
		}
		board[i].AbilityRows = rows
	}
	if !declared {
		t.Fatal("the frozen view's Black Widow already declares her drain")
	}
	p.Input.View.Battlefield.Cards = board
	if r := Run(context.Background(), []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("chose %q, want the attack before Morbid Bloom", r.Label)
	}
	cfg := heuristic.DefaultConfig()
	cfg.GraveyardDrainFirst = false
	if r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("chose %q with GraveyardDrainFirst off; the test no longer shows the difference", r.Label)
	}
}

// Cultivate's window was recorded before Amulet of Vigor declared that it
// untaps what enters tapped. On a copy of its view with today's declaration,
// the turn plan pays for Cultivate and Merrow Reejerey both.
func TestADeclaredAmuletPaysForTheSecondSpell(t *testing.T) {
	p := loadIDs(t, "judged-854d4654-624-s1")[0]
	board := slices.Clone(p.Input.View.Battlefield.Cards)
	declared := false
	for i := range board {
		if board[i].Name != "Amulet of Vigor" {
			continue
		}
		rows := slices.Clone(board[i].AbilityRows)
		for j := range rows {
			if rows[j].Kind == "triggered" && rows[j].Purpose == nil {
				rows[j].Purpose = &protocol.PurposeView{UntapsTappedEntries: "permanents"}
				declared = true
			}
		}
		board[i].AbilityRows = rows
	}
	if !declared {
		t.Fatal("the frozen view's Amulet of Vigor already declares its untap")
	}
	p.Input.View.Battlefield.Cards = board
	if r := Run(context.Background(), []Position{p}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("chose %q, want Cultivate, then Merrow Reejerey", r.Label)
	}
	cfg := heuristic.DefaultConfig()
	cfg.CountUntappedEntries = false
	if r := Run(context.Background(), []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("chose %q with CountUntappedEntries off; the test no longer shows the difference", r.Label)
	}
}
