package game

// damage_pause.go — state-based actions wait for a damage, life or
// counter event paused outside a resolution (#7572, CR 510.2, CR 704.3).
//
// THE RULE. All of a combat damage step's damage is dealt at once
// (CR 510.2), and state-based actions are checked when a player would
// next get priority (CR 704.3), which is after all of it.
//
// THE BUG. A combat damage event that two replacement effects apply to
// asks its affected player their order (CR 616.1) and lands from the
// answer. The rest of the step's damage lands without waiting, and the
// step then ran the state-based actions with the question still open. A
// creature that died there took its own replacement effect with it: a
// Watchful Radstag dealt 4 under Gisela and Angrath's Marauders was asked
// the order, the Marauders died, and the answer dealt 8 instead of 16.
//
// THE FIX. The boundary waits for the answer, as it does for a paused
// resolution (resolution_pause.go) and for an open damage assignment
// (combat_damage_hold.go). It holds the trigger drain too: triggers go on
// the stack at the same moment (CR 603.3b). The answer ends in
// runStateChecksLocked, which holds again while another event of the step
// is still waiting.
//
// In a combat damage step a life or counter event holds as well: lifelink's
// life gain and infect's and wither's counters are results of the damage
// (CR 120.3) and pause the same way.
//
// It cannot wedge a table. Only a prompt that blocks the table holds, and
// such a prompt always has a legal answer. When its chooser leaves the
// game the prompt goes with them, and concedeLocked runs the boundary.
//
// Nothing is stored: the hold is read off the open prompts, so an undo or
// a restore has it too.

// holdForPausedDamageLocked reports whether the CR 704.3 boundary must
// wait for an open prompt that damage, or a result of combat damage, is
// paused on.
//
// Caller must hold g.mu.
func (g *Game) holdForPausedDamageLocked() bool {
	for _, c := range g.PendingChoices {
		if c == nil || c.replacementResume == nil || c.replacementResume.ev == nil {
			continue
		}
		switch c.replacementResume.ev.Kind {
		case RepEventDamage:
		case RepEventLife, RepEventCounter:
			switch g.Turn.Step {
			case StepFirstStrikeDamage, StepCombatDamage, StepLastStrikeDamage:
			default:
				continue
			}
		default:
			continue
		}
		if g.ChoicePromptBlocksTable(c) {
			return true
		}
	}
	return false
}
