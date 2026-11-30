package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Juxtapose — Sorcery {3}{U} (Legends, S82 OLD batch 877, #5639):
//
//	"You and target player exchange control of the creature you each control
//	 with the greatest mana value. Then exchange control of artifacts the same
//	 way. If two or more permanents a player controls are tied for greatest,
//	 their controller chooses one of them."
//
// Two passes, creatures then artifacts. In a pass each of the two players has
// the permanent of that type with the greatest mana value (read after the
// layers); a player with a tie chooses among the tied ones (the caster first),
// and a player with none leaves the exchange undone (CR 701.12a: it needs two
// permanents). The first exchange is finished before the artifacts are read, so
// a creature that is also an artifact has moved already. The picks, the
// target and the pass ride the prompts as data.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a52ccb40-e950-4cd0-93ab-50daa52b03f3",
		Name:         "Juxtapose",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetPlayer {
					return juxtaposeStep(ctx, t.ID, 0, 0, uuid.Nil)
				}
			}
			return nil
		},
	})
}

// juxtaposeKind reads the permanent type of a pass: 0 creatures, 1 artifacts.
func juxtaposeIsKind(c game.Card, pass int) bool {
	if pass == 0 {
		return c.IsCreature()
	}
	return c.IsArtifact()
}

// juxtaposeTop is the permanents of the pass's type `player` controls that tie
// for the greatest mana value.
func juxtaposeTop(g *game.Game, player uuid.UUID, pass int) []uuid.UUID {
	best := -1
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != player || !juxtaposeIsKind(c, pass) {
			continue
		}
		switch mv := c.ManaValue(); {
		case mv > best:
			best, ids = mv, []uuid.UUID{c.InstanceID}
		case mv == best:
			ids = append(ids, c.InstanceID)
		}
	}
	return ids
}

// juxtaposeStep is one decision of the spell. `pass` is 0 for creatures and 1
// for artifacts, `who` is 0 while the caster's permanent is chosen and 1 while
// the target player's is, and `mine` is the caster's pick once made.
func juxtaposeStep(ctx *effects.Context, target uuid.UUID, pass, who int, mine uuid.UUID) error {
	g, item := ctx.Game, ctx.Item
	for pass < 2 {
		player := ctx.Controller()
		if who == 1 {
			player = target
		}
		top := juxtaposeTop(g, player, pass)
		switch {
		case len(top) == 1:
			// no choice to make
		case len(top) > 1:
			word := "creature"
			if pass == 1 {
				word = "artifact"
			}
			g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:   player,
				Source:    item.SourceCardID,
				Question:  "Juxtapose — choose the " + word + " you control with the greatest mana value",
				Cards:     top,
				Min:       1,
				Max:       1,
				ThenKey:   juxtaposePick,
				LiveZone:  game.ZoneBattlefield,
				Carry:     []uuid.UUID{target, mine},
				CarryNums: []int{pass, who},
				Asked:     game.NewAskedItem(item),
			})
			return nil
		}
		var pick uuid.UUID
		if len(top) == 1 {
			pick = top[0]
		}
		if who == 0 {
			mine, who = pick, 1
			continue
		}
		if err := juxtaposeExchange(ctx, mine, pick); err != nil {
			return err
		}
		pass, who, mine = pass+1, 0, uuid.Nil
	}
	return nil
}

// juxtaposeExchange swaps the two picks when both exist (CR 701.12a).
func juxtaposeExchange(ctx *effects.Context, mine, theirs uuid.UUID) error {
	if mine == uuid.Nil || theirs == uuid.Nil {
		return nil
	}
	return effects.ExchangeControl{A: mine, B: theirs, Label: "Juxtapose — exchange control"}.Apply(ctx)
}

var juxtaposePick game.ChooseCardsThen

func init() {
	juxtaposePick = effects.AskedPick("choose-cards/juxtapose-pick", func(ctx *effects.Context, r game.CardsChosen) error {
		if len(r.Carry) < 2 || len(r.Nums) < 2 {
			return nil
		}
		target, mine := r.Carry[0], r.Carry[1]
		pass, who := r.Nums[0], r.Nums[1]
		var pick uuid.UUID
		if len(r.Picked) > 0 {
			pick = r.Picked[0]
		}
		if who == 0 {
			return juxtaposeStep(ctx, target, pass, 1, pick)
		}
		if err := juxtaposeExchange(ctx, mine, pick); err != nil {
			return err
		}
		return juxtaposeStep(ctx, target, pass+1, 0, uuid.Nil)
	})
}
