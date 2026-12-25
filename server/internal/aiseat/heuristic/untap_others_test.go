package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_others_test.go — #8010 (judged66, seed 6666302 round 8): Endbringer
// at 11 life, 1v1 against two 5/6 Pyrogoyfs. It untaps during each other
// player's untap step, so its {T} draw at the bot's own end step costs no
// block on the opponent's turn.

func endbringer(id string, stamped bool) protocol.CardView {
	c := creature(id, 0, "Endbringer", 5, 5)
	c.ManaCost = "{5}{C}"
	c.UntapsOnOthersTurns = stamped
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: "{T}: Draw a card.", TapCost: true,
		Purpose: &protocol.PurposeView{Draws: 1},
	}}
	return c
}

// endbringerRank prices Endbringer's row 0 and passing for seat 0 in step
// of turn 8, whose active seat is active.
func endbringerRank(t *testing.T, cfg heuristic.Config, src protocol.CardView, active int, step string) (act, pass float64) {
	t.Helper()
	bf := []protocol.CardView{src}
	for i := range 4 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	bf = append(bf,
		creature(cardID(80), 1, "Pyrogoyf", 5, 6),
		creature(cardID(81), 1, "Pyrogoyf", 5, 6))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(11)), newSeat(1)},
		withBattlefield(bf...), withTurn(8, active, step))
	m := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: src.Name + ": " + src.ActivatedAbilities[0].Label, Source: uuid.MustParse(src.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": src.InstanceID, "ability_index": 0}),
	}
	vals := map[int]float64{}
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), input(0, v, passMove(0), m)) {
		vals[r.Index] = r.Value
	}
	return vals[1], vals[0]
}

func TestEndbringerTapsAtItsOwnEndStep(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.TapUntapsOnOthersTurns = false
	if a, pass := endbringerRank(t, on, endbringer(cardID(1), true), 0, "end"); a <= pass || a <= on.PassThreshold {
		t.Errorf("Endbringer's draw at its own end step: %.2f against pass %.2f, want it activated", a, pass)
	}
	if a, pass := endbringerRank(t, off, endbringer(cardID(1), true), 0, "end"); a >= pass {
		t.Errorf("switch off: %.2f against pass %.2f, want the lost-blocker charge to keep it home", a, pass)
	}
}

// A creature the view doesn't stamp keeps its charge.
func TestUnstampedCreatureKeepsItsBlockerCharge(t *testing.T) {
	on := heuristic.DefaultConfig()
	if a, pass := endbringerRank(t, on, endbringer(cardID(1), false), 0, "end"); a >= pass {
		t.Errorf("an unstamped 5/5's draw at 11 life: %.2f against pass %.2f, want it kept home", a, pass)
	}
}

// Before an opponent's blocks it is still this combat's blocker.
func TestEndbringerStaysHomeBeforeAnOpponentsCombat(t *testing.T) {
	on := heuristic.DefaultConfig()
	if a, pass := endbringerRank(t, on, endbringer(cardID(1), true), 1, "begin_combat"); a >= pass {
		t.Errorf("Endbringer's draw in the opponent's beginning of combat: %.2f against pass %.2f, want it kept home", a, pass)
	}
}
