package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// haste_equip_move.go — #7207: moving Lightning Greaves or Swiftfoot
// Boots onto a creature cast this turn, priced by the attack the bot's
// own planner would then make (Config.MoveHasteByPlan).
//
// equip_move.go (#2449) lets an Equipment move between the bot's own
// creatures only when the new host, as it stands, is worth more than the
// old host with it. A summoning-sick creature is discounted, so moving a
// haste Equipment onto one never paid: in the aggro2 round's 72 games, 16
// turns had Greaves or Boots on a creature that could attack without it
// beside a sick creature of power 3 or more (Malakir Bloodwitch beside a
// hasty Edgar Markov, seed 210302 turn 7; Bayou Groff beside Goreclaw,
// 210300 turn 4).
//
// A first cut priced the move by the sick creature's pumpAttackGain, and
// in 18 replays only 2 of the 6 creatures it moved onto then attacked:
// the planner's keep-home and attrition plans decide the swing. #7150's
// Config.EquipHasteToFresh (equip_haste.go) then priced the same move by
// the new host's attackGivenUp, which reads that one creature's attack
// alone and has the same blind spot. So here the planner decides, as the
// one price of such a move: with Config.MoveHasteByPlan and
// EquipHasteToFresh both on, an equip in the bot's own precombat main
// phase of an Equipment whose static row grants haste, from one of the
// bot's creatures onto a summoning-sick one, is not priced by
// equipHasteValue. It runs the planner twice (plannedAttack,
// attack_dry_run.go): on the board as it is, and on the board after the
// move, with the new host able to attack and the old host sick again if
// it entered this turn. The move is worth what it adds only when the new
// host is among the attackers sent after it and the swing sent gains
// damage (swingHit): that damage at DamageToOpponent, plus a first
// shield (shroud, hexproof, indestructible or protection) the Equipment
// brings the new host, less the shield the old host loses, each at
// attachShieldShare of the host's worth, must be above nothing; the move
// then skips equip_move.go's idleEquip and keeps the equip's ordinary
// price. Otherwise the old rule (idleEquip) stands. A first equip, from
// no host, is still equipHasteValue's. With MoveHasteByPlan off the move
// is priced as develop priced it, by equipHasteValue; with
// EquipHasteToFresh off nothing prices a haste move by its attack.
//
// With Config.HasteMovePaysMana (#7283) the mana the equip costs comes off
// too, at AttackTaxPenalty a mana: the mana buys an attack, as a CR 508.1h
// attack tax does. In data28's curated 52210 A, Swiftfoot Boots' {1} took
// hexproof off a 3/3 Grumgully for a 2/2 Thopter's attack, a net +0.15
// that did not see the {1}. Lightning Greaves' {0} is priced as before.
//
// An Equipment moves this way at most once a turn (p.hasteMoves), so a
// host left sick can not pull it back in the same main phase.

// attachShieldShare is the share of its host's worth a shield an
// Equipment grants is priced at, gained or lost.
const attachShieldShare = 0.15

// commanderShieldShare is the share of the bot's commander's worth the
// shield it loses is priced at when a haste Equipment moves off it
// (Config.HasteMoveGuardsCommander, #7283). A commander removed costs {2}
// more each time it is cast again (CR 903.8), and its deck is built
// around it: in data28, Greaves left Yuriko for Thrummingbird and Kynaios
// and Tiro for Orzhov Advokist, a one-power attack each, at the flat
// share.
const commanderShieldShare = 0.30

var (
	equipHasteRe  = regexp.MustCompile(`(?i)^(?:attached|equipped) creature (?:gets [+-]\d+/[+-]\d+ and )?has [^.]*\bhaste\b`)
	equipShieldRe = regexp.MustCompile(`(?i)^(?:attached|equipped) creature (?:gets [+-]\d+/[+-]\d+ and )?has [^.]*\b(?:shroud|hexproof|indestructible|protection from)\b`)
)

// equipGrants reports whether Equipment src's static rows give its
// creature haste, and a shield.
func equipGrants(src *protocol.CardView) (haste, shield bool) {
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		l := strings.TrimSpace(r.Label)
		haste = haste || equipHasteRe.MatchString(l)
		shield = shield || equipShieldRe.MatchString(l)
	}
	return haste, shield
}

// turnEquipMoves is the Equipment one rule moved this turn: the haste moves
// here, equip_split.go's there.
type turnEquipMoves struct {
	seat string
	turn int
	ids  map[string]bool
}

// hasteMoveByPlan prices an equip that moves a haste Equipment from one
// of the bot's creatures onto another of them. ruled is true when this
// rule, not equipHasteValue, judges the move; pays is then whether the
// planner sends the new host for more damage, net of the shields moved
// and, with Config.HasteMovePaysMana, of the mana the equip costs.
func (p *Policy) hasteMoveByPlan(st *state, src *protocol.CardView, cp activateParams, mana int) (pays, ruled bool) {
	host, target, ruled, run := p.hasteMoveRun(st, src, cp)
	if !run {
		return false, ruled
	}
	// #9944 (equip_dry_run_cap.go): past the decision's dry runs, the move
	// is not proven.
	if !p.equipRunAllowed(st, src, target) {
		return false, true
	}
	before := p.hasteBase(st)
	moved := *st.view
	moved.Battlefield.Cards = append([]protocol.CardView(nil), st.view.Battlefield.Cards...)
	hostSick := st.enteredThisTurn(host.InstanceID)
	for i := range moved.Battlefield.Cards {
		c := &moved.Battlefield.Cards[i]
		switch c.InstanceID {
		case target.InstanceID:
			c.SummoningSick = false
			c.Abilities = append(append([]string(nil), c.Abilities...), "haste")
		case host.InstanceID:
			if hostSick {
				c.SummoningSick = true
			}
		}
	}
	after := p.sharedMoved(st, moved, target.InstanceID, host.InstanceID, hostSick)
	if _, ok := after[target.InstanceID]; !ok {
		return false, true
	}
	gain := sentDamage(st, after) - sentDamage(st, before)
	if gain <= 0 {
		return false, true
	}
	v := float64(gain) * p.cfg.DamageToOpponent
	if _, shield := equipGrants(src); shield {
		v += p.shieldMoveValue(st, host, target)
	}
	if p.cfg.HasteMovePaysMana {
		v -= float64(mana) * p.cfg.AttackTaxPenalty
	}
	return v > 0, true
}

// hasteMoveRun is hasteMoveByPlan's test of whether it judges the move
// and, when it does, whether a dry run on the moved board is needed for
// the answer: ruled as hasteMoveByPlan's, and run when the planner must
// be asked, with the Equipment's host and its target.
func (p *Policy) hasteMoveRun(st *state, src *protocol.CardView, cp activateParams) (host, target *protocol.CardView, ruled, run bool) {
	if !p.cfg.MoveHasteByPlan || !p.cfg.EquipHasteToFresh || src == nil || src.Controller != st.me || st.view == nil || !st.myTurn {
		return nil, nil, false, false
	}
	if st.step != "precombat_main" && st.step != "begin_combat" {
		return nil, nil, false, false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip {
		return nil, nil, false, false
	}
	haste, _ := equipGrants(src)
	if !haste {
		return nil, nil, false, false
	}
	host = st.attach.hostOf(src)
	if host == nil || host.Controller != st.me || !isCreature(host) {
		return nil, nil, false, false
	}
	for _, t := range cp.Targets {
		if t.Kind != "player" {
			target = st.bf[t.ID]
			break
		}
	}
	if target == nil || target.Controller != st.me || target.InstanceID == host.InstanceID {
		return nil, nil, false, false
	}
	// From here the move is this rule's: what follows only says no.
	if st.step != "precombat_main" || len(st.stack) > 0 {
		return nil, nil, true, false
	}
	if h := p.hasteMoves; h != nil && h.seat == st.me && h.turn == st.turn && h.ids[src.InstanceID] {
		return nil, nil, true, false
	}
	if !target.SummoningSick || target.Tapped || combatPower(target) <= 0 || hasKeyword(target, "defender") {
		return nil, nil, true, false
	}
	return host, target, true, true
}

// shieldMoveValue is a shield Equipment's shield gained by target less the
// one host loses.
func (p *Policy) shieldMoveValue(st *state, host, target *protocol.CardView) float64 {
	hostShare := attachShieldShare
	if p.cfg.HasteMoveGuardsCommander && host.IsCommander && host.Owner == st.me {
		hostShare = commanderShieldShare
	}
	return attachShieldShare*st.permanentValue(target) - hostShare*st.permanentValue(host)
}

// hasteBase is plannedAttack on the board as it stands, once a decision.
func (p *Policy) hasteBase(st *state) map[string]string {
	if !st.hasteBaseDone {
		st.hasteBase = p.sharedBase(st)
		st.hasteBaseDone = true
	}
	return st.hasteBase
}

// sentDamage is the damage the attackers sent deal unblocked.
func sentDamage(st *state, sent map[string]string) int {
	n := 0
	for id := range sent {
		if c := st.bf[id]; c != nil {
			n += swingHit(c)
		}
	}
	return n
}

// noteHasteMove records an equip of a haste Equipment made in the bot's
// own precombat main phase, so it is not moved by plan again this turn.
func (p *Policy) noteHasteMove(st *state, moves []legal.Move, d aiseat.Decision) {
	if h := p.hasteMoves; h != nil && (h.seat != st.me || h.turn != st.turn) {
		p.hasteMoves = nil
	}
	if !p.cfg.MoveHasteByPlan || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindActivate ||
		!st.myTurn || st.step != "precombat_main" {
		return
	}
	cp := decode[activateParams](moves[d.Index].Params)
	src := st.bf[cp.SourceCardID]
	if src == nil {
		return
	}
	if row := rowAt(src, cp.AbilityIndex); row == nil || !row.Equip {
		return
	}
	if haste, _ := equipGrants(src); !haste {
		return
	}
	if p.hasteMoves == nil {
		p.hasteMoves = &turnEquipMoves{seat: st.me, turn: st.turn, ids: map[string]bool{}}
	}
	p.hasteMoves.ids[src.InstanceID] = true
}
