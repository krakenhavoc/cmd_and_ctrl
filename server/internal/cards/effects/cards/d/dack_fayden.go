package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dack Fayden — Legendary Planeswalker — Dack {1}{U}{R}, loyalty 3:
//
//	"+1: Target player draws two cards, then discards two cards.
//	 −2: Gain control of target artifact.
//	 −6: You get an emblem with "Whenever you cast a spell that targets one or
//	 more permanents, gain control of those permanents.""
//
// The +1 is Cephalid Broker's loot for the target player: both draws, then the
// discard prompt over the hand they made. The −2 takes the artifact for good
// (no stated duration, CR 611.2b). The emblem's trigger fires as the spell is
// cast (CR 601.2i), when its targets are already chosen (CR 601.2c): it
// reads the spell's targets on the stack, the ones that are permanents, and
// takes control of each that is still on the battlefield as it resolves; the
// spell resolves after it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9d4b1e44-3c66-4b1b-8a1d-308aa4f841f8",
		Name:            "Dack Fayden",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 3,
		Emblem: &effects.EmblemSpec{
			Label: "Dack Fayden emblem",
			Text:  "Whenever you cast a spell that targets one or more permanents, gain control of those permanents.",
			Triggered: []game.TriggeredAbility{
				{
					Watches:   []game.EventKind{game.EventCast},
					AppliesTo: dackFaydenEmblemCast,
					Key:       dackFaydenEmblemLabel,
					Build:     dackFaydenEmblemRecord,
					Effect:    dackFaydenEmblemSteal,
				},
			},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Target player draws two cards, then discards two cards.",
				Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, Draws: 2, Discards: 2}),
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetPlayer("target player"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					p, ok := effects.FirstLegalPlayerTarget(effects.NewContext(g, item))
					if !ok {
						return nil
					}
					return effects.DrawThenDiscard(g, p, item.SourceCardID, 2, 2, "")
				},
			},
			{
				Label:   "−2: Gain control of target artifact.",
				Cost:    effects.LoyaltyCost(-2),
				Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.GainControl{Target: id, Controller: item.Controller, Duration: game.IndefiniteDuration(),
						Label: "Dack Fayden — gain control (no stated duration)"}.Apply(ctx)
				},
			},
			{
				Label: "−6: You get an emblem with \"Whenever you cast a spell that targets one or more permanents, " +
					"gain control of those permanents.\"",
				Cost: effects.LoyaltyCost(-6),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.CreateEmblem{}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}

// dackFaydenSpellPermanentTargets is the battlefield permanents a spell on the
// stack targets, or targeted as it last existed there (CR 608.2h).
func dackFaydenSpellPermanentTargets(g *game.Game, spell uuid.UUID) []uuid.UUID {
	var ids []uuid.UUID
	for _, t := range g.LastKnownSpellTargetsForEffect(spell) {
		if t.Kind == game.TargetCard && t.ID != uuid.Nil && g.Battlefield.Contains(t.ID) {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// dackFaydenEmblemCast is "whenever you cast a spell that targets one or more
// permanents": the emblem's owner cast it and one of its targets is a permanent.
func dackFaydenEmblemCast(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return source != nil && ev.Actor == source.Controller && len(dackFaydenSpellPermanentTargets(g, ev.CardID)) > 0
}

const dackFaydenEmblemLabel = "Dack Fayden emblem — gain control of the permanents the spell targets"

// dackFaydenEmblemRecord fills the item's payload with those permanents, as
// the objects they are when the spell is cast (CR 400.7).
func dackFaydenEmblemRecord(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	item := game.NewTriggeredItem(source, dackFaydenEmblemLabel)
	for _, id := range dackFaydenSpellPermanentTargets(g, ev.CardID) {
		if ref, ok := g.PermanentRefForEffect(id); ok {
			item.Payload = append(item.Payload, game.PayloadObjectRef(ref))
		}
	}
	return item
}

// dackFaydenEmblemSteal takes control of those permanents: the ones the spell
// targeted as it was cast, which is what triggered the emblem (CR 608.2k), even
// if the spell has been given new targets since. One that has left the
// battlefield is not taken, nor is the new object its card came back as.
func dackFaydenEmblemSteal(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	taken := ctx.Payload()
	if len(taken) == 0 {
		// A restore point from before the record: the spell's targets now.
		for _, id := range dackFaydenSpellPermanentTargets(g, item.Trigger.Event.CardID) {
			if ref, ok := g.PermanentRefForEffect(id); ok {
				taken = append(taken, game.PayloadObjectRef(ref))
			}
		}
	}
	for _, t := range taken {
		if !effects.OnBattlefield(g, t.ID) || g.ObjectEpochForEffect(t.ID) != t.Epoch {
			continue
		}
		if err := (effects.GainControl{Target: t.ID, Controller: item.Controller, Duration: game.IndefiniteDuration(),
			Label: "Dack Fayden emblem — gain control (no stated duration)"}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
