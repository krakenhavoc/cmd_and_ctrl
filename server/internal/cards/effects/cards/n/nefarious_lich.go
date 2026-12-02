package cardsn

import (
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nefarious Lich — Enchantment {B}{B}{B}{B} (Odyssey, #5613):
//
//	"If damage would be dealt to you, exile that many cards from your
//	 graveyard instead. If you can't, you lose the game.
//	 If you would gain life, draw that many cards instead.
//	 When this enchantment leaves the battlefield, you lose the game."
//
// The first line is a damage replacement whose replacing event is the
// exile (ReplaceDamageDealtTo, ThenInstead): you are never dealt the
// damage, so you lose no life and a lifelink source gains nothing (CR
// 614.1a), and "damage can't be prevented" does not stop it. Several
// sources dealing damage to you at once are one exile of the total. You
// choose which cards; with fewer cards than that in your graveyard you
// can't, and lose the game. Immortal Coil's pick, with the loss.
//
// The second is Lich's: the gain is cancelled and each point is one draw
// (CR 614.1a). The third triggers on any departure from the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d79e8ec4-b44b-4598-991c-7781dab55868",
		Name:         "Nefarious Lich",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.ReplaceDamageDealtTo(effects.PreventionStatic{
				To:    effects.ToYou,
				Then:  nefariousLichExileBody,
				Label: "Nefarious Lich — if damage would be dealt to you, exile that many cards from your graveyard instead",
			}),
			{
				Watches: []game.EventKind{game.EventChangeLife},
				AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
					return ev.Kind == game.RepEventLife && ev.LifeDelta > 0 && src != nil && ev.LifePlayer == src.Controller
				},
				Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
					n := ev.LifeDelta
					ev.Cancel()
					return g.DrawNForEffect(src.Controller, n)
				},
				Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
					return src.Controller
				},
				Label: "Nefarious Lich — if you would gain life, draw that many cards instead",
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisLeaves("Nefarious Lich — you lose the game", effects.Do(effects.LoseTheGame{})),
		},
	})
}

// nefariousLichExileBody is "exile that many cards from your graveyard. If
// you can't, you lose the game." An on-disk key: never renamed, never
// reused.
var nefariousLichExileBody = game.DelayedBody("nefarious-lich/exile-that-many", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	n := p.Amount
	you := g.PlayerByIDForEffect(item.Controller)
	if n <= 0 || you == nil {
		return nil
	}
	var cards []uuid.UUID
	if you.Graveyard != nil {
		for _, c := range you.Graveyard.Cards {
			cards = append(cards, c.InstanceID)
		}
	}
	if len(cards) < n {
		return effects.LoseTheGame{Player: you.ID}.Apply(effects.NewContext(g, item))
	}
	if n == len(cards) {
		g.ExileCardsForEffect(cards)
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  you.ID,
		Source:   item.SourceCardID,
		Question: fmt.Sprintf("Nefarious Lich — exile %d cards from your graveyard", n),
		Cards:    cards,
		Min:      n,
		Max:      n,
		ThenKey:  nefariousLichExileChosen,
	})
	return nil
})

// nefariousLichExileChosen exiles the picked cards still in the graveyard,
// topping up from the candidates so exactly that many go. An on-disk key.
var nefariousLichExileChosen = game.RegisterChooseCardsThen("choose-cards/nefarious-lich-exile", func(g *game.Game, r game.CardsChosen) error {
	inGraveyard := func(id uuid.UUID) bool {
		z := g.FindCardZoneForEffect(id)
		return z != nil && z.Kind == game.ZoneGraveyard && z.Owner == r.Chooser
	}
	var exile []uuid.UUID
	for _, ids := range [][]uuid.UUID{r.Picked, r.Candidates} {
		for _, id := range ids {
			if len(exile) < r.Min && inGraveyard(id) && !slices.Contains(exile, id) {
				exile = append(exile, id)
			}
		}
	}
	g.ExileCardsForEffect(exile)
	return nil
})
