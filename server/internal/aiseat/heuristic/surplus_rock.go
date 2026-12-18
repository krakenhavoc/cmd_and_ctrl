package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// surplus_rock.go is #6764's Config.SurplusRocks: a mana rock in hand is
// not kept over a land once the bot has the mana it wants.
//
// #6816 (surplus_land.go) took the land floor from a land the deck no
// longer needs: with RampWantCap (7) mana sources a land in hand keeps
// only landWantedValue, 0.30. A mana rock in hand kept its board price,
// ManaSource (1.00), whatever the bot already had. So at nine sources,
// with twelve Beast tokens out, the cleanup discard threw away Exotic
// Orchard and kept Fellwar Stone (judged-f83a81fc-1998-s1). Both add one
// mana, but the land is free to play and the rock costs two.
//
// With the switch on and RampWantCap sources reached, a rock in hand (a
// noncreature, nonland permanent that makes repeatable mana and has no
// other ability row) keeps at most SurplusRockShare of what a surplus
// land keeps, per mana it makes: below the land, and still above
// nothing. A rock with an ability row besides its mana (Mind Stone's
// draw) keeps its price, and so does any rock while the bot is short of
// RampWantCap.

// surplusRockShare is the share of a surplus land's keep value a rock in
// hand keeps per mana it makes: the land is free to play, the rock is
// not.
const surplusRockShare = 0.5

// surplusRockKeep caps a rock's keep value v once the bot's sources reach
// RampWantCap. v unchanged for any other card, below the cap, and with
// the switch off.
func (st *state) surplusRockKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.SurplusRocks || c == nil || isLand(c) || isCreature(c) || !isPermanentSpell(c) || len(c.AbilityRows) > 0 {
		return v
	}
	n := repeatableMana(c)
	if n <= 0 {
		return v
	}
	sources := st.manaSources()
	if sources < cfg.RampWantCap {
		return v
	}
	return min(v, st.landWantedValue(cfg, sources)*float64(n)*surplusRockShare)
}
