package cardsg

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glyph of Reincarnation — Instant {G} (Legends, S82 seam block-record-controller,
// #5639):
//
//	"Cast this spell only after combat.
//	 Destroy all creatures that were blocked by target Wall this turn. They can't be
//	 regenerated. For each creature that died this way, put a creature card from the
//	 graveyard of the player who controlled that creature the last time it became
//	 blocked by that Wall onto the battlefield under its owner's control."
//
// "Only after combat" is Jabari's Influence's window (the postcombat main phase and
// the end step). The creatures are the attacker OBJECTS the turn's per-pair block
// record (TurnTally.CombatBlocks) names under the Wall as it is now (CR 400.7), still
// on the battlefield as those objects; they are destroyed together, ignoring
// regeneration (CR 701.19c). A creature "died this way" when the destroy put it into
// a graveyard (CR 700.4, 701.8a): an indestructible one, or one a replacement sent
// elsewhere, did not. For each that died, in the order destroyed, the player is the
// one the block record stamped as its controller when it last became blocked by that
// Wall (CombatBlockRecord.AttackerController, CR 608.2h), even when control changed
// later; the caster picks a creature card from that player's graveyard (one with a
// single candidate needs no question), never the same card twice, and once every pick
// is made the chosen cards enter together under their owners' control (CR 603.6a).
//
// No simplification.
func init() {
	glyphOfReincarnationPicked = game.RegisterChooseCardsThen("choose-cards/s82-seam-glyph-of-reincarnation", func(g *game.Game, r game.CardsChosen) error {
		if r.Asked == nil || len(r.Nums) != 1 || r.Nums[0] > len(r.Carry) {
			return nil
		}
		chosen := append([]uuid.UUID(nil), r.Carry[:r.Nums[0]]...)
		players := append([]uuid.UUID(nil), r.Carry[r.Nums[0]:]...)
		chosen = append(chosen, r.Picked...)
		return glyphOfReincarnationNext(g, r.Asked, chosen, players)
	})
	effects.Register(effects.Spec{
		OracleID:           "93d9a1c6-9f6f-487f-a46c-bfd80946ccdf",
		Name:               "Glyph of Reincarnation",
		Completeness:       effects.CompletenessFull,
		Purpose:            effects.WithAnswers(game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}}, game.AnswerRemove|game.AnswerMakesBlocker),
		CastCondition:      effects.CastOnlyAfterCombat,
		CastConditionLabel: "Cast this spell only after combat.",
		Targets:            effects.TargetCreature("target Wall", effects.OfSubtype("Wall")),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			wall, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			blocked := glyphOfReincarnationBlocked(ctx.Game, wall)
			if len(blocked) == 0 {
				return nil
			}
			return effects.DestroyAllMatching{
				Match:             func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return blocked[c.InstanceID] && c.IsCreature() },
				CantBeRegenerated: true,
				ThenTail:          ctx.ItemTail(glyphOfReincarnationDied),
			}.Apply(ctx)
		},
	})
}

// glyphOfReincarnationBlocked is "creatures that were blocked by <wall> this turn":
// every attacker object a block this turn names under the Wall as it is now, still
// that object on the battlefield.
func glyphOfReincarnationBlocked(g *game.Game, wall uuid.UUID) map[uuid.UUID]bool {
	epoch := g.ObjectEpochForEffect(wall)
	out := map[uuid.UUID]bool{}
	for _, r := range g.TurnTally.CombatBlocks {
		if r.Blocker.ID != wall || r.Blocker.Epoch != epoch {
			continue
		}
		if !effects.B15OnBattlefield(g, r.Attacker.ID) || g.ObjectEpochForEffect(r.Attacker.ID) != r.Attacker.Epoch {
			continue
		}
		out[r.Attacker.ID] = true
	}
	return out
}

// glyphOfReincarnationDied is the "for each creature that died this way" clause, told
// the pre-move copies of the creatures destroyed. An on-disk key: never renamed, never
// reused.
var glyphOfReincarnationDied = effects.MassTail("mass/s82-seam-glyph-of-reincarnation", func(ctx *effects.Context, swept []game.Card, _ int) error {
	wall, ok := ctx.ClauseTarget(0)
	if !ok || wall.Kind != game.TargetCard {
		return nil
	}
	wallRef := game.ObjectRef{ID: wall.ID, Epoch: ctx.Game.ObjectEpochForEffect(wall.ID)}
	var players []uuid.UUID
	for _, s := range swept {
		z := ctx.Game.FindCardZoneForEffect(s.InstanceID)
		died := (z != nil && z.Kind == game.ZoneGraveyard) || (z == nil && s.IsToken())
		if !died {
			continue
		}
		who, ok := ctx.Game.LastBlockControllerForEffect(wallRef, game.ObjectRef{ID: s.InstanceID, Epoch: s.ObjectEpoch})
		if !ok {
			who = s.Controller
		}
		players = append(players, who)
	}
	return glyphOfReincarnationNext(ctx.Game, ctx.Item, nil, players)
})

// glyphOfReincarnationNext asks the next pick: a creature card from the graveyard of
// players[0], none already chosen. A graveyard with no such card asks nothing for that
// creature, one with a single card takes it, and once every creature is answered the
// chosen cards enter together under their owners' control.
func glyphOfReincarnationNext(g *game.Game, item *game.StackItem, chosen, players []uuid.UUID) error {
	for len(players) > 0 {
		from := players[0]
		players = players[1:]
		var cands []uuid.UUID
		if p := g.PlayerByIDForEffect(from); p != nil && !p.Eliminated && p.Graveyard != nil {
			for _, c := range p.Graveyard.Cards {
				if c.IsCreature() && !slices.Contains(chosen, c.InstanceID) {
					cands = append(cands, c.InstanceID)
				}
			}
		}
		switch len(cands) {
		case 0:
			continue
		case 1:
			chosen = append(chosen, cands[0])
			continue
		}
		carry := make([]uuid.UUID, 0, len(chosen))
		carry = append(append(carry, chosen...), players...)
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    item.Controller,
			FromPlayer: from,
			Source:     item.SourceCardID,
			Question:   "Glyph of Reincarnation — choose a creature card to put onto the battlefield under its owner's control",
			Cards:      cands,
			Min:        1,
			Max:        1,
			ThenKey:    glyphOfReincarnationPicked,
			LiveZone:   game.ZoneGraveyard,
			Carry:      carry,
			CarryNums:  []int{len(chosen)},
			Asked:      game.NewAskedItem(item),
		})
		return nil
	}
	if len(chosen) == 0 {
		return nil
	}
	return effects.ReturnFromGraveyardTogether{Targets: chosen}.Apply(effects.NewContext(g, item))
}

// glyphOfReincarnationPicked is the keyed answer to one pick: the chosen cards so far
// and the players still to ask ride the prompt as data. An on-disk key: never renamed,
// never reused.
//
// Assigned in init, not at package level: the continuation asks the next pick, which
// names this key, and a package-level var would be an initialization cycle.
var glyphOfReincarnationPicked game.ChooseCardsThen
