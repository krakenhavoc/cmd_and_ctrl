package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// defense_pick.go is Config.PriceDefensePicks (#7553): the opponent named by
// a card that then answers that player's attack on the bot.
//
// Stalking Leonin's "secretly choose an opponent" is an option_pick no rule
// read, so the first listed opponent was named, 8 of 8 in data53. Its reveal
// exiles an attacking creature only if the named player controls it, so a
// seat that never attacks wastes the card. The prompt now says what the card
// does (control_purpose "defense"), and the bot names the opponent with the
// most power to attack with, evasive power counted again, as the threat model
// weighs them (table_threat.go). With no power anywhere, or level power, the
// opponent closest to winning is named.
//
// The choice is secret. The reason says how it was made and never who was
// named, because a reason can be logged.

// controlForDefense is game.ControlForDefense on the wire.
const controlForDefense = "defense"

// defensePickValue scores one seat of such a prompt. ok is false when the
// prompt is not one, or the switch is off.
func (p *Policy) defensePickValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !p.cfg.PriceDefensePicks || ch == nil || ch.ControlPurpose != controlForDefense ||
		index == nil || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "", false
	}
	const why = "defend against the biggest attacker"
	// The enumerator's order breaks every tie.
	tie := -float64(*index) / 1e6
	s := st.table().Of(ch.PickOptions[*index].Player)
	if s == nil || s.ID == st.me {
		return tie - 1000, why, true
	}
	tw := st.w.Table
	return tw.Power*float64(s.Power) + tw.Evasive*float64(s.EvasivePower) + s.Score/1000 + tie, why, true
}
