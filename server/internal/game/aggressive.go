package game

import "github.com/google/uuid"

// aggressive.go — S7-12 (#6479): aggressive, the keyword of Bear with Set's
// Mechanic (Mystery Booster 2 playtest):
//
//	"Aggressive (During your turn, there is an additional combat phase
//	 after the first, and only creatures with aggressive may attack
//	 during it.)"
//
// The keyword is a static ability with no rule number of its own, so the
// reminder text is the rule. Read as the engine reads every other "there is
// an additional combat phase" (turn_plan.go): the phase is added as the
// first combat phase of the turn ends, if the active player then controls a
// permanent with aggressive. That is the one moment the static's statement
// decides anything — a turn whose first combat has passed cannot have a
// phase "after the first" put behind it, and a permanent that left before
// then had stopped saying so. The phase follows the first combat directly
// (AnchorThisPhase puts it ahead of anything already added after it, CR
// 500.8), and its "only creatures with aggressive may attack" is a
// "can't attack" on every creature without the keyword, read live and bound
// to that combat phase (ScopeCreaturesMatching through
// DuringCombatPhaseRuleEffectForEffect), so a creature that gains or loses
// aggressive before attackers are declared is judged as it is then.
//
// How many phases: one, however many permanents with aggressive the player
// controls. The keyword states a fact about the turn ("there is an
// additional combat phase … during it"), and the restriction names that one
// phase; a second instance states the same fact again. Under shared team
// turns (CR 805.4) the turn is each active player's, so any of them may
// control the permanent, and the team's turn still gets one phase.

// KeywordAggressive is the canonical token.
const KeywordAggressive = "aggressive"

// aggressiveCombatLabel is the restriction's label in the log and the view.
const aggressiveCombatLabel = "Aggressive — only creatures with aggressive may attack during this combat"

// addAggressiveCombatLocked adds the aggressive combat phase as the cursor
// leaves the end of combat step of the turn's first combat phase, when the
// active player (any of them, under shared team turns) controls a
// permanent with aggressive. Called from advanceCursorLocked before the
// cursor moves.
//
// Caller must hold g.mu (write).
func (g *Game) addAggressiveCombatLocked() {
	if g.Turn.Step != StepEndCombat || g.Battlefield == nil {
		return
	}
	if first, ok := g.nthPhaseIDLocked(PhaseKindCombat, 1); !ok || first != g.Turn.PhaseID {
		return
	}
	var source, controller uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if g.IsActiveTeamPlayerLocked(c.Controller) && HasKeyword(c, KeywordAggressive) {
			source, controller = c.InstanceID, c.Controller
			break
		}
	}
	if source == uuid.Nil {
		return
	}
	ids := g.AddPhasesForEffect(source, PhaseAnchor{Kind: AnchorThisPhase}, PhaseKindCombat)
	if len(ids) == 0 {
		return
	}
	g.DuringCombatPhaseRuleEffectForEffect(ids[0], source, ScopeCreaturesMatching, controller,
		[]Mod{MatchingRestrictionMod(CantAttack, []PermanentQuery{{WithoutKeyword: KeywordAggressive}})},
		aggressiveCombatLabel)
}
