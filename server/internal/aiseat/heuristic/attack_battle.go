package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_battle.go: an attack at a battle the bot controls, priced by
// the defense it removes (Config.AttackOwnBattles, #9673).
//
// A Siege's controller chooses an opponent to protect it, and its
// controller and the others may attack it (CR 310.9a). The enumerator
// offers those attacks, but decideAttack priced a target that is not a
// seat only through walkerAttack, which prices planeswalkers alone. So
// the bot never attacked its own battle: 61 Sieges cast and 0 attacked in
// judged119's 24 games, an Edgar Markov on 8/8 swinging at a player on 40
// beside an Invasion of Gobakhan on 3 (seed 11910122, round 8).
//
// Combat damage to a battle removes that many defense counters, and one
// with none left is defeated: a Siege is exiled and cast transformed
// (CR 310.11b). The price is the share of the defense left that the
// attacker removes, of the transformed face's value (a permanent at its
// board value, a spell at SpellPerMana per mana of the front face), less
// the protector's best block, as walkerAttackValue prices a block. Power
// the bot has already sent at the battle counts against its defense, so
// a second attacker adds only what is left. Defense removed stays
// removed, so a share short of the defeat is still worth its share.
//
// The bot attacks only a battle it controls: an attack at another
// opponent's battle helps that opponent defeat it.

// battleAttackValue is what attacking battle b with atk is worth. ok is
// false when b is not a battle of the bot's that this rule prices.
func (p *Policy) battleAttackValue(st *state, atk, b *protocol.CardView) (float64, string, bool) {
	if !p.cfg.AttackOwnBattles || atk == nil || b == nil || !isType(b, "battle") ||
		b.Controller != st.me || b.ProtectorPlayer == "" || b.ProtectorPlayer == st.me {
		return 0, "", false
	}
	def := st.evals[b.ProtectorPlayer]
	if def == nil || def.Eliminated {
		return 0, "", false
	}
	power := combatPower(atk)
	if power <= 0 || protectedFrom(b, atk) {
		return 0, "nothing to a battle", true
	}
	left := battleDefense(b)
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.AttackingTarget == b.InstanceID && c.InstanceID != atk.InstanceID {
			left -= combatPower(c)
		}
	}
	if left <= 0 {
		return 0, "the battle is already defeated", true
	}
	share := 1.0
	if power < left {
		share = float64(power) / float64(left)
	}
	v := share * p.battleDefeatValue(st, b)
	reason := fmt.Sprintf("%d of %s's %d defense", min(power, left), b.Name, left)
	if share >= 1 {
		reason = "defeats " + b.Name
	}

	// The protector's best block: the defense it keeps, plus the
	// attacker it kills, less the blocker it loses.
	var blockers []*protocol.CardView
	for _, c := range defenderBlockers(st, b.ProtectorPlayer) {
		if couldBlock(st, b.ProtectorPlayer, atk, c) {
			blockers = append(blockers, c)
		}
	}
	declared, _ := declaredAgainst(st, b.ProtectorPlayer, p.cfg.FocusNeedsValue)
	if len(blockers) == 0 || len(blockers) <= declared && !hasKeyword(atk, "menace") {
		return v, "attack battle: " + reason + ", undefended", true
	}
	killed := max(st.w.CombatValue(atk), st.permanentValue(atk)) + p.commanderDeath(st, atk) + st.ownHeldValue(p.cfg, atk)
	worst := 0.0
	for _, blk := range blockers {
		gain := v
		blockerKills, attackerKills := st.soloExchange(atk, blk, p.cfg.AttackStrikeOrder)
		if blockerKills {
			gain += killed
		}
		if attackerKills {
			gain -= st.w.CombatValue(blk)
		}
		worst = max(worst, gain)
	}
	return v - worst, "attack battle: " + reason + ", blocked", true
}

// battleDefense is the battle's defense counters.
func battleDefense(b *protocol.CardView) int {
	if b.Defense > 0 {
		return b.Defense
	}
	return b.Counters["defense"]
}

// battleDefeatValue is what defeating b is worth to the bot: its
// transformed face, cast for free. A permanent face is priced at its
// board value, and any face at no less than SpellPerMana per mana of
// the front face's cost, which is what the cast saves.
func (p *Policy) battleDefeatValue(st *state, b *protocol.CardView) float64 {
	floor := p.cfg.SpellPerMana * float64(manaValue(b.ManaCost, 0))
	if len(b.Faces) < 2 {
		return floor
	}
	back := b.Faces[1]
	face := protocol.CardView{
		InstanceID: b.InstanceID, Name: back.Name, TypeLine: back.TypeLine, ManaCost: b.ManaCost,
		Power: back.Power, Toughness: back.Toughness, Controller: st.me, Owner: b.Owner,
		Purpose: back.Purpose,
	}
	if isPermanentSpell(&face) || isCreature(&face) {
		return max(floor, st.w.permanentValue(&face))
	}
	return floor
}

// battleAttack prices one attack move at the bot's battle inside
// decideAttack, with the charges a walker attack gets (walkerAttack):
// the reserve kept home, the attack tax, and what the attacker is worth
// on defence until the bot untaps.
func (p *Policy) battleAttack(st *state, m legal.Move, atk *protocol.CardView, home []*protocol.CardView,
	push, secured map[string]bool, keepHome, available int) (float64, string, bool) {
	ap := decode[attackParams](m.Params)
	b := st.bf[ap.Target]
	v, reason, ok := p.battleAttackValue(st, atk, b)
	if !ok || len(push) > 0 || secured[b.ProtectorPlayer] {
		return 0, "", false
	}
	if keepHome > 0 && available <= keepHome && !hasKeyword(atk, "vigilance") {
		return 0, "", false
	}
	if tax := attackTaxValue(m); tax > 0 {
		v -= float64(tax) * p.cfg.AttackTaxPenalty
		reason += fmt.Sprintf(" (pays %d)", tax)
	}
	if k := p.keepValue(st, home, atk); k > 0 {
		v -= k
		reason += fmt.Sprintf(" (needed at home −%.2f)", k)
	}
	if k := p.castManaCost(st, []*protocol.CardView{atk}); k > 0 {
		v -= k
		reason += fmt.Sprintf(" (its mana −%.2f)", k)
	}
	if k := p.hitForgone(st, atk); k > 0 {
		v -= k
		reason += fmt.Sprintf(" (its hit triggers −%.2f)", k)
	}
	return v, reason, true
}
