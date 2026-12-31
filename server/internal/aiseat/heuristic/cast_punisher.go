package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_punisher.go is Config.PriceCastPunishers (#8273): a cast the bot
// makes under an opponent's per-cast punisher costs it the life that
// punisher may take.
//
// Kaervek the Merciless's "whenever an opponent casts a spell, Kaervek
// deals damage equal to that spell's mana value to any target" declared
// only its target (#7213), so the bot priced its own casts as if the
// trigger were not there. In bot128's seed 12800203, round 9, heuristic1
// on 7 life cast Beast Whisperer (4 to its face, leaving 3) and then Myr
// Battlesphere, whose 7 killed it. Passing kept it alive with its board.
//
// The row now declares `fires: opponent_cast` beside its target. With the
// switch, each such row of an opponent whose target takes the cast's mana
// value (DamageIsCastMV) charges the cast that mana value at the bot's
// life price (LifeCostValue), since its controller may aim it at the
// caster, as draw_punisher.go charges Orcish Bowmasters' damage for a
// draw. A cast whose charge is all the bot's life is refused like any
// other suicide. Off (BaselineConfig and the arena's
// `heuristic-without:PriceCastPunishers`) the cast is priced as before.
//
// Config.CastPunishersHitCaster (#10362) charges a row that hits the
// caster too: Gleeful Arsonist's "whenever an opponent casts a
// noncreature spell, this creature deals damage equal to its power to
// that player" (CasterHitAtPower) and Kambal, Consul of Allocation's
// "that player loses 2 life" (CasterLosesLife), on the spells the row's
// CastSpells names. In judged159's seed 15910003 (round 9, seq 1834)
// dsc-death-toll on 1 life cast Deluge of Doom into an opponent's
// untapped 2/3 Arsonist and died to its trigger before the Deluge
// resolved.

// castPunishLoss is the most life m's cast can cost the bot to its
// opponents' declared per-cast punishers.
func (p *Policy) castPunishLoss(st *state, m legal.Move) int {
	if !p.cfg.PriceCastPunishers || m.Kind != legal.KindCast || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	rows, hit := 0, 0
	var card *protocol.CardView
	var cp castParams
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || c.Unimplemented || c.PhasedOut {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "opponent_cast" {
				continue
			}
			if r.Purpose.Targets != nil {
				for _, t := range *r.Purpose.Targets {
					if t.DamageIsCastMV {
						rows++
					}
				}
			}
			// #10362: a hit on the caster, on the spells it fires on.
			if !p.cfg.CastPunishersHitCaster || (r.Purpose.CasterLosesLife <= 0 && !r.Purpose.CasterHitAtPower) {
				continue
			}
			if card == nil {
				cp = decode[castParams](m.Params)
				if card = st.castCard(cp); card == nil {
					return 0
				}
			}
			if !castKindMatches(card, r.Purpose.CastSpells) {
				continue
			}
			if r.Purpose.CasterHitAtPower {
				hit += max(c.Power, 0)
			} else {
				hit += r.Purpose.CasterLosesLife
			}
		}
	}
	if rows == 0 {
		return hit
	}
	if card == nil {
		cp = decode[castParams](m.Params)
		if card = st.castCard(cp); card == nil {
			return 0
		}
	}
	return hit + rows*manaValue(card.ManaCost, cp.XValue)
}

// chargeCastPunishers takes the life m's cast may cost the bot to its
// opponents' punishers off its price.
func (p *Policy) chargeCastPunishers(st *state, m legal.Move, v float64, reason string) (float64, string) {
	n := p.castPunishLoss(st, m)
	if n <= 0 {
		return v, reason
	}
	if n >= st.myEval.Life {
		return suicideValue, "cast declined: an opponent's punisher can take the bot's last life for it"
	}
	return v - st.w.LifeCostValue(st.myEval.Life, n), reason + " (an opponent's punisher may hit me for it)"
}
