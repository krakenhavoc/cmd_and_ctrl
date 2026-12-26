package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// signature_spell_hold_test.go is #8522's Config.SignatureSpellWaits: an
// Oathbreaker's instant signature spell at a face waits for the end step
// before the bot's turn.

func noSigWait() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SignatureSpellWaits = false
	return heuristic.NewWithConfig(c)
}

// sigBolt is the bot's Lightning Bolt as its signature spell, declared as
// 3 damage.
func sigBolt(id string) protocol.CardView {
	c := myBolt(id)
	c.IsCommander = true
	c.IsSignatureSpell = true
	return c
}

func castFromCommand(t *testing.T, id, label string, targets ...map[string]string) legal.Move {
	m := castMove(t, 0, id, label, targets...)
	params := map[string]any{"instance_id": id, "from_zone": "command"}
	if len(targets) > 0 {
		params["targets"] = targets
	}
	m.Params = mustJSON(t, params)
	return m
}

// sigTable is four seats: the bot (seat 0) has Chandra out and Lightning
// Bolt in its command zone, three Mountains, and seat 1 a Bear. at sets
// whose turn and step it is.
func sigTable(t *testing.T, active int, step string, target map[string]string, opts ...func(*protocol.GameView)) (aiseat.Input, string) {
	t.Helper()
	bolt := sigBolt(cardID(20))
	chandra := walkerCard(cardID(21), 0, "Chandra, Torch of Defiance", 4)
	chandra.IsCommander = true
	bear := creature(cardID(1), 1, "Bear", 2, 2)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, func(s *protocol.PlayerView) {
				s.Life = 20
				s.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{bolt}}
			}),
			newSeat(1, func(s *protocol.PlayerView) { s.Life = 20 }),
			newSeat(2, func(s *protocol.PlayerView) { s.Life = 20 }),
			newSeat(3, func(s *protocol.PlayerView) { s.Life = 20 }),
		},
		withBattlefield(append([]protocol.CardView{chandra, bear}, manaLands(3, 0, 100)...)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	for _, o := range opts {
		o(&v)
	}
	const label = "Cast Lightning Bolt"
	return input(0, v, passMove(0), castFromCommand(t, bolt.InstanceID, label, target)), label
}

func TestSignatureSpellAtAFaceWaitsForTheEndStepBeforeMyTurn(t *testing.T) {
	theirSpell := withStack(spell(cardID(30), 1, "Divination", "{2}{U}"))
	lowLife := func(v *protocol.GameView) { v.Seats[1].Life = 3 }
	for _, tc := range []struct {
		name   string
		active int
		step   string
		opts   []func(*protocol.GameView)
		hold   bool
	}{
		{"own first main phase", 0, "precombat_main", nil, true},
		{"own second main phase", 0, "postcombat_main", nil, true},
		{"an opponent's main phase", 1, "precombat_main", nil, true},
		{"an opponent's end step, another turn before mine", 1, "end", nil, true},
		{"the end step before my turn", 3, "end", nil, false},
		{"lethal on the face", 0, "precombat_main", []func(*protocol.GameView){lowLife}, false},
		{"an opponent's spell on the stack", 1, "precombat_main", []func(*protocol.GameView){theirSpell}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := sigTable(t, tc.active, tc.step, playerTarget(1), tc.opts...)
			if got := chose(t, in, decide(t, noSigWait(), in)); got != label {
				t.Fatalf("with the hold off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.hold {
				if got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for the end step before my turn") {
					t.Errorf("chose %q (%q), want a pass that holds the signature spell", got, d.Reason)
				}
				return
			}
			if got != label {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
			}
		})
	}
}

// Only a face-only signature spell from the command zone waits: at a
// planeswalker it is cast as before, and so is a Bolt that is no
// signature spell.
func TestSignatureSpellHoldLeavesOtherCastsAlone(t *testing.T) {
	in, _ := sigTable(t, 0, "precombat_main", cardTarget(cardID(1)))
	if on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, noSigWait(), in)); on != off {
		t.Errorf("at a creature: chose %q with the hold, %q without", on, off)
	}

	plain, _ := sigTable(t, 0, "precombat_main", playerTarget(1), func(v *protocol.GameView) {
		v.Seats[0].Command.Cards[0].IsSignatureSpell = false
	})
	if on, off := chose(t, plain, decide(t, heuristic.New(), plain)), chose(t, plain, decide(t, noSigWait(), plain)); on != off {
		t.Errorf("a Bolt that is no signature spell: chose %q with the hold, %q without", on, off)
	}
}

func TestBaselineDoesNotHoldSignatureSpells(t *testing.T) {
	if heuristic.BaselineConfig().SignatureSpellWaits {
		t.Error("BaselineConfig holds signature spells; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().SignatureSpellWaits {
		t.Error("DefaultConfig does not hold a face-only signature spell (#8522)")
	}
}
