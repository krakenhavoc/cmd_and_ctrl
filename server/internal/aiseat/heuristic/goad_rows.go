package heuristic

import (
	"reflect"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_rows.go is #7627's Config.PriceGoadRows: an activated ability that
// only goads its target is worth what the goad stops.
//
// The row declares no purpose, so it was priced as removal of the creature:
// Laurine, the Diversion sacrificed Mind Stone and paid {2} to goad a 2/2
// (judged-ce272312-546-s3), and Sol Ring in her own upkeep for a second
// goad while the first was still on the stack (judged-7bd6bdf4-748-s0).
//
// A goad makes the creature attack somebody else until the bot's next turn.
// It is worth tapAttackShare of the creature for each of:
//
//   - the blocker the attack taps, when it has no vigilance and could block
//     a creature the bot can attack with. A Vehicle is left out: it attacks
//     by tapping another attacker;
//   - the attack it turns away, when another opponent is there to take it
//     and none of the bot's creatures would hold it: the whole share for
//     goadFullPower or more, in proportion below that. One damage from a
//     1/4 is not an attack worth paying to send elsewhere.
//
// That is what mass_goad.go gives each creature, with both halves read off
// the board. It replaces the flat ActivateBase, and a goad that stops
// nothing loses that too. goad_regoad.go still drops a creature the bot has
// goaded already.

// #10163 (data170): roll-up 168 (#10148) declared Laurine's row a
// sac_outlet answer (ADR 0142). That says what the row's cost lets the bot
// do, not what its goad does. goadRowPicks read any declared purpose as a
// row that isn't a goad, so her goad went back to targetsValue: the bot's
// own creature at OwnPermanentTarget's +0.40 plus the flat ActivateBase, an
// opponent's as a removal pick. She paid {2} and a Blood, a Treasure or an
// Equipment to goad the bot's own Nighthawk Scavenger, Kamber, Olivia and
// herself (seeds 17002009, 17002012, 17002015, 17002016), and goaded one
// Vampire Demon four times in a main phase (17002015, turn 12).
// goadRowUndeclared reads a purpose that names only that answer as none.

// goadFullPower is the power whose attack a goad turns away for its whole
// share: a tenth of a starting life.
const goadFullPower = 4

// goadRowPicks prices the picks of a goad-only row. ok is false, and the
// targets keep their ordinary price, for any other row or with the switch
// off.
//
// modes is the move's chosen bullets: a modal row whose every chosen
// bullet only goads is a goad row too (goad_mode.go, #9698).
func (p *Policy) goadRowPicks(st *state, row *protocol.ActivatedAbilityView, modes []int, targets []targetRef) (v float64, ok bool) {
	if !p.cfg.PriceGoadRows || row == nil {
		return 0, false
	}
	if (!goadRowUndeclared(row.Purpose) || !goadOnlyLabel(row.Label)) && !p.goadModeChosen(row, modes) {
		return 0, false
	}
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil {
			v += p.goadPickValue(st, c)
		}
	}
	return v, true
}

// goadPickValue is what goading c stops before the bot's next turn.
func (p *Policy) goadPickValue(st *state, c *protocol.CardView) float64 {
	if c.Controller == st.me || !isCreature(c) || hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") {
		return 0
	}
	teams := p.cfg.TeamGoadRows && len(st.mates) > 0
	if (teams && st.mateCard(c)) || (p.cfg.LateGoadRowsIdle && st.goadLateWindow()) {
		return 0
	}
	body := *c
	body.Tapped, body.SummoningSick = false, false
	share := tapAttackShare * p.cfg.RemovalConfidence * st.w.CreatureValue(&body)
	blocks, held := false, false
	for i := range st.view.Battlefield.Cards {
		m := &st.view.Battlefield.Cards[i]
		if m.Controller != st.me || !isCreature(m) || hasSubtypeWord(m, "vehicle") {
			continue
		}
		if combatPower(m) > 0 && !hasKeyword(m, "defender") && !hasRestriction(m, "cant_attack") && couldBlock(st, c.Controller, m, c) {
			blocks = true
		}
		if !m.Tapped && couldBlock(st, st.me, c, m) && (kills(m, c) || !kills(c, m)) {
			held = true
		}
	}
	others := 0
	for _, s := range st.view.Seats {
		if st.goadTurnsTo(teams, &s, c.Controller) {
			others++
		}
	}
	// #9601 (goad_rows_team.go): at a team table with nobody off the
	// bot's team to take it, the attack comes at the team's shared life.
	if teams && others == 0 && !st.teamHoldsAttack(c) {
		return 0
	}
	// bot132 (goad_heads_up.go): with nobody else to attack, an attack
	// none of the bot's creatures holds comes at the bot.
	if p.cfg.HeadsUpGoadNeedsHold && !teams && others == 0 && !st.holdsAttack(c) {
		return 0
	}
	v := 0.0
	if blocks && !hasKeyword(c, "vigilance") {
		v += share
	}
	if power := combatPower(c); others > 0 && !held && power > 0 {
		v += share * float64(min(power, goadFullPower)) / goadFullPower
	}
	return v
}

// goadRowUndeclared reports whether purpose declares nothing about what the
// row does: none at all, or only the sac_outlet answer its sacrifice cost
// gives (#10163).
func goadRowUndeclared(purpose *protocol.PurposeView) bool {
	if purpose == nil {
		return true
	}
	if purpose.Answers == nil || len(*purpose.Answers) == 0 {
		return false
	}
	for _, a := range *purpose.Answers {
		if a != "sac_outlet" {
			return false
		}
	}
	rest := *purpose
	rest.Answers = nil
	return reflect.DeepEqual(rest, protocol.PurposeView{})
}
