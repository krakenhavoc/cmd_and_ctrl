package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// choose_player.go answers "choose a player / an opponent" at
// resolution (#3615): an option_pick whose options are seats
// (PickOptionView.Player) and whose control_purpose says what the rest
// of the card does to the seat chosen.
//
// Before this file the prompt had no rule, so every option scored the
// same and the bot took the enumerator's first seat, the one with the
// most life (#6578's "mistakes found but not fixed"). Myrkul's Edict
// then made the opponent with the most life sacrifice, whoever was
// winning, and Wishclaw Talisman went to whoever had the most life.
//
// Now, with Config.PricePlayerChoices on and a purpose on the prompt:
//
//   - "harm": the opponent the threat model (table_threat.go) reads as
//     closest to winning, the seat the harm slows most. Never the bot.
//   - "benefit": the bot itself when the card lets it choose itself
//     (Stadium Vendors), otherwise the opponent the model reads as
//     furthest from winning, the seat the help threatens least.
//
// A prompt with no purpose (who separates Fact or Fiction's piles), a
// ballot (vote.go) and every other option pick are left as they were.

// choosePlayerValue scores one seat of a "choose a player" prompt. The
// last return is false when the prompt is not one this file prices.
func (st *state) choosePlayerValue(cfg Config, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !cfg.PricePlayerChoices || ch == nil || index == nil || ch.CouncilVote != nil {
		return 0, "", false
	}
	harm := ch.ControlPurpose == "harm"
	if !harm && ch.ControlPurpose != "benefit" {
		return 0, "", false
	}
	i := *index
	if i < 0 || i >= len(ch.PickOptions) || ch.PickOptions[i].Player == "" {
		return 0, "", false
	}
	opt := ch.PickOptions[i]
	// The enumerator's order breaks every tie.
	tie := -float64(i) / 1000
	if opt.Player == st.me {
		if harm {
			return tie - 1000, "choose a player: not ourselves for a harm (" + opt.Label + ")", true
		}
		return tie + 1000, "choose a player: ourselves for a benefit (" + opt.Label + ")", true
	}
	if st.mate(opt.Player) {
		// #8521 (teams.go): the teammate is the bot's own team, just
		// below the bot itself.
		if harm {
			return tie - 900, "choose a player: not our teammate for a harm (" + opt.Label + ")", true
		}
		return tie + 900, "choose a player: our teammate for a benefit (" + opt.Label + ")", true
	}
	t := st.table()
	if t.Of(opt.Player) == nil {
		// A seat the model has no read of: below every live one.
		return tie - 500, "choose a player: " + opt.Label, true
	}
	score := t.Score(opt.Player)
	if harm {
		return score + tie, "harm the opponent closest to winning (" + opt.Label + ")", true
	}
	return -score + tie, "help the opponent furthest from winning (" + opt.Label + ")", true
}
