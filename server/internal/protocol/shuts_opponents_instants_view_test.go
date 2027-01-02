package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// shuts_opponents_instants_view_test.go is #10268: a card whose static is
// "Each opponent can cast spells only any time they could cast a sorcery"
// (Teferi, Time Raveler) says so on the stack and on the battlefield; a
// conditional or narrower timing rule does not.

func TestCardViewShowsShutsOpponentsInstants(t *testing.T) {
	const teferi, narrow = "teferi-time-raveler", "narrow-timing"
	old := game.CatalogCastTimings
	game.CatalogCastTimings = func(oracle string) []game.CastTimingRule {
		switch oracle {
		case teferi:
			return []game.CastTimingRule{{Timing: game.TimingSorcery, Affects: game.TimingAffectsEachOpponent,
				Label: "Each opponent can cast spells only any time they could cast a sorcery."}}
		case narrow:
			return []game.CastTimingRule{{Timing: game.TimingSorcery, Affects: game.TimingAffectsEachOpponent,
				Filter: game.PermissionFilter{CreatureOnly: true}}}
		}
		return nil
	}
	t.Cleanup(func() { game.CatalogCastTimings = old })

	g := buildActiveGame(t)
	onStack := pushStackSpell(g, "Teferi, Time Raveler", teferi, game.PaidCost{}, game.StackItemSpell)
	plain := pushStackSpell(g, "Bolt", "plain", game.PaidCost{}, game.StackItemSpell)
	permID, narrowID := uuid.New(), uuid.New()
	ctl := g.Seats[1].ID
	g.WithWriteLock(func() {
		g.Battlefield.Cards = append(g.Battlefield.Cards,
			game.Card{InstanceID: permID, Name: "Teferi, Time Raveler", TypeLine: "Legendary Planeswalker — Teferi", OracleID: teferi, Owner: ctl, Controller: ctl},
			game.Card{InstanceID: narrowID, Name: "Narrow", TypeLine: "Creature", OracleID: narrow, Owner: ctl, Controller: ctl})
	})
	v := ViewOfGame(g)
	want := map[string]bool{onStack.String(): true, plain.String(): false, permID.String(): true, narrowID.String(): false}
	seen := 0
	for _, zone := range [][]CardView{v.Stack.Cards, v.Battlefield.Cards} {
		for _, c := range zone {
			if w, ok := want[c.InstanceID]; ok {
				seen++
				if c.ShutsOpponentsInstants != w {
					t.Errorf("%s (%s): shuts_opponents_instants %v, want %v", c.Name, c.InstanceID, c.ShutsOpponentsInstants, w)
				}
			}
		}
	}
	if seen != len(want) {
		t.Fatalf("saw %d of the %d cards in the view", seen, len(want))
	}
}
