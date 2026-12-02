package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shell of the Last Kappa — Legendary Artifact {3} (Champions of Kamigawa, #5603):
//
//	"{3}, {T}: Exile target instant or sorcery spell that targets you. (The
//	 spell has no effect.)
//	 {3}, {T}, Sacrifice Shell of the Last Kappa: You may cast a spell from
//	 among cards exiled with Shell of the Last Kappa without paying its mana
//	 cost."
//
// The first ability exiles the spell from the stack without countering it,
// linked to this Shell as the object it is (Spell Queller's exile, CR 607.2a).
// The second sacrifices the Shell as a cost, so it reads the link from the
// Shell's last-known object (CR 400.7) and grants one free cast over all the
// linked cards (CastsLeft 1, Rod of Absorption's offer), made during the
// resolution (CR 608.2g).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a8b24b38-019c-45e7-a5f4-a1bc3014f7a2",
		Name:         "Shell of the Last Kappa",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{3}, {T}: Exile target instant or sorcery spell that targets you.",
				Purpose: game.Purpose{Answers: game.AnswerRemove},
				Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
				Targets: effects.TargetSpell("target instant or sorcery spell that targets you", effects.Or(effects.Instant(), effects.Sorcery()), effects.OldB318SpellTargetsYou),
				Effect:  effects.GapExileTargetSpellLinked,
			},
			{
				Label:   "{3}, {T}, Sacrifice this artifact: You may cast a spell from among cards exiled with this artifact without paying its mana cost.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost(), effects.SacrificeThis()),
				Effect:  shellOfTheLastKappaCast,
			},
		},
	})
}

func shellOfTheLastKappaCast(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	controller := ctx.Controller()
	var cards []game.Card
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		if c.IsLand() {
			continue
		}
		cards = append(cards, *c)
		ids = append(ids, c.InstanceID)
	}
	if len(cards) == 0 {
		return nil
	}
	g.GrantCastPermissionToCardsForEffect(game.CastPermission{
		Player:      controller,
		Zone:        game.ZoneExile,
		Cost:        "{0}",
		Timing:      game.TimingFlash,
		CastOnly:    true,
		LapseOnPass: game.LapseStaysInExile,
		AnyNumber:   true,
		CastsLeft:   1,
		Source:      ctx.Source(),
		SourceName:  "Shell of the Last Kappa",
		Label:       "Cast a spell exiled with Shell of the Last Kappa without paying its mana cost",
	}, cards)
	effects.OfferResolutionCastOver(g, controller, ctx.Source(), "Shell of the Last Kappa", game.MayCastKeywordFreeCast, effects.DeclineLeaveInExile, ids...)
	return nil
}
