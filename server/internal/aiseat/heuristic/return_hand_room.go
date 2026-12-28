package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// return_hand_room.go is Config.ReturnReadsHandRoom (#8136): a regrowth
// row such as Phyrexian Reclamation's "{1}{B}, Pay 2 life: Return target
// creature card from your graveyard to your hand", activated on the bot's
// own turn when the card it returns would be discarded at that turn's
// cleanup (CR 514.1).
//
// The row's pick is priced at the card's worth in hand (graveyard_to_hand.go,
// returned_card.go), whatever the hand holds. bot102's mkc-revenant-recon
// seat returned a creature with Phyrexian Reclamation on four turns running
// (seed 10200303, rounds 7 to 10), each time into a hand of six to eight
// cards with the turn's last mana, and each cleanup discarded a card (Teval's
// Judgment, Disinformation Campaign, Cemetery Reaper, Sinister Starfish). On
// seed 10200307 round 9 it stacked three returns in its upkeep on a hand of
// four, tapping out before its draw, and discarded Eldrazi Confluence. The
// 2 life and two mana of each bought nothing.
//
// With the switch on, on the bot's own turn, an activation that does nothing
// but return the bot's own graveyard cards to its hand ranks below the pass
// when the hand has no room for them through the cleanup. The room is the
// maximum hand size less the cards held, less the returns of the same source
// already on the stack and the draw step's card still to come, plus one play
// the bot can still make after paying for the activation: a land drop with a
// land in hand, or a card in hand or the command zone that the mana left
// pays for. drawRoom (draw_value.go) assumes that play on every turn; a
// regrowth paid with the turn's last mana is the case where it isn't made.
func (p *Policy) returnPastHandRoom(st *state, m legal.Move, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets []targetRef) bool {
	if !p.cfg.ReturnReadsHandRoom || !st.myTurn || st.seat == nil || st.seat.MaxHandSize < 0 || src == nil {
		return false
	}
	if !toHandOnlyRow(row) || len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		if c := st.graveyard[t.ID]; c == nil || c.Owner != st.me {
			return false
		}
	}
	held := st.seat.Hand.Count + st.pendingReturnsFrom(src.InstanceID)
	switch st.view.Turn.Step {
	case "untap", "upkeep":
		held++ // the draw step's card
	}
	return st.seat.MaxHandSize-held+st.playLeftThisTurn(st.myMana-st.manaSpentBy(m)) <= 0
}

// playLeftThisTurn is 1 when the bot can still play a card this turn with
// `mana` to spend, and 0 otherwise: a land drop with a land in hand, or a
// card in hand or the command zone the mana pays for.
func (st *state) playLeftThisTurn(mana int) int {
	if st.landDropsLeft() > 0 {
		for i := range st.seat.Hand.Cards {
			if isLand(&st.seat.Hand.Cards[i]) {
				return 1
			}
		}
	}
	if st.biggestCastWithin(mana) > 0 {
		return 1
	}
	return 0
}

// toHandOnlyRow reports whether row does nothing but return its picks to
// their owner's hand: every declared target entry is a bare to_hand, and
// the purpose prices nothing else.
func toHandOnlyRow(row *protocol.ActivatedAbilityView) bool {
	if row == nil || row.Modes != nil || row.Purpose == nil || row.Purpose.Targets == nil || len(*row.Purpose.Targets) == 0 {
		return false
	}
	rest := *row.Purpose
	rest.Targets = nil
	if rest.Priced() {
		return false
	}
	for _, e := range *row.Purpose.Targets {
		if e != (protocol.TargetPurposeView{Slot: e.Slot, ToHand: true}) {
			return false
		}
	}
	return true
}

// pendingReturnsFrom counts the bot's activated abilities of source id on
// the stack: returns already paid for, whose cards reach the hand first.
func (st *state) pendingReturnsFrom(id string) int {
	n := 0
	for i := range st.view.StackItems {
		if it := &st.view.StackItems[i]; it.Controller == st.me && it.SourceCardID == id && it.Kind == "activated" {
			n++
		}
	}
	return n
}
