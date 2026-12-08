package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Niv-Mizzet's Diary — {3}{U}{R} Artifact — Book (S82 GAP10 seam S10-16,
// owner answer Q27, #6479):
//
//	"Imprint - Whenever a player casts an instant or sorcery spell, exile it
//	 as it resolves.
//	 At the beginning of your upkeep, you may copy an imprinted card and cast
//	 the copy without paying its mana cost. It can't cause you to take extra
//	 turns. Then, if there are three or more cards imprinted on this
//	 artifact, sacrifice it and create a token that's a copy of Niv-Mizzet,
//	 Firemind."
//
// Built on the owner's Q27 reading (docs/rulings/un-readings.md): "Niv-
// Mizzet, Firemind" is Niv-Mizzet, the Firemind (the catalog card; no card
// has the printed name), and "it can't cause you to take extra turns" means
// the copy's extra-turn effects give you no extra turn.
//
// The imprint is River Song's Diary's trigger over every instant or sorcery
// spell, wherever it was cast from: resolving, it marks the spell so that it
// is exiled linked to this Diary as it resolves (CR 607.2a). The upkeep
// trigger asks for one imprinted card (none is the "may"), copies it in
// exile and offers the free cast of the copy during the resolution (CR
// 707.12, CR 608.2g). The copy carries Card.NoExtraTurnsFor (S10-16), so
// while it resolves no extra turn is queued for the Diary's controller; the
// rest of the spell happens. Then, with three or more cards exiled with this
// object, the Diary is sacrificed if it is still here and a token copy of
// Niv-Mizzet, the Firemind is created.
func init() {
	effects.Register(effects.Spec{
		OracleID:        NivMizzetsDiaryOracleID,
		Name:            "Niv-Mizzet's Diary",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{nivMizzetsDiaryReading},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, nivMizzetsDiaryInstantOrSorcery,
				"Niv-Mizzet's Diary — exile that spell as it resolves",
				effects.MarkTriggeringSpellExilesLinked),
			effects.AtYourUpkeep("Niv-Mizzet's Diary — you may copy an imprinted card and cast the copy without paying its mana cost",
				nivMizzetsDiaryUpkeep),
		},
	})
}

// NivMizzetsDiaryOracleID is the card's oracle_id.
const NivMizzetsDiaryOracleID = "25b8f23b-9bea-4912-bd0a-88a1f8390bf4"

// nivMizzetTheFiremindOracleID is Niv-Mizzet, the Firemind's oracle_id.
const nivMizzetTheFiremindOracleID = "959acb66-84ca-4535-bca2-ad591895735e"

// nivMizzetsDiaryReading is the owner's Q27 reading, as the card's caveat.
const nivMizzetsDiaryReading = "Read as the owner ruled: the token is a copy of Niv-Mizzet, the Firemind, and the copied spell can't give you an extra turn."

// nivMizzetsDiaryInstantOrSorcery is "whenever a player casts an instant or
// sorcery spell".
func nivMizzetsDiaryInstantOrSorcery(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor == uuid.Nil {
		return false
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	return ok && (spell.IsInstant() || spell.IsSorcery())
}

// nivMizzetsDiaryImprinted is the cards exiled with this Diary object.
func nivMizzetsDiaryImprinted(ctx *effects.Context) []uuid.UUID {
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	return ids
}

// nivMizzetsDiaryUpkeep asks for the imprinted card to copy.
func nivMizzetsDiaryUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	imprinted := nivMizzetsDiaryImprinted(ctx)
	if len(imprinted) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: "Niv-Mizzet's Diary — you may copy an imprinted card and cast the copy without paying its mana cost",
		Cards:    imprinted,
		Min:      0,
		Max:      1,
		LiveZone: game.ZoneExile,
		ThenKey:  nivMizzetsDiaryPicked,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// nivMizzetsDiaryPicked copies the chosen card and offers its free cast,
// barred from giving its caster an extra turn, then sacrifices the Diary for
// the token with three or more cards imprinted. An on-disk key.
var nivMizzetsDiaryPicked = effects.AskedPick("choose-cards/niv-mizzets-diary-copy", func(ctx *effects.Context, r game.CardsChosen) error {
	g, controller := ctx.Game, ctx.Controller()
	if len(r.Picked) > 0 {
		offer := game.CardCopyOffer{
			Player:           controller,
			Source:           ctx.Source(),
			SourceName:       "Niv-Mizzet's Diary",
			Cost:             "{0}",
			Timing:           game.TimingFlash,
			Lapse:            game.LapseStaysInExile,
			DuringResolution: true,
		}
		for _, id := range g.CopyCardsAndOfferCastsForEffect(offer, r.Picked[:1]) {
			g.MarkNoExtraTurnsForEffect(id, controller)
		}
	}
	if len(nivMizzetsDiaryImprinted(ctx)) < 3 {
		return nil
	}
	if err := effects.SacrificeThisIfStillThere(ctx); err != nil {
		return err
	}
	t, ok := game.CatalogTemplateForEffect(nivMizzetTheFiremindOracleID)
	if !ok {
		return nil
	}
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: controller,
		Source:     ctx.Source(),
		Groups:     []game.TokenGroup{{Template: effects.CopiedToken(effects.TokenCopyTemplateFromCard(t)), Count: 1}},
	}, game.KeyedTail{})
})
