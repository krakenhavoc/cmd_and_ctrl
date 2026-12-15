package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_pump_test.go pins #6608's second slice: the crack-back
// sees an opponent's attack-trigger team pump (Config.CrackBackAttackPumps)
// and the share of a trampler a blocker at home soaks up
// (Config.CrackBackTrample). judged-df04bd5c-917-s1 cut down: at 8
// poison, Goreclaw makes the 7/7 infect Hydra an 8/8 trampler, so every
// point the flier at home absorbs is a poison counter the bot does not
// take.

// goreclawRow is Goreclaw, Terror of Qal Sisma's attack trigger as the
// catalog declares it.
func goreclawRow() cardOpt {
	return func(c *protocol.CardView) {
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{
			Kind:  "triggered",
			Label: "Pump and trample for power-4 creatures",
			Purpose: &protocol.PurposeView{
				Fires:            "self_attacks",
				TeamPump:         &protocol.PumpView{Power: 1, Toughness: 1, Keywords: []string{"trample"}},
				TeamPumpMinPower: 4,
			},
		})
	}
}

func TestFlierStaysHomeAgainstAGoreclawPumpedInfectTrampler(t *testing.T) {
	me := newSeat(0, withLife(30))
	me.Poison = 8
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Drake", 4, 4, keywords("flying")),
		creature(cardID(2), 0, "Goblin", 1, 1),
		creature(cardID(900), 2, "Goreclaw", 4, 3, tapped(), goreclawRow()),
		creature(cardID(901), 2, "Phyrexian Hydra", 7, 7, keywords("infect"), tapped()),
	}
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(21, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))

	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); the Drake soaks 4 of the pumped Hydra's 8 poison", got, d.Reason)
	}
	for name, off := range map[string]func(*heuristic.Config){
		"pumps off":   func(c *heuristic.Config) { c.CrackBackAttackPumps = false },
		"trample off": func(c *heuristic.Config) { c.CrackBackTrample = false },
	} {
		od := decideWith(t, in, off)
		if got := chose(t, in, od); !strings.Contains(got, "Attack") {
			t.Errorf("%s: decided %q (%s); want the old attack", name, got, od.Reason)
		}
	}
}
