package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ichor Aberration — Creature — Phyrexian Horror {1}{U}{B}, 3/3 (Alchemy:
// Phyrexia: All Will Be One; S82 GAP7 batch f127, #6479):
//
//	"Flying, Defender
//	 As long as Ichor Aberration's power is 7 or greater, it can attack as
//	 though it didn't have defender.
//	 Whenever you proliferate, if Ichor Aberration is in your graveyard or
//	 on the battlefield, Ichor Aberration perpetually gets +1/+1. You may
//	 cast it from your graveyard this turn."
//
// The waiver is Karsus Depthguard's, read through the layered power (the
// perpetual +1/+1 counts). The proliferate trigger works from the
// battlefield and the graveyard (Zones, Firemane Angel's shape; "you" is
// the card's owner in a graveyard), with the intervening "if" checked as it
// triggers (the zone walk) and again as it resolves (CR 603.4): it is still
// in one of those zones. The card perpetually gets +1/+1 (S7-04), wherever
// it is; "you may cast it from your graveyard this turn" is a cast-only
// permission for this turn, given only when the card is in the graveyard as
// the ability resolves (on the battlefield there is nothing to cast).
//
// No simplification.
func init() {
	t := effects.WheneverYouProliferate("Ichor Aberration — it perpetually gets +1/+1; you may cast it from your graveyard this turn", ichorAberrationResolve)
	t.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneGraveyard}
	effects.Register(effects.Spec{
		OracleID:        "1b06a75f-a67b-4184-97e8-3a8d989639b8",
		Name:            "Ichor Aberration",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "defender"},
		Static: []game.StaticAbility{effects.AvB18CanAttackAsThoughNoDefenderWhile(
			"As long as Ichor Aberration's power is 7 or greater, it can attack as though it didn't have defender.",
			func(_ *game.Game, source *game.Card) bool { return source.CurrentPower() >= 7 })},
		Triggered: []game.TriggeredAbility{t},
	})
}

func ichorAberrationResolve(g *game.Game, item *game.StackItem) error {
	id := item.SourceCardID
	z := g.FindCardZoneForEffect(id)
	if z == nil || (z.Kind != game.ZoneBattlefield && z.Kind != game.ZoneGraveyard) {
		return nil
	}
	if err := g.PerpetuallyModifyForEffect(id, "Ichor Aberration", game.ModifyPTMod(1, 1)); err != nil {
		return err
	}
	if z.Kind != game.ZoneGraveyard {
		return nil
	}
	card, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	g.GrantCastPermissionToCardsForEffect(game.CastPermission{
		Player:     item.Controller,
		Zone:       game.ZoneGraveyard,
		CastOnly:   true,
		Source:     id,
		SourceName: "Ichor Aberration",
		Label:      "Ichor Aberration — cast it from your graveyard this turn",
	}, []game.Card{card})
	return nil
}
