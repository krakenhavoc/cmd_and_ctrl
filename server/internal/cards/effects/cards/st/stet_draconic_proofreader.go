package cardsst

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stet, Draconic Proofreader — Legendary Creature — Dragon Bureaucrat
// {4}{R}{R}, 4/4 (Unknown Event playtest, S82 seam S10-20, #6479):
//
//	"Flying
//	 Whenever Stet attacks, you may exile a card from your graveyard. When you
//	 do, Stet deals 4 damage to any target whose name begins with the same
//	 letter as the exiled card.
//	 {W}: Delete the first letter of target permanent or player's name until
//	 end of turn."
//
// A player's name is the one the table shows for the seat; "delete the first
// letter" of it lasts until cleanup and the seat's view carries the edited name
// as game_name (game/player_name_edit.go). A permanent's is a layer-3 name
// record built from its current name (CR 612.8). "The first letter" is the
// name's first letter wherever it stands (a leading quotation mark stays), and
// letters compare without case.
//
// The attack trigger's "you may" is the pick itself (none is the answer "no");
// the exile happens as it is answered, and "When you do" is a reflexive trigger
// (CR 603.12) whose target clause carries the exiled card's first letter as
// data (Params.Name), so a waiting or resolving trigger is a restore point. Its
// target is chosen as it goes on the stack, and checked again as it resolves
// (CR 608.2b): a target renamed in response is illegal.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "aff9237a-b6fb-4f78-84bf-b6fa10e8a1ac",
		Name:            "Stet, Draconic Proofreader",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Stet — you may exile a card from your graveyard",
				func(g *game.Game, item *game.StackItem) error {
					p := g.PlayerByIDForEffect(item.Controller)
					if p == nil || p.Graveyard == nil || len(p.Graveyard.Cards) == 0 {
						return nil
					}
					cards := make([]uuid.UUID, 0, len(p.Graveyard.Cards))
					for _, c := range p.Graveyard.Cards {
						cards = append(cards, c.InstanceID)
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:  item.Controller,
						Source:   item.SourceCardID,
						Question: "Stet — you may exile a card from your graveyard",
						Cards:    cards,
						Min:      0,
						Max:      1,
						ThenKey:  stetExiled,
						LiveZone: game.ZoneGraveyard,
						Asked:    game.NewAskedItem(item),
					})
					return nil
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}: Delete the first letter of target permanent or player's name until end of turn.",
			Cost:    effects.ManaCost("{W}"),
			Targets: stetPermanentOrPlayer(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				for _, t := range effects.NewContext(g, item).LegalTargets() {
					switch t.Kind {
					case game.TargetPlayer:
						g.DeleteFirstLetterOfPlayerNameForEffect(t.ID)
					case game.TargetCard:
						g.DeleteFirstLetterOfPermanentNameForEffect(item.SourceCardID, t.ID)
					}
				}
				return nil
			},
		}},
	})
}

// stetPermanentOrPlayer is "target permanent or player".
func stetPermanentOrPlayer() *game.TargetSpec {
	return &game.TargetSpec{
		Mode:    "any",
		Label:   "target permanent or player",
		Players: true,
		Zones:   []game.ZoneKind{game.ZoneBattlefield},
		CardOK:  func(*game.Game, uuid.UUID, game.Card, game.ZoneKind) bool { return true },
		Min:     1, Max: 1,
	}
}

// stetExiled exiles the picked card and, when it did, creates the reflexive
// trigger with the card's first letter. An on-disk key: never renamed, never
// reused.
var stetExiled = game.RegisterChooseCardsThen("choose-cards/stet-draconic-proofreader", func(g *game.Game, r game.CardsChosen) error {
	if !r.Answered || len(r.Picked) != 1 || r.Asked == nil || !slices.Contains(r.Candidates, r.Picked[0]) {
		return nil
	}
	item := r.Asked
	c, ok := g.LookupCardForEffect(r.Picked[0])
	if !ok {
		return nil
	}
	if z := g.FindCardZoneForEffect(c.InstanceID); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	if err := effects.ExileFromGraveyardIfStillThere(g, item, c.InstanceID); err != nil {
		return err
	}
	if z := g.FindCardZoneForEffect(c.InstanceID); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	letter, ok := game.FirstLetter(c.Name)
	if !ok {
		// A name with no letter: no name begins with its letter, so the
		// trigger has no legal target and is removed (CR 603.3d).
		letter = 0
	}
	g.QueueReflexiveTriggerForEffect(item, game.ReflexiveTrigger{
		Label:   "Stet — 4 damage to any target whose name begins with " + string(letter),
		Payload: []game.TargetRef{{Kind: game.TargetCard, ID: c.InstanceID}},
		Body:    stetDamage,
		Params:  game.EffectParams{Name: string(letter)},
	})
	return nil
})

// stetDamage is "Stet deals 4 damage to any target whose name begins with the
// same letter as the exiled card", its clause built from the letter.
var stetDamage = game.ReflexiveBody("reflexive/stet-draconic-proofreader", func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		return effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: 4}.Apply(ctx)
	}
	return nil
}, func(_ uuid.UUID, p game.EffectParams) *game.TargetSpec {
	letter := []rune(p.Name + " ")[0]
	spec := effects.TargetAny()
	spec.Label = "any target whose name begins with " + p.Name
	spec.CardOK = func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool {
		return (c.IsCreature() || c.IsPlaneswalker() || c.IsBattle()) && !c.FaceDown &&
			game.NameBeginsWithLetter(game.EffectiveNameOf(c), letter)
	}
	spec.PlayerOK = func(g *game.Game, _ uuid.UUID, pl *game.Player) bool {
		return game.NameBeginsWithLetter(g.PlayerNameForEffect(pl), letter)
	}
	return spec
})
