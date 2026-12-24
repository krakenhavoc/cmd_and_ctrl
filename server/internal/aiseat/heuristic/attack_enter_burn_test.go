package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_enter_burn_test.go pins Config.SwingAtLethalBurn (#7640): the
// swing at an opponent whose token burn kills the bot next turn.

func goblinType(c *protocol.CardView) { c.TypeLine = "Creature — Goblin" }

// burnBoard is seat 1 on 11 life with a tapped Goblin maker, two more
// Goblins and a 2-damage enter payoff: three Goblins next turn, 6 damage.
// The bot has a 9/9 trampler and a 5/5.
func burnBoard(makerCost string, more ...protocol.CardView) []protocol.CardView {
	forge := withRows(permanentCard(cardID(900), "Forge", "Enchantment"),
		protocol.AbilityRowView{Kind: "triggered", Label: "2 damage to each opponent",
			Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 2}}})
	forge.Owner, forge.Controller = seatID(1).String(), seatID(1).String()
	boss := creature(cardID(901), 1, "Boss", 3, 3, goblinType)
	boss.Tapped = true
	boss.ActivatedAbilities = []protocol.ActivatedAbilityView{{TapCost: true, ManaCost: makerCost,
		Purpose: &protocol.PurposeView{TokensPerControlled: "goblin"}}}
	return append([]protocol.CardView{
		creature(cardID(1), 0, "Rhino", 9, 9, keywords("trample")),
		creature(cardID(2), 0, "Queen", 5, 5),
		forge, boss,
		creature(cardID(902), 1, "Goblin", 1, 1, goblinType),
		creature(cardID(903), 1, "Goblin", 1, 1, goblinType),
		// The third seat's swing is why the 9/9 and the 5/5 stayed home.
		creature(cardID(910), 2, "Giant", 7, 7),
		creature(cardID(911), 2, "Giant", 7, 7),
	}, more...)
}

func burnChoice(t *testing.T, life int, cards []protocol.CardView, mut func(*heuristic.Config)) (string, string) {
	t.Helper()
	seats := []protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1, withLife(11)), newSeat(2)}
	var moves []legal.Move
	for i := 1; i <= 2; i++ {
		if cards[i-1].AttackingTarget == "" {
			moves = append(moves, attackMove(t, 0, cardID(i), 1), attackMove(t, 0, cardID(i), 2))
		}
	}
	return homeChoice(t, seats, cards, moves, mut)
}

const burnReason = "their tokens burn me"

// 14 power into 11 life: a Goblin has to block, and with one Goblin fewer
// the burn is 4 at 6 life.
func TestSwingsAtALethalTokenBurn(t *testing.T) {
	got, why := burnChoice(t, 6, burnBoard(""), nil)
	if !strings.Contains(got, "Seat1 with "+cardID(1)) || !strings.Contains(why, burnReason) {
		t.Errorf("decided %q (%s); want the 9/9 at the seat whose Goblins burn for 6", got, why)
	}
	off := func(c *heuristic.Config) { c.SwingAtLethalBurn = false }
	if got, why := burnChoice(t, 6, burnBoard(""), off); !strings.Contains(got, "Pass") {
		t.Errorf("switch off: decided %q (%s); want the old pass", got, why)
	}

	// 9 power alone doesn't make it block, so the 5/5 follows.
	cards := burnBoard("")
	cards[0].AttackingTarget, cards[0].Tapped = seatID(1).String(), true
	if got, why := burnChoice(t, 6, cards, nil); !strings.Contains(got, "Seat1 with "+cardID(2)) || !strings.Contains(why, burnReason) {
		t.Errorf("with the 9/9 declared: decided %q (%s); want the 5/5 to follow", got, why)
	}
}

func TestLethalTokenBurnSwingStaysOut(t *testing.T) {
	walls := []protocol.CardView{
		creature(cardID(920), 1, "Wall", 0, 12),
		creature(cardID(921), 1, "Wall", 0, 12),
	}
	for name, tc := range map[string]struct {
		life  int
		cards []protocol.CardView
	}{
		"the burn does not kill":                  {7, burnBoard("")},
		"the maker costs mana":                    {6, burnBoard("{R}")},
		"walls block for free":                    {6, burnBoard("", walls...)},
		"one Goblin fewer still burns for enough": {4, burnBoard("")},
	} {
		if got, why := burnChoice(t, tc.life, tc.cards, nil); strings.Contains(why, burnReason) {
			t.Errorf("%s: decided %q (%s); the swing buys nothing", name, got, why)
		}
	}
}
