package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d004_helpers.go — S82 gap batch d004 (Torment, #5612).

// S82OldD004ChampionEnters is Laquatus's Champion's enters ability: the target
// player loses 6 life, and is remembered on the Champion (its chosen player) so
// the leaves ability can name "that player".
func S82OldD004ChampionEnters(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		if SourceIsStillThisPermanent(g, item) {
			if err := g.SetChosenPlayerForEffect(item.SourceCardID, t.ID); err != nil {
				return err
			}
		}
		return g.ChangePlayerLifeForEffect(item.SourceCardID, t.ID, -6)
	}
	return nil
}

// S82OldD004ChampionLeaves is the leaves ability: the player the enters ability
// chose, as the Champion last had them (CR 608.2h), gains 6 life. A Champion
// whose enters ability never resolved names nobody.
func S82OldD004ChampionLeaves(g *game.Game, item *game.StackItem) error {
	info, ok := g.LastKnownPermanentForEffect(item.SourceCardID)
	if !ok || info.ChosenPlayer == uuid.Nil {
		return nil
	}
	if p := g.PlayerByIDForEffect(info.ChosenPlayer); p == nil || p.Eliminated {
		return nil
	}
	return g.ChangePlayerLifeForEffect(item.SourceCardID, info.ChosenPlayer, 6)
}

// S82OldD004CreatureCardsInYourGraveyardAtLeast is Mortal Combat's intervening
// "if": the controller's graveyard holds n or more creature cards.
func S82OldD004CreatureCardsInYourGraveyardAtLeast(g *game.Game, player uuid.UUID, n int) bool {
	p := g.PlayerByIDForEffect(player)
	return p != nil && !p.Eliminated && CreatureCardsInGraveyard(g, player) >= n
}
