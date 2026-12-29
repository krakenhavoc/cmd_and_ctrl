package cardsj

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jackknight — Artifact Creature — Cyborg Knight {1}{W}, 1/1 (Unstable,
// The List, S82 GAP7 f144, #6479):
//
//	"Whenever another artifact you control enters, put a +1/+1 counter on
//	 this creature. If that artifact is a Contraption, this creature gains
//	 lifelink until end of turn."
//
// One trigger. Whether the artifact is a Contraption is read as it
// resolves, as the artifact is or last was on the battlefield (CR 608.2h):
// an assembled Contraption is one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "81025603-f62b-4635-bbf1-5814cc60d615",
		Name:         "Jackknight",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WithEntryArtifact(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, true)
				return ok && c.IsArtifact()
			}, "Jackknight — put a +1/+1 counter on this creature", jackknightResolve), true),
		},
	})
}

func jackknightResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if err := (effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
		return err
	}
	info, ok := ctx.TriggeringPermanent()
	if !ok || !slices.ContainsFunc(info.Characteristic.Subtypes, func(s string) bool {
		return strings.EqualFold(s, game.ContraptionSubtype)
	}) {
		return nil
	}
	if ctx.IsNewSourceObject(ctx.Source()) {
		return nil
	}
	return effects.GrantKeywordUntilEOT{Target: ctx.Source(), Keywords: []string{"lifelink"}, Label: "Jackknight — lifelink"}.Apply(ctx)
}
