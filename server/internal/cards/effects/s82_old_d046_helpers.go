package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d046_helpers.go — gap batch d046 (S82 OLD, #5610): Kamahl's Summons and
// Kaboom!.

// OldD046KamahlsSummons is "each player may reveal any number of creature cards
// from their hand. Then each player creates a 2/2 green Bear creature token for
// each card they revealed this way." Every player in APNAP order picks any number
// of the creature cards in their hand (a player with none is not asked); nothing
// is revealed until the last has chosen, so no choice is made knowing another,
// then every pick is revealed together and each player creates their Bears.
func OldD046KamahlsSummons(ctx *Context) error {
	g := ctx.Game
	var legs []game.ChooseCardsPrompt
	players := ApnapOrder(g, TablePlayers(ctx))
	for _, id := range players {
		var creatures []uuid.UUID
		if p := g.PlayerByIDForEffect(id); p != nil && p.Hand != nil {
			for _, c := range p.Hand.Cards {
				if c.IsCreature() {
					creatures = append(creatures, c.InstanceID)
				}
			}
		}
		if len(creatures) == 0 {
			continue
		}
		legs = append(legs, game.ChooseCardsPrompt{
			Chooser:    id,
			FromPlayer: id,
			Source:     ctx.Source(),
			Question:   "Kamahl's Summons — reveal any number of creature cards from your hand",
			Cards:      creatures,
			Min:        0,
			Max:        len(creatures),
		})
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect(legs, oldD046SummonsRevealed, ctx.Source(), ctx.RunData(players))
	return err
}

// oldD046SummonsRevealed reveals every chosen card together, then each player
// creates a Bear for each of their own revealed cards. An on-disk key: never
// renamed, never reused.
var oldD046SummonsRevealed = RunThen("prompt-run/old-d046-kamahls-summons", func(ctx *Context, r game.RunDone) error {
	picks := r.Picks()
	revealed := picks.Cards()
	if len(revealed) == 0 {
		return nil
	}
	ctx.Game.RevealForEffect(game.RevealSpec{
		Source: ctx.Source(),
		Reason: "Kamahl's Summons — each player reveals creature cards",
		Cards:  revealed,
	})
	for _, id := range r.Carry {
		n := len(picks.By(id))
		if n == 0 {
			continue
		}
		if err := (CreateToken{Controller: id, Template: TokenCard("2/2 green Bear"), N: n}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
