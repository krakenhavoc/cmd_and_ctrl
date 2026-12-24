package decks

import (
	"regexp"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// edictRowNotDeclared are the untargeted triggered rows whose label reads
// as an edict and that rightly declare none (#7595).
var edictRowNotDeclared = map[string]string{
	"Bronze Bombshell":             "its own controller gives up the Bombshell itself, nothing else",
	"Fandaniel, Telophoroi Ascian": "printed as \"may sacrifice\": the player can lose life instead",
	"The Five Stages of Grief":     "the bot would read its targeted chapters II and IV, which declare nothing, as this removal (heuristic stackItemTrigger)",
	"Pharika's Spawn":              "the edict needs the escape, and the row fires on any entry (ADR 0009's #3882 amendment)",
}

var (
	edictLabel = regexp.MustCompile(`(?i)\b(that player|each player|each opponent|each other player) sacrifices\b`)
	// "loses 3 life unless that player sacrifices ..." leaves the
	// sacrifice to the player: it takes nothing they would keep.
	edictUnless      = regexp.MustCompile(`(?i)unless (that player|they) sacrifices?\b`)
	edictOfOnePlayer = regexp.MustCompile(`(?i)\bthat player sacrifices\b`)
)

// TestEdictTriggerRowsDeclareTheEdict holds every untargeted triggered row
// (an emblem's too) whose label says a player sacrifices to a declaration
// smart auto-pass can read: AnswerRemove on the row, or a sweep on the row
// or the card (#7595). An edict on "that player" at the beginning of a step
// also says it takes from that step's player.
func TestEdictTriggerRowsDeclareTheEdict(t *testing.T) {
	n := 0
	for _, spec := range effects.All() {
		rows := spec.Triggered
		if spec.Emblem != nil {
			rows = append(rows[:len(rows):len(rows)], spec.Emblem.Triggered...)
		}
		for _, row := range rows {
			if row.Targets != nil || row.TargetsFrom != nil || !edictLabel.MatchString(row.Key) || edictUnless.MatchString(row.Key) || edictRowNotDeclared[spec.Name] != "" {
				continue
			}
			n++
			if !row.Purpose.Answers.Has(game.AnswerRemove) && row.Purpose.Sweep.IsZero() && spec.Purpose.Sweep.IsZero() {
				t.Errorf("%s: %q declares no edict; wrap it in effects.TriggerEdict or TriggerEdictOf", spec.Name, row.Key)
			}
			step := false
			for _, k := range row.Watches {
				step = step || k == game.EventBeginUpkeep || k == game.EventBeginEndStep
			}
			if step && edictOfOnePlayer.MatchString(row.Key) && row.Purpose.EdictPlayer != game.EdictEventActor {
				t.Errorf("%s: %q takes from the step's player; declare it with TriggerEdictOf(game.EdictEventActor, ...)", spec.Name, row.Key)
			}
		}
	}
	if n < 60 {
		t.Errorf("only %d edict rows read, want at least 60: the label pattern has drifted", n)
	}
}

// edictOfOpponents reads a label whose edict takes only from the row
// controller's opponents: "each opponent sacrifices", Grave Pact's "each
// other player sacrifices", "defending player sacrifices".
var edictOfOpponents = regexp.MustCompile(`(?i)\b(each opponent|each other player|defending player)\b[^;]*\bsacrifices\b`)

// opponentEdictNotDeclared are the rows edictOfOpponents reads that rightly
// leave EdictOpponents off.
var opponentEdictNotDeclared = map[string]string{
	"Gisa's Favorite Shovel": "an Equipment's controller need not be the attacking player, so the defending player can be the Shovel's controller",
}

// TestOpponentEdictRowsDeclareTheirOpponents holds every untargeted
// triggered edict whose label takes only from its controller's opponents
// to EdictOpponents (#7858), so smart auto-pass doesn't read the seat's
// own Dictate of Erebos trigger as a threat to its own creatures.
func TestOpponentEdictRowsDeclareTheirOpponents(t *testing.T) {
	n := 0
	for _, spec := range effects.All() {
		rows := spec.Triggered
		if spec.Emblem != nil {
			rows = append(rows[:len(rows):len(rows)], spec.Emblem.Triggered...)
		}
		for _, row := range rows {
			if row.Targets != nil || row.TargetsFrom != nil || !row.Purpose.Answers.Has(game.AnswerRemove) || !row.Purpose.Sweep.IsZero() || !edictOfOpponents.MatchString(row.Key) || opponentEdictNotDeclared[spec.Name] != "" {
				continue
			}
			n++
			if row.Purpose.EdictPlayer != game.EdictOpponents {
				t.Errorf("%s: %q takes only from opponents; declare it with TriggerEdictOf(game.EdictOpponents, ...) or EdictPlayer: game.EdictOpponents", spec.Name, row.Key)
			}
		}
	}
	if n < 50 {
		t.Errorf("only %d opponent edict rows read, want at least 50: the label pattern has drifted", n)
	}
}
