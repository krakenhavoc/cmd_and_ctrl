package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// target_outcomes.go is #6763's Config.PriceTargetOutcomes: the pick of
// one of the bot's own triggers is priced by what the trigger's text
// says happens to it, for five kinds of text the catalog row declares
// no purpose for. destroy_targets.go reads a trigger's label the same
// way (its precedent); a row that declares target entries keeps
// trigger_targets.go's price.
//
// The round-10 judged study (#3615) found each priced as removal:
//
//   - a fight ("it fights up to one target creature you don't
//     control"): Apex Altisaur at a 21/21 that kills it, Voracious Hydra
//     at a 2/4 its 2 power cannot kill. A fight is worth the kill when
//     the bot's creature kills, less the bot's creature when the pick
//     kills it back;
//   - a plain "N damage to any target" with no declared entry (Raging
//     Regisaur's 1 at a 4/3 it does not kill): priced as if the row
//     declared its damage, so a creature it does not kill is a chip and
//     a player is the damage's gift;
//   - "destroy …, Elephants for their controllers" (Terastodon): the
//     3/3 goes to the permanent's controller, so an opponent's pick is
//     the removal less the token handed over, and the bot's own land is
//     the token less the land;
//   - "target land you control becomes a creature with haste" (Druid
//     Class): an untapped land can attack this turn, a tapped one
//     cannot;
//   - "exile target player's graveyard" (Bojuka Bog): worth what is in
//     the graveyard, not the seat's threat.
//
// Damage at a player near death is priced by giftsValue's danger
// premium (target_purpose.go), on the same flag.

// outcomeLabel is the lower-cased trigger label a pick_target answers,
// without its "<card> — " prefix: from the prompt's SharedTargetKey, else
// the source's only triggered row.
func outcomeLabel(ch *protocol.PendingChoiceView, src *protocol.CardView) string {
	l := sharedKeyLabel(ch.SharedTargetKey)
	if l == "" && src != nil {
		n := 0
		for i := range src.AbilityRows {
			if src.AbilityRows[i].Kind == "triggered" {
				l = src.AbilityRows[i].Label
				n++
			}
		}
		if n != 1 {
			l = ""
		}
	}
	if i := strings.Index(l, "\u2014 "); i >= 0 {
		l = l[i+len("\u2014 "):]
	}
	return strings.ToLower(strings.TrimSpace(l))
}

// plainDamageLabel matches a trigger whose whole text deals a fixed
// amount of damage to one target.
var plainDamageLabel = regexp.MustCompile(`^(?:it deals |deals )?(\d+) damage to (?:any target|target creature or player|target player or planeswalker)$`)

// targetOutcomeValue prices a pick_target answer for the bot's own
// trigger by what its label says happens to the pick. ok is false when
// the Config does not price it, the trigger is not the bot's, or the
// label is none of the five.
func (p *Policy) targetOutcomeValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, string, bool) {
	if !p.cfg.PriceTargetOutcomes || ch == nil || ch.PickTarget == nil || len(targets) == 0 {
		return 0, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return 0, "", false
	}
	label := outcomeLabel(ch, src)
	if label == "" {
		return 0, "", false
	}
	switch {
	case strings.Contains(label, "fight") && !strings.Contains(label, "target creature you control fight") && isCreature(src):
		if v, ok := p.fightValue(st, src, targets); ok {
			return v, "pick target: a fight it wins", true
		}
	case strings.Contains(label, "elephants for their controllers") || strings.Contains(label, "its controller creates"):
		if v, ok := p.destroyForTokenValue(st, targets); ok {
			return v, "pick target: the token goes to its controller", true
		}
	case strings.Contains(label, "land you control becomes a creature"):
		return st.animateLandValue(targets), "pick target: a land that can attack", true
	case strings.Contains(label, "exile target player's graveyard"):
		return st.graveyardHateValue(p.cfg, targets), "pick target: the graveyard worth exiling", true
	}
	if v, ok := p.opposingShrinkValue(st, ch, src, label, targets); ok {
		return v, "pick target: what the -1/-1 counters do", true
	}
	if m := plainDamageLabel.FindStringSubmatch(label); m != nil && triggerRowTargets(src, ch.SharedTargetKey) == nil {
		n, err := strconv.Atoi(m[1])
		if err == nil && n > 0 {
			entry := &protocol.TargetPurposeView{Damage: n}
			v, _ := p.pricedTargetsValue(st, targets, func(targetRef) *protocol.TargetPurposeView { return entry }, nil, src)
			return v, "pick target: what the damage does", true
		}
	}
	return 0, "", false
}

// fightValue prices src fighting each pick (CR 701.14a: each deals
// damage equal to its power to the other): the kill, by damageCardValue,
// less src itself when the pick's damage kills it. False for a pick that
// is not a creature on the battlefield.
func (p *Policy) fightValue(st *state, src *protocol.CardView, targets []targetRef) (float64, bool) {
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || !isCreature(c) {
			return 0, false
		}
		x := p.fightExchange(st, src, t, c)
		if x == suicideValue {
			return suicideValue, true
		}
		v += x
		if p.cfg.PriceFightChains && c.Controller != st.me {
			// #6763 (fight_chain.go): the enrage and death triggers.
			v += p.fightChain(st, src, c, map[string]bool{t.ID: true}, fightChainDepth)
		}
	}
	return v, true
}

// fightExchange is one fight's deaths, src against pick t, creature c:
// fightValue without what the fight sets off. suicideValue when the
// victim's death would drain the bot to death.
func (p *Policy) fightExchange(st *state, src *protocol.CardView, t targetRef, c *protocol.CardView) float64 {
	var v float64
	kill, _ := p.damageCardValue(st, t.ID, max(src.Power, 0), src)
	if c.Controller == st.me {
		// A fight with its own creature: whatever it costs.
		v += kill
	} else if damageKills(src, c, max(src.Power, 0)) {
		v += kill
		if p.cfg.KillPricesManaCreatures && kill > 0 {
			// #6763 (kill_mana_creature.go): its mana goes with it.
			v += st.w.killedManaValue(c) * p.cfg.RemovalConfidence * st.removalBoost(p.cfg, c)
		}
		// #6917 (kill_drains.go): less what its death drains.
		dv, refuse := p.killDrainCost(st, []targetRef{t}, func(targetRef, *protocol.CardView) bool { return true })
		if refuse {
			return suicideValue
		}
		v -= dv
		// #6917 (victim_dies.go): and what its own death makes.
		v -= p.victimDiesValue(st, []targetRef{t}, func(targetRef, *protocol.CardView) bool { return true })
	}
	if damageKills(c, src, max(c.Power, 0)) {
		v -= st.w.CreatureValue(src)
	}
	return v
}

// elephantToken is the 3/3 Terastodon gives a destroyed permanent's
// controller.
const elephantPower, elephantToughness = 3, 3

// destroyForTokenValue prices a destroy whose controller gets a 3/3 for
// the permanent: an opponent's pick is the removal less the token, the
// bot's own noncreature permanent the token less the permanent. An
// indestructible pick is not destroyed and gives no token.
func (p *Policy) destroyForTokenValue(st *state, targets []targetRef) (float64, bool) {
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil {
			return 0, false
		}
		if hasKeyword(c, "indestructible") {
			continue
		}
		token := protocol.CardView{Power: elephantPower, Toughness: elephantToughness, IsToken: true, Controller: c.Controller, TypeLine: "Token Creature — Elephant"}
		tv := st.w.CreatureValue(&token)
		if c.Controller == st.me {
			v += tv - st.permanentValue(c)
			continue
		}
		v += (st.permanentValue(c) - tv) * p.cfg.RemovalConfidence * st.leaderBoost(p.cfg, c.Controller)
	}
	return v, true
}

// animateLandValue prefers an untapped land of the bot's own for an
// animation with haste: it can attack this turn.
func (st *state) animateLandValue(targets []targetRef) float64 {
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if c == nil || c.Controller != st.me {
			v -= 1
			continue
		}
		if !c.Tapped {
			v += 1
		}
	}
	return v
}

// graveyardHateValue prices exiling a player's graveyard by what is in
// it: each card a little, a creature card (reanimation and recursion
// fodder) more, and (ExileReadsDredge, #6900) a dredge card by its N.
// The bot's own graveyard is a cost.
func (st *state) graveyardHateValue(cfg Config, targets []targetRef) float64 {
	var v float64
	for _, t := range targets {
		if t.Kind != "player" {
			continue
		}
		var w float64
		for i := range st.view.Seats {
			s := &st.view.Seats[i]
			if s.ID != t.ID {
				continue
			}
			for j := range s.Graveyard.Cards {
				w += 0.3
				if isCreature(&s.Graveyard.Cards[j]) {
					w += 0.3
				}
				if cfg.ExileReadsDredge {
					// #6900: a dredge card returns on every draw its
					// owner replaces; exiling it ends the engine.
					w += landDropDredgeShare * float64(s.Graveyard.Cards[j].Dredge)
				}
			}
		}
		if t.ID == st.me {
			v -= w + cfg.SelfTargetPenalty
			continue
		}
		v += w
	}
	return v
}

// shrinkCount matches a row that gives its target "+X/+X or -X/-X" with X
// a count of the controller's permanents of one type (Liliana of the Dark
// Realms' −3, "where X is the number of Swamps you control").
var shrinkCount = regexp.MustCompile(`[+]x/[+]x or [-−]x/[-−]x until end of turn, where x is the number of (\w+?)s? you control`)

// dropUnkilledShrinks is the activation half of #6715's leftover (#6763's
// flag): a "+X/+X or -X/-X" row's pick of an opposing creature is worth
// its removal price only when -X/-X kills it. A creature that survives is
// dropped from the picks priced, so Liliana's −3 is no longer priced as
// removal of a 25/23 her three Swamps do not kill. A pick of the bot's
// own creature (the pump) is left as it was.
func (st *state) dropUnkilledShrinks(src *protocol.CardView, row *protocol.ActivatedAbilityView, targets []targetRef) []targetRef {
	if src == nil || row == nil {
		return targets
	}
	m := shrinkCount.FindStringSubmatch(strings.ToLower(row.Label))
	if m == nil {
		return targets
	}
	x := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && hasSubtypeWord(c, m[1]) {
			x++
		}
	}
	var out []targetRef
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "card" && c != nil && c.Controller != st.me && isCreature(c) && x < effectiveToughness(c) {
			continue
		}
		out = append(out, t)
	}
	return out
}
