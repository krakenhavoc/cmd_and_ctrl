package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// exile_hold.go is Config.HoldLastingExileCasts (#10351): an instant the
// bot may cast from exile for as long as it stays exiled is a hold card.
//
// bot386, seed 38610401, round 8: Gonti, Canny Acquisitor had exiled an
// opponent's Putrefy, castable with any mana while it stays exiled. With
// Putrefy the top price (+16.06) the bot cast Phyrexian Arena (+1.50),
// also from exile, with the mana Putrefy needed, and passed every window
// of the opponents' turns with nothing to cast. Putrefy was held for 20
// windows and never cast. holdCards skipped it: a cast from any zone but
// the hand was no hold card, so holdUp had nothing to weigh against the
// Arena.
//
// A grant that ends this turn is not a hold: expiring_cast.go and
// turn_grant_hold.go cast it first (#8253). One that closes when priority
// passes (once_offered.go), one under a condition the view says is unmet,
// and one that is someone else's are left out too. What is left is the
// card in hand's case: castable on the opponents' turns, so its mana is
// worth keeping open as the same card's would be.

// A grant that lets mana of any type pay (Gonti's) is held at its total
// as generic mana: the open sources pay it whatever their colours.

// permissionWhileExiled is protocol's ExilePlayView.Until for a grant that
// lasts while the card stays exiled.
const permissionWhileExiled = "while_exiled"

// lastingExileHold reports whether cp casts a card from exile under the
// bot's own grant that lasts while it stays exiled (see the file
// comment). The caller checks the card is an instant.
func (p *Policy) lastingExileHold(st *state, cp castParams) bool {
	if !p.cfg.HoldLastingExileCasts || cp.FromZone != "exile" {
		return false
	}
	card := st.castCard(cp)
	if card == nil || card.ExilePlay == nil {
		return false
	}
	g := card.ExilePlay
	return g.Player == st.me && !g.ClosesOnPass && !g.ConditionUnmet && g.Until == permissionWhileExiled
}

// exileHoldCost is cost as a lasting exile hold pays it: all generic when
// the grant lets mana of any type be spent, as it is unchanged otherwise.
func (p *Policy) exileHoldCost(st *state, cp castParams, card *protocol.CardView, cost manaCost) manaCost {
	if !p.lastingExileHold(st, cp) || card == nil || card.ExilePlay == nil || !card.ExilePlay.AnyColor {
		return cost
	}
	return manaCost{generic: cost.total(), admits: cost.admits}
}
