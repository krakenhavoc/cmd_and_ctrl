package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_dies_rows.go is two reads of what a death in a block pays
// (#7141): Config.BlockLossPaysBack for the bot's own blocker and
// Config.BlockKillPaysBack for the attacker it kills.
//
// blockerLoss took one card (Weights.Hand) off a blocker with a dies row,
// whatever the row does, and nothing off one whose death turns a clause
// on without a trigger. At 29 life the bot would not block Sun Titan with
// Wurmcoil Engine, whose death leaves two 3/3s (judged-3b87c178-1365-s2);
// at 27, not a 4/4 token with Enduring Curiosity, which comes back as an
// enchantment (judged-62ad45d8-1003-s0); at 38 under 28 power, not a
// Steelbane Hydra with Brawn, whose text works from the graveyard
// (judged-65bef702-1104-s3). With BlockLossPaysBack on:
//
//   - a dies row pays the larger of a card and the creature tokens it
//     declares (selfDiesTokens), each times one plus the bot's
//     death_extra_triggers, as deathPayback reads an attacker's;
//   - a row that puts its own card back as a noncreature permanent
//     (ReturnsSource "noncreature") pays at least that permanent's worth,
//     once: the body is lost and the rest is not. A token does not come
//     back;
//   - a nontoken card whose clause works from the graveyard
//     (GraveyardTeamWith), when the bot controls the land it needs and
//     has no copy of it there yet, costs its body less a card, as a dies
//     row does, and is cashed rather than traded (tradedCards).
//
// On the other side deathPayback took the larger of a card and the
// tokens, so a row that does both paid for one, and attackerDeathCost
// skips the attacker's own rows. At 8 life the bot killed a 7/7 Flaming
// Tyrannosaurus whose death deals 7 to each opponent, which left it on 1
// (judged-204aadcf-2078-s3). With BlockKillPaysBack on, declared draws
// and tokens add up (Clavileño's grant, a card and a 4/3), and a kill
// costs the life the attacker's own self_dies drain takes (selfDiesDrain,
// times its controller's death_extra_triggers) from what the combat
// leaves.

// ownDiesRowPays is diesRowCredit with BlockLossPaysBack on: what c's own
// dies rows pay the bot.
func (p *Policy) ownDiesRowPays(st *state, c *protocol.CardView, card float64) float64 {
	if !p.cfg.BlockLossPaysBack {
		return card
	}
	mult := 1
	if p.cfg.BlockDeathCredits {
		mult += st.deathExtraOf(c.Controller)
	}
	v := max(card, st.selfDiesTokens(c)*float64(mult))
	if !c.IsToken && returnsAsNoncreature(c) {
		v = max(v, st.w.utilityPermanentValue(c))
	}
	return v
}

// returnsAsNoncreature reports whether c has a self_dies row that puts it
// back onto the battlefield as a noncreature permanent.
func returnsAsNoncreature(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if pp := c.AbilityRows[i].Purpose; pp != nil && pp.Fires == "self_dies" && pp.ReturnsSource == "noncreature" {
			return !c.Unimplemented
		}
	}
	return false
}

// cashedInGraveyard reports whether the bot's creature c works from its
// graveyard once it dies: Brawn with a Forest under the bot's control and
// no other Brawn in the graveyard.
func (p *Policy) cashedInGraveyard(st *state, c *protocol.CardView) bool {
	if !p.cfg.BlockLossPaysBack || c == nil || c.IsToken || c.Unimplemented || c.Owner != st.me ||
		c.Purpose == nil || c.Purpose.GraveyardTeamWith == "" || st.seat == nil {
		return false
	}
	if slices.ContainsFunc(st.seat.Graveyard.Cards, func(g protocol.CardView) bool { return g.Name == c.Name }) {
		return false
	}
	for _, l := range st.bf {
		if l.Controller == st.me && isLand(l) && hasSubtypeWord(l, c.Purpose.GraveyardTeamWith) {
			return true
		}
	}
	return false
}

// selfDiesDraws is what the cards atk's own self_dies rows declare they
// draw are worth to its controller, per firing.
func (st *state) selfDiesDraws(atk *protocol.CardView) float64 {
	v := 0.0
	for i := range atk.AbilityRows {
		r := &atk.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_dies" {
			v += float64(r.Purpose.Draws) * st.w.Hand
		}
	}
	return v
}

// ownDrainCost is what killing atk costs the bot through atk's own
// self_dies drain, with left life after the combat's damage.
func (p *Policy) ownDrainCost(st *state, atk *protocol.CardView, left int) float64 {
	if !p.cfg.BlockKillPaysBack || atk == nil || atk.Controller == st.me {
		return 0
	}
	n := st.selfDiesDrain(st.baseCard(atk), st.me) * (1 + st.deathExtraOf(atk.Controller))
	if n == 0 {
		return 0
	}
	return st.w.LifeCostValue(left, n)
}
