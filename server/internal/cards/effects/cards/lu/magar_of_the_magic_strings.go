package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Magar of the Magic Strings — Legendary Creature — Minotaur Performer
// {1}{B}{R} 3/3 (unf; S82 GAP11 seam S11-10, #6479):
//
//	"{1}{B}{R}: Note the name of target instant or sorcery card in your
//	 graveyard and put it onto the battlefield face down. It's a 3/3
//	 creature with "Whenever this creature deals combat damage to a
//	 player, you may create a copy of the card with the noted name. You
//	 may cast the copy without paying its mana cost" and "If this creature
//	 would leave the battlefield, exile it instead of putting it anywhere
//	 else.""
//
// The card enters face down with a LISTED body (CR 708.2, S10-21's bread is
// the precedent): a 3/3 creature whose whole text is one granted-ability
// bundle declared here (game.ListedGrantTextKey), and nothing of the card
// underneath. The noted name rides the listing (FaceDownListing.NotedName),
// so it is the object's and is kept as long as the body is. "Put it onto the
// battlefield" puts it under the activator's control; nothing brings it face
// up but an effect (it has no morph or disguise).
//
// The trigger stamps the noted name on its item as it triggers (the
// creature's "If this creature would leave the battlefield" exiles it before
// a trigger from its own death could resolve), and the resolution makes a
// copy of the catalog card with that name outside the game and offers its
// cast without paying its mana cost while the ability resolves (CR 707.13,
// CR 707.12, CR 608.2g). A copy nobody casts ceases to exist (CR 707.10a).
// The replacement is the body's own (a replacement of the recipient's while
// it has the bundle), so an ability-removing effect takes it away with the
// rest of the body's text (CR 613.1f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     MagarOfTheMagicStringsOracleID,
		Name:         "Magar of the Magic Strings",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Activated: []effects.ActivatedAbility{{
			Label: "{1}{B}{R}: Note the name of target instant or sorcery card in your graveyard and put it onto the battlefield face down. It's a 3/3 creature with \"Whenever this creature deals combat damage to a player, you may create a copy of the card with the noted name. You may cast the copy without paying its mana cost\" and \"If this creature would leave the battlefield, exile it instead of putting it anywhere else.\"",
			Cost:  effects.ManaCost("{1}{B}{R}"),
			Targets: effects.TargetCardInGraveyard("target instant or sorcery card in your graveyard",
				effects.Or(effects.Instant(), effects.Sorcery()), effects.YouOwn()),
			Effect: magarPutFaceDown,
		}},
		Grants: []effects.AbilityGrant{{
			Key: magarBodyGrant,
			Triggered: []game.TriggeredAbility{effects.Optional(game.TriggeredAbility{
				Watches:     []game.EventKind{game.EventDealDamage},
				DamageWatch: game.DamageWatch{CombatOnly: true},
				Key:         magarCopyLabel,
				AppliesTo:   effects.ThisDealtCombatDamageToAPlayer,
				Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, magarCopyLabel)
					item.Params.Name = game.NotedNameOf(source)
					return item
				},
				Effect: magarCastCopy,
			}, "Create a copy of the card with the noted name? You may cast it without paying its mana cost.")},
			Replacements: []game.ReplacementEffect{magarExileInsteadOfLeaving()},
			Text:         "Whenever this creature deals combat damage to a player, you may create a copy of the card with the noted name. You may cast the copy without paying its mana cost. If this creature would leave the battlefield, exile it instead of putting it anywhere else.",
		}},
	})
}

// MagarOfTheMagicStringsOracleID is the card's oracle_id.
const MagarOfTheMagicStringsOracleID = "f6fee76b-5c34-4e95-962d-d2b38fcef540"

// magarBodyGrant is the face-down body's text bundle. An on-disk key.
const magarBodyGrant = "magar-of-the-magic-strings/face-down-body"

const magarCopyLabel = "Magar of the Magic Strings — create a copy of the card with the noted name"

// MagarFaceDownBody is the listed body of a card Magar puts onto the
// battlefield: a 3/3 creature with the bundle's text and the noted name.
func MagarFaceDownBody(noted string) *game.FaceDownListing {
	return &game.FaceDownListing{
		Types:     []string{"Creature"},
		Power:     3,
		Toughness: 3,
		TextKey:   game.ListedGrantTextKey(magarBodyGrant),
		NotedName: noted,
	}
}

// magarPutFaceDown is the activation's resolution: note the target's name,
// then put that card onto the battlefield face down under the activator's
// control with the listed body. An illegal target does nothing (CR 608.2b).
func magarPutFaceDown(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if len(item.Targets) == 0 || !ctx.IsTargetLegal(item.Targets[0]) {
		return nil
	}
	c, ok := g.LookupCardForEffect(item.Targets[0].ID)
	if !ok {
		return nil
	}
	_, err := g.ReturnFromGraveyardFaceDownForEffect(c.InstanceID, item.Controller, false, MagarFaceDownBody(c.Name))
	return effects.NothingIfGone(err)
}

// magarCastCopy is the trigger's resolution: a copy of the catalog card with
// the noted name, offered for a free cast during the resolution.
func magarCastCopy(g *game.Game, item *game.StackItem) error {
	name := item.Params.Name
	if name == "" {
		return nil
	}
	t, ok := effects.CatalogTemplateNamed(name, game.CatalogCardFilter{})
	if !ok {
		return nil
	}
	g.CopyCatalogCardsAndOfferCastForEffect(game.CardCopyOffer{
		Player:           item.Controller,
		Source:           item.SourceCardID,
		SourceName:       "Magar of the Magic Strings",
		Cost:             "{0}",
		Timing:           game.TimingFlash,
		DuringResolution: true,
	}, []game.Card{t})
	return nil
}

// magarExileInsteadOfLeaving is the body's "If this creature would leave the
// battlefield, exile it instead of putting it anywhere else." (CR 614.1a):
// a self-replacement on the recipient's own move. `NewZone != ZoneExile`
// keeps it from replacing its own result (CR 614.5).
func magarExileInsteadOfLeaving() game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return src != nil && ev.Kind == game.RepEventMove && ev.CardID == src.InstanceID &&
				ev.OldZone == game.ZoneBattlefield && ev.NewZone != game.ZoneExile
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.NewZone = game.ZoneExile
			ev.NewZoneOwner = uuid.Nil
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		SelfReplacement: true,
		Label:           "Magar's face-down creature: exiled instead of leaving the battlefield",
	}
}
