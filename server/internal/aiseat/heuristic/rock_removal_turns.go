package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// rock_removal_turns.go is Config.RemovalPricesRockTurns (#8103): a pick
// for removal prices an opposing mana rock by the mana it would make over
// the rounds left, and charges the bot's own Auras that go with a pick.
//
// A rock was priced by permanentValue's ADR 0126 §2 arm, about one
// ManaSource a mana it makes: one turn's worth. Summon: Yojimbo's chapter
// I exiled a tapped 2/2 (+4.15) on round 4 over Sol Ring (+1.85), which
// makes two extra mana every turn for the rest of the game
// (judged-d4271053-510-s3). With the switch on, in a window where every
// answer is a pick (decideChoice: a trigger's target, as the chapter's
// was), an opposing noncreature, nonland permanent whose only rows are
// mana abilities is worth at least
// its repeatable mana times SpellPerMana for each round before
// rockRemovalHorizon: Sol Ring on round 4 is 2 × 0.60 × 4 = 4.80, a Signet
// 2.40. From the horizon on a rock keeps its old price, since the game
// is mostly decided and its mana matters less than a body.
//
// A cast or an activation is not read: there the price is also weighed
// against holding the removal, and a rock at this price drew a Seal of
// Cleansing on round 2 (judged-c5463711-258-s0) and an Assassin's Trophy
// (judged-d133e5f0-309-s2) that strong players keep for a threat.
//
// The 2/2 also wore the bot's own Redemption Arc, which goaded it at the
// others. An Aura goes to the graveyard once its host leaves, so
// each Aura the bot controls on a pick is charged at its own price.

// rockRemovalHorizon is the round from which an opposing rock's removal
// counts no future mana.
const rockRemovalHorizon = 8

// rockRemovalFloor is the least removing c, an opposing pure mana rock,
// is worth this round, or 0 for any other permanent.
func (st *state) rockRemovalFloor(cfg Config, c *protocol.CardView) float64 {
	if !cfg.RemovalPricesRockTurns || !st.choiceWindow || c == nil || c.Controller == st.me || isCreature(c) || isLand(c) ||
		len(c.AbilityRows) > 0 || c.IsCommander {
		return 0
	}
	m := repeatableMana(c)
	rounds := rockRemovalHorizon - st.view.Turn.Number
	if m <= 0 || rounds <= 0 {
		return 0
	}
	return float64(m) * cfg.SpellPerMana * float64(rounds)
}

// ownAurasLost is what the bot's own Auras attached to c are worth, each
// priced as the permanent it is, 0 with the switch off.
func (st *state) ownAurasLost(cfg Config, c *protocol.CardView) float64 {
	if !cfg.RemovalPricesRockTurns || c == nil || c.Controller == st.me {
		return 0
	}
	var v float64
	for _, b := range st.bfCards() {
		if b.Controller != st.me || !isType(b, "aura") || b.AttachedTo == nil || b.AttachedTo.Kind != "card" || b.AttachedTo.ID != c.InstanceID {
			continue
		}
		v += st.w.permanentValue(b)
	}
	return v
}
