package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_reattach.go is Config.EquipStaysOnAttacker (#7301): an optional
// trigger that moves the bot's own Equipment onto a creature that just
// entered ("Whenever a Hamster, Mouse, Rat, or Squirrel you control
// enters, you may attach this Equipment to that creature": Sword of the
// Squeak; Inventor's Goggles, Hero's Blade, Quintessential Katana and
// Cloak and Dagger ask the same) is declined while the Equipment is on a
// creature of the bot's that can still attack this turn.
//
// The prompt had no rule of its own, so it kept the may-prompt's default
// yes. judged30's judged-9ea977e1-1215-s0: in its own precombat main the
// bot moved Sword of the Squeak off Rose Room Treasurer, a hasty 10/9
// about to attack, onto a summoning-sick Squirrel token, and the
// Treasurer attacked as a 5/4.
//
// The creature that entered did so this turn, so it cannot attack unless
// something gives it haste. The rule therefore declines only when all of
// these hold: it is the bot's own turn before attackers are declared, the
// Equipment's current host is the bot's untapped creature that can
// attack (not summoning sick without haste, no defender, no "can't
// attack"), and the Equipment itself grants no haste (an Obsidian
// Battle-Axe moved onto a new Warrior lets it attack too). Anywhere else
// the yes stands: an unattached Equipment, a host that cannot attack, or
// a prompt after combat, when the new creature is as good a home.

// equipReattachDecline reports whether ch is such a prompt that the bot
// should decline.
func (p *Policy) equipReattachDecline(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.EquipStaysOnAttacker || ch == nil || ch.Kind != choiceTriggerPrompt || !st.myTurn {
		return false
	}
	if !strings.Contains(strings.ToLower(ch.Reason), "attach") {
		return false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
	default:
		return false
	}
	eq := st.bf[ch.Source]
	if eq == nil || eq.Controller != st.me || !strings.Contains(eq.TypeLine, "Equipment") ||
		eq.AttachedTo == nil || eq.AttachedTo.Kind != "card" || equipmentGrantsHaste(eq) {
		return false
	}
	host := st.bf[eq.AttachedTo.ID]
	if host == nil || host.Controller != st.me || !isCreature(host) || host.Tapped ||
		sickToAttack(host) || hasKeyword(host, "defender") || hasRestriction(host, "cant_attack") {
		return false
	}
	return true
}

// equipmentGrantsHaste reports whether one of eq's ability rows gives the
// equipped creature haste.
func equipmentGrantsHaste(eq *protocol.CardView) bool {
	for _, r := range eq.AbilityRows {
		if strings.Contains(strings.ToLower(r.Label), "haste") {
			return true
		}
	}
	return false
}
