package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Heron Moon — Legendary Land (Mystery Booster 2 playtest, #5465):
//
//	"{T}: Add {C}.
//	 {1}, {T}: Exile the bottom card of target opponent's library.
//	 Whenever one or more cards an opponent owns are put into exile, put a
//	 release counter on The Heron Moon. Then if it has thirteen or more
//	 release counters on it, sacrifice it and create a copy of Emrakul, the
//	 Promised End. Cast it without paying its mana cost."
//
// The trigger is The War Doctor's once-per-batch "cards put into exile from
// anywhere" narrowed to cards an opponent owns (a token is not a card). The
// counter lands only on the land that triggered (CR 400.7). With thirteen or
// more, the land is sacrificed and a copy of Emrakul, the Promised End is
// made outside the game from the card database (CR 707.13,
// game.CreateCardCopyOutsideForEffect), which its controller must cast
// without paying its mana cost as the ability resolves (CR 608.2g, Omen
// Machine's mandatory free cast): Emrakul's own cast trigger then triggers.
// The copy is not made only on a successful sacrifice: the text joins the
// two with "and", not "if you do".
//
// Simplification (#9066): cascade and discover exile their cards one at a
// time, which is one trigger for each card. The engine exiles them as one
// batch, so The Heron Moon gets one counter.
func init() {
	const name = "The Heron Moon"
	effects.Register(effects.Spec{
		OracleID:     "4e7d4fdb-ff80-4192-a78c-78c8bce8c955",
		Name:         name,
		Completeness: effects.CompletenessCaveats,
		Caveats:      []string{"When several cards are exiled one after another, such as until a nonland card turns up, The Heron Moon gets one release counter instead of one for each card."},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, {T}: Exile the bottom card of target opponent's library.",
			Cost:    game.AbilityCost{Mana: "{1}", Tap: true},
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					p := g.PlayerByIDForEffect(t.ID)
					if t.Kind != game.TargetPlayer || p == nil || p.Library == nil || len(p.Library.Cards) == 0 {
						continue
					}
					// Index 0 is the bottom (Zone.Bottom).
					return effects.ExileTarget{Target: p.Library.Cards[0].InstanceID}.Apply(ctx)
				}
				return nil
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(game.TriggeredAbility{
				Watches: []game.EventKind{game.EventZoneMove, game.EventDiscardCard, game.EventCounterSpell},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					if !effects.OtherCardPutIntoExile(ev, source, g) {
						return false
					}
					c, ok := g.LookupCardForEffect(ev.CardID)
					return ok && c.Owner != uuid.Nil && g.IsOpponent(source.Controller, c.Owner)
				},
				Key:    name + " — cards an opponent owns were put into exile: a release counter",
				Effect: heronMoonRelease,
			}),
		},
	})
}

// heronMoonRelease puts the release counter on The Heron Moon and, at
// thirteen or more, sacrifices it and has its controller cast a free copy of
// Emrakul, the Promised End.
func heronMoonRelease(g *game.Game, item *game.StackItem) error {
	const name = "The Heron Moon"
	if !effects.SourceIsStillThisPermanent(g, item) {
		return nil
	}
	ctx := effects.NewContext(g, item)
	if err := (effects.AddCounter{Target: item.SourceCardID, Kind: "release", N: 1}).Apply(ctx); err != nil {
		return err
	}
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok || c.Counters["release"] < 13 {
		return nil
	}
	if err := (effects.SacrificePermanent{Target: item.SourceCardID}).Apply(ctx); err != nil {
		return err
	}
	cp, err := g.CreateCardCopyOutsideForEffect(item.Controller, "Emrakul, the Promised End")
	if err != nil {
		// No card database installed: there is no card to copy.
		return nil
	}
	// Emrakul is not a land, so this is Omen Machine's mandatory free cast
	// (CR 608.2g), from outside the game: the permission over the copy, then
	// the offer that must be taken if able.
	g.GrantCastPermissionToCardsForEffect(game.CastPermission{
		Player:     item.Controller,
		Zone:       game.ZoneOutside,
		Duration:   g.UntilEndOfTurnDuration(),
		Cost:       "{0}",
		CastOnly:   true,
		Timing:     game.TimingFlash,
		Source:     item.SourceCardID,
		SourceName: name,
		Label:      name + " — cast the copy of Emrakul, the Promised End without paying its mana cost",
	}, []game.Card{cp})
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      item.Controller,
		Source:       item.SourceCardID,
		Reason:       name,
		Cards:        []uuid.UUID{cp.InstanceID},
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Don't cast it",
		Must:         true,
	})
	return nil
}
