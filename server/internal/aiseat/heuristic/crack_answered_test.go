package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_answered_test.go — #6791 (Config.CrackBackAnswered): a lone
// blocker the swinging opponent's own board can answer is no defence.

func crackUnanswered() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CrackBackAnswered = false
	return heuristic.NewWithConfig(cfg)
}

const teferiAnyTurn = "You may activate loyalty abilities of Teferi on any player's turn any time you could cast an instant."

// phaseWalker is Teferi, Master of Time: +1, and −3 to phase out one of
// the bot's creatures.
func phaseWalker(id string, controller, loyalty int, static string, targets ...string) protocol.CardView {
	plus, minus := 1, -3
	w := walkerCard(id, controller, "Teferi, Master of Time", loyalty)
	w.LoyaltyActivated = true
	w.ActivatedAbilities = []protocol.ActivatedAbilityView{
		{Index: 0, LoyaltyCost: &plus, Purpose: &protocol.PurposeView{Draws: 1, Discards: 1}},
		{Index: 1, LoyaltyCost: &minus,
			LegalTargets: &protocol.LegalTargetsView{Cards: targets, Min: 1, Max: 1},
			Purpose:      &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{PhasesOut: true}}}},
	}
	if static != "" {
		w.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: static}}
	}
	return w
}

// answeredBoard is judged-88a151a3-1431-s2 cut down. The bot (seat 0) has
// taken 16 commander damage from seat 2's Atraxa, an 8/8 flier. Drana can
// attack an open seat; a summoning-sick Bloodcaster is the other flying
// blocker. extra is seat 2's answer, if any.
func answeredBoard(t *testing.T, extra ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	atraxa := creature(cardID(60), 2, "Atraxa, Praetors' Voice", 8, 8, keywords("flying", "vigilance", "deathtouch", "lifelink"), commander())
	sick := creature(cardID(11), 0, "Marshland Bloodcaster", 3, 5, keywords("flying"))
	sick.SummoningSick = true
	me := newSeat(0, withLife(20), func(p *protocol.PlayerView) {
		p.CommanderDamage = map[string]int{atraxa.InstanceID: 16}
	})
	cards := append([]protocol.CardView{
		creature(cardID(10), 0, "Drana, Liberator of Malakir", 3, 4, keywords("flying", "first strike")),
		sick, atraxa,
	}, extra...)
	v := newView([]protocol.PlayerView{me, newSeat(1, withLife(26)), newSeat(2, withLife(39)), newSeat(3, withLife(50))},
		withBattlefield(cards...), withTurn(8, 0, "declare_attackers"))
	return v, []legal.Move{passMove(0), attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(10), 3)}
}

func bothFliers() []string { return []string{cardID(10), cardID(11)} }

// Teferi on 2 loyalty reaches 3 before its controller's turn and phases
// the last flying blocker out, so the second flier stays home.
func TestTheSecondBlockerStaysHomeWhenTheirBoardAnswersOne(t *testing.T) {
	killer := creature(cardID(62), 2, "Shooter", 0, 1)
	shoot := func(dmg int, mana string) protocol.CardView {
		c := killer
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
			TapCost: true, ManaCost: mana,
			LegalTargets: &protocol.LegalTargetsView{Cards: bothFliers(), Min: 1, Max: 1},
			Purpose:      &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Damage: dmg}}},
		}}
		return c
	}
	for _, tc := range []struct {
		name  string
		extra []protocol.CardView
		home  bool
	}{
		{"Teferi climbs to three in time", []protocol.CardView{phaseWalker(cardID(61), 2, 2, teferiAnyTurn, bothFliers()...)}, true},
		{"Teferi cannot reach three", []protocol.CardView{phaseWalker(cardID(61), 2, 1, teferiAnyTurn, bothFliers()...)}, false},
		{"a walker on its own turn only, one short", []protocol.CardView{phaseWalker(cardID(61), 2, 2, "", bothFliers()...)}, false},
		{"a walker on its own turn only, with the loyalty", []protocol.CardView{phaseWalker(cardID(61), 2, 3, "", bothFliers()...)}, true},
		{"it can target neither flier", []protocol.CardView{phaseWalker(cardID(61), 2, 3, "")}, false},
		{"another seat's walker does not clear Atraxa's way", []protocol.CardView{phaseWalker(cardID(61), 3, 5, "", bothFliers()...)}, false},
		{"five damage kills the Bloodcaster", []protocol.CardView{shoot(5, "")}, true},
		{"two damage kills neither", []protocol.CardView{shoot(2, "")}, false},
		{"mana it does not have", []protocol.CardView{shoot(5, "{4}{R}")}, false},
		{"no answer on the board", nil, false},
	} {
		v, moves := answeredBoard(t, tc.extra...)
		in := input(0, v, moves...)
		if d := decide(t, heuristic.New(), in); (d.Index == 0) != tc.home {
			t.Errorf("%s: chose %q (%s); want home %v", tc.name, in.Moves[d.Index].Label, d.Reason, tc.home)
		}
		if d := decide(t, crackUnanswered(), in); d.Index == 0 {
			t.Errorf("%s: with CrackBackAnswered off the bot stayed home: %s", tc.name, d.Reason)
		}
	}
}
