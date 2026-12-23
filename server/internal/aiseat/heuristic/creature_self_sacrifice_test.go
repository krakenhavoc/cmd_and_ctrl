package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// creature_self_sacrifice_test.go is #7438's
// Config.ChargeCreatureSelfSacrifice (#3615 judged42).

const whisperwoodSac = `Sacrifice this creature: Until end of turn, face-up nontoken creatures you control gain "When this creature dies, manifest the top card of your library."`

// whisperwood is a tapped 4/4 (it attacked, as in judged42's window)
// whose only row sacrifices it and declares nothing, as Whisperwood
// Elemental's does.
func whisperwood(token bool) protocol.CardView {
	c := creature(cardID(1), 0, "Whisperwood Elemental", 4, 4)
	c.Tapped = true
	c.ManaCost = "{3}{G}{G}"
	c.IsToken = token
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: whisperwoodSac, SacrificeSelf: true}}
	return c
}

func freeCreatureSac() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ChargeCreatureSelfSacrifice = false
	return heuristic.NewWithConfig(c)
}

// Whisperwood is kept when nothing threatens it and sacrificed into a
// Wrath it dies to anyway. Off, it is sacrificed either way at the flat
// activation price.
func TestWhisperwoodIsSacrificedOnlyIntoASweep(t *testing.T) {
	wrath := sorcery(cardID(9), 1, "Wrath of God", "{2}{W}{W}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
	wi := protocol.StackItemView{ID: "item-" + cardID(9), Kind: "spell", Controller: seatID(1).String(), SourceCardID: cardID(9)}
	for _, tc := range []struct {
		name     string
		view     protocol.GameView
		want     string
		wantFree string
	}{
		{"a Wrath it dies to", respond([]protocol.CardView{whisperwood(false)}, wrath, wi), whisperwoodSac, whisperwoodSac},
		{"its own second main, nothing threatening", ownMain(whisperwood(false)), "Pass priority", whisperwoodSac},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := input(0, tc.view, passMove(0), activate(t, 0, cardID(1), whisperwoodSac, nil))
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Errorf("the heuristic chose %q, want %q", got, tc.want)
			}
			if got := chose(t, in, decide(t, freeCreatureSac(), in)); got != tc.wantFree {
				t.Errorf("switch off: chose %q, want %q", got, tc.wantFree)
			}
		})
	}
}

// ownMain is the bot's own second main phase with cards out and an empty
// stack.
func ownMain(cards ...protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(cards...), withTurn(5, 0, "postcombat_main"))
}

// A token keeps the flat proxy: its body is the fuel the row was for,
// as #7079 leaves a granted row's token.
func TestATokensOwnSacrificeRowKeepsTheProxy(t *testing.T) {
	in := input(0, ownMain(whisperwood(true)), passMove(0), activate(t, 0, cardID(1), whisperwoodSac, nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != whisperwoodSac {
		t.Errorf("the heuristic chose %q, want the token's row at the flat price", got)
	}
}
