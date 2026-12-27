package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// signature_spell_rescue_test.go pins
// Config.SignatureSpellBeforeItsOathbreaker (#8647,
// signature_spell_rescue.go): a held signature spell is cast before the
// stack takes the bot's Oathbreaker.

func rescuePolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SignatureSpellBeforeItsOathbreaker = on
	return heuristic.NewWithConfig(c)
}

// sigSwords is Swords to Plowshares as the bot's signature spell: exile
// target creature.
func sigSwords(id string) protocol.CardView {
	c := spell(id, 0, "Swords to Plowshares", "{W}")
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Exiles: true}}, Answers: &[]string{"remove"}}
	c.IsCommander = true
	c.IsSignatureSpell = true
	return c
}

// rescueTable is seed 10430001 round 4 cut down: seat 1's main phase,
// seat 1's Syr Konrad on the battlefield, the bot's Elspeth out with
// Swords to Plowshares in its command zone and a Plains untapped. With
// doomed, seat 1's Murder is on the stack at Elspeth; else its Divination.
func rescueTable(t *testing.T, doomed bool) aiseat.Input {
	t.Helper()
	swords := sigSwords(cardID(20))
	elspeth := walkerCard(cardID(21), 0, "Elspeth, Knight-Errant", 4)
	elspeth.IsCommander = true
	konrad := creature(cardID(1), 1, "Syr Konrad, the Grim", 5, 4)
	var opt viewOpt
	if doomed {
		murder, item := removal(1, cardID(30), elspeth.InstanceID)
		murder.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
		opt = func(v *protocol.GameView) {
			withStack(murder)(v)
			withStackItems(item)(v)
		}
	} else {
		div := spell(cardID(30), 1, "Divination", "{2}{U}")
		opt = func(v *protocol.GameView) {
			withStack(div)(v)
			withStackItems(protocol.StackItemView{ID: "item-div", Kind: "spell", Controller: seatID(1).String(), SourceCardID: div.InstanceID})(v)
		}
	}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, func(s *protocol.PlayerView) {
				s.Life = 20
				s.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{swords}}
			}),
			newSeat(1, func(s *protocol.PlayerView) { s.Life = 20 }),
			newSeat(2, func(s *protocol.PlayerView) { s.Life = 20 }),
			newSeat(3, func(s *protocol.PlayerView) { s.Life = 20 }),
		},
		withBattlefield(append([]protocol.CardView{elspeth, konrad}, manaLands(1, 0, 100)...)...),
		withTurn(4, 1, "precombat_main"),
		opt,
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castFromCommand(t, swords.InstanceID, "Swords Syr Konrad", cardTarget(konrad.InstanceID)))
}

// The stack kills Elspeth: Swords is cast now, while it still can be.
// Off, it is held for a later turn and is locked out once Elspeth dies.
func TestASignatureSpellIsCastBeforeTheStackKillsItsOathbreaker(t *testing.T) {
	in := rescueTable(t, true)
	if got := chose(t, in, decide(t, rescuePolicy(true), in)); got != "Swords Syr Konrad" {
		t.Errorf("chose %q, want Swords cast before Elspeth dies", got)
	}
	if got := chose(t, in, decide(t, rescuePolicy(false), in)); got != "Pass priority" {
		t.Errorf("switch off chose %q, want the hold; the test no longer shows the difference", got)
	}
}

// With Elspeth safe the hold is as before.
func TestASignatureSpellIsStillHeldWithItsOathbreakerSafe(t *testing.T) {
	in := rescueTable(t, false)
	if got := chose(t, in, decide(t, rescuePolicy(true), in)); got != "Pass priority" {
		t.Errorf("chose %q, want the hold for a later turn", got)
	}
}

func TestSignatureSpellBeforeItsOathbreakerIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().SignatureSpellBeforeItsOathbreaker {
		t.Error("off in DefaultConfig")
	}
	if heuristic.BaselineConfig().SignatureSpellBeforeItsOathbreaker {
		t.Error("on in BaselineConfig")
	}
}
