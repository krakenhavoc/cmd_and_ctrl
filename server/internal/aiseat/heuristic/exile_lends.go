package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// exile_lends.go is Config.PriceExileLends (#7588): a graveyard exile that
// declares `exile_lends` is worth more than graveyard hate when the pick's
// activated abilities go to permanents of the bot's.
//
// Hazel's Brewmaster exiles up to one card and gives every Food its
// controller controls the exiled creature card's activated abilities. The
// bot exiled its own Kopala, Warden of Waves, which has only static
// abilities, over an opponent's Walking Ballista (judged-26a109ca-808-s0).
//
// The pick's abilities are its ability_rows of kind "activated", which the
// view sends for a face-up graveyard card, and its mana abilities. They
// carry a purpose but no cost, so a price is what the row does, not how
// often the bot can pay for it.

// The shares of a lent ability's price, which is a +1/+1 counter's
// (Power + Toughness), as graveyardExileValue counts a counter.
const (
	// lentUnknownShare is a row that declares no effect the bot can price.
	lentUnknownShare = 0.5
	// lentManaShare is a mana ability: a Food or a creature that taps for
	// mana, rather than a new effect.
	lentManaShare = 0.35
	// lentRestShare is each ability after the pick's best one: they share
	// the bot's mana.
	lentRestShare = 0.25
	// lentMoreShare is each permanent after the first that gains them, up
	// to lentMoreCap more.
	lentMoreShare = 0.25
	lentMoreCap   = 4
)

// exileLendsValue is what exiling graveyard card c lends the bot's
// permanents: nothing when it is not a card that lends, when the lending
// source is gone, when nothing of the bot's gains the abilities now or by
// the same effect, or when an earlier exile already lends them. A creature
// card of the bot's own that a reanimation spell in its hand would return
// is charged what that would return.
func (p *Policy) exileLendsValue(st *state, c *protocol.CardView, l *protocol.ExileLendsView, source *protocol.CardView) float64 {
	if !p.cfg.PriceExileLends || l == nil {
		return 0
	}
	return st.lentValue(c, l, source) - max(st.reanimationLoss(c), p.conditionalReturnLoss(st, c))
}

func (st *state) lentValue(c *protocol.CardView, l *protocol.ExileLendsView, source *protocol.CardView) float64 {
	if source == nil || st.bf[source.InstanceID] == nil || !lends(c, l.Cards) || st.alreadyLent(c, source) {
		return 0
	}
	n, creatures := st.lentTo(l, source)
	if n == 0 {
		return 0
	}
	var best, sum float64
	add := func(share float64) {
		best = max(best, share)
		sum += share
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "activated" && !st.graveyardOnlyRow(c, r.Label) {
			add(lentRowShare(r.Purpose, creatures))
		}
	}
	if repeatableMana(c) > 0 {
		add(lentManaShare)
	}
	return (best + lentRestShare*(sum-best)) * (1 + lentMoreShare*float64(min(n-1, lentMoreCap))) * (st.w.Power + st.w.Toughness)
}

// lends reports whether c is of the card type that lends.
func lends(c *protocol.CardView, cards string) bool {
	switch cards {
	case "":
		return true
	case "creature":
		return isCreature(c)
	case "land":
		return isLand(c)
	}
	return false
}

// lentTo counts the bot's permanents that gain the abilities, the ones the
// same effect makes included, and reports whether any is a creature.
func (st *state) lentTo(l *protocol.ExileLendsView, source *protocol.CardView) (n int, creatures bool) {
	bare := 0 // creatures with no +1/+1 counter
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		gains := false
		switch l.To {
		case "source":
			gains = b.InstanceID == source.InstanceID
		case "foods":
			gains = hasSubtypeWord(b, "food")
		case "creatures":
			gains = isCreature(b)
		case "countered_creatures":
			gains = isCreature(b) && b.Counters["+1/+1"] > 0
			if isCreature(b) && !gains {
				bare++
			}
		}
		if gains {
			n++
			creatures = creatures || isCreature(b)
		}
	}
	made := l.New
	if l.To == "countered_creatures" {
		// The counter needs a creature to go on.
		made = min(made, bare)
		creatures = creatures || made > 0
	}
	return n + made, creatures
}

// alreadyLent reports whether a card of c's name is already exiled with
// source, or already lends to a permanent of the bot's.
func (st *state) alreadyLent(c, source *protocol.CardView) bool {
	for _, x := range st.exile {
		if x.ExiledWith == source.InstanceID && x.Name == c.Name {
			return true
		}
	}
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		for i := range b.ActivatedAbilities {
			a := &b.ActivatedAbilities[i]
			if a.BorrowedFrom != nil && a.BorrowedFrom.Name == c.Name && a.GrantedBy != nil && a.GrantedBy.ID == source.InstanceID {
				return true
			}
		}
	}
	return false
}

// graveyardOnlyRow reports whether the row labelled label is one c offers
// from the graveyard (a self-return), which a permanent it is lent to
// can't use. Only the bot's own cards show those rows.
func (st *state) graveyardOnlyRow(c *protocol.CardView, label string) bool {
	for i := range c.ZoneAbilities {
		if c.ZoneAbilities[i].Label == label {
			return true
		}
	}
	return false
}

// lentRowShare is how much of a lent ability's price a row earns. A row
// that only changes its own body (a pump, a counter, a keyword, a shield)
// does nothing on a permanent that is not a creature.
func lentRowShare(p *protocol.PurposeView, creature bool) float64 {
	if p == nil {
		return lentUnknownShare
	}
	q := *p
	q.Pump, q.SourceCounters = nil, 0
	if q.Priced() {
		return 1
	}
	if p.Pump != nil || p.SourceCounters > 0 {
		if creature {
			return 1
		}
		return 0
	}
	for _, a := range []string{"remove", "restrict", "prevent", "graveyard", "sac_outlet", "makes_blocker"} {
		if p.Declares(a) {
			return 1
		}
	}
	if !creature && (p.Declares("pump") || p.Declares("combat_grant") || p.Declares("survive") || p.Declares("protect")) {
		return 0
	}
	return lentUnknownShare
}

// reanimationLoss is what exiling c costs the bot when c is the best
// creature card in its graveyard and a card in its hand reanimates one:
// what it adds over the next best.
func (st *state) reanimationLoss(c *protocol.CardView) float64 {
	if c.Owner != st.me || !isCreature(c) {
		return 0
	}
	ready := false
	for _, h := range st.seatHand() {
		ready = ready || reanimates(&h)
	}
	if !ready {
		return 0
	}
	next := 0.0
	for _, g := range st.myGraveyardCards() {
		if g.InstanceID != c.InstanceID && isCreature(g) {
			next = max(next, st.w.CreatureValue(g))
		}
	}
	return max(st.w.CreatureValue(c)-next, 0)
}
