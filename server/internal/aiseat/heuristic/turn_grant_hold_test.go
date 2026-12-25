package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// turn_grant_hold_test.go is #8253's Config.TurnGrantsSkipHolds: on the
// bot's own turn a cast it may make only this turn is not held for a
// later turn.

// turnGrantTable is data93's seed 9393203, round 7, cut down: the bot's
// own main phase, an instant removal spell it may cast from zone only
// this turn (Mission Briefing's grant from the graveyard, Aminatou's
// Augury's from exile), and an Ogre at seat 1 that is in no combat. until
// is the grant's end.
func turnGrantTable(t *testing.T, zone, until string, active int, step string, extra ...viewOpt) (in aiseat.Input, castLabel string) {
	t.Helper()
	ogre := creature(cardID(1), 1, "Ogre", 3, 3)
	mine := cardID(20)
	removal := myMortify(mine)
	removal.ExilePlay = &protocol.ExilePlayView{Player: seatID(0).String(), CastOnly: true, Until: until}
	removal.CastableHere = true
	me := newSeat(0)
	opts := []viewOpt{withBattlefield(append([]protocol.CardView{ogre}, manaLands(3, 0, 100)...)...), withTurn(9, active, step)}
	opts = append(opts, extra...)
	if zone == "graveyard" {
		me = newSeat(0, withGraveyardCards(removal))
	} else {
		opts = append(opts, withExile(removal))
	}
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2)}, opts...)
	v.Turn.PriorityHolder = 0
	label := "Cast Mortify from " + zone + " targeting Ogre"
	cast := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: label, Source: uuid.MustParse(mine),
		Params: mustJSON(t, map[string]any{"instance_id": mine, "from_zone": zone, "alternative_cost": "granted-cost",
			"targets": []map[string]string{cardTarget(ogre.InstanceID)}}),
	}
	return input(0, v, passMove(0), cast), label
}

func TestThisTurnGrantIsCastNotHeldForALaterTurn(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.TurnGrantsSkipHolds = false })
	for _, tc := range []struct {
		name   string
		zone   string
		until  string
		active int
		step   string
		cast   bool // with the switch on
		extra  []viewOpt
	}{
		{"Mission Briefing's graveyard cast in my first main phase", "graveyard", "end_of_turn", 0, "precombat_main", true, nil},
		{"Aminatou's Augury's exile cast in my second main phase", "exile", "end_of_turn", 0, "postcombat_main", true, nil},
		{"a grant that lasts past this turn is still held", "exile", "while_exiled", 0, "postcombat_main", false, nil},
		{"on an opponent's turn the hold still reads it", "exile", "end_of_turn", 1, "precombat_main", false, nil},
		// The stack resolves inside this turn: a hold that waits for it
		// (judged-5b23f877-3098-s2) is left alone.
		{"its own spell on the stack", "exile", "end_of_turn", 0, "precombat_main", false,
			[]viewOpt{withStack(spell(cardID(30), 0, "Divination", "{2}{U}"))}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := turnGrantTable(t, tc.zone, tc.until, tc.active, tc.step, tc.extra...)
			d := decide(t, off, in)
			if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
				t.Fatalf("with the switch off the heuristic chose %q (%q), want the hold's pass: the test shows nothing", got, d.Reason)
			}
			d = decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.cast && got != label {
				t.Errorf("chose %q (%q), want %q: no later turn offers it", got, d.Reason, label)
			}
			if !tc.cast && got == label {
				t.Errorf("cast %q (%q), want it held", label, d.Reason)
			}
		})
	}
	if heuristic.BaselineConfig().TurnGrantsSkipHolds {
		t.Fatal("baseline must hold a this-turn grant as before")
	}
}
