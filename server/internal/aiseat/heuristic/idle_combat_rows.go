package heuristic

import (
	"regexp"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_combat_rows.go is Config.IdleCombatRows (#7573, #3615 data56):
// rows of the bot's own whose only effect is on a combat that is over or
// not happening.
//
// idle_keyword_grant.go (#7274) holds a self grant of first strike,
// trample and the like after the bot's own combat. Three neighbours kept
// the flat ActivateBase and were spent as "mana sink last", or, with the
// mana gone, by paying Phyrexian life:
//
//   - Immolating Souleater's "{R/P}: This creature gets +1/+0 until end
//     of turn." in its own postcombat main: in data56's seed 7710005,
//     turn 4, fourteen activations, thirteen paid with 2 life each
//     (38 → 11). Power until end of turn after combat deals no damage.
//   - Shore Snapper's "{U}: This creature gains islandwalk until end of
//     turn." (47 activations in 42 games), postcombat and in an
//     opponent's end step. Landwalk is evasion (CR 702.14) and matters
//     only when blockers are declared.
//   - Tidal Flats' "{U}{U}: For each attacking creature without flying,
//     its controller may pay {1}. ..." in the bot's own precombat main
//     (73 activations): with no creature attacking it asks nothing and
//     does nothing.
//
// So, with nothing of an opponent's on the stack:
//
//   - a self pump that adds power and no toughness, or a self grant of
//     combat or evasion keywords only, waits for the stack in a
//     postcombat main or end step of any turn, once the turn's combat is
//     over (idleAfterCombatGrant);
//   - an untargeted row whose text speaks of attacking or blocking
//     creatures, and declares nothing but a combat grant, waits while no
//     creature is attacking or blocking (idleNoCombatRow).
//
// A toughness pump stays idle_pump.go's, and keywords that save or
// matter outside combat (indestructible, hexproof, protection, lifelink,
// deathtouch) keep their price.

// afterCombatKeywords are the keywords that do nothing once the turn's
// combat damage is dealt: combat and evasion keywords.
var afterCombatKeywords = map[string]bool{
	"first strike": true, "double strike": true, "trample": true, "menace": true,
	"flying": true, "reach": true, "vigilance": true, "fear": true, "intimidate": true,
	"shadow": true, "horsemanship": true, "skulk": true, "flanking": true,
	"islandwalk": true, "swampwalk": true, "forestwalk": true, "mountainwalk": true,
	"plainswalk": true, "landwalk": true, "desertwalk": true,
}

// combatOverStep reports whether step comes after its turn's combat.
func combatOverStep(step string) bool {
	switch step {
	case "postcombat_main", "end", "cleanup":
		return true
	}
	return false
}

// combatOnlyAnswers reports whether a purpose's answers are only pump and
// combat_grant (or none).
func combatOnlyAnswers(pv *protocol.PurposeView) bool {
	if pv.Answers == nil {
		return true
	}
	for _, a := range *pv.Answers {
		if a != "pump" && a != "combat_grant" {
			return false
		}
	}
	return true
}

// idleAfterCombatGrant reports whether activating row on src now is a
// self power pump or combat keyword grant after the turn's combat.
func (st *state) idleAfterCombatGrant(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if src == nil || row == nil || src.Controller != st.me || !isCreature(src) || !combatOverStep(st.step) {
		return false
	}
	pv := row.Purpose
	if pv == nil || pv.Pump == nil || !combatOnlyAnswers(pv) {
		return false
	}
	rest := *pv
	rest.Pump = nil
	if rest.Priced() {
		return false
	}
	pm := pv.Pump
	if pm.Toughness > 0 || pm.Power < 0 || pm.CantBlock || (pm.Power == 0 && len(pm.Keywords) == 0 && !pm.CantBeBlocked) {
		return false
	}
	for _, k := range pm.Keywords {
		if !afterCombatKeywords[k] {
			return false
		}
	}
	return !st.opponentOnStack()
}

// combatCreaturesText matches a row that speaks of attacking or blocking
// creatures.
var combatCreaturesText = regexp.MustCompile(`(?i)\b(?:attacking|blocking) creatures?\b`)

// idleNoCombatRow reports whether row on src is a combat grant over
// attacking or blocking creatures with none in combat.
func (st *state) idleNoCombatRow(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if src == nil || row == nil || src.Controller != st.me || !combatCreaturesText.MatchString(row.Label) {
		return false
	}
	pv := row.Purpose
	if pv == nil || pv.Priced() || pv.Answers == nil || len(*pv.Answers) == 0 || !combatOnlyAnswers(pv) {
		return false
	}
	for _, c := range st.bf {
		if c != nil && inCombat(c) {
			return false
		}
	}
	return !st.opponentOnStack()
}
