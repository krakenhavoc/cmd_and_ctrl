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
	if f, _ := p.reflectFight(st, cp); f != nil {
		// #7892: the fight pays back at an opponent (fight_reflect.go).
		return 0, "", false
	}
	payoff := p.fightDamagePayoff(st, fighter, victim)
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

// fightDamagePayoff is ownDamagePayoff for one fight between fighter and
// victim. With Config.FightPayoffNeedsFighter (#9898, data146) a row that
// fires only when its own creature is dealt damage counts only when that
// creature is one of the two: in seed 14610400 T8 Ranging Raptors'
// "Enrage: search for a basic land card" made Wayta's fight between Wayta
// and the bot's own Pantlaza, which damages neither the Raptors nor
// anything else that pays, worth the row's flat +0.70.
func (p *Policy) fightDamagePayoff(st *state, fighter, victim *protocol.CardView) bool {
	if !p.cfg.FightPayoffNeedsFighter {
		return st.ownDamagePayoff(p.cfg.FightRowsReadEnrage)
	}
	keyword := p.cfg.FightRowsReadEnrage
	for _, c := range st.bf {
		if c.Controller != st.me {
			continue
		}
		fights := c.InstanceID == fighter.InstanceID || c.InstanceID == victim.InstanceID
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind != "triggered" || !damagePayoffRow(r.Label, keyword) {
				continue
			}
			if fights || !selfDamageRow(c.Name, r.Label, keyword) {
				return true
			}
		}
	}
	return false
}

// selfDamageRow reports a damage payoff row that fires only when its own
// creature is dealt damage: an enrage row labelled by its ability word,
// "this creature is dealt damage", or the card's own name ("whenever
// Boros Reckoner is dealt damage"). Anything else ("a creature you
// control", "one or more creatures") is read as about any creature, the
// direction that keeps the fight's price.
func selfDamageRow(name, label string, keyword bool) bool {
	if keyword && enrageKeyword.MatchString(label) {
		return true
	}
	l := strings.ToLower(label)
	if i := strings.Index(l, " — "); i >= 0 && strings.HasPrefix(l, strings.ToLower(name)) {
		l = l[i+len(" — "):]
	}
	if selfDamagedRow.MatchString(l) {
		return true
	}
	n := strings.ToLower(name)
	return n != "" && strings.Contains(l, n+" is dealt damage")
}

// selfDamagedRow is "whenever this creature (or it) is dealt damage".
var selfDamagedRow = regexp.MustCompile(`\b(?:this creature|it) (?:is|was) dealt damage\b`)

// damagePayoffRow is ownDamagePayoff's test for one triggered row.
func damagePayoffRow(label string, keyword bool) bool {
	if enrageRow.MatchString(label) && !strings.Contains(strings.ToLower(label), "combat damage to a player") {
		return true
	}
	return keyword && enrageKeyword.MatchString(label)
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
			if r.Kind == "triggered" && damagePayoffRow(r.Label, keyword) {
				return true
			}
		}
	}
	return false
}

// opposingFightPicks is Config.FightRowsReadOutcome (#7694, #3615 bot41):
// an activated fight row whose victim is an opponent's creature is worth
// what the fight does, not the victim's removal.
//
// The row declares nothing, so the victim was priced as removed and the
// fighter at the flat OwnPermanentTarget, whatever the two powers. In
// bot41's seed 7890005 (round 14) Wayta, Trainer Prodigy's row priced
// every one of the bot's nine creatures at +23.09 against an opponent's
// 16/14 Worldspine Wurm, and Wakening Sun's Avatar 7/7 fought it and died
// with the Wurm untouched; in 7890004 (round 5) Domri, Anarch of Bolas's
// -2 sent a 2/1 Thopter into a 3/3 at +5.05.
//
// With the switch the two picks leave the ordinary target price and the
// fight is priced by fightValue (CR 701.14a: each deals damage equal to
// its power to the other): the kill when the fighter's power kills the
// victim, less the fighter when the victim's power kills it back. A fight
// that kills neither is worth nothing. It is left alone, as
// FightRowsHarmOwn leaves its fight, while the bot has a payoff for its
// creatures being dealt damage, or when the fighter's own death pays (a
// dies row, Dinosaur Egg's discover): there the fight may be the point.
// A death payoff elsewhere on the board (Tributary Instructor's draw) is
// added to the outcome under Config.FightDeathReadsOutcome (#8480), and a
// commander fighter that dies is charged its recast; without it that
// payoff left the fight unpriced too, and Wayta sent Pantlaza 4/4 into
// Thassa 5/5 at +13.48. A pick the row's purpose declares an entry
// for keeps its price, and so does a fight whose picks are not a creature
// of the bot's and an opponent's.
//
// Config.FightPayoffReadsOutcome (#8429, data105) prices the fight while
// the bot has such a payoff too: fightValue plus ActivateBase for the
// payoff, as ownFightRowValue prices its own fights. Without it every
// fighter was priced as removing the victim: in seed 10520403 Wayta sent
// Kinjalli's Sunwing 4/2 into a 7/7 Patron of the Vein (+4.51) and Strong,
// the Brutish Thespian 13/13 into a 22/22 Havoc Eater (+32.31, the same
// price as Wayta 1/5's own fight), because Strong's enrage was on the
// board. Both fighters died and both victims lived.
//
// It returns rowTargets without the fight's picks, the fight's value, and
// whether it priced the fight.
func (p *Policy) opposingFightPicks(st *state, cp activateParams, rowTargets []targetRef) ([]targetRef, float64, bool) {
	if !p.cfg.FightRowsReadOutcome || len(cp.Targets) == 0 {
		return rowTargets, 0, false
	}
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return rowTargets, 0, false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil {
		return rowTargets, 0, false
	}
	for _, t := range cp.Targets {
		if t.Kind != "card" || rowEntryFor(src, cp.AbilityIndex, t) != nil {
			return rowTargets, 0, false
		}
	}
	var fighter, victim *protocol.CardView
	switch {
	case twoPickFight.MatchString(row.Label) && len(cp.Targets) == 2:
		fighter, victim = st.bf[cp.Targets[0].ID], st.bf[cp.Targets[1].ID]
	case selfFight.MatchString(row.Label) && len(cp.Targets) == 1:
		fighter, victim = src, st.bf[cp.Targets[0].ID]
	default:
		return rowTargets, 0, false
	}
	if fighter == nil || victim == nil || !isCreature(fighter) || !isCreature(victim) ||
		fighter.Controller != st.me || victim.Controller == st.me {
		return rowTargets, 0, false
	}
	payoff := p.fightDamagePayoff(st, fighter, victim)
	if payoff && !p.cfg.FightPayoffReadsOutcome {
		return rowTargets, 0, false
	}
	var deathPay float64
	if damageKills(victim, fighter, max(victim.Power, 0)) {
		if diesRow(fighter) {
			// Its own dies row (Dinosaur Egg's discover): the death is
			// the point.
			return rowTargets, 0, false
		}
		if pays := p.myDeathValue(st, fighter); pays > 0 {
			if !p.cfg.FightDeathReadsOutcome {
				return rowTargets, 0, false
			}
			// #8480: a death payoff elsewhere on the board is added to
			// the outcome, not read as the fight's whole point.
			deathPay = pays
		}
		if p.cfg.FightDeathReadsOutcome && fighter.IsCommander && fighter.Owner == st.me {
			// #8480: and the commander it loses is cast again for more.
			deathPay -= p.cfg.CommanderBonus + st.w.CommanderTax*float64(1+st.commanderCasts(fighter.InstanceID))
		}
	}
	v, ok := p.fightValue(st, fighter, []targetRef{{Kind: "card", ID: victim.InstanceID}})
	if !ok {
		return rowTargets, 0, false
	}
	v += deathPay
	if payoff {
		// #8429 (Config.FightPayoffReadsOutcome): the damage pays, so the
		// fight is worth the row's flat price on top of what it does, the
		// way ownFightRowValue prices a fight between its own creatures,
		// and not the victim's removal whatever the powers.
		v += p.cfg.ActivateBase
	}
	rest := make([]targetRef, 0, len(rowTargets))
	for _, t := range rowTargets {
		if t.Kind == "card" && (t.ID == fighter.InstanceID || t.ID == victim.InstanceID) {
			continue
		}
		rest = append(rest, t)
	}
	return rest, v, true
}
