package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Simulacrum Synthesizer — Artifact {2}{U} (EDHREC rank 1718):
//
//	"When this artifact enters, scry 2.
//	 Whenever another artifact you control with mana value 3 or
//	 greater enters, create a 0/0 colorless Construct artifact
//	 creature token with "This token gets +1/+1 for each artifact
//	 you control.""
//
// The artifact deck's Construct factory: every real rock or
// equipment after it is a Karnstruct. The entry scry is Temple's;
// the Construct trigger reads the entering artifact's mana value off
// the permanent (b15AnotherBigArtifactYouControlEntered — a token
// with no cost is zero, so Treasures make nothing). The row declares
// that filter (EntryWatch, #8531), so the trigger-order check does not
// read it as reacting to a Thopter or a Treasure a batch makes.
//
// The Construct is Urza's (UrzaConstructToken): the "+1/+1 for each
// artifact you control" is the token's OWN static (ADR 0083), so it keeps
// sizing itself after the Synthesizer leaves and is never smaller than
// 1/1, as printed.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eb7a1f21-a66d-415b-8520-710b44890bb6",
		Name:         "Simulacrum Synthesizer",
		Purpose:      game.Purpose{Scry: 2},
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Simulacrum Synthesizer — scry 2", effects.Do(effects.Scry{N: 2})),
			simulacrumSynthesizerEntryWatch(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B15AnotherBigArtifactYouControlEntered(ev, source, g)
			}, "Simulacrum Synthesizer — create a Construct", effects.Do(effects.CreateToken{Template: effects.UrzaConstructToken(), N: 1}))),
		},
	})
}

// simulacrumSynthesizerEntryWatch declares the Construct row's filter:
// an artifact entering under its controller with mana value 3 or
// greater (#8531).
func simulacrumSynthesizerEntryWatch(t game.TriggeredAbility) game.TriggeredAbility {
	t.EntryWatch = game.EntryWatch{Artifact: true, YourControl: true, MinManaValue: 3}
	return t
}
