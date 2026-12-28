package protocol

import "testing"

// trig135: the precon trigger-order audit. Promise of Aclazotz's "you may
// sacrifice a non-Demon creature. If you do, populate" and Encore's
// "sacrifice the tokens" trigger at the same end step (lcc-blood-rites).
// The forced sacrifice takes the Encore tokens either way, so the choice
// first can spend one of them and populate can copy another.

var (
	trig135Promise = [2]string{"Promise of Aclazotz — you may sacrifice a non-Demon creature; if you do, populate",
		"At the beginning of your end step, you may sacrifice a non-Demon creature. If you do, populate. (Create a token that's a copy of a creature token you control.)"}
	trig135Encore     = [2]string{"Encore — sacrifice the tokens", ""}
	trig135Mobilize   = [2]string{"Mobilize — sacrifice the Warriors", ""}
	trig135Chitter    = [2]string{"Chitterspitter — sacrifice a token, put an acorn counter on it", "At the beginning of your upkeep, you may sacrifice a token. If you do, put an acorn counter on this artifact."}
	trig135Stench     = [2]string{"Stenchskipper — sacrifice this creature", "At the beginning of the end step, if you control no Goblins, sacrifice this creature."}
	trig135Taskmaster = [2]string{"Demonic Taskmaster — sacrifice a creature other than this creature", "At the beginning of your upkeep, sacrifice a creature other than this creature."}
)

func TestSuggestTriggerOrderChosenSacrificeBeforeForcedSacrifice(t *testing.T) {
	const rule = "a sacrifice of your choice before your forced sacrifice"
	for _, first := range [][2]string{trig135Promise, trig135Chitter, trig135Taskmaster} {
		for _, then := range [][2]string{trig135Encore, trig135Mobilize, trig135Stench} {
			wantFirst(t, 30, first, then, rule)
		}
	}
}

// Two forced sacrifices, or two of the player's choice, keep their order:
// neither can spend what the other takes.
func TestSuggestTriggerOrderKeepsTwoSacrificesOfOneKind(t *testing.T) {
	wantUnsorted(t, 30, trig135Encore, trig135Mobilize)
	wantUnsorted(t, 30, trig135Chitter, trig135Taskmaster)
}
