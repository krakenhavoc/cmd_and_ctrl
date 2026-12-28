package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_steals.go is Config.PriceHeldSteals (#8307, bot134): an opposing
// permanent that holds one of the bot's own cards "for as long as" it
// stays is worth, to the bot's removal, the card that comes back too.
//
// Sower of Temptation: "When this creature enters, gain control of target
// creature for as long as this creature remains on the battlefield." Its
// removal was priced as a 2/2 flier, and the bot's own stolen creature as
// any opposing creature. So in bot134's games the bot aimed its removal
// at its own card: Swords to Plowshares at its own commander Kamber
// (seed 13400103, turn 5), Abrade at its own Welcoming Vampire and Oko's
// +1 at its own commander Atraxa (13400203, turn 5), while the Sower, the
// pick that gives the card back, was legal each time.
//
// The view says which permanent holds a steal, not which card it holds.
// A holder is an opposing permanent with a row whose label gains control
// "for as long as" (Sower's spent enters row; Kellogg's activation), or a
// steal Aura (Purpose.Steals) attached to a card the bot owns. What it
// holds is that Aura's host, or the bot's most valuable card of the row's
// kind that the holder's controller controls: the steals the view can't
// tell apart (one that lasts for good, Thieving Skydiver's or Keiga's) are
// read as the holder's, once per holder. The card back is worth its
// removal from that opponent (cardTargetValue) and its board value on the
// bot's side.

// heldReturnValue is what removing c, an opposing permanent, gives back to
// the bot: the card c holds, off its controller's side and on the bot's.
// Zero with the switch off, for a permanent of the bot's own, and for one
// that holds nothing of the bot's.
func (st *state) heldReturnValue(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceHeldSteals || c == nil || c.Controller == st.me || st.heldPricing || st.targetsStay {
		return 0
	}
	h := st.heldCard(c)
	if h == nil {
		return 0
	}
	st.heldPricing = true
	defer func() { st.heldPricing = false }()
	back := *h
	back.Controller = st.me
	return max(st.cardTargetValue(cfg, h.InstanceID), 0) + st.permanentValue(&back)
}

// heldCard is the bot's own card that c holds, or nil.
func (st *state) heldCard(c *protocol.CardView) *protocol.CardView {
	if c.Purpose != nil && c.Purpose.Steals && c.AttachedTo != nil {
		if h := st.bf[c.AttachedTo.ID]; h != nil && h.Owner == st.me && h.Controller == c.Controller {
			return h
		}
		return nil
	}
	kind := heldKind(c)
	if kind == "" || st.view == nil {
		return nil
	}
	var best *protocol.CardView
	bestV := 0.0
	for i := range st.view.Battlefield.Cards {
		h := &st.view.Battlefield.Cards[i]
		if h.InstanceID == c.InstanceID || h.Owner != st.me || h.Controller != c.Controller || (kind != "permanent" && !anyType(h, []string{kind})) {
			continue
		}
		if v := st.w.permanentValue(h); best == nil || v > bestV {
			best, bestV = h, v
		}
	}
	return best
}

// heldKind is the card type a row of c's takes "for as long as" c stays
// ("Gain control of target creature for as long as this remains"):
// "creature", "artifact" or "permanent". Empty when no row says so.
func heldKind(c *protocol.CardView) string {
	for i := range c.AbilityRows {
		l := strings.ToLower(c.AbilityRows[i].Label)
		at := strings.Index(l, "gain control of ")
		if at < 0 || !strings.Contains(l[at:], "for as long as") {
			continue
		}
		rest := l[at:]
		for _, k := range []string{"creature", "artifact", "enchantment", "land", "planeswalker", "permanent"} {
			if strings.Contains(rest, k) {
				return k
			}
		}
	}
	return ""
}

// keepsTargets sets targetsStay while a move whose label changes its pick
// on the battlefield is priced (Oko, Thief of Crowns' +1: "loses all
// abilities and becomes a green Elk"), and returns the reset. A holder
// that loses its abilities still holds: the steal is an effect of a
// trigger that has resolved, and it lasts while the holder stays.
func (st *state) keepsTargets(label string) func() {
	l := strings.ToLower(label)
	was := st.targetsStay
	st.targetsStay = strings.Contains(l, "loses all abilities") || strings.Contains(l, "becomes a")
	return func() { st.targetsStay = was }
}

// heldOwnLoss is what removing c, the bot's own card that an opponent's
// holder gives back, costs the bot: the card it would get back, at its
// board value on the bot's side. Zero with the switch off and for any
// card no opposing holder returns.
func (st *state) heldOwnLoss(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceHeldSteals || c == nil || c.Owner != st.me || c.Controller == st.me || st.view == nil || st.heldPricing {
		return 0
	}
	for i := range st.view.Battlefield.Cards {
		h := &st.view.Battlefield.Cards[i]
		if h.Controller != c.Controller || h.InstanceID == c.InstanceID {
			continue
		}
		if held := st.heldCard(h); held != nil && held.InstanceID == c.InstanceID {
			back := *c
			back.Controller = st.me
			return st.permanentValue(&back)
		}
	}
	return 0
}

// ownHeldValue is Config.PriceOwnHolders (#8317, bot134): what the bot
// loses beyond c when its own holder c dies, the opponent's card c holds
// "for as long as" it stays, at its board value on the bot's side.
//
// The bot priced its own Sower of Temptation as a 2/2 flier in combat. In
// seed 13400205's turn 11 it sent the Sower, holding Edgar Markov, at Ugin
// for 2 loyalty past Ugin's controller's untapped Atraxa (a 4/4 deathtouch
// flier), read as drawn by Edgar, who was attacking Ugin too. Atraxa
// blocked the Sower, and Edgar went back to his owner.
//
// With the switch on, an attacker's death and a blocker's death cost
// this too (attackValueOf, walkerAttackValue, blockerLoss), and an
// attacker that holds a card is exposed to a free blocker that kills it,
// whatever the other attackers draw. Zero with the switch off, for a
// permanent of an opponent's, and for one that holds nothing.
//
// #9468: and what c holds in exile "until it leaves", with that change's own
// switch (freed_exiles.go).
func (st *state) ownHeldValue(cfg Config, c *protocol.CardView) float64 {
	freed := st.freedExiles(cfg, c)
	if !cfg.PriceOwnHolders || c == nil || c.Controller != st.me || st.view == nil || st.heldPricing {
		return freed
	}
	kind := heldKind(c)
	if kind == "" {
		return freed
	}
	best := 0.0
	for i := range st.view.Battlefield.Cards {
		h := &st.view.Battlefield.Cards[i]
		if h.InstanceID == c.InstanceID || h.Owner == "" || h.Owner == st.me || h.Controller != st.me ||
			(kind != "permanent" && !anyType(h, []string{kind})) {
			continue
		}
		best = max(best, st.permanentValue(h))
	}
	return freed + best
}

// holderExposed reports whether atk, a holder of the bot's that holds a
// card, dies to one of blockers in a block of its own (#8317).
func (p *Policy) holderExposed(st *state, atk *protocol.CardView, blockers []*protocol.CardView) bool {
	if st.ownHeldValue(p.cfg, atk) <= 0 {
		return false
	}
	for _, b := range blockers {
		if bk, _ := st.soloExchange(atk, b, p.cfg.AttackStrikeOrder); bk {
			return true
		}
	}
	return false
}
