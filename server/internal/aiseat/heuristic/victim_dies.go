package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// victim_dies.go is Config.PriceVictimDies (#6917): a kill of one
// opposing creature is worth less by what the creature's own death
// makes for its controller.
//
// #3615's round 13 lost games: Feed the Swarm on Elenda, the Dusk Rose
// at 24 power made 24 lifelink Vampires (D 13005 ns), and Generous Gift
// on a Hangarback Walker with five counters made five flying Thopters
// over a Mycoloth (C 13017 ns). Round 12's judged study found Wurmcoil
// Engine the top-priced pick of one-for-one destroy removal in six games
// of six, each leaving two 3/3s. The kill was priced as the body gone,
// as if nothing came back.
//
// With the switch on, a pick that kills an opposing creature (killedPicks,
// a fight it wins) is worth less by the creature tokens its own self_dies
// rows declare: a printed number (Wurmcoil's two 3/3s) or one its state
// counts (TokensCounted: Hangarback's +1/+1 counters, Elenda's power),
// each at the CreatureValue of a token of the declared size, on the
// removal's scale (RemovalConfidence × removalBoost), as net_removal.go
// prices a declared gift. An exile is no death and keeps its full price.

// selfDiesTokens is what the creature tokens c's own self_dies rows
// make for its controller when it dies are worth to that controller.
func (st *state) selfDiesTokens(c *protocol.CardView) float64 {
	if c == nil || c.Unimplemented {
		return 0
	}
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil || pp.Fires != "self_dies" {
			continue
		}
		v += st.countedTokensValue(c, pp)
	}
	return v
}

// countedTokensValue is what the creature tokens purpose pp declares
// for source c's controller are worth: CreatureTokens, or the count
// TokensCounted reads off c, each a token of the declared size. Zero
// when the size is undeclared.
func (st *state) countedTokensValue(c *protocol.CardView, pp *protocol.PurposeView) float64 {
	if pp.CreatureTokenPower+pp.CreatureTokenToughness <= 0 {
		return 0
	}
	n := countedTokens(c, pp)
	if n <= 0 {
		return 0
	}
	token := protocol.CardView{Power: pp.CreatureTokenPower, Toughness: pp.CreatureTokenToughness, IsToken: true,
		TypeLine: "Token Creature", Controller: c.Controller}
	return float64(n) * st.w.CreatureValue(&token)
}

// countedTokens is how many creature tokens purpose pp makes for source
// c: CreatureTokens, or the count TokensCounted reads off c.
func countedTokens(c *protocol.CardView, pp *protocol.PurposeView) int {
	n := pp.CreatureTokens
	switch pp.TokensCounted {
	case "source_plus_one_counters":
		n = c.Counters["+1/+1"]
	case "source_counters":
		n = 0
		for _, k := range c.Counters {
			n += k
		}
	case "source_power":
		n = c.Power
	}
	return n
}

// selfDiesTokenBodies is the creature tokens c's own self_dies rows make
// for its controller when it dies, one view each, untapped: those whose
// size the row declares (#7738).
func selfDiesTokenBodies(c *protocol.CardView) []*protocol.CardView {
	if c == nil || c.Unimplemented {
		return nil
	}
	var out []*protocol.CardView
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil || pp.Fires != "self_dies" || pp.CreatureTokenToughness <= 0 {
			continue
		}
		body := protocol.CardView{Power: pp.CreatureTokenPower,
			Toughness: pp.CreatureTokenToughness, IsToken: true, TypeLine: "Token Creature", Controller: c.Controller}
		for _, k := range strings.Split(pp.CreatureTokenKeywords, ",") {
			if k = strings.TrimSpace(k); k != "" {
				body.Abilities = append(body.Abilities, k)
			}
		}
		for k := countedTokens(c, pp); k > 0; k-- {
			b := body
			b.InstanceID = fmt.Sprintf("%s/dies-token-%d-%d", c.InstanceID, i, k)
			out = append(out, &b)
		}
	}
	return out
}

// victimDiesValue is what the opposing creatures killed names (the picks
// that kill, killedPicks) leave their controllers on dying, on the
// removal's scale, for the caller to take off the pick's price.
func (p *Policy) victimDiesValue(st *state, killed []targetRef) float64 {
	if !p.cfg.PriceVictimDies {
		return 0
	}
	var v float64
	for _, t := range killed {
		if t.Kind == "player" {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || c.Controller == st.me || !isCreature(c) {
			continue
		}
		v += (st.selfDiesTokens(c) + p.selfDiesSteal(st, c) + p.selfDiesCards(st, c)) * p.cfg.RemovalConfidence * st.removalBoost(p.cfg, c)
	}
	return v
}

// countedTokensRowValue prices an activated row of the bot's own whose
// creature tokens its source's state counts (#6665, TokensCounted):
// Twitching Doll's "{T}, Sacrifice this creature: Create a 2/2 green
// Spider creature token with reach for each counter on this creature."
// Declared tokens were worth the flat TokenWeight, which knows no size,
// so three 2/2 Spiders priced below the 2/2 Doll and the row was never
// used. Here each is the CreatureValue of a token of the declared size;
// the caller charges the sacrificed source and the tapped creature as
// it does every purpose-priced row's. False with Config.PriceCountedTokens
// off or for a row that declares no count.
func (p *Policy) countedTokensRowValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceCountedTokens || src == nil || row == nil || row.Purpose == nil || row.Purpose.TokensCounted == "" {
		return 0, false
	}
	if row.Purpose.TokensCounted == tokensByLands {
		return p.landCountedTokensValue(st, src, row.Purpose)
	}
	return st.countedTokensValue(src, row.Purpose), true
}
