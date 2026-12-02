package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thundercloud Elemental — Creature — Elemental {5}{U}{U}, 3/4 (Scourge, S82
// gap batch d030, #5608):
//
//	"Flying
//	 {3}{U}: Tap all creatures with toughness 2 or less.
//	 {3}{U}: All other creatures lose flying until end of turn."
//
// The first taps every creature on the battlefield, its own included, whose
// toughness is 2 or less as it resolves (CR 701.26a). The second removes flying
// from every OTHER creature on the battlefield as it resolves (CR 611.2c): a
// creature that arrives later keeps it, and the Elemental keeps its own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "24b44a35-496a-48e9-91ee-98b327d867e4",
		Name:            "Thundercloud Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{3}{U}: Tap all creatures with toughness 2 or less.",
				Purpose: game.Purpose{Answers: game.AnswerRestrict},
				Cost:    effects.ManaCost("{3}{U}"),
				Effect:  thundercloudElementalTapSmall,
			},
			{
				Label:   "{3}{U}: All other creatures lose flying until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerRestrict},
				Cost:    effects.ManaCost("{3}{U}"),
				Effect:  thundercloudElementalGroundOthers,
			},
		},
	})
}

func thundercloudElementalTapSmall(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() && !c.Tapped && c.CurrentToughness() <= 2 {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := (effects.TapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

func thundercloudElementalGroundOthers(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, c := range g.BattlefieldCardsForEffect() {
		if !c.IsCreature() || c.InstanceID == item.SourceCardID {
			continue
		}
		if err := effects.UntilEndOfTurn(ctx, c.InstanceID, nil, "Thundercloud Elemental — loses flying", game.RemoveKeywordsMod("flying")); err != nil {
			return err
		}
	}
	return nil
}
