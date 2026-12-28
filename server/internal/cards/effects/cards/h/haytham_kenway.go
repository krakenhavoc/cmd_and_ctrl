package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Haytham Kenway — Legendary Creature — Human Knight {2}{W}{U}, 3/3
// (Assassin's Creed, #5948):
//
//	"Protection from Assassins
//	 Other Knights you control get +2/+2 and have protection from Assassins.
//	 When Haytham Kenway enters, for each opponent, exile up to one target
//	 creature that player controls until Haytham Kenway leaves the
//	 battlefield."
//
// Protection from creatures of the type is a printed keyword on Haytham
// and a layer 6 grant on the other Knights you control (Riders of Gavony's
// token), beside Lord of the Accursed's TribalAnthem for the +2/+2, the lord
// excluded and read through the layers.
//
// The enters trigger has one "up to one target creature" clause per opponent
// (taken in turn order), each limited to that opponent's
// creatures. Each chosen creature is
// exiled until this permanent leaves (Banisher Priest's ExileUntil, CR 610.3),
// each one still legal at resolution (CR 608.2b); Haytham gone before the trigger
// resolves exiles nothing.
//
// No simplification.
func init() {
	const label = "Haytham Kenway — for each opponent, exile up to one target creature that player controls until Haytham Kenway leaves the battlefield"
	t := effects.TriggerWithPurpose(effects.Targeting(effects.On(game.EventETB, effects.Self, label, haythamExile), haythamTargets), game.Purpose{ExilesUntilLeaves: true})
	knights := effects.TribeFilter{Tribes: []string{"Knight"}, Others: true, YoursOnly: true}
	effects.Register(effects.Spec{
		OracleID:        "ee6a9bac-cf5b-4edd-8cb2-874d8dd0e62a",
		Name:            "Haytham Kenway",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.ProtectionFromCreaturesOfType("Assassin")},
		Static: []game.StaticAbility{
			effects.TribalAnthem(knights, 2, 2),
			effects.TribalKeywordGrant(knights, game.ProtectionFromCreaturesOfType("Assassin")),
		},
		Triggered: []game.TriggeredAbility{t},
	})
}

// haythamTargets is "for each opponent, … up to one target creature that
// player controls": one clause for each opponent in turn order after
// Haytham's controller (PerOpponentClauses). A clause whose opponent has left
// the game or has no creature offers nothing and is skipped.
var haythamTargets = effects.PerOpponentClauses(game.MaxOpponents, "creature", effects.Creature())

// haythamExile exiles each still-legal target until Haytham leaves.
func haythamExile(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if !effects.OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	seen := map[uuid.UUID]bool{}
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard || seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		if err := (effects.ExileUntil{Target: t.ID, ThisLeaves: true, Label: "Haytham Kenway — the exiled creature returns when Haytham Kenway leaves the battlefield"}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
