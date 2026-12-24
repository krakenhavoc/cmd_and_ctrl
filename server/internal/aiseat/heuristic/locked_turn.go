package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// locked_turn.go is Config.ActBeforeLockedTurn (#6696): instant removal is
// not held for a turn the bot can't cast spells in.
//
// hold_removal.go keeps instant removal for the opponents' turns, where it
// answers an attacker once it attacks. Under an opponent's "your opponents
// can't cast spells during your turn" (Dragonlord Dromoka, Grand Abolisher,
// Voice of Victory) that window never comes: the bot holds the card through
// every turn it could be cast in and dies with it in hand. In
// judged-ef05687d-1492-s1 the bot was at 15 life with Swords to Plowshares
// and a Plains up, facing 19 flying power (Korvold 9/9, Dromoka, Armament
// Dragon). It passed, held through the next player's turn too, and died to
// the swing.
//
// The rule is only about the swing that kills. A creature is a locked
// turn's killer when its controller has such a row, that seat's next
// all-in swing at the bot is lethal through the bot's blockers with it, and
// falls short without it (commanderMakesSwingLethal's count, which any
// creature can be asked). Then:
//
//   - instant removal at it is not held, in any window: every one before
//     that seat's turn may be the last, and a hold can lose its mana;
//   - its removal is priced at LethalClockFloor or more, as a commander's
//     whose next hit kills the bot is (removal_threat.go), so the mana does
//     not go to development first.
//
// Removal at anything else that seat controls is held as before, as is
// removal that leaves the swing lethal: one card does not save the bot
// there. The lock is read off the row's locks_opponents_on_your_turn, which
// the engine takes from the card's declared restriction.

// locksMyCasts reports whether opponent `seat` has a permanent that stops
// the bot casting spells during that opponent's turn.
func (st *state) locksMyCasts(seat string) bool {
	if seat == "" || seat == st.me {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat {
			continue
		}
		for j := range c.AbilityRows {
			if c.AbilityRows[j].LocksOpponentsOnYourTurn {
				return true
			}
		}
	}
	return false
}

// lockedTurnKiller reports whether opposing creature c makes its
// controller's next swing kill the bot in a turn the bot can't cast in
// (see the file comment).
func (st *state) lockedTurnKiller(cfg Config, c *protocol.CardView) bool {
	if !cfg.ActBeforeLockedTurn || c == nil || c.Controller == st.me || st.seat == nil || !isCreature(c) ||
		combatPower(c) <= 0 || st.goadedAway(c) || (st.myEval != nil && st.myEval.CantLoseLife) {
		return false
	}
	return st.locksMyCasts(c.Controller) && st.commanderMakesSwingLethal(c)
}

// savesFromLockedTurn reports whether m is a cast that removes a locked
// turn's killer.
func (p *Policy) savesFromLockedTurn(st *state, m legal.Move) bool {
	if !p.cfg.ActBeforeLockedTurn || m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil {
		return false
	}
	for _, t := range spellTargets(card, cp) {
		if t.Kind == "card" && removalPick(card, cp, t) && st.lockedTurnKiller(p.cfg, st.bf[t.ID]) {
			return true
		}
	}
	return false
}
