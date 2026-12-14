package aiseat_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// beneficial_pick_bot_test.go — #6572, whole-engine: the real catalog
// Bristly Bill, Spine Sower, the real enumerator, view and heuristic.
//
// Bill's landfall puts a +1/+1 counter on "target creature", any creature
// at the table. The pick_target prompt said nothing of which way the pick
// cuts, so the heuristic priced an opponent's creature as a removal
// target and grew it (17 strength-suite positions). The clause is now
// declared Beneficial (effects.Beneficial), which the wire carries as
// pick_target.beneficial, and the bot puts the counter on its own.
//
// Not behind AISEAT_GAME_TESTS: one land drop, milliseconds.

const botBristlyBillOracle = "d3b2d8a2-d3bc-448c-9cf6-6bead6010c28"

func TestHeuristicPutsBristlyBillsCounterOnItsOwnCreature(t *testing.T) {
	for _, on := range []bool{true, false} {
		name := "price on"
		if !on {
			name = "price off"
		}
		t.Run(name, func(t *testing.T) {
			g := newSettledTable(t, 6572)
			advanceToStep(t, g, game.StepPrecombatMain)
			me := g.Seats[g.Turn.ActiveSeat]
			them := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			everyone := seatIDs(g)
			bill := game.Card{InstanceID: uuid.New(), Name: "Bristly Bill, Spine Sower", OracleID: botBristlyBillOracle,
				TypeLine: "Legendary Creature — Plant Druid", ManaCost: "{1}{G}", Colors: []string{"G"},
				Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
			lark := game.Card{InstanceID: uuid.New(), Name: "Test Lark", TypeLine: "Creature — Elemental Bird",
				ManaCost: "{3}{W}{W}", Power: 4, Toughness: 3, Owner: them.ID, Controller: them.ID}
			forest := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest",
				Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}
			g.WithWriteLock(func() {
				for _, s := range g.Seats {
					s.Hand.Cards = nil
					s.Command.Cards = nil
				}
				me.Hand.Cards = []game.Card{forest}
				bill.AddKnowersAll(everyone)
				lark.AddKnowersAll(everyone)
				g.Battlefield.PushTop(lark)
				g.Battlefield.PushTop(bill)
			})
			g.BumpLayerVersionForTest()

			var land *legal.Move
			for _, m := range legal.EnumerateFor(g, me.ID) {
				if m.Source == forest.InstanceID {
					m := m
					land = &m
				}
			}
			if land == nil {
				t.Fatal("the bot is not offered its Forest")
			}
			if err := actions.Dispatch(g, actions.Action{Type: actions.Type(land.Type), Player: land.Player, Caller: me.ID, Params: land.Params}); err != nil {
				t.Fatalf("play the Forest: %v", err)
			}
			view := protocol.ViewOfGameFor(g, me.ID.String())
			beneficial := false
			for _, c := range view.PendingChoices {
				if c.Kind == "pick_target" && c.PickTarget != nil {
					beneficial = beneficial || c.PickTarget.Beneficial
				}
			}
			if !beneficial {
				t.Fatalf("Bristly Bill's landfall pick does not reach the bot's view as beneficial: %s", openChoices(g, me.ID))
			}

			cfg := heuristic.DefaultConfig()
			cfg.PriceBeneficialPicks = on
			took := driveChoices(t, g, heuristic.NewWithConfig(cfg), me.ID, 10)
			own := len(took) > 0 && strings.Contains(strings.Join(took, "|"), "Bristly Bill")
			if on && !own {
				t.Errorf("the bot put Bill's counter elsewhere; took %v", took)
			}
			if !on && own {
				t.Errorf("with PriceBeneficialPicks off the bot still picked Bill; the test no longer shows the difference (took %v)", took)
			}
		})
	}
}
