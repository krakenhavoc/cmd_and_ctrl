package heuristic

import (
	"fmt"
	"math"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_returns.go is Config.PriceSweepReturns (#7682): a sweep's price
// counts what it gives the players whose permanents it takes.
//
// Oversimplify exiles every creature and gives each player a 0/0 Fractal
// with a +1/+1 counter for each point of power they lost. Nothing declared
// the Fractals, so it was priced as a clean wipe (+12.52) with no creature
// on the bot's side, and it was cast over the land that let the bot cast
// Kodama of the East Tree (judged-bbfde25a-920-s3).
//
// The sweep now declares `returns` (game.SweepReturn), and each player's
// loss to it is reduced by what they are given, for each permanent the
// sweep takes (by the share it takes of it, so half for a partial sweep)
// or once with `per_player`:
//
//   - a creature token at its body, as net_removal.go prices Pongify's;
//   - with `total_power_counters`, one token as big as the total power of
//     the creatures taken from that player, nothing at zero or less;
//   - a card at Hand, a land at ManaSource.
//
// The bot's own sweeps and an opponent's on the stack (sweepCostBy) are
// both read this way, and the tokens block a swing after the sweep
// (sweptSwingKills).

// sweepGift is what the sweeps give one player.
type sweepGift struct {
	tokens []protocol.CardView
	value  float64
}

// sweepReturns is, by seat, what sweeps give back, where takes is the share
// of a permanent one of them removes. Nil under the switch off.
func (st *state) sweepReturns(cfg Config, sweeps []protocol.SweepView, takes func(*protocol.CardView, *protocol.SweepView) float64) map[string]*sweepGift {
	if !cfg.PriceSweepReturns {
		return nil
	}
	var out map[string]*sweepGift
	for k := range sweeps {
		s := &sweeps[k]
		r := s.Returns
		if r == nil {
			continue
		}
		times, power := map[string]float64{}, map[string]float64{}
		cards := st.view.Battlefield.Cards
		for i := range cards {
			c := &cards[i]
			if e := st.evals[c.Controller]; e == nil || e.Eliminated {
				continue
			}
			t := takes(c, s)
			if t > 0 {
				power[c.Controller] += t * float64(c.Power)
			}
			switch {
			case !r.PerPlayer:
				times[c.Controller] += t
			case sweepMatches(c, s.Matches):
				times[c.Controller] = 1
			}
		}
		for seat, n := range times {
			g := sweepGift{value: n * (st.w.Hand*float64(r.Draws) + st.w.ManaSource*float64(r.Lands))}
			if r.CreatureTokens > 0 && n > 0 {
				token := protocol.CardView{TypeLine: "Token Creature", Power: r.TokenPower, Toughness: r.TokenToughness, IsToken: true, Controller: seat}
				if r.TokenKeywords != "" {
					token.Abilities = strings.Split(r.TokenKeywords, ",")
				}
				if r.TotalPowerCounters {
					token.Power = int(math.Round(power[seat]))
					token.Toughness = token.Power
				}
				if token.Toughness > 0 {
					made := n * float64(r.CreatureTokens)
					g.value += made * st.w.CreatureValue(&token)
					for i := range int(math.Round(made)) {
						token.InstanceID = fmt.Sprintf("sweep-return-%d-%s-%d", k, seat, i)
						g.tokens = append(g.tokens, token)
					}
				}
			}
			if g.value == 0 {
				continue
			}
			if out == nil {
				out = map[string]*sweepGift{}
			}
			if o := out[seat]; o != nil {
				o.value += g.value
				o.tokens = append(o.tokens, g.tokens...)
			} else {
				out[seat] = &g
			}
		}
	}
	return out
}
