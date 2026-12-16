package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6659: a commander's cast is priced by the rows the command zone now
// carries, as a hand card's is. Adeline, Resplendent Cathar is the case
// the judged games found: a */4 for three whose value is a 1/1 Human for
// each opponent every time its controller attacks. Read as the bare 0/4
// it looks like off the battlefield, she lost her first cast on curve to
// a flier of the same cost in four-player games.
func TestCommanderCastCountsItsAttackTokensPerOpponent(t *testing.T) {
	cmdr := creature(cardID(999), 0, "Adeline", 0, 4, commander(), keywords("vigilance"))
	cmdr.ManaCost = "{1}{W}{W}"
	cmdr.AbilityRows = []protocol.AbilityRowView{{
		Kind:  "triggered",
		Label: "A tapped and attacking Human for each opponent",
		Purpose: &protocol.PurposeView{
			Fires: "you_attack", Tokens: 1, CreatureTokens: 1, PerOpponent: true,
		},
	}}
	angel := creature(cardID(5), 0, "Valkyrie", 3, 3, keywords("flying"))
	angel.ManaCost = "{2}{W}"
	seat := newSeat(0, withHand(angel))
	seat.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{cmdr}}
	var bf []protocol.CardView
	for i := range 3 {
		bf = append(bf, planForest(cardID(30+i)))
	}
	v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)}, withBattlefield(bf...))
	in := input(0, v,
		passMove(0),
		castMove(t, 0, angel.InstanceID, "Cast Valkyrie"),
		commandCastMove(t, 0, cmdr.InstanceID, "Cast Adeline"),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Adeline" {
		t.Errorf("chose %q, want the commander: three Humans a swing outweigh the bigger body", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceCommandZoneRows = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "Cast Valkyrie" {
		t.Errorf("rows off: chose %q, want the bare-body pick Cast Valkyrie", got)
	}
	if heuristic.BaselineConfig().PriceCommandZoneRows {
		t.Fatal("baseline must read the commander without its command zone rows")
	}
}
