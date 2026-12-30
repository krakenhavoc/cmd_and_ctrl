package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_pick.go is #7566's Config.GraveyardPickByUse: a search that
// puts a card into the bot's own graveyard (Entomb, Buried Alive's three,
// Final Parting's second half, Unmarked Grave, Vile Entomber) prices each
// candidate by what it does once it is there.
//
// A heuristic seat playing the Syr Konrad, the Grim precon cast Entomb and
// put a five-mana sorcery into its graveyard. #7147's graveyardSearchValue
// priced a creature only by what it added over the best creature already
// there, so with a bigger body in the graveyard every creature scored
// nothing, tied with the sorcery, and the first card listed was taken.
// It also saw a reanimation spell only in hand, and Syr Konrad's damage
// for each creature card put into a graveyard not at all.
//
// The price, in order of what matters:
//
//  1. A reanimation target: a creature, at its worth on the battlefield,
//     times how soon the bot can bring it back. A reanimation spell in
//     hand, a castable one in the graveyard, or a reanimating row on the
//     bot's battlefield is ready (all of it); one still in the library
//     (the search's own candidates show it) or on its commander in the
//     command zone is soon (graveyardPickSoon); none at all is later
//     (graveyardSearchLater). A creature no better than one already there
//     is a backup target and keeps graveyardPickBackup of that, so it
//     still beats a card that does nothing.
//  2. A card that works from the graveyard: one cast from there
//     (flashback, escape, disturb; a reanimation spell cast from there
//     prices the creature it returns, as #7147 has it), or one with an
//     ability that functions there (unearth, embalm, eternalize,
//     scavenge, a self-return trigger, dredge: CardView.GraveyardUses).
//     It keeps graveyardSearchRecast of its worth. A creature takes the
//     better of this and its reanimation price.
//  3. A payoff for a creature card entering a graveyard (Syr Konrad's
//     death_payoff_creature_cards row): every creature card adds that
//     row's damage to each opponent.
//  4. Anything else is worth nothing, so a sorcery with no graveyard use
//     is taken only from a set with nothing better in it.
//
// Threshold and delirium are not read: no card declares either on the
// wire.

// graveyardPickSoon is the share of a creature's worth a search into the
// graveyard earns with a reanimation spell the bot can see in its library
// or on its commander in the command zone: a draw or a cast away.
// graveyardPickBackup is the share a creature keeps when one at least as
// good is already in the graveyard: a second target, for a second spell
// or after the first is answered.
const (
	graveyardPickSoon   = 0.5
	graveyardPickBackup = 0.25
)

// graveyardPlan is what the bot's graveyard plans make of a card put
// there: the share of a creature's worth a return earns, the best
// creature already there, and the damage per creature card a payoff on
// its battlefield deals.
type graveyardPlan struct {
	share  float64
	best   float64
	payoff float64
	// worth prices a creature card on the battlefield; nil is its body
	// (Weights.CreatureValue). graveyard_pick_worth.go sets it.
	worth func(*protocol.CardView) float64
	// conditional is what a creature card is worth to the bot's returns
	// with terms (Victimize), nil when it holds none.
	// withConditionalReturns (conditional_returns.go) sets it.
	conditional func(*protocol.CardView) float64
	// mass is set when the bot holds a mass return it can cast
	// (graveyard_pick_mass.go).
	mass bool
}

// worthOf is c on the battlefield, by pl's worth.
func (pl graveyardPlan) worthOf(st *state, c *protocol.CardView) float64 {
	if pl.worth != nil {
		return pl.worth(c)
	}
	return st.w.CreatureValue(c)
}

// graveyardPlanFor reads the bot's graveyard plans for search choice ch.
func (st *state) graveyardPlanFor(cfg Config, ch *protocol.PendingChoiceView) graveyardPlan {
	pl := graveyardPlan{share: graveyardSearchLater}
	if st.seat == nil {
		return pl
	}
	ready, soon := false, false
	for i := range st.seat.Graveyard.Cards {
		g := &st.seat.Graveyard.Cards[i]
		if isCreature(g) {
			pl.best = max(pl.best, st.w.CreatureValue(g))
		}
		ready = ready || returnsCreatures(g) && len(g.AlternativeCosts) > 0
	}
	for _, h := range st.seatHand() {
		ready = ready || returnsCreatures(&h)
	}
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		ready = ready || rowsReanimate(b)
		pl.payoff += creatureCardPayoff(cfg, b, len(st.opps))
	}
	for i := range st.seat.Command.Cards {
		soon = soon || rowsReanimate(&st.seat.Command.Cards[i])
	}
	if ch != nil {
		for i := range ch.Options {
			soon = soon || returnsCreatures(&ch.Options[i])
		}
	}
	// #9138 (graveyard_pick_mass.go): a mass return brings them all.
	pl.mass = st.massReturnReady(cfg)
	switch {
	case ready:
		pl.share = graveyardSearchReady
	case soon:
		pl.share = graveyardPickSoon
	}
	return pl
}

// graveyardPickValue is Config.GraveyardPickByUse's price of putting c
// from the bot's library into its graveyard under plan pl.
func (st *state) graveyardPickValue(cfg Config, pl graveyardPlan, c *protocol.CardView) float64 {
	if c == nil || st.seat == nil {
		return 0
	}
	var back, use, paid float64
	if isCreature(c) {
		paid = pl.payoff
	}
	if cfg.GraveyardLeaversWorthless && c.LeavesGraveyard {
		// #7643's audit: Worldspine Wurm shuffles itself away and
		// Kozilek the whole graveyard, so neither is a reanimation
		// target or a graveyard use; only what the arrival pays (Syr
		// Konrad) is left.
		return paid
	}
	if isCreature(c) {
		cv := pl.worthOf(st, c)
		back = pl.share * (max(cv-pl.best, 0) + graveyardPickBackup*min(cv, pl.best))
		if pl.mass {
			back = max(back, cv)
		}
		if pl.conditional != nil {
			back = max(back, pl.conditional(c))
		}
	}
	switch {
	case c.CastsFromGraveyard && returnsCreatures(c):
		use = graveyardSearchSpell * pl.best
	case c.CastsFromGraveyard || c.GraveyardUses > 0:
		worth := st.nonlandKeepValue(cfg, c)
		if isCreature(c) {
			worth = max(worth, st.w.CreatureValue(c))
		}
		use = graveyardSearchRecast * worth
	}
	return max(back, use) + paid
}

// returnsCreatures reports whether a card declares that it puts creature
// cards from a graveyard onto the battlefield: a targeted reanimation
// (Reanimate, Animate Dead, Necromancy) or Living Death's mass return.
func returnsCreatures(c *protocol.CardView) bool {
	return reanimates(c) || c != nil && c.Purpose != nil && c.Purpose.ReturnsGraveyardCreatures
}

// rowsReanimate reports whether one of c's ability rows declares that it
// returns a creature card from a graveyard to the battlefield (Meren of
// Clan Nel Toth's end-step return, Chainer's activation).
func rowsReanimate(c *protocol.CardView) bool {
	if c == nil || c.Unimplemented {
		return false
	}
	for i := range c.AbilityRows {
		pp := c.AbilityRows[i].Purpose
		if pp == nil || pp.Targets == nil {
			continue
		}
		for _, t := range *pp.Targets {
			if t.Reanimates && t.ReturnTerms == nil {
				return true
			}
		}
	}
	return false
}

// creatureCardPayoff is what one creature card put into a graveyard from
// the library is worth through c's death_payoff_creature_cards rows (Syr
// Konrad's 1 damage to each opponent), against opps opponents.
func creatureCardPayoff(cfg Config, c *protocol.CardView, opps int) float64 {
	if c == nil || c.Unimplemented {
		return 0
	}
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil || !pp.DeathPayoff || !pp.DeathPayoffCreatureCards {
			continue
		}
		v += cfg.DamageToOpponent * float64((pp.DamageEachOpponent+pp.LoseLifeEachOpponent)*opps)
		if e := entryAt(pp, 0); e != nil {
			v += cfg.DamageToOpponent * float64(e.LifeLoss+e.Damage)
		}
	}
	return v
}
