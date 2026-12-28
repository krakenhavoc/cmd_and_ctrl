package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// evasion_grant_wait.go is Config.EvasionGrantsWaitForCombat (#9784): an
// activation that only makes the bot's own creature unblockable (or
// gives it evasion or haste) until end of turn waits in the bot's
// precombat main for the beginning of combat.
//
// pump_timing.go (#6598) and instant_pump_timing.go (#7698) hold a pump
// for the blocks but leave such a grant alone (grantsAnAttack): it
// changes who attacks and who can block, so it must come before blocks.
// Nothing made it wait for the combat, though. In bot282's arena games
// (develop b0e0ebc8f, seeds 28200–28207 on the mono-green-stompy /
// mono-white-weenie / boros-voltron / wubrg-dragons table) Rogue's
// Passage's "{4}, {T}: Target creature can't be blocked this turn" was
// activated 13 times in the precombat main and twice in the declare
// attackers step. Seed 28206, turn 10: the Passage picked Phyrexian
// Germ, then the main phase's next play moved Batterskull to a Bird, the
// 0/0 Germ died, and the 4 mana bought nothing.
//
// The beginning of combat comes after every sorcery-speed play of the
// main phase and before attackers are declared, so the grant does there
// all it does in the main phase, on the board the bot attacks with. With
// the switch on, in the bot's own precombat main with the stack empty or
// holding only the bot's own items, such an activation is held (a pass when nothing else clears the bar),
// unless it is priced at a kill (LethalBonus or more): then the main
// phase's casts must not spend its mana first. In the beginning of
// combat it clears PassThreshold, the main phase's bar, rather than
// InstantThreshold, or a grant priced between them would be lost.
//
// The bot's own items on the stack are no reason to make it now: in the
// replay of seed 28206 turn 10 with the switch on, the bot equipped
// Batterskull to the Bird first and then, with that equip on the stack,
// made the Germ unblockable (+1.68, over InstantThreshold); the equip then
// resolved and the 0/0 Germ died. Priority comes back to the main phase
// once they resolve.

// evasionGrantWaits reports whether m, priced v, is an evasion grant that
// waits for the beginning of combat.
func (p *Policy) evasionGrantWaits(st *state, m legal.Move, v float64) bool {
	return p.cfg.EvasionGrantsWaitForCombat && st.myTurn && st.step == "precombat_main" &&
		(st.sorcerySpeed || st.stackAllMine()) && v < p.cfg.LethalBonus && st.evasionGrantRow(m)
}

// evasionGrantNow reports whether m is such a grant in the bot's own
// beginning of combat with the stack empty: the window it waited for,
// where it clears PassThreshold as it would have in the main phase, not
// InstantThreshold.
func (p *Policy) evasionGrantNow(st *state, m legal.Move) bool {
	return p.cfg.EvasionGrantsWaitForCombat && st.myTurn && st.step == "begin_combat" &&
		len(st.view.Stack.Cards) == 0 && len(st.view.StackItems) == 0 && st.evasionGrantRow(m)
}

// evasionGrantRow reports whether m activates an instant-speed row of the
// bot's whose only effect is an evasion grant until end of turn on its
// own creature: the row's source itself, or its one pick.
func (st *state) evasionGrantRow(m legal.Move) bool {
	if m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || row.SorcerySpeed || row.Purpose == nil || src.Controller != st.me {
		return false
	}
	switch len(ap.Targets) {
	case 0:
		return isCreature(src) && onlyEvasion(row.Purpose.Pump)
	case 1:
		t := ap.Targets[0]
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || c.Controller != st.me || !isCreature(c) || row.Purpose.Targets == nil {
			return false
		}
		for _, e := range *row.Purpose.Targets {
			if e.Slot == t.Slot {
				return e.UntilEndOfTurn == targetBenefit && onlyEvasion(e.Pump)
			}
		}
	}
	return false
}

// onlyEvasion reports whether pump grants "can't be blocked" or evasion
// keywords, and nothing else. Haste is left out: a haste grant may be for
// a {T} row whose card or mana the main phase uses (haste_tap.go).
func onlyEvasion(pump *protocol.PumpView) bool {
	if pump == nil || pump.Power != 0 || pump.Toughness != 0 || pump.CantBlock || len(pump.OneOf) > 0 {
		return false
	}
	if !pump.CantBeBlocked && len(pump.Keywords) == 0 {
		return false
	}
	for _, k := range pump.Keywords {
		if k != "landwalk" && !evasionKeywords[k] {
			return false
		}
	}
	return true
}
