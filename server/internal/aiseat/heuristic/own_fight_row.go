package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_fight_row.go is Config.FightRowsHarmOwn (#7274, #3615 judged27): an
// activated fight row whose fight is between two of the bot's own
// creatures is worth what the fight does to them, not the flat
// ActivateBase.
//
// Wayta, Trainer Prodigy's "{2}{G}, {T}: Target creature you control
// fights another target creature" declares nothing, because either pick
// may be anyone's. Undeclared, both of the bot's own picks were priced at
// the flat OwnPermanentTarget, the price a pump gets, and the row was
// spent six times in judged27's 240 games on a fight between two of the
// bot's own creatures (judged-c55638c9-1273-s1: Pantlaza against Wayta,
// +0.70, with no payoff on the board). Each creature deals damage to the
// other (CR 701.14a), and nothing of an opponent's is touched.
//
// With the switch, such a fight is priced by fightValue (what each of the
// bot's own creatures it kills costs), below passing: idleEquipMove plus
// that loss. It is left alone while one of the bot's own permanents has a
// triggered row that fires when a creature is dealt damage (enrage:
// "Whenever this creature is dealt damage"), since for that deck the fight
// is the point (and Wayta makes such a trigger fire twice). A fight whose
// victim is an opponent's creature keeps its price.

// ownFightRowLabel reads the fighter of an activated fight row: slot is 0
// for "target creature you control fights another target creature" (two
// picks, the first fights the second), and -1 for "this creature fights
// another target creature" (one pick; the source fights it).
var (
	twoPickFight = regexp.MustCompile(`(?i)\btarget creature you control fights (?:another )?target creature\b`)
	selfFight    = regexp.MustCompile(`(?i)\b(?:this creature|it) fights (?:another )?target creature\b`)
	enrageRow    = regexp.MustCompile(`(?i)\b(?:is|are|was) dealt damage\b`)
	// enrageKeyword is a row the view labels by its ability word alone
	// ("Enrage: draw a card", Ripjaw Raptor; "Enrage — +X/+0 until end of
	// turn"), not "Enraged …" (a card name).
	enrageKeyword = regexp.MustCompile(`(?i)^\s*enrage\b`)
)

// ownFightRowValue prices an activation of the bot's fight row whose
// victim is one of its own creatures. ok is false when the rule has no
// opinion: the switch is off, the row is another kind, a pick is not a
// creature on the battlefield, the victim is an opponent's, or the bot
// has a payoff for its creatures being dealt damage.
func (p *Policy) ownFightRowValue(st *state, cp activateParams) (float64, string, bool) {
	src := st.bf[cp.SourceCardID]
	if !p.cfg.FightRowsHarmOwn || src == nil || src.Controller != st.me || len(cp.Targets) == 0 {
		return 0, "", false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || rowEntryFor(src, cp.AbilityIndex, cp.Targets[0]) != nil {
		return 0, "", false
	}
	var fighter, victim *protocol.CardView
	switch {
	case twoPickFight.MatchString(row.Label) && len(cp.Targets) == 2:
		fighter, victim = st.bf[cp.Targets[0].ID], st.bf[cp.Targets[1].ID]
	case selfFight.MatchString(row.Label) && len(cp.Targets) == 1:
		fighter, victim = src, st.bf[cp.Targets[0].ID]
	default:
		return 0, "", false
	}
	for _, t := range cp.Targets {
		if t.Kind == "player" {
			return 0, "", false
		}
	}
	if fighter == nil || victim == nil || !isCreature(fighter) || !isCreature(victim) {
		return 0, "", false
	}
	if fighter.Controller != st.me || victim.Controller != st.me {
		return 0, "", false
	}
	payoff := st.ownDamagePayoff(p.cfg.FightRowsReadEnrage)
	if payoff && !p.cfg.FightRowsReadEnrage {
		return 0, "", false
	}
	v, ok := p.fightValue(st, fighter, []targetRef{{Kind: "card", ID: victim.InstanceID}})
	if !ok {
		return 0, "", false
	}
	if payoff {
		// #3615 data41: the damage pays (Ripjaw Raptor draws, twice
		// under Wayta), so a fight that kills none of the bot's own
		// creatures keeps the row's price, and one that kills a creature
		// is charged it: Wayta fights Ripjaw rather than Pantlaza.
		if v >= 0 {
			return 0, "", false
		}
		return p.cfg.ActivateBase + v, "fight between its own creatures for the enrage payoff, less the creature it kills", true
	}
	return idleEquipMove + min(v, 0), "fight between its own creatures, with no payoff for the damage", true
}

// ownDamagePayoff reports whether a permanent of the bot's has a
// triggered row that fires when a creature is dealt damage (enrage).
// keyword also reads a row labelled by the ability word alone
// (Config.FightRowsReadEnrage).
func (st *state) ownDamagePayoff(keyword bool) bool {
	for _, c := range st.bf {
		if c.Controller != st.me {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind != "triggered" {
				continue
			}
			if enrageRow.MatchString(r.Label) && !strings.Contains(strings.ToLower(r.Label), "combat damage to a player") {
				return true
			}
			if keyword && enrageKeyword.MatchString(r.Label) {
				return true
			}
		}
	}
	return false
}
