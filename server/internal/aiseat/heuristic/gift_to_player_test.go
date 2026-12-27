package heuristic_test

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// gift_to_player_test.go covers Config.GiftsPickWhoGains (#9157) at the
// policy: prices on the issue's board. aiseat's gift_to_player_game_test.go
// casts the real cards.

func noGifts(c *heuristic.Config) { c.GiftsPickWhoGains = false }

const giftAt = "Cast the gift targeting heuristic"

// giftOffers is the issue's board, the bot on myLife with the card in hand and
// a cast at each of the four seats on offer.
func giftOffers(t *testing.T, myLife, x int, typeLine string, purpose *protocol.PurposeView) aiseat.Input {
	t.Helper()
	id := cardID(1)
	c := spell(id, 0, "Gift", "{X}{G}")
	c.TypeLine, c.Purpose = typeLine, purpose
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(myLife), withHand(c)), newSeat(1, withLife(57)), newSeat(2, withLife(31)), newSeat(3, withLife(30)),
	}, withBattlefield(append(manaLands(6, 0, 40), leadersBoard()...)...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0))
	for i := range 4 {
		in.Moves = append(in.Moves, legal.Move{
			Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: giftAt + string(rune('0'+i)), Source: uuid.MustParse(id),
			Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x, "targets": []map[string]string{playerTarget(i)}}),
		})
	}
	return in
}

func giftPrices(t *testing.T, p *heuristic.Policy, in aiseat.Input) (out [4]float64) {
	t.Helper()
	for i := range out {
		out[i] = rankValue(t, p, in, giftAt+string(rune('0'+i)))
	}
	return out
}

func TestGiftsPickWhoGainsSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().GiftsPickWhoGains || heuristic.BaselineConfig().GiftsPickWhoGains {
		t.Error("want GiftsPickWhoGains on in DefaultConfig and off in BaselineConfig")
	}
}

const (
	giftSorcery = "Sorcery"
	giftAura    = "Enchantment — Aura"
)

// Life for an X or for each creature costs and pays what the same life
// printed as a number does: the board has four creatures.
func TestCountedLifeIsPricedAsThatMuchLife(t *testing.T) {
	for _, myLife := range []int{30, 8} {
		want := giftPrices(t, heuristic.New(), giftOffers(t, myLife, 4, giftSorcery, targetEntries(protocol.TargetPurposeView{LifeGain: 8})))
		for name, e := range map[string]protocol.TargetPurposeView{"twice X": {LifeGainPerX: 2}, "each creature": {LifeGainPerCreature: 2}} {
			got := giftPrices(t, heuristic.New(), giftOffers(t, myLife, 4, giftSorcery, targetEntries(e)))
			for i := range got {
				if math.Abs(got[i]-want[i]) > 1e-9 {
					t.Errorf("%s at %d life: seat %d %.2f, want %.2f", name, myLife, i, got[i], want[i])
				}
			}
			if !(got[0] > got[2] && got[2] > got[1]) {
				t.Errorf("%s at %d life: %.2f; want the bot first and the leader last", name, myLife, got)
			}
		}
	}
}

// X=0 gives nobody anything, so no seat is offered it.
func TestAGiftOfNothingIsHeld(t *testing.T) {
	in := giftOffers(t, 8, 0, giftSorcery, targetEntries(protocol.TargetPurposeView{LifeGainPerX: 1}))
	if d := decide(t, heuristic.New(), in); in.Moves[d.Index].Kind != legal.KindPass {
		t.Errorf("chose %q", in.Moves[d.Index].Label)
	}
}

// Switched off, every newly declared card is priced as it was undeclared.
func TestGiftsSwitchedOffArePricedUndeclared(t *testing.T) {
	entry := func(e protocol.TargetPurposeView) *protocol.PurposeView { return targetEntries(e) }
	for name, tc := range map[string]struct {
		typeLine string
		purpose  *protocol.PurposeView
	}{
		"X life":          {giftSorcery, entry(protocol.TargetPurposeView{LifeGainPerX: 1})},
		"creature life":   {giftSorcery, entry(protocol.TargetPurposeView{LifeGainPerCreature: 2})},
		"basics":          {giftSorcery, entry(protocol.TargetPurposeView{UntapsBasics: true})},
		"upkeeps":         {giftAura, &protocol.PurposeView{Aura: "benefit", EnchantedPlayerUpkeeps: 1}},
		"beginning phase": {giftAura, &protocol.PurposeView{Aura: "benefit", EnchantedPlayerUpkeeps: 1, EnchantedPlayerDraws: 1}},
	} {
		off := withConfig(noGifts)
		got := giftPrices(t, off, giftOffers(t, 30, 4, tc.typeLine, tc.purpose))
		want := giftPrices(t, off, giftOffers(t, 30, 4, tc.typeLine, nil))
		if got != want {
			t.Errorf("%s: %.2f declared, %.2f undeclared", name, got, want)
		}
		if got[1] <= got[0] {
			t.Errorf("%s: %.2f; the leader is no longer the pick with the switch off", name, got)
		}
	}
}

// Harm keeps its price and its leader premium: declared, undeclared, and a
// true Curse.
func TestHarmPicksKeepTheirPrice(t *testing.T) {
	for name, tc := range map[string]struct {
		typeLine string
		purpose  *protocol.PurposeView
	}{
		"undeclared":  {giftSorcery, nil},
		"life loss":   {giftSorcery, targetEntries(protocol.TargetPurposeView{LifeLoss: 3})},
		"discard":     {giftSorcery, targetEntries(protocol.TargetPurposeView{Discards: 2})},
		"X damage":    {giftSorcery, targetEntries(protocol.TargetPurposeView{DamageIsX: true})},
		"curse":       {giftAura, nil},
		"curse, harm": {giftAura, &protocol.PurposeView{Aura: "harm"}},
	} {
		in := giftOffers(t, 30, 4, tc.typeLine, tc.purpose)
		if on, off := giftPrices(t, heuristic.New(), in), giftPrices(t, withConfig(noGifts), in); on != off {
			t.Errorf("%s: %.2f with the switch, %.2f without", name, on, off)
		}
	}
}

// The same Aura put onto the battlefield without being cast (CR 303.4f).
func TestAHelpfulAuraEntersOnTheBot(t *testing.T) {
	prompt := protocol.PendingChoiceView{ID: "aura-host-3", Kind: "aura_host", Chooser: seatID(0).String(), AuraPurpose: "benefit"}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(57)), newSeat(2, withLife(30))},
		withBattlefield(leadersBoard()[:2]...), withChoice(prompt))
	in := input(0, v)
	for i, l := range []string{"me", "the leader", "the other"} {
		in.Moves = append(in.Moves, choiceMove(t, 0, prompt.ID, l, map[string]any{"target": playerTarget(i)}))
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "me" {
		t.Errorf("chose %q, want the bot", got)
	}
	if got := chose(t, in, decide(t, withConfig(noGifts), in)); got != "the leader" {
		t.Errorf("switch off chose %q, want the leader as before", got)
	}
}

// Two opponents behind the leader price alike without the tie-break, and the
// first listed got the gift: declared on the row, and read from its label.
func TestATriggersGiftBreaksTiesTowardTheLeastThreat(t *testing.T) {
	declared := triggeredRows(creature(cardID(2), 0, "Giver", 3, 3), "you and target opponent each draw a card")
	declared.AbilityRows[0].Purpose = targetEntries(protocol.TargetPurposeView{Draws: 1})
	for name, src := range map[string]protocol.CardView{
		"declared": declared, "label": creature(cardID(2), 0, "Ms. Bumbleflower", 1, 5),
	} {
		label := bumbleflowerLabel
		if name == "declared" {
			label = "you and target opponent each draw a card"
		}
		v := giftBoard(0, src, label)
		v.Seats = []protocol.PlayerView{newSeat(0), newSeat(1, withLife(57)), newSeat(2, withLife(31)), newSeat(3, withLife(30))}
		v.Battlefield.Cards = append([]protocol.CardView{src}, leadersBoard()...)
		moves := playerPickMoves(t, 1, 2, 3)
		if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
			t.Errorf("%s: picked %d (%s), want the seat with the least board", name, i, why)
		}
		if i, why := decideOn(t, withConfig(noGifts), v, moves...); i != 1 {
			t.Errorf("%s: switch off picked %d (%s), want the first seat behind the leader", name, i, why)
		}
	}
}
