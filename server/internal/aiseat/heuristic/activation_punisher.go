package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_punisher.go is Config.PriceActivationPunishers (#10397): an
// activation the bot makes under an opponent's "whenever an opponent
// activates" punisher costs it the life that punisher takes.
//
// Harsh Mentor's "whenever an opponent activates an ability of an
// artifact, creature, or land on the battlefield, if it isn't a mana
// ability, this creature deals 2 damage to that player" declared nothing,
// so the bot priced its activations as if it were not there. judged162's
// seed 16230000, round 10: m3c-creative-energy on 5 life tapped Emry,
// Lurker of the Loch (+4.30) and went to 2, then on 2 activated Cayth,
// Famed Mechanist's populate (+9.42, seq 1847) and died to the Mentor,
// with three 6/7 Pyrogoyfs and a 10/10 untapped.
//
// The row now declares `fires: opponent_activates` with the life one
// firing takes (ActivatorLosesLife) and the card types of the source it
// watches (ActivatorSourceTypes; Burning-Tree Shaman's ActivatorAnyPlayer
// fires on its controller too). With the switch, each such row of an
// opponent (and an any-player row of the bot's own) that the activation
// sets off charges its life at the bot's life price (LifeCostValue), as
// cast_punisher.go charges Kambal's, and an activation whose charge is
// all the bot's life is refused like any other suicide. A mana ability is
// never a move here, so Avalanche of Sector 7's hit on one is not read.

// activationPunishLoss is the life m's activation costs the bot to the
// declared activation punishers on the battlefield.
func (p *Policy) activationPunishLoss(st *state, m legal.Move) int {
	if !p.cfg.PriceActivationPunishers || m.Kind != legal.KindActivate || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Unimplemented || c.PhasedOut {
			continue
		}
		for _, r := range c.AbilityRows {
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "opponent_activates" || pp.ActivatorLosesLife <= 0 {
				continue
			}
			if c.Controller == st.me && !pp.ActivatorAnyPlayer {
				continue
			}
			if !activationSourceMatches(src, pp.ActivatorSourceTypes) {
				continue
			}
			n += pp.ActivatorLosesLife
		}
	}
	return n
}

// activationSourceMatches reports whether an ability of src sets off a
// row that watches the card types in types ("" is any ability). A source
// off the battlefield (a card cycled from hand) is no permanent.
func activationSourceMatches(src *protocol.CardView, types string) bool {
	if types == "" {
		return true
	}
	if src == nil {
		return false
	}
	for _, t := range strings.Split(types, ",") {
		if isType(src, t) {
			return true
		}
	}
	return false
}

// chargeActivationPunishers takes the life m's activation costs the bot to
// the punishers off its price.
func (p *Policy) chargeActivationPunishers(st *state, m legal.Move, v float64, reason string) (float64, string) {
	if v <= suicideValue {
		return v, reason
	}
	n := p.activationPunishLoss(st, m)
	if n <= 0 {
		return v, reason
	}
	if n+st.stackLossAtMe() >= st.myEval.Life {
		return suicideValue, "activation declined: an opponent's punisher takes the bot's last life for it"
	}
	return v - st.w.LifeCostValue(st.myEval.Life, n), reason + " (an opponent's punisher hits me for it)"
}
