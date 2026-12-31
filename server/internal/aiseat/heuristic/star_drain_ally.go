package heuristic

// star_drain_ally.go is #10399: at a Star table a death drain's target
// player is an enemy whenever one is in the game.
//
// drainTargetValue prices a drain trigger's player pick as the opponent
// closest to dead. At a Star table that counted the bot's allies of
// convenience, its two neighbours, whose departure wins the bot nothing
// (ADR 0252 §6): 29 of 86 drain picks in 15 Star games went at one. In
// seed 61963301 a Falkenrath Noble batch drained an ally on 14 out of the
// game while the bot's enemies sat at 48 and 37. That ally's enemies were
// the bot's enemy and the bot's other ally, so the enemy then needed only
// the bot gone, and won.
//
// #9888 (star_removal.go) already scales removal at an ally of
// convenience, under Config.StarAllyRemoval; a drain follows the same
// switch. Such an ally's drain is priced at starAllyDrainValue, below
// every enemy still in the game (100 − life, with life under 100) and
// above a pick whose drain is wasted (an eliminated seat, −50). A racing
// ally, one departure from ending the bot's game, keeps its price.

// starAllyDrainValue is a drain pick's price at an ally of convenience.
const starAllyDrainValue = 0.0

// starAllyDrain reports whether seat is an ally of convenience a drain
// should pass over at a Star table.
func (st *state) starAllyDrain(cfg Config, seat string) bool {
	return cfg.StarAware && cfg.StarAllyRemoval && seat != st.me && starAllyOfConvenience(st.evals[seat])
}
