package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Would You Have Done the Same? — Instant {B} (Unknown Event, S82 gap7
// f172, #6479):
//
//	"Cast this spell only if you control a creature.
//	 Destroy target creature. That creature's controller may create an
//	 Arrest token attached to a creature you control. (It's a copy of the
//	 card Arrest)"
//
// "That creature's controller" is read as the spell resolves, so the offer
// stands whether or not the creature was destroyed (it may be
// indestructible). That player creates the token, controls it, and picks
// which of the caster's creatures it enters attached to, or declines. The
// token is an Arrest made from the card's printed record (NamedCardToken),
// so it has Arrest's abilities; it enters through the ordinary token path
// already attached (CR 303.4f does not ask again), and a host that can no
// longer be enchanted means no token (CR 303.4i).
func init() {
	effects.CheckNamedCardTokens("Would You Have Done the Same?", "Arrest")
	effects.Register(effects.Spec{
		OracleID:     "545290b0-1e8b-4589-b68e-f1d2883a0a79",
		Name:         "Would You Have Done the Same?",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature"),
		CastCondition: func(g *game.Game, controller uuid.UUID, _ game.Card) bool {
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.Controller == controller && c.IsCreature() {
					return true
				}
			}
			return false
		},
		CastConditionLabel: "Cast this spell only if you control a creature.",
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			c, ok := ctx.Game.LookupCardForEffect(t.ID)
			if !ok {
				return nil
			}
			creator := c.Controller
			if err := (effects.DestroyTarget{Target: t.ID}).Apply(ctx); err != nil {
				return err
			}
			return wouldYouOfferArrest(ctx.Game, creator, item.Controller, item.SourceCardID)
		},
	})
}

func wouldYouOfferArrest(g *game.Game, creator, caster, source uuid.UUID) error {
	arrest := effects.NamedCardToken("Arrest")
	var hosts []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == caster && c.IsCreature() && effects.CanBeAttachedTo(g, creator, arrest, c.InstanceID) {
			hosts = append(hosts, c.InstanceID)
		}
	}
	if len(hosts) == 0 || func() bool { p := g.PlayerByIDForEffect(creator); return p == nil || p.Eliminated }() {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  creator,
		Source:   source,
		Question: "Would You Have Done the Same? — you may create an Arrest token attached to a creature its caster controls",
		Cards:    hosts,
		Min:      0,
		Max:      1,
		ThenKey:  wouldYouArrestPick,
		Carry:    []uuid.UUID{caster},
		LiveZone: game.ZoneBattlefield,
	})
	return nil
}

// wouldYouArrestPick creates the Arrest token attached to the picked
// creature, if the caster (the one carried ID) still controls it. An
// on-disk key.
var wouldYouArrestPick = game.RegisterChooseCardsThen("choose-cards/would-you-have-done-the-same-arrest", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || len(r.Carry) == 0 {
		return nil
	}
	host, ok := g.LookupCardForEffect(r.Picked[0])
	if !ok || !effects.OnBattlefield(g, host.InstanceID) || host.Controller != r.Carry[0] || !host.IsCreature() {
		return nil
	}
	_, err := g.CreateTokensForEffect(r.Chooser, effects.NamedCardToken("Arrest"), 1,
		game.TokenEntryOptions{AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host.InstanceID}})
	return err
})
