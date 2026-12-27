package heuristic_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// waitmain_hand_test.go is #6700's Config.WaitForMainFromHand
// (waitmain_hand.go): a play from hand that costs mana waits for the
// bot's first main phase, whatever gives it instant speed.

func upkeepHandPlays() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.WaitForMainFromHand = false
	return heuristic.NewWithConfig(c)
}

// handTable is a window with seven lands, `hand` in the bot's hand and
// `theirs` on seat 1's board.
func handTable(hand protocol.CardView, theirs []protocol.CardView, move legal.Move, opts ...func(*protocol.GameView)) aiseat.Input {
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(hand)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(append([]protocol.CardView{}, theirs...), manaLands(7, 0, 100)...)...),
	)
	for _, o := range opts {
		o(&v)
	}
	return input(0, v, passMove(0), move)
}

func withMana(m legal.Move, cost string) legal.Move {
	m.Cost = &legal.MoveCost{Mana: cost}
	return m
}

// withParam sets one more key of a move's params.
func withParam(t *testing.T, m legal.Move, key string, val any) legal.Move {
	t.Helper()
	obj := map[string]any{}
	if err := json.Unmarshal(m.Params, &obj); err != nil {
		t.Fatal(err)
	}
	obj[key] = val
	m.Params = mustJSON(t, obj)
	return m
}

func rowMove(t *testing.T, src, label string, targets ...map[string]string) legal.Move {
	t.Helper()
	params := map[string]any{"source_card_id": src, "ability_index": 0}
	if len(targets) > 0 {
		params["targets"] = targets
	}
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(src), Params: mustJSON(t, params),
	}
}

func onStep(step string) func(*protocol.GameView) { return withTurn(9, 0, step) }

const passIt = "Pass priority"

func wantPick(t *testing.T, name string, in aiseat.Input, on, off string) {
	t.Helper()
	wantPickWith(t, name, in, heuristic.DefaultConfig(), on, off)
}

// wantPickWith is wantPick from Config base.
func wantPickWith(t *testing.T, name string, in aiseat.Input, base heuristic.Config, on, off string) {
	t.Helper()
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(base), in)); got != on {
		t.Errorf("%s: chose %q, want %q", name, got, on)
	}
	base.WaitForMainFromHand = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(base), in)); got != off {
		t.Errorf("%s: with WaitForMainFromHand off chose %q, want %q", name, got, off)
	}
}

// judged-5484c787-1416-s0: Kianne gave Thelonite Hermit flash.
func TestACastGivenFlashWaitsForTheMainPhase(t *testing.T) {
	const cast = "Cast Big Dragon"
	dragon := bigSpell(cardID(20))
	move := withMana(castMove(t, 0, dragon.InstanceID, cast), "{4}{R}{R}")
	table := func(m legal.Move, opts ...func(*protocol.GameView)) aiseat.Input {
		return handTable(dragon, nil, m, opts...)
	}
	for _, step := range []string{"upkeep", "draw"} {
		in := table(move, onStep(step))
		wantPick(t, step, in, passIt, cast)
		if d := decide(t, heuristic.New(), in); !strings.HasPrefix(d.Reason, "wait for the main phase") {
			t.Errorf("%s: passed with reason %q, want it to say it waits for the main phase", step, d.Reason)
		}
	}
	wantPick(t, "own main phase", table(move, onStep("precombat_main")), cast, cast)
	wantPick(t, "an added upkeep with no main phase left",
		table(move, onStep("upkeep"), withUpcoming("end", "cleanup")), cast, cast)
	// The cast costs no mana, so it spends nothing the main phase wants.
	wantPick(t, "a free cast", table(castMove(t, 0, dragon.InstanceID, cast), onStep("upkeep")), cast, cast)
	// CR 702.94a: the main phase does not offer the miracle.
	wantPick(t, "a miracle cast",
		table(withMana(withParam(t, castMove(t, 0, dragon.InstanceID, cast), "alternative_cost", "miracle"), "{R}"), onStep("draw")), cast, cast)
}

// An instant with miracle (CR 702.94a): the gate read it as any instant
// and held it past its only window. The same card at its mana cost still
// waits, with the switch on or off.
func TestAMiracleInstantIsCastInTheDrawStep(t *testing.T) {
	const cast = "Cast Sudden Insight"
	insight := spell(cardID(20), 0, "Sudden Insight", "{4}{U}")
	insight.Purpose = &protocol.PurposeView{Draws: 4}
	plain := withMana(castMove(t, 0, insight.InstanceID, cast), "{4}{U}")
	miracle := withMana(withParam(t, plain, "alternative_cost", "miracle"), "{U}")
	wantPick(t, "miracle", handTable(insight, nil, miracle, onStep("draw")), cast, passIt)
	wantPick(t, "its mana cost", handTable(insight, nil, plain, onStep("draw")), passIt, passIt)
}

// judged-0c5ca041-443-s3: Shark Typhoon cycled in the draw step. The
// test is the wait, not what cycling a castable six-drop is worth, which
// #8649's PriceHandDiscardRows charges (hand_discard_row.go): it runs
// with that switch off.
func TestCyclingWaitsForTheMainPhase(t *testing.T) {
	const cycle = "Cycle"
	base := heuristic.DefaultConfig()
	base.PriceHandDiscardRows = false
	wantPick := func(t *testing.T, name string, in aiseat.Input, on, off string) {
		t.Helper()
		wantPickWith(t, name, in, base, on, off)
	}
	card := withHandRow(spell(cardID(20), 0, "Shark Typhoon", "{5}{U}"), "{X}{1}{U}", &protocol.PurposeView{Draws: 1})
	in := func(opts ...func(*protocol.GameView)) aiseat.Input {
		return handTable(card, nil, withParam(t, rowMove(t, card.InstanceID, cycle), "x_value", 3), opts...)
	}
	for _, step := range []string{"upkeep", "draw"} {
		wantPick(t, step, in(onStep(step)), passIt, cycle)
	}
	wantPick(t, "own main phase", in(onStep("precombat_main")), cycle, cycle)
	wantPick(t, "the end step before its turn", in(withTurn(9, 3, "end")), cycle, cycle)
	wantPick(t, "an opponent's spell to answer",
		in(onStep("draw"), withStack(spell(cardID(9), 1, "Divination", "{2}{U}"))), cycle, cycle)
}

// An upkeep-only activation has no main-phase window: it is not held.
func TestAnUpkeepOnlyActivationIsNotHeld(t *testing.T) {
	const use = "Draw three"
	well := protocol.CardView{
		InstanceID: cardID(1), Name: "Arcane Well", TypeLine: "Artifact", KnownByYou: true,
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, ManaCost: "{3}", TapCost: true, Purpose: &protocol.PurposeView{Draws: 3},
			Label: "{3}, {T}: Draw three cards. Activate only during your upkeep.",
		}},
	}
	in := handTable(land(cardID(2), 0), []protocol.CardView{well}, rowMove(t, well.InstanceID, use), onStep("upkeep"))
	wantPick(t, "upkeep", in, use, passIt)
}

// Channel at a permanent that punishes the draw goes before the draw
// (removesDrawPunisher, for a row).
func TestChannelAnswersADrawPunisherBeforeTheDraw(t *testing.T) {
	const channel = "Channel"
	card := withHandRow(land(cardID(20), 0), "{1}{G}", &protocol.PurposeView{Answers: &[]string{"remove"}})
	foe := creature(cardID(1), 1, "Punisher", 4, 5, func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "opponent_draw"}}}
	})
	at := func(step string) aiseat.Input {
		return handTable(card, []protocol.CardView{foe}, rowMove(t, card.InstanceID, channel, cardTarget(foe.InstanceID)), onStep(step))
	}
	wantPick(t, "upkeep", at("upkeep"), channel, channel)
	wantPick(t, "draw step, the draw is done", at("draw"), passIt, channel)
}

func TestBaselinePlaysFromHandInItsUpkeep(t *testing.T) {
	if heuristic.BaselineConfig().WaitForMainFromHand {
		t.Error("BaselineConfig holds hand plays for the main phase; it is the pre-S66 heuristic")
	}
}
