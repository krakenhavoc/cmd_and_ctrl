package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// signature_guard.go is Config.CounterGuardsSignature (#10179): a
// counterspell guards the bot against an opponent's signature spell
// that is that opponent's lethal line.
//
// At an Oathbreaker table (ADR 0249) a player's signature spell sits face
// up in the command zone, and while that player's Oathbreaker is on the
// battlefield they may cast it (rule 906.11). It is a known card, as
// public as a revealed one. judged143's seed 14310600 (round 9, seq 437):
// heuristic0 (Tezzeret, 11 life) held Swan Song with five Islands open;
// heuristic1 had Garruk Wildspeaker out, eight creatures and Overrun in
// the command zone. The bot cast Hangarback Walker for X=3 (+4.06), which
// tapped every source, and on heuristic1's turn Overrun killed it with
// Swan Song in hand. The ordinary hold prices a counter at
// holdCounterShare of CounterValue at the chance of any spell, which a
// four-mana body outbids; nothing read the command zone.
//
// With the switch on, a counterspell in hand is held at KillGuardValue
// (kill_guard.go's price for the kill a counter stops) while some live
// opponent has, in its command zone, a signature spell that:
//
//   - is not refused a cast (no `cant_cast`, so its Oathbreaker is out),
//     and that opponent controls an Oathbreaker on the battlefield;
//   - declares a team pump (Overrun, +3/+3 and trample);
//   - that opponent can pay for next turn: its mana value plus {2} for
//     each earlier cast (the tax, CR 903.8) is no more
//     than the mana its permanents make;
//   - makes its next attack lethal on the bot: every creature it
//     controls that could attack on its turn, pumped, gets the bot's
//     life through the bot's untapped blockers (unblockedPower).
//
// The attack without the pump is not asked about. unblockedPower reads
// any wide board as lethal past a few blockers (in the seed, 28 power in
// eight bodies into three blockers), but such a swing trades the
// attacker's board into the bot's blockers, and in the seed heuristic1
// had not made it on the turns before. The pump is what makes the
// all-in attack free, so it is the spell to counter.
//
// Nor while the bot's own signature spell is a counterspell it may cast:
// then it has the answer in its command zone at no card, and the hand's
// counter is a second one. In the first head to head (64 deals of
// Tezzeret against Garruk, seeds from 14310600) the guard held a hand
// counter beside a castable signature Counterspell in deals 14310611
// and 14310653, over Wurmcoil Engine and a Phyrexian Metamorph, and
// lost both deals develop won: the signature Counterspell answered
// Overrun from the mana develop's lines left anyway, and the board
// those lines built held off the attack. In the seed the bot's
// Oathbreaker was in the command zone, so its Counterspell was locked.
//
// The chance is one minus killGuardMiss for each such opponent: the
// spell is there for sure, so the only miss is the opponent not seeing
// the line. A blocker the bot may attack with this turn is not counted
// home, as fog_hold_blockers.go reads it (Config.FogHoldSkipsAttackers).
// A bot that can't lose life (CantLoseLife) is not guarded.

// signatureGuard is a counterspell's hold value and chance while an
// opponent's castable team-pump signature spell makes that opponent's
// next attack lethal, and false when none does.
func (p *Policy) signatureGuard(st *state) (float64, float64, bool) {
	if !p.cfg.CounterGuardsSignature || p.cfg.KillGuardValue <= 0 || st.myEval == nil ||
		st.myEval.CantLoseLife || st.myEval.Life <= 0 || st.view == nil {
		return 0, 0, false
	}
	if st.ownSignatureCounter() {
		return 0, 0, false
	}
	miss := 1.0
	for _, o := range st.opps {
		if o == nil || o.Eliminated || st.shareTeam(o.ID, st.me) {
			continue
		}
		if p.signatureKills(st, o.ID) {
			miss *= killGuardMiss
		}
	}
	if miss >= 1 {
		return 0, 0, false
	}
	return p.cfg.KillGuardValue, 1 - miss, true
}

// signatureKills reports whether seat has a castable, affordable
// team-pump signature spell whose pump makes seat's next attack lethal
// on the bot.
func (p *Policy) signatureKills(st *state, seat string) bool {
	sv := st.seatByID(seat)
	if sv == nil || !controlsOathbreaker(st, seat) {
		return false
	}
	mana := st.manaSourcesOf(seat)
	for i := range sv.Command.Cards {
		c := &sv.Command.Cards[i]
		if !c.IsSignatureSpell || c.CantCast != "" || c.Purpose == nil || c.Purpose.TeamPump == nil {
			continue
		}
		if manaValue(c.ManaCost, 0)+2*sv.CommanderCasts[c.InstanceID] > mana {
			continue
		}
		if p.pumpedSwingKills(st, seat, c.Purpose) {
			return true
		}
	}
	return false
}

// controlsOathbreaker reports whether seat controls an Oathbreaker (a
// commander planeswalker that is no signature spell) on the battlefield.
func controlsOathbreaker(st *state, seat string) bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == seat && c.IsCommander && !c.IsSignatureSpell && !c.IsToken && isType(c, "planeswalker") {
			return true
		}
	}
	return false
}

// pumpedSwingKills reports whether seat's creatures, as they could attack
// on seat's next turn and given the team pump purpose declares, deal the
// bot its life past its blockers.
func (p *Policy) pumpedSwingKills(st *state, seat string, purpose *protocol.PurposeView) bool {
	var plain []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || !isCreature(c) {
			continue
		}
		// On seat's turn its creatures untap and are no longer summoning
		// sick (CR 502.3, 302.6).
		cp := *c
		cp.Tapped, cp.SummoningSick, cp.AttackingTarget = false, false, ""
		if hasKeyword(&cp, "defender") {
			continue
		}
		plain = append(plain, &cp)
	}
	if len(plain) == 0 {
		return false
	}
	pump := *purpose.TeamPump
	pump.Keywords = slices.Clone(pump.Keywords)
	if purpose.TeamPumpPerCreature {
		pump.Power *= len(plain)
		pump.Toughness *= len(plain)
	}
	var big []*protocol.CardView
	for _, c := range plain {
		if purpose.TeamPumpMinPower > 0 && c.Power < purpose.TeamPumpMinPower ||
			purpose.TeamPumpSubtype != "" && !hasSubtypeWord(c, strings.ToLower(purpose.TeamPumpSubtype)) ||
			purpose.TeamPumpExceptSubtype != "" && hasSubtypeWord(c, strings.ToLower(purpose.TeamPumpExceptSubtype)) {
			big = append(big, c)
			continue
		}
		big = append(big, pumped(c, []*protocol.PurposeView{{Pump: &pump}}))
	}
	keep := func(cs []*protocol.CardView) []*protocol.CardView {
		var out []*protocol.CardView
		for _, c := range cs {
			if combatPower(c) > 0 {
				out = append(out, c)
			}
		}
		return out
	}
	return unblockedPower(st, st.me, keep(big), p.guardBlockers(st)) >= st.myEval.Life
}

// guardBlockers are the bot's untapped creatures expected home to block
// before its next turn (homeBlockers' reading, as a list).
func (p *Policy) guardBlockers(st *state) []*protocol.CardView {
	attacksLeft := p.cfg.FogHoldSkipsAttackers && st.myTurn && (st.step == "precombat_main" || st.step == "begin_combat")
	var out []*protocol.CardView
	for _, c := range defenderBlockers(st, st.me) {
		if attacksLeft && c.Controller == st.me && couldAttack(c) && !hasKeyword(c, "vigilance") {
			continue
		}
		out = append(out, c)
	}
	return out
}

// ownSignatureCounter reports whether the bot's own signature spell in its
// command zone is a counterspell it may cast (no `cant_cast`).
func (st *state) ownSignatureCounter() bool {
	if st.seat == nil {
		return false
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		if c.IsSignatureSpell && c.Owner == st.me && c.CantCast == "" && c.TargetMode == "stack_spell" {
			return true
		}
	}
	return false
}
