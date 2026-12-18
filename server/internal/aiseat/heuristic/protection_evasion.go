package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// protection_evasion.go is Config.ProtectionEvasion (#6723): protection
// from a colour is evasion against a seat whose blockers are all that
// colour.
//
// A creature with protection from a quality can't be blocked by creatures
// with it (CR 702.16f). The bot read protection only as the damage it
// prevents (protectedFrom, CR 702.16e): couldBlock, which every attack
// and kill check asks for the defender's possible blockers, let a green
// creature block a pro-green attacker. And a grant of protection from
// the colour of the bot's choice made before attackers (Mother of Runes)
// was priced by the attack it adds with no protection in it, which is
// nothing. In judged-8807cd3a-1321-s2 (B 5013 sw, seq 1321, decisive in a
// lost game, judged wrong blind) Mother of Runes on Adeline, protection
// from green, made her unblockable at the all-green seat she had dealt 8
// commander damage to, and her 12 power and the attack's tokens were
// lethal; the bot sent her alone into Miirym instead.
//
// With the switch on:
//
//   - couldBlock leaves out a blocker the attacker has protection from;
//   - pumpAttackGain prices a grant of protection from a chosen colour,
//     against each seat, with the colour every creature that could block
//     there shares: the one that shuts them all out. A seat with no such
//     colour gains nothing from it, as before. It is priced in the
//     declare-attackers step too, before the creature attacks, where the
//     bot is offered the activation beside its attacks;
//   - in that step, a grant that makes an all-in kill at a seat where
//     there is none without it is activated before the attack is chosen
//     (protectionOpensKill): the attack decision comes first in a window
//     that offers attacks, and it never prices an activation.
//
// The colour is named when the grant resolves (choices.go): one whose
// protection opens such a kill is named first (protectionKillColor),
// ahead of the colour of the biggest threat.
//
// The kill itself counts what the attack adds: Adeline's power is the
// number of creatures her controller controls (the card declares
// PowerCountsCreatures), so the Humans she makes as she attacks grow her
// by one per opponent (grownByAttackTokens, attack_tokens.go).

// beforeAttackers reports whether the bot is in its own declare-attackers
// step, where an activation is offered beside the attacks it has not
// declared yet.
func (st *state) beforeAttackers() bool {
	return st.protectionEvades && st.myTurn && st.step == "declare_attackers"
}

// protectionAgainst is up with the protection a "protection from the
// colour of your choice" grant in pump gives it against seat def's
// blockers: the colour they all share, when they share one. up itself
// when pump grants no such protection, def has nothing that could block
// up, or its blockers share no colour.
func (st *state) protectionAgainst(up *protocol.CardView, pump *protocol.PumpView, def string) *protocol.CardView {
	if !st.protectionEvades || pump == nil || !slices.Contains(pump.Keywords, "protection") {
		return up
	}
	var blockers []*protocol.CardView
	for _, b := range defenderBlockers(st, def) {
		if couldBlock(st, def, up, b) {
			blockers = append(blockers, b)
		}
	}
	common := sharedColors(blockers)
	if len(common) == 0 {
		return up
	}
	slices.Sort(common)
	out := *up
	out.Protection = append(slices.Clone(up.Protection), protocol.ProtectionView{
		Kind: "color", Value: common[0], Printed: colorWords[common[0]],
	})
	return &out
}

// colorWords is the colour word of each colour letter, for a granted
// protection's Printed.
var colorWords = map[string]string{"W": "white", "U": "blue", "B": "black", "R": "red", "G": "green"}

// protectionOpensKill is the activation, offered beside the bot's attacks
// in its declare-attackers step, of a protection grant on its creature
// that makes an all-in kill at some seat that is not there without it.
// The attack decision is taken before any activation is priced, so the
// grant that opens a kill is taken first; the attacks follow it.
func (p *Policy) protectionOpensKill(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !st.beforeAttackers() || !anyKind(moves, legal.KindAttack) {
		return aiseat.Decision{}, false
	}
	for i, m := range moves {
		if m.Kind != legal.KindActivate {
			continue
		}
		picks, entries := st.temporaryPicks(m, p.cfg.PriceXPumps)
		for j, t := range picks {
			e := entries[j]
			c := st.bf[t.ID]
			if c == nil || c.Controller != st.me || e.UntilEndOfTurn != targetBenefit || e.Pump == nil ||
				!slices.Contains(e.Pump.Keywords, "protection") || c.AttackingTarget != "" || c.Tapped || c.SummoningSick {
				continue
			}
			for _, o := range st.opps {
				if p.lethalPushAs(st, o, nil) {
					continue
				}
				up := st.protectionAgainst(c, e.Pump, o.ID)
				if up != c && p.lethalPushAs(st, o, up) {
					return aiseat.Decision{Index: i, Reason: "protection opens a kill at " + o.ID}, true
				}
			}
		}
	}
	return aiseat.Decision{}, false
}

// protectionKillColor is what naming `color` for a protection grant is
// worth when protection from it makes one of the bot's creatures that can
// still attack this turn open an all-in kill at a seat with none without
// it: LethalBonus, above every threat biggestThreatOfColor ranks. Zero
// otherwise, which leaves the colour to the threats as before.
func (p *Policy) protectionKillColor(st *state, color string) float64 {
	if !st.protectionEvades || !st.myTurn || colorWords[color] == "" {
		return 0
	}
	switch st.step {
	case "precombat_main", "begin_combat", "declare_attackers":
	default:
		return 0
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.Tapped || c.SummoningSick || c.AttackingTarget != "" || hasKeyword(c, "defender") {
			continue
		}
		cp := *c
		cp.Protection = append(slices.Clone(c.Protection), protocol.ProtectionView{Kind: "color", Value: color, Printed: colorWords[color]})
		for _, o := range st.opps {
			if !p.lethalPushAs(st, o, nil) && p.lethalPushAs(st, o, &cp) {
				return p.cfg.LethalBonus
			}
		}
	}
	return 0
}
