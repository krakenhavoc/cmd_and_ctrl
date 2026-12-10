package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f280_helpers.go — shared pieces of the GAP7 batch f280 cards
// (#6479). A file of its own, so concurrent batches never collide.

// RecordingCounter is the name of the counter Critter, Behind the Camera puts
// on the cards it exiles (CR 122.1: a counter with no rule of its own).
const RecordingCounter = "recording"

// CameraEquipmentToken is the Camera as PRINTED: a colorless Equipment
// artifact token named Camera with "Whenever equipped creature attacks, surveil
// 1" and equip {1}. Its slug is an on-disk identity.
func CameraEquipmentToken() game.Card { return TokenFromCatalog(printedGap7F280CameraToken) }

func printedGap7F280CameraToken() TokenTemplate {
	return TokenTemplate{
		Slug: "camera-equipment",
		Card: game.Card{
			Name:     "Camera",
			TypeLine: "Token Artifact — Equipment",
		},
		Text: "Whenever equipped creature attacks, surveil 1.\nEquip {1}",
		Triggered: []game.TriggeredAbility{
			On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return AttachedCreatureAttacked(ev, source)
			}, "Camera — surveil 1", Do(Surveil{N: 1})),
		},
		Activated: ActivatedShapes([]ActivatedAbility{EquipAbility("{1}")}),
	}
}

// EquippedCreatureYouControlDealtCombatDamageToAPlayer is "Whenever an equipped
// creature you control deals combat damage to a player": the damage event's
// source is a creature the source's controller controls, equipped as the
// damage is dealt (CR 301.5).
func EquippedCreatureYouControlDealtCombatDamageToAPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !CombatDamageToPlayerBy(ev, source.Controller, g) {
		return false
	}
	dealer, ok := g.LookupCardForEffect(ev.Source)
	return ok && IsEquippedCreature(g, dealer)
}

// CastFromExileWithCounterFree is "you may cast a card from exile with a
// `kind` counter on it without paying its mana cost" as an ability's whole
// resolution (CR 608.2g): one permission over every nonland card in exile
// carrying the counter, whoever owns it, priced {0}, for one spell, offered
// during the resolution. A card not cast stays in exile with its counter.
func CastFromExileWithCounterFree(g *game.Game, item *game.StackItem, name, kind string) {
	controller := item.Controller
	if g.Exile == nil {
		return
	}
	var cards []game.Card
	var ids []uuid.UUID
	for _, c := range g.Exile.Cards {
		if c.Counters[kind] > 0 && !c.IsLand() {
			cards = append(cards, c)
			ids = append(ids, c.InstanceID)
		}
	}
	if len(cards) == 0 {
		return
	}
	g.GrantCastPermissionToCardsForEffect(game.CastPermission{
		Player:      controller,
		Zone:        game.ZoneExile,
		Duration:    g.UntilEndOfTurnDuration(),
		Cost:        "{0}",
		Timing:      game.TimingFlash,
		CastOnly:    true,
		CastsLeft:   1,
		LapseOnPass: game.LapseStaysInExile,
		Source:      item.SourceCardID,
		SourceName:  name,
		Label:       name + " — cast a card with a " + kind + " counter without paying its mana cost",
	}, cards)
	OfferResolutionCastOver(g, controller, item.SourceCardID, name,
		game.MayCastKeywordFreeCast, DeclineLeaveInExile, ids...)
}

// CreateTokenAttachedToSource is createTokenAttachedToSource for a card
// shard: "create [an Equipment token] … Attach it to [this creature]".
func CreateTokenAttachedToSource(g *game.Game, item *game.StackItem, template game.Card) error {
	return createTokenAttachedToSource(g, item, template)
}
