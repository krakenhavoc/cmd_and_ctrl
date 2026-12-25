package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_team_trick.go — #8205: a team indestructible that also declares
// an undeclared-amount pump is a shield spell.
//
// Make a Stand ("Creatures you control get +1/+0 and gain indestructible
// until end of turn") declares Answers survive|pump and nothing else: no
// target, no team_pump amount. defensiveAnswerOnly turns away any `pump`
// answer, so isShieldSpell was false, #6596's shield price never saw it,
// and the mana-value proxy priced it a flat +0.60 in every window. In
// bot119's audit the bot held it through a combat its blocker died in and
// then cast it at that opponent's end step (seed 11900101 round 18), and
// cast it three times in its first main phase with no threat.
//
// With Config.ShieldsTakeTeamTricks such a cast is a shield spell
// (teamTrickShield): no permanent, no target, no modes; a purpose that is
// not otherwise priced and declares no Pump or TeamPump amount; answers
// that are only `survive`, `protect` and `prevent` beside `pump` and
// `combat_grant`, at least one of them `survive` or `protect`. So it waits
// in hand for a threat on the stack or, with #8204, for the creatures the
// combat damage would kill.

// teamTrickShield reports whether card is such a team trick.
func teamTrickShield(card *protocol.CardView, cp castParams) bool {
	if card == nil || isPermanentSpell(card) || card.Modes != nil || len(spellTargets(card, cp)) > 0 {
		return false
	}
	pv := card.Purpose
	if pv == nil || pv.Priced() || pv.Pump != nil || pv.TeamPump != nil || pv.Answers == nil {
		return false
	}
	shield := false
	for _, a := range *pv.Answers {
		switch a {
		case "survive", "protect":
			shield = true
		case "prevent", "pump", "combat_grant":
		default:
			return false
		}
	}
	return shield
}
