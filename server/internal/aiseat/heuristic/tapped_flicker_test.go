package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tapped_flicker_test.go is #9691's Config.TappedFlickers: Eldrazi Displacer
// at a table with a teammate, and as the tap it is.

const displacerRow = "{2}{C}: Exile another target creature, then return it to the battlefield tapped under its owner's control."

func flickerer(label string) protocol.CardView {
	return creature(cardID(1), 0, "Eldrazi Displacer", 3, 3, sick(), func(c *protocol.CardView) {
		c.ManaCost = "{2}{W}"
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: label, ManaCost: "{2}{C}",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Flickers: true}}}}}
	})
}

// flickerInput offers a pass, then label's row at each of targets.
func flickerInput(t *testing.T, label string, active int, step string, seats []protocol.PlayerView, board []protocol.CardView, targets ...string) aiseat.Input {
	t.Helper()
	bf := []protocol.CardView{flickerer(label), land(cardID(70), 0), land(cardID(71), 0), land(cardID(72), 0)}
	v := newView(seats, withBattlefield(append(bf, board...)...), withTurn(8, active, step))
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0)}
	for _, id := range targets {
		moves = append(moves, legal.Move{
			Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label: "flicker " + id, Source: uuid.MustParse(cardID(1)),
			Params: mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0,
				"targets": []map[string]string{cardTarget(id)}}),
		})
	}
	return input(0, v, moves...)
}

func flickerPolicies() (on, off *heuristic.Policy) {
	return heuristic.New(), withConfig(func(c *heuristic.Config) { c.TappedFlickers = false })
}

// The team's first main phase: the teammate's attacker, a token or a card, is
// a cost, and the opposing blocker in front of it is the pick.
func TestDisplacerTapsTheBlockerNotTheTeammatesAttacker(t *testing.T) {
	on, off := flickerPolicies()
	blocker := creature(cardID(10), 2, "Giant", 3, 5)
	for _, kind := range [][]cardOpt{nil, {tokenOpt}} {
		ox := creature(cardID(2), 1, "Ox", 4, 4, kind...)
		in := flickerInput(t, displacerRow, 0, "precombat_main", twoTeams(), []protocol.CardView{ox, blocker}, cardID(2), cardID(10))
		if got := decide(t, on, in).Index; got != 2 {
			t.Errorf("token %v: chose move %d, want the opposing blocker", ox.IsToken, got)
		}
		if v := moveValue(t, on, in, 1); v >= 0 {
			t.Errorf("token %v: the teammate's attacker is worth %.2f, want a cost", ox.IsToken, v)
		}
		if got := decide(t, off, in).Index; got == 2 {
			t.Errorf("token %v: with the switch off it already chose the blocker", ox.IsToken)
		}
	}
}

// The same tap with no teammate: before the bot's own attack, and before an
// opponent's when nothing at home blocks the attacker.
func TestDisplacerIsATap(t *testing.T) {
	on, off := flickerPolicies()
	mine := creature(cardID(3), 0, "Bear", 4, 4)
	giant := func(opts ...cardOpt) []protocol.CardView {
		return []protocol.CardView{mine, creature(cardID(10), 1, "Giant", 5, 5, append(opts, keywords("flying"))...)}
	}
	enters := func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "When Giant enters, draw a card.", Enters: true}}
	}
	back := "{2}{C}: Exile another target creature, then return it to the battlefield under its owner's control."
	for _, tc := range []struct {
		name, label string
		active      int
		step        string
		board       []protocol.CardView
		want        int
	}{
		{"its blocker", displacerRow, 0, "precombat_main", giant(), 1},
		{"their attacker", displacerRow, 1, "begin_combat", giant(), 1},
		{"a tapped creature", displacerRow, 1, "begin_combat", giant(tapped()), 0},
		{"a defender", displacerRow, 1, "begin_combat", giant(keywords("defender")), 0},
		{"one just cast", displacerRow, 1, "begin_combat", giant(sick()), 0},
		{"a declared attacker", displacerRow, 1, "declare_attackers", giant(tapped(), attacking(0)), 0},
		{"a vigilant declared attacker", displacerRow, 1, "declare_attackers", giant(keywords("vigilance"), attacking(0)), 0},
		{"its blocker after combat", displacerRow, 0, "postcombat_main", giant(), 0},
		{"one that enters again", displacerRow, 0, "precombat_main", giant(enters), 0},
		{"a flicker that returns it untapped", back, 0, "precombat_main", giant(), 0},
	} {
		in := flickerInput(t, tc.label, tc.active, tc.step, duelAt(8), tc.board, cardID(10))
		if got := decide(t, on, in).Index; got != tc.want {
			t.Errorf("%s: chose move %d, want %d", tc.name, got, tc.want)
		}
		if got := decide(t, off, in).Index; got != 0 {
			t.Errorf("%s: with the switch off chose move %d, want a pass", tc.name, got)
		}
	}
}

// The bot's own attacker is charged the attack it gives up.
func TestDisplacerChargesTheBotsOwnTap(t *testing.T) {
	on, off := flickerPolicies()
	in := flickerInput(t, displacerRow, 0, "precombat_main", duelAt(20), []protocol.CardView{creature(cardID(3), 0, "Bear", 4, 4)}, cardID(3))
	if a, b := moveValue(t, on, in, 1), moveValue(t, off, in, 1); a >= b {
		t.Errorf("its own attacker: %.2f on, %.2f off; want less with the switch on", a, b)
	}
	// An opposing token is still exiled for good.
	in = flickerInput(t, displacerRow, 0, "precombat_main", duelAt(20), []protocol.CardView{creature(cardID(10), 1, "Dragon", 4, 4, tokenOpt)}, cardID(10))
	if a, b := moveValue(t, on, in, 1), moveValue(t, off, in, 1); a != b || a < 1 {
		t.Errorf("an opposing token: %.2f on, %.2f off; want the same removal price", a, b)
	}
}

func TestTappedFlickersIsOffInTheBaseline(t *testing.T) {
	if !heuristic.DefaultConfig().TappedFlickers || heuristic.BaselineConfig().TappedFlickers {
		t.Error("want TappedFlickers on in the defaults and off in the baseline")
	}
}

// A teammate's creature targeted by the teammate's own trigger is not under
// threat, and one under an opponent's removal is worth saving. Seed 9691100's
// run, turn 9: Ms. Bumbleflower's own counter trigger was read as removal.
func TestDisplacerReadsWhoTargetsTheTeammatesCreature(t *testing.T) {
	on, _ := flickerPolicies()
	flower := creature(cardID(2), 1, "Ms. Bumbleflower", 1, 5)
	at := func(sp *protocol.CardView, it protocol.StackItemView) float64 {
		in := flickerInput(t, displacerRow, 0, "precombat_main", twoTeams(), []protocol.CardView{flower}, cardID(2))
		if sp != nil {
			in.View.Stack.Cards = []protocol.CardView{*sp}
		}
		in.View.StackItems = []protocol.StackItemView{it}
		return moveValue(t, on, in, 1)
	}
	own := protocol.StackItemView{ID: cardID(90), Kind: "triggered", Controller: seatID(1).String(), SourceCardID: cardID(2),
		Label: "a +1/+1 counter on target creature", Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(2)}}}
	if v := at(nil, own); v > 0 {
		t.Errorf("under the teammate's own trigger the flicker is worth %.2f, want nothing", v)
	}
	sp, it := bolt(2, cardID(91), cardID(2), 5)
	if v := at(&sp, it); v < 1 {
		t.Errorf("under an opponent's removal the flicker is worth %.2f, want the save", v)
	}
}
