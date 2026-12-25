package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_aim.go is #7629's Config.AimEdictsByLoss: a "target opponent
// sacrifices a creature" pick is priced by the permanent that player gives
// up.
//
// The pick was priced as any harm to a player is, so it went to the seat the
// bot fears most, whatever that seat had to give: an edict took a token from
// the leader beside a player whose only creature was their commander.
//
// The player chooses, so each opponent is priced by the permanent of the
// named kind that costs them least to give up, at that cost: the terms the
// bot prices its own sacrifice by (sacrifice_loss.go), so a commander is its
// body and the tax on the recast, and a token less than a card. The cost is
// scaled as a removal's is (the table leader's permanent counts for more),
// and a permanent that is worth more as a threat to the bot keeps that price
// (threatRemovalValue). A player with nothing to give is worth nothing. The
// usual price only breaks ties. The kind is read as
// edict_bullets.go reads a modal bullet's; a clause it does not understand,
// and one where the player does not choose ("with the greatest mana value"),
// keeps the usual price.

// edictPickTie is the share of the usual target price that breaks a tie.
const edictPickTie = 0.01

// edictPickValue prices a one-player pick of such a trigger. ok is false for
// every other pick.
func (p *Policy) edictPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.AimEdictsByLoss || ch == nil || ch.PickTarget == nil || len(targets) != 1 || targets[0].Kind != "player" {
		return 0, false
	}
	var kind string
	entry := p.edictEntry(st, ch)
	if entry != nil {
		kind = entry.Sacrifices
	} else {
		label := strings.TrimSuffix(outcomeLabel(ch, st.bf[ch.Source]), ".") + "."
		m := edictBulletRe.FindStringSubmatch(label)
		if m == nil || strings.Contains(label, "greatest") {
			return 0, false
		}
		kind = strings.TrimSpace(m[1])
	}
	if _, understood := edictKindMatches(kind, &protocol.CardView{}); !understood {
		return 0, false
	}
	seat := targets[0].ID
	var victim *protocol.CardView
	least := 0.0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat {
			continue
		}
		if match, _ := edictKindMatches(kind, c); !match {
			continue
		}
		if cost := st.edictGiveUp(p.cfg, c); victim == nil || cost < least {
			victim, least = c, cost
		}
	}
	tie := edictPickTie * st.targetsValue(p.cfg, targets)
	if entry != nil {
		// What else the same player gives up: Archon of Cruelty's card
		// and 3 life, a kill at 3 or less.
		tie += p.giftsValue(st, map[string]*giftAmounts{seat: {
			draws: entry.Draws, discards: entry.Discards, tokens: entry.Tokens,
			lifeGain: entry.LifeGain, lifeLoss: entry.LifeLoss,
		}}, nil)
	}
	switch {
	case victim == nil:
		return tie, true
	case seat == st.me:
		return tie - least, true
	}
	v := least * p.cfg.RemovalConfidence * st.removalBoost(p.cfg, victim)
	return tie + max(v, st.threatRemovalValue(p.cfg, victim, st.permanentValue(victim))), true
}

// edictEntry is the declared edict of the trigger a pick_target answers
// (TargetPurpose.Sacrifices, Config.PriceEdictEntries), nil when its row
// declares none. Archon of Cruelty's label names no kind of permanent, so
// the label alone sent its edict at the leader's spare creature beside a
// player whose only creature was their commander
// (judged-d611acb5-1439-s1).
func (p *Policy) edictEntry(st *state, ch *protocol.PendingChoiceView) *protocol.TargetPurposeView {
	src := st.bf[ch.Source]
	if !p.cfg.PriceEdictEntries || src == nil || src.Controller != st.me {
		return nil
	}
	pu := triggerRowTargets(src, ch.SharedTargetKey)
	if pu == nil || len(*pu.Targets) != 1 || (*pu.Targets)[0].Sacrifices == "" {
		return nil
	}
	return &(*pu.Targets)[0]
}

// edictGiveUp is what giving c up costs its controller: the terms
// sacrificeLoss prices the bot's own sacrifice by.
func (st *state) edictGiveUp(cfg Config, c *protocol.CardView) float64 {
	whole := *c
	whole.Tapped, whole.SummoningSick = false, false
	v := st.permanentValue(&whole)
	if !c.IsToken {
		v += sacrificeCardCost
	}
	if c.IsCommander && c.Owner == c.Controller {
		casts := 0
		for i := range st.view.Seats {
			if s := &st.view.Seats[i]; s.ID == c.Controller {
				casts = s.CommanderCasts[c.InstanceID]
			}
		}
		v += cfg.CommanderBonus + st.w.CommanderTax*float64(1+casts)
	}
	return v
}
