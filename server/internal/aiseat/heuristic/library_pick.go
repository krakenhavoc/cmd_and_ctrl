package heuristic

import (
	"math"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// library_pick.go prices a pick from a set the bot is shown by where the
// picked card goes (#7147). Four picks were priced by cardValue, which is
// the worth of a card as a board piece.
//
//   - Config.LibraryPicksByHand: a look that puts a card into the bot's
//     hand (Dragonlord Ojutai, Dig Through Time) prices it as a card in
//     hand. cardValue gave a late land 1.50 while the bot's lands were
//     tapped and a one-mana counter 0.60, so a tenth land was taken over
//     Flusterstorm (judged-ccc9443f-1845-s1).
//   - Config.PriceGraveyardSearch: a search into the bot's graveyard
//     (Entomb) prices the card by what it does there. Plague Belcher was
//     taken as a 5/4 for {3} with nothing to bring it back
//     (judged-acd6d4dd-1164-s3).
//   - Config.SearchBounceLand: a land that returns a land as it enters
//     (Simic Growth Chamber) hands the bot its next land drop
//     (judged-f5a4e379-1944-s0).
//   - Config.ManifestKeepsCreature: a creature card manifested from hand
//     can still be turned face up for its mana cost (CR 701.40b), so
//     naming it gives up part of the card, not all of it
//     (judged-210186d2-530-s0).

// intoYourHand reports whether a library look's prompt puts the named
// cards into the bot's hand. The prompt carries no destination, so its
// text is the signal, as manifestDreadReason is.
func intoYourHand(ch *protocol.PendingChoiceView) bool {
	return ch != nil && strings.Contains(strings.ToLower(ch.Reason), "into your hand")
}

// intoYourGraveyard reports whether a library search puts what it finds
// into the bot's graveyard.
func intoYourGraveyard(ch *protocol.PendingChoiceView) bool {
	if ch == nil {
		return false
	}
	r := strings.ToLower(ch.Reason)
	return strings.Contains(r, "to your graveyard") && !strings.Contains(r, "hand")
}

// surplusLandSources is the mana sources past which one land in hand is
// the bot's next land drop and a second is a spare.
const surplusLandSources = 5

// lookPickNearShort is the mana short (counting the lands in hand as
// drops) that libraryPickValue discounts one step whatever the distance:
// a card the next land drop or two make castable. Past it,
// Config.LookPickFarDiscount adds a step a mana (#7623).
const lookPickNearShort = 2

// libraryPickValue is what a card taken from a look into the bot's hand is
// worth: its keep value in hand, with three corrections. An instant the
// bot can cast is worth at least a card (Weights.Hand), however little it
// costs. A card it can't cast yet is discounted once while it is at most
// lookPickNearShort mana short, and a step more for each mana past that
// with Config.LookPickFarDiscount (#7623: bot48's Professor Onyx took an
// 11-mana Worldspine Wurm at four lands over a castable Nightmare
// Shepherd). A land or a mana rock is a spare once the hand holds the
// next land drop.
func (st *state) libraryPickValue(cfg Config, c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	sources := st.manaSources()
	spare := st.rampSpare(cfg, sources)
	switch {
	case isLand(c) && spare:
		return st.w.ManaSource*0.3 + st.landColorFit(cfg, c)
	case isLand(c):
		return st.w.ManaSource*1.5 + st.landColorFit(cfg, c)
	case spare && isPureRock(c):
		return min(st.nonlandKeepValue(cfg, c), st.w.ManaSource*0.3*float64(repeatableMana(c)))
	}
	v := st.nonlandKeepValue(cfg, c)
	short := st.manaShort(cfg, c, sources, "")
	if cfg.DiscardByDistance && short > 1 {
		// A card taken is kept until it can be cast, so distance costs it
		// one step of DistanceDiscount, as cardValue has it, not one a mana.
		v *= math.Pow(cfg.DistanceDiscount, float64(1-short))
		// #7623: past a turn or two of land drops, each mana is a turn
		// the card waits, so it costs a step again.
		if cfg.LookPickFarDiscount && short > lookPickNearShort {
			v *= math.Pow(cfg.DistanceDiscount, float64(short-lookPickNearShort))
		}
	}
	if isType(c, "instant") && short == 0 {
		v = max(v, st.w.Hand)
	}
	return v
}

// lookDrawPunished is worth, a card's price taken from a look into the
// bot's hand, less what its draws will cost (Config.LookPickDrawPunish,
// #8264). A draw spell's cards each cost the life an opponent's per-draw
// punisher takes (drawPunishCost: Sheoldred, the Apocalypse's 2), and a
// spell whose draws would take all the bot's life is one it will never
// cast, worth nothing. Treasure Cruise was taken at 7 life under
// Sheoldred as if its three cards were free (judged-85ef7b58-1866-s3).
func (st *state) lookDrawPunished(cfg Config, c *protocol.CardView, worth float64) float64 {
	if !cfg.LookPickDrawPunish || c == nil || c.Purpose == nil || c.Purpose.Draws <= 0 || worth <= 0 {
		return worth
	}
	cost, dead := st.drawPunishCost(cfg, float64(c.Purpose.Draws))
	if dead {
		return 0
	}
	return max(worth-cost, 0)
}

// isPureRock reports whether c is a noncreature, nonland permanent whose
// only use is its repeatable mana.
func isPureRock(c *protocol.CardView) bool {
	return !isLand(c) && !isCreature(c) && isPermanentSpell(c) && len(c.AbilityRows) == 0 && repeatableMana(c) > 0
}

// The shares of a creature's worth a search into the graveyard earns: all
// of it with a reanimation spell to hand, half for the reanimation spell
// that is cast from the graveyard itself (its cost is still to pay), and a
// quarter for a creature the bot may later draw a way to return.
const (
	graveyardSearchReady  = 1.0
	graveyardSearchSpell  = 0.5
	graveyardSearchLater  = 0.25
	graveyardSearchRecast = 0.5
)

// graveyardSearchValue is Config.PriceGraveyardSearch's price of putting c
// from the bot's library into its graveyard.
func (st *state) graveyardSearchValue(cfg Config, c *protocol.CardView) float64 {
	if c == nil || st.seat == nil {
		return 0
	}
	best := 0.0
	ready := false
	for i := range st.seat.Graveyard.Cards {
		g := &st.seat.Graveyard.Cards[i]
		if isCreature(g) {
			best = max(best, st.w.CreatureValue(g))
		}
		ready = ready || reanimates(g) && len(g.AlternativeCosts) > 0
	}
	for _, h := range st.seatHand() {
		ready = ready || reanimates(&h)
	}
	switch {
	case c.CastsFromGraveyard && reanimates(c):
		return graveyardSearchSpell * best
	case c.CastsFromGraveyard:
		return graveyardSearchRecast * st.nonlandKeepValue(cfg, c)
	case isCreature(c):
		// Only what it adds over the best creature already there.
		share := graveyardSearchLater
		if ready {
			share = graveyardSearchReady
		}
		return share * max(st.w.CreatureValue(c)-best, 0)
	}
	return 0
}

// reanimates reports whether a card declares that it returns a creature
// from a graveyard to the battlefield. A return with terms (Victimize) is
// not one: conditional_returns.go reads those.
func reanimates(c *protocol.CardView) bool {
	return c != nil && purposeReanimates(c.Purpose)
}

// purposeReanimates is reanimates for a card's or a row's purpose.
func purposeReanimates(ps *protocol.PurposeView) bool {
	if ps == nil || ps.Targets == nil {
		return false
	}
	for _, t := range *ps.Targets {
		if t.Reanimates && t.ReturnTerms == nil {
			return true
		}
	}
	return false
}

// bounceLandDrop is Config.SearchBounceLand's credit for a land that
// returns a land as it enters, searched onto the battlefield while the bot
// has a land drop left and no land in hand: the returned land is that
// drop, one more mana source.
func (st *state) bounceLandDrop(cfg Config, ch *protocol.PendingChoiceView, c *protocol.CardView) float64 {
	if !cfg.SearchBounceLand || ch == nil || c == nil || c.Purpose == nil || !c.Purpose.ReturnsLandOnEntry || st.seat == nil {
		return 0
	}
	if !st.myTurn || st.seat.LandDropsPerTurn <= st.seat.LandsPlayedThisTurn || !strings.Contains(strings.ToLower(ch.Reason), "onto the battlefield") {
		return 0
	}
	for _, h := range st.seatHand() {
		if isLand(&h) {
			return 0
		}
	}
	return st.w.ManaSource
}

// manifestCreatureKeep is the share of a creature card's keep value that
// stays with the bot when it manifests the card from hand: it can still be
// turned face up, but its enters triggers and its surprise are gone.
const manifestCreatureKeep = 0.5

// manifestedKeep is what the bot still has of card c once it manifests c
// from its hand: a share of a creature card, which can be turned face up,
// and nothing of any other. The pick (valueKeptInHand) and the price of the
// row that asks for it (manifestLoss) both read it.
func (st *state) manifestedKeep(cfg Config, c *protocol.CardView) float64 {
	if !cfg.ManifestKeepsCreature || !isCreature(c) || c.ManaCost == "" {
		return 0
	}
	return manifestCreatureKeep * st.handKeepValue(cfg, c)
}
