package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Summons of Saruman — Sorcery {X}{U}{R} (The Lord of the Rings: Tales of
// Middle-earth Commander, S82 gap batch d127, #5475):
//
//	"Amass Orcs X. Mill X cards. You may cast an instant or sorcery spell
//	 with mana value X or less from among them without paying its mana
//	 cost.
//	 Flashback—{3}{U}{R}, Exile X cards from your graveyard."
//
// Amass Orcs X is the amass primitive with the spell's X. The mill reports
// the cards that reached the graveyard to a keyed tail (CR 701.17c, "among
// them"), which offers ONE free cast over just those cards — Diviner of
// Mist's permission with the mana value cap read from X rather than printed
// (CastPermission.MaxSpellManaValue, judged face by face), offered as the
// spell resolves (CR 608.2g) after the mill has settled. A milled card that
// is not an instant or sorcery, or is over the cap, is not on offer; passing
// leaves every card in the graveyard.
//
// The flashback cost is the #6122 seam (flashback_exile_x.go): X is
// announced with the cast and names exactly X graveyard cards to exile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "aede5485-7b8c-4e29-a3a4-9a3513dc733f",
		Name:             "Summons of Saruman",
		Completeness:     effects.CompletenessFull,
		XMatters:         true,
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.FlashbackExileX("{3}{U}{R}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if err := (effects.Amass{Subtype: "Orc", N: x}).Apply(ctx); err != nil {
				return err
			}
			return effects.MillToZone{N: x, ThenTail: ctx.ItemTail(summonsOfSarumanMilled)}.Apply(ctx)
		},
	})
}

// summonsOfSarumanMilled is the third sentence: one free cast of an instant
// or sorcery with mana value X or less from among the milled cards. An
// on-disk key: never renamed, never reused.
var summonsOfSarumanMilled = effects.CardTail("summons-of-saruman/milled", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	you := ctx.Controller()
	limit := ctx.X()
	perm := game.CastPermission{
		Player:      you,
		Zone:        game.ZoneGraveyard,
		Duration:    g.UntilEndOfTurnDuration(),
		Cost:        "{0}",
		AltCostKey:  game.AltCostKeyGrantedCost,
		Filter:      game.PermissionFilter{InstantOrSorceryOnly: true},
		Timing:      game.TimingFlash,
		CastOnly:    true,
		LapseOnPass: game.LapseStaysInHand,
		Source:      ctx.Source(),
		SourceName:  "Summons of Saruman",
		Label:       "Summons of Saruman — cast an instant or sorcery spell with mana value X or less from among the milled cards without paying its mana cost",
	}
	perm.MaxSpellManaValue = &limit
	var offered []uuid.UUID
	for _, id := range o.IDs {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			continue
		}
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		if perm.OffersASpell(c) {
			offered = append(offered, id)
		}
	}
	if len(offered) == 0 {
		return nil
	}
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      you,
		Source:       ctx.Source(),
		Reason:       "Summons of Saruman",
		Cards:        offered,
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: effects.DeclineLeaveInGraveyard,
	})
	return nil
})
