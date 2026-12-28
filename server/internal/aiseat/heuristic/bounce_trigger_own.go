package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bounce_trigger_own.go is Config.BounceTriggerSparesOwn (#9585): a
// mandatory bounce trigger whose pick must be one of the bot's own
// permanents bounces the one it costs least to have back in hand.
//
// A trigger's target is chosen as it goes on the stack (CR 603.3d), and a
// target the rules demand is chosen even when every legal one is the
// bot's own. Man-o'-War's and Mist Raven's "return target creature to its
// owner's hand" declare no purpose, so the pick fell to targetsValue, where
// every permanent of the bot's is the flat OwnPermanentTarget (+0.40, a
// pump's price). The picks tied and the first listed went: with the
// opponents' boards empty, Man-o'-War returned the bot's seven-mana
// commander over a one-mana Elf and over itself (trig126 probe).
//
// With the switch, a pick of the bot's own or the teammate's permanent
// costs what the bounce takes: a token for good (CR 111.7, 704.5d), as an
// exile trigger's pick is priced (team_trigger_losses.go); any other card
// the mana of casting it again, the counters it loses, and a turn of its
// attack, never more than losing it would cost. The cheapest goes, and an
// opponent's permanent, when one is legal, keeps the price it had and
// beats all of them. A cast whose enters bounce must take one of them is
// charged the cheapest (forcedOwnBounceCost), as #8643 charges a forced
// exile. Off (BaselineConfig and
// `heuristic-without:BounceTriggerSparesOwn`) the tie stands.

// bounceOnlyLabel reports whether a trigger's text returns the permanent
// it targets to its owner's hand and does nothing else to it: no "you
// control" (Kor Skyfisher's is printed to be aimed at the bot's own), no
// graveyard, library or battlefield (a reanimation, a tuck, a flicker).
func bounceOnlyLabel(label string) bool {
	l := strings.ToLower(label)
	if !strings.Contains(l, "return") || !strings.Contains(l, "target") ||
		!(strings.Contains(l, "owner's hand") || strings.Contains(l, "owners' hands")) {
		return false
	}
	for _, other := range []string{"you control", "graveyard", "library", "battlefield", " card"} {
		if strings.Contains(l, other) {
			return false
		}
	}
	return true
}

// pickBouncesOnly reports whether a pick_target of the bot's own trigger
// returns its pick to its owner's hand: by the label its SharedTargetKey
// names, else by the one triggered row of its source that does.
func (st *state) pickBouncesOnly(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil || ch.PickTarget.Beneficial {
		return false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return false
	}
	if l := sharedKeyLabel(ch.SharedTargetKey); l != "" {
		return bounceOnlyLabel(l)
	}
	n := 0
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == "triggered" && bounceOnlyLabel(r.Label) {
			n++
		}
	}
	return n == 1
}

// ownBounceLoss is what returning the bot's own (or the teammate's)
// permanent c to its owner's hand costs: a token's or a land's whole worth, else the
// mana to cast it again, the counters it loses and one turn of its attack,
// capped at what losing it outright would cost.
func (st *state) ownBounceLoss(cfg Config, c *protocol.CardView) float64 {
	// Its whole worth as sacrificeLoss reads it: untapped and not sick. A
	// bouncer that has just entered costs its recast like any card, or it
	// would return itself and be cast again for as long as the mana lasts.
	body := *untappedLoss(cfg, c)
	body.Tapped, body.SummoningSick = false, false
	whole := st.permanentValue(&body)
	if c.IsToken || isType(c, "land") {
		// A token ceases to exist; a land costs the land drop that plays
		// it again.
		return whole
	}
	v := cfg.SpellPerMana * float64(manaValue(c.ManaCost, 0))
	if isCreature(c) {
		fresh := copyBody(c)
		v += max(st.w.CreatureValue(c)-st.w.CreatureValue(&fresh), 0)
		v += cfg.DamageToOpponent * float64(max(c.Power, 0))
	}
	return min(v, whole)
}

// bounceTriggerOwnValue prices a bounce trigger's pick that takes the bot's
// own or the teammate's permanent at what the bounce costs, the rest as
// before. ok is false when the switch is off, the trigger is no bounce, or
// no pick is the bot's side's.
func (p *Policy) bounceTriggerOwnValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.BounceTriggerSparesOwn || !st.pickBouncesOnly(ch) {
		return 0, false
	}
	var rest []targetRef
	var loss float64
	own := false
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && (c.Controller == st.me || p.teamLossCard(st, c)) {
			loss += st.ownBounceLoss(p.cfg, c)
			own = true
			continue
		}
		rest = append(rest, t)
	}
	if !own {
		return 0, false
	}
	v, ok := p.triggerTargetValue(st, ch, rest)
	if !ok {
		v = st.targetsValue(p.cfg, rest)
	}
	return v - loss, true
}

// forcedOwnBounceCost is what casting c costs when its enters trigger must
// return a permanent to hand and every permanent it could take is the
// bot's own or the teammate's, c itself included unless the text says
// "another": the cheapest bounce of them, which bounceTriggerOwnValue then
// picks. Man-o'-War cast onto a board where no opponent has a creature was
// priced as the bare 2/2 (+1.95), and its trigger then returned the
// Man-o'-War itself or a creature of the bot's (trig126). A trigger that
// may take nothing ("up to"), or only an opponent's permanent, costs
// nothing; so does one with an opposing permanent to take.
func (p *Policy) forcedOwnBounceCost(st *state, c *protocol.CardView) float64 {
	if !p.cfg.BounceTriggerSparesOwn || c == nil || st.view == nil {
		return 0
	}
	var cost float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || !r.Enters || !bounceOnlyLabel(r.Label) {
			continue
		}
		l := strings.ToLower(r.Label)
		if strings.Contains(l, "up to") || strings.Contains(l, "opponent") || strings.Contains(l, "don't control") {
			continue
		}
		least, found := 0.0, false
		if !strings.Contains(l, "another") && exileLabelTakes(l, c) {
			least, found = st.ownBounceLoss(p.cfg, c), true
		}
		opposing := false
		for j := range st.view.Battlefield.Cards {
			b := &st.view.Battlefield.Cards[j]
			if b.InstanceID == c.InstanceID || !exileLabelTakes(l, b) {
				continue
			}
			if p.opposingCard(st, b) {
				opposing = true
				break
			}
			if loss := st.ownBounceLoss(p.cfg, b); !found || loss < least {
				least, found = loss, true
			}
		}
		if !opposing && found && least > 0 {
			cost += least
		}
	}
	return cost
}
