package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_put_board.go is Config.ExilePutsByBoard (#7643): an exiled card
// that a prompt puts onto the battlefield is priced by the permanent it
// becomes, and by the creature its own enters trigger brings back.
//
// exile_put.go priced both of Winter, Cynical Opportunist's picks with
// cardValue, the price of a card still to be cast. That reads the bot's
// untapped mana, and Winter asks at the end step with the lands tapped, so
//
//   - every permanent worth more than a mana was discounted as "can't cast
//     it for a while", and a land read as one of the first few: a tenth
//     mana source went in over Carrion Grub at 9 life
//     (judged-7bd6bdf4-1205-s2);
//   - Metamorphosis Fanatic was its body alone. Exiling Titania and
//     putting her in left the Fanatic behind, where the Fanatic with
//     Titania still in the graveyard is both (judged-15383311-1401-s3).
//
// An enchantment that is neither a creature nor an Aura is worth only what
// its rows do, and those are the rows an exiled card hides. By mana value
// alone Black Market Connections lost to a 0/5 Carrion Grub at 39 life
// (judged-0970e17d-841-s2), so it is credited a card (Weights.Hand) for
// what it will do while it stays: more than a body with no power, less
// than an attacker.
//
// The size of the exiled set is priced as before (exiledYardCost).

// returnsOwnCreature is the text of a row that takes any creature card
// back from its controller's graveyard. A row that names a narrower card
// ("Vampire or Wizard") or another graveyard is not read: the bot cannot
// tell which cards it reaches.
const returnsOwnCreature = "target creature card from your graveyard to the battlefield"

// exiledPutWorth is the price of card c put onto the battlefield from
// exile. The ability rows are left out, because an exiled card does not
// show them: Winter's exile pick reads the card in the graveyard, where
// it does, and has to foresee what the put after it will choose.
func (p *Policy) exiledPutWorth(st *state, c *protocol.CardView, tapped bool) float64 {
	if !p.cfg.ExilePutsByBoard {
		return st.cardValue(p.cfg, c)
	}
	if isLand(c) {
		return p.putGain(st, c, tapped)
	}
	bare := *c
	bare.AbilityRows = nil
	v := p.returnedPermanentValue(st, &bare)
	if isType(c, "enchantment") && !isCreature(c) && !strings.Contains(c.TypeLine, "Aura") {
		// Its rows are all it does, and they are hidden here.
		v += st.w.Hand
	}
	return v
}

// enterReturnWorth is the best creature card c's enters trigger brings
// back from the bot's graveyard once the cards named in gone have left
// it. c is the graveyard's own copy, which shows its rows.
func (p *Policy) enterReturnWorth(st *state, c *protocol.CardView, gone map[string]bool) float64 {
	if !p.cfg.ExilePutsByBoard || c == nil || st.seat == nil || !returnsCreatureOnEntry(c) {
		return 0
	}
	best := 0.0
	for i := range st.seat.Graveyard.Cards {
		g := &st.seat.Graveyard.Cards[i]
		if g.InstanceID == c.InstanceID || gone[g.InstanceID] || !isCreature(g) {
			continue
		}
		best = max(best, p.returnedPermanentValue(st, g))
	}
	return best
}

// returnsCreatureOnEntry reports whether creature card c declares a
// reanimation on a triggered row that says no other time it fires. A row
// with no Fires is its card's enters trigger, as teamPumpOf reads one.
func returnsCreatureOnEntry(c *protocol.CardView) bool {
	if !isCreature(c) {
		return false
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Dies || r.Purpose == nil || r.Purpose.Fires != "" || r.Purpose.Targets == nil ||
			!strings.Contains(strings.ToLower(r.Label), returnsOwnCreature) {
			continue
		}
		for _, t := range *r.Purpose.Targets {
			if t.Reanimates && t.ReturnTerms == nil {
				return true
			}
		}
	}
	return false
}
