package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_outnumber_trade_test.go pins #7851 (Config.AttackOutnumberTrades).

func theirWurmcoil(id int) protocol.CardView {
	w := creature(cardID(id), 1, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink"))
	w.ManaCost = "{6}"
	w.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create two 3/3 Wurms", Dies: true,
		Purpose: &protocol.PurposeView{Fires: "self_dies", Tokens: 2, CreatureTokens: 2, CreatureTokenPower: 3, CreatureTokenToughness: 3}}}
	return w
}

// bot62's 6262504 turn 31 cut down: Hornet Queen and four Insects are
// already at seat 1 on 46, which has Syr Konrad and Wurmcoil Engine
// untapped. Goreclaw, the bot's commander, stays home with the switch
// on: Wurmcoil takes the trade. Off, it goes as "outnumbers their
// blockers". In front of two 4/4s, which cannot kill it, it still goes.
func TestCommanderDoesNotSwingIntoADeathtoucherItTradesWith(t *testing.T) {
	gore := creature(cardID(10), 0, "Goreclaw, Terror of Qal Sisma", 8, 5, keywords("trample"))
	gore.IsCommander = true
	gore.ManaCost = "{3}{G}"
	cards := []protocol.CardView{gore,
		creature(cardID(11), 0, "Hornet Queen", 2, 2, keywords("flying", "deathtouch"), tapped(), attacking(1))}
	for i := range 4 {
		cards = append(cards, asToken(creature(cardID(12+i), 0, "Insect", 1, 1, keywords("flying", "deathtouch"), tapped(), attacking(1))))
	}
	konrad := creature(cardID(20), 1, "Syr Konrad, the Grim", 5, 4)
	konrad.ManaCost = "{3}{B}{B}"
	run := func(blockers []protocol.CardView, tweak func(*heuristic.Config)) (bool, string) {
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(46))},
			withBattlefield(append(append([]protocol.CardView{}, cards...), blockers...)...), withTurn(31, 0, "declare_attackers"))
		in := input(0, v, passMove(0), attackMove(t, 0, cardID(10), 1))
		return attacksIn(t, withConfig(func(c *heuristic.Config) {
			if tweak != nil {
				tweak(c)
			}
		}), in)
	}
	off := func(c *heuristic.Config) { c.AttackOutnumberTrades = false; c.AttackGangPastDeclared = false }
	if ok, got := run([]protocol.CardView{konrad, theirWurmcoil(21)}, nil); ok {
		t.Errorf("Goreclaw went into Wurmcoil: %s", got)
	}
	if ok, got := run([]protocol.CardView{konrad, theirWurmcoil(21)}, off); !ok || !strings.Contains(got, "outnumbers") {
		t.Errorf("switch off: want the old outnumber attack, got %v %s", ok, got)
	}
	// Two 4/4s: neither kills Goreclaw, which goes.
	small := []protocol.CardView{creature(cardID(20), 1, "Ogre", 4, 4), creature(cardID(21), 1, "Other Ogre", 4, 4)}
	if ok, got := run(small, nil); !ok {
		t.Errorf("nothing that kills it: Goreclaw should still go: %s", got)
	}
}

// bot62's 6262509 turn 34 cut down: Goreclaw (7/6 trample) and two 3/3s
// against a seat on 34 whose one untapped creature is Wurmcoil Engine.
// Priced at its whole body, Wurmcoil's block of Goreclaw cost its
// controller more than the commander was worth, and Goreclaw went
// ("blocked at a loss"). With the switch on its Wurms come off that loss,
// and Goreclaw stays home.
func TestCommanderStaysHomeFromAWurmcoilThatTradesForItsWurms(t *testing.T) {
	gore := creature(cardID(10), 0, "Goreclaw, Terror of Qal Sisma", 7, 6, keywords("trample"))
	gore.IsCommander = true
	gore.ManaCost = "{3}{G}"
	cards := []protocol.CardView{gore,
		creature(cardID(11), 0, "Bear One", 3, 3), creature(cardID(12), 0, "Bear Two", 3, 3), theirWurmcoil(20)}
	sendsGoreclaw := func(tweak func(*heuristic.Config)) (bool, string) {
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(34))},
			withBattlefield(cards...), withTurn(34, 0, "declare_attackers"))
		in := input(0, v, passMove(0), attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(12), 1))
		d := decide(t, withConfig(func(c *heuristic.Config) {
			if tweak != nil {
				tweak(c)
			}
		}), in)
		return d.Index == 1, chose(t, in, d) + " — " + d.Reason
	}
	if ok, got := sendsGoreclaw(nil); ok {
		t.Errorf("Goreclaw was sent into Wurmcoil: %s", got)
	}
	if ok, got := sendsGoreclaw(func(c *heuristic.Config) { c.AttackOutnumberTrades = false }); !ok {
		t.Errorf("switch off: want the old attack, got %s", got)
	}
}
