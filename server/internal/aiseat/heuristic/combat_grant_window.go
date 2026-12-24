package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_grant_window.go is Config.CombatGrantWindows (#7761, #3615
// data62): a change until end of turn on the bot's own creature in combat
// whose every part is past the point of the combat where it does anything.
//
// temporaryBenefitValue added CombatGrant to any grant on a creature that
// is attacking or blocking, and spareCombatGrant let it go at
// LeftoverThreshold. In data62's games (develop d48e9d78a):
//
//   - seed 7930702, rounds 7 and 8: Otepec Huntmaster tapped in its own
//     declare attackers step, after the attack, to give haste to the
//     attacking Wrathful Raptors (+0.20 each time). Haste matters when
//     attackers are declared and for a {T} ability; the Raptors had
//     attacked and have none, and the Huntmaster was not home to block.
//   - seed 7930306, round 13: Higure, the Still Wind paid {2} to make
//     itself unblockable while it blocked Sai on the opponent's turn
//     (+0.20). Evasion restricts how a creature is blocked; it does
//     nothing for a blocker, or once blockers are declared.
//
// idle_combat_rows.go (#7573) holds such grants after combat; this holds
// them inside it. With the switch on, a grant of no power or toughness
// whose keywords (and "can't be blocked") are all past their window is
// priced as redundantGrant, below passing:
//
//   - haste and vigilance on a creature already in combat (haste keeps
//     its price on a summoning-sick creature with a {T} row);
//   - reach on any creature in combat;
//   - evasion (can't be blocked, flying, menace, landwalk, fear,
//     intimidate, skulk, shadow, horsemanship) on a blocker, or on an
//     attacker once blockers are declared.
//
// Power, toughness and the keywords that matter in combat damage (first
// strike, trample, deathtouch, lifelink, indestructible, protection) keep
// their price, and so does a grant with a choice of keywords (OneOf).

// evasionKeywords restrict how their creature can be blocked: they matter
// for an attacker until blockers are declared, and never for a blocker.
var evasionKeywords = map[string]bool{
	"flying": true, "menace": true, "fear": true, "intimidate": true,
	"skulk": true, "shadow": true, "horsemanship": true, "landwalk": true,
}

// blocksDeclaredStep reports whether step comes after the turn's blockers
// are declared, within combat.
func blocksDeclaredStep(step string) bool {
	switch step {
	case "declare_blockers", "first_strike_damage", "combat_damage", "end_combat":
		return true
	}
	return false
}

// grantPastWindow reports whether every part of pump, a benefit on the
// bot's own creature c in combat, is past the point where it does
// anything (Config.CombatGrantWindows).
func (p *Policy) grantPastWindow(st *state, c *protocol.CardView, pump *protocol.PumpView) bool {
	if !p.cfg.CombatGrantWindows || pump == nil || c == nil || !inCombatNow(st, c) {
		return false
	}
	if pump.Power != 0 || pump.Toughness != 0 || pump.CantBlock || len(pump.OneOf) > 0 {
		return false
	}
	if !pump.CantBeBlocked && len(pump.Keywords) == 0 {
		return false
	}
	blocking := c.BlockingTarget != ""
	evasionGone := blocking || blocksDeclaredStep(st.step)
	if pump.CantBeBlocked && !evasionGone {
		return false
	}
	for _, k := range pump.Keywords {
		switch {
		case k == "vigilance", k == "reach":
		case k == "haste":
			if c.SummoningSick && hasTapRow(c) {
				return false
			}
		case evasionKeywords[k] || strings.HasSuffix(k, "walk"):
			if !evasionGone {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// hasTapRow reports whether c has an activated ability with {T} in its
// cost.
func hasTapRow(c *protocol.CardView) bool {
	for i := range c.ActivatedAbilities {
		if c.ActivatedAbilities[i].TapCost {
			return true
		}
	}
	return false
}
