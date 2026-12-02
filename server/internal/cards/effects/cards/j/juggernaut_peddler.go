package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Juggernaut Peddler — Creature — Human Artificer {W}{B}, 2/2 (Year of the
// Brothers' War, Arena Alchemy; #6479):
//
//	"Vigilance
//	 When Juggernaut Peddler enters, target player reveals all nonland cards in
//	 their hand. You may choose one of those cards. If you do, that player
//	 exiles it and conjures a card named Juggernaut into their hand."
//
// Only the nonland cards are revealed (the rest of the hand stays hidden); you
// may choose one of them, it is exiled from that player's hand, and the
// Juggernaut is conjured into THAT player's hand (they conjure it, so they own
// it), but only if the card really reached exile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1015f68c-f6fe-4e19-80c4-2bd489b379be",
		Name:            "Juggernaut Peddler",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Juggernaut Peddler — target player reveals all nonland cards in their hand; you may choose one, and if you do, that player exiles it and conjures a card named Juggernaut into their hand",
				juggernautPeddlerEnters),
				effects.TargetPlayer("target player")),
		},
	})
}

func juggernautPeddlerEnters(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	target := effects.TargetedPlayer(ctx)
	if target == uuid.Nil {
		return nil
	}
	p := g.PlayerByIDForEffect(target)
	if p == nil || p.Hand == nil {
		return nil
	}
	var nonland []uuid.UUID
	for _, c := range p.Hand.Cards {
		if !c.IsLand() {
			nonland = append(nonland, c.InstanceID)
		}
	}
	if len(nonland) > 0 {
		g.RevealForEffect(game.RevealSpec{Player: target, Source: item.SourceCardID, Cards: nonland,
			Reason: "Juggernaut Peddler — reveal all nonland cards in your hand"})
	}
	return effects.ChooseFromRevealedHand{
		Player:   target,
		Filter:   effects.Nonland(),
		Label:    "nonland card",
		Exile:    true,
		Optional: true,
		Revealed: true,
		Then:     juggernautPeddlerConjure,
	}.Apply(ctx)
}

// juggernautPeddlerConjure conjures the Juggernaut into the hand of the player
// whose card was exiled, if it reached exile. An on-disk key: never renamed,
// never reused.
var juggernautPeddlerConjure = effects.RevealedPickThen("revealed-pick/juggernaut-peddler-conjure",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		if len(pick.Chosen) == 0 {
			return nil
		}
		if z := ctx.Game.FindCardZoneForEffect(pick.Chosen[0].InstanceID); z == nil || z.Kind != game.ZoneExile {
			return nil
		}
		effects.CheckConjure("Juggernaut Peddler", effects.Conjure{Names: []string{"Juggernaut"}, Zone: game.ZoneHand})
		_, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
			Player: pick.FromPlayer, Source: pick.Source, Names: []string{"Juggernaut"}, Zone: game.ZoneHand,
		})
		return err
	})
