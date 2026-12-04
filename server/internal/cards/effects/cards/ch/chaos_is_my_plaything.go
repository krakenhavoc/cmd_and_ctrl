package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chaos Is My Plaything — Scheme (Duskmourn Commander, GAP7 batch f214,
// seam S7-19, ADR 0231):
//
//	"When you set this scheme in motion, for each opponent, exile target
//	 permanent that player controls. Then each player reveals cards from
//	 the top of their library until they reveal a permanent card, puts it
//	 onto the battlefield, and puts the rest on the bottom of their
//	 library in a random order."
//
// Sylvan Primordial's one required target per opponent
// (PerOpponentRequiredClauses), exiled together. Then each player in turn
// order (APNAP) reveals until a permanent card; the permanent cards found
// enter together, each under its owner's control (CR 110.2), and each
// player's other revealed cards go to the bottom of their library in a
// random order. A player whose library holds no permanent card reveals it
// all and puts it all on the bottom. The rest happens even when no target
// was left to exile.
//
// No simplification.
func init() {
	t := effects.WhenYouSetThisSchemeInMotion("Chaos Is My Plaything — for each opponent, exile target permanent that player controls; then each player reveals until a permanent card and puts it onto the battlefield",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			var ids []uuid.UUID
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetCard {
					ids = append(ids, t.ID)
				}
			}
			if len(ids) == 0 {
				return chaosIsMyPlaythingReveal(ctx)
			}
			return g.ExileCardsKeyedForEffect(ids, ctx.ItemTail(chaosIsMyPlaythingExiled))
		})
	t.Targets = effects.PerOpponentRequiredClauses("permanent")
	effects.Register(effects.Spec{
		OracleID:     "63de6d28-4b75-4f48-aee1-e15c355fb7b2",
		Name:         "Chaos Is My Plaything",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}

// chaosIsMyPlaythingExiled is the "Then": the reveals once the exile is
// done. An on-disk key: never renamed, never reused.
var chaosIsMyPlaythingExiled = effects.CardTail("tail/chaos-is-my-plaything-exiled", func(ctx *effects.Context, _ game.TailOutcome) error {
	return chaosIsMyPlaythingReveal(ctx)
})

// chaosIsMyPlaythingReveal is each player's reveal, in APNAP order, and
// the permanent cards found put onto the battlefield together.
func chaosIsMyPlaythingReveal(ctx *effects.Context) error {
	g := ctx.Game
	var entries []game.BatchEntry
	var revealed []uuid.UUID
	for _, p := range effects.ApnapPlayers(g) {
		run, hit := effects.RevealUntil(ctx, p, func(c game.Card) bool { return c.IsPermanent() }, "Chaos Is My Plaything — reveal until a permanent card")
		revealed = append(revealed, run...)
		if hit != uuid.Nil {
			entries = append(entries, game.BatchEntry{CardID: hit, From: game.ZoneLibrary})
		}
	}
	tail := effects.WithCarry(ctx.Tail(chaosIsMyPlaythingBottom), revealed...)
	tail.Player, tail.Source = ctx.Controller(), ctx.Source()
	return g.PutOntoBattlefieldTogetherKeyedForEffect(entries, game.ZoneEntryOptions{}, tail)
}

// chaosIsMyPlaythingBottom is "puts the rest on the bottom of their
// library in a random order": each player's revealed cards still in a
// library. An on-disk key: never renamed, never reused.
var chaosIsMyPlaythingBottom = effects.CardTail("tail/chaos-is-my-plaything-bottom", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	byOwner := map[uuid.UUID][]uuid.UUID{}
	for _, id := range o.Tail.Carry {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneLibrary {
			continue
		}
		if c, ok := g.LookupCardForEffect(id); ok {
			byOwner[c.Owner] = append(byOwner[c.Owner], id)
		}
	}
	for _, p := range effects.ApnapPlayers(g) {
		if ids := byOwner[p]; len(ids) > 0 {
			if err := g.PutOnBottomInRandomOrderForEffect(p, game.ZoneLibrary, ids); err != nil {
				return err
			}
		}
	}
	return nil
})
