package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// RobbyAnotherDwarfOracle is Robby, Another Dwarf's oracle ID.
const RobbyAnotherDwarfOracle = "91e01193-5f3e-40e0-b502-17c2df137321"

// RobbySquadKey is the key of Robby's granted squad cost, as recorded on
// PaidCost.GrantedOptional and CastProvenance.GrantedOptional, once per
// payment. An on-disk identity: never renamed, never reused.
const RobbySquadKey = "granted-squad-not-legendary"

// robbySquadTokens is "create that many tokens that are copies of it",
// not legendary, in one creation (CR 702.157a; the copies enter at the
// same time). The count was read off the cast record as the trigger was
// built and rides the item's params, so a trigger waiting on the stack is
// a restore point and a permanent that left in response is still copied
// from last-known information (CR 608.2h). An on-disk key.
var robbySquadTokens = game.SimpleDelayedBody("squad/granted-tokens-not-legendary", func(g *game.Game, item *game.StackItem) error {
	if item.Params.Amount <= 0 {
		return nil
	}
	return effects.CreateTokenCopiesTogether{
		Controller: item.Controller,
		Copies:     []uuid.UUID{item.SourceCardID},
		N:          item.Params.Amount,
		Except: func(t *game.Card) {
			t.TypeLine = effects.RemoveLegendaryFromTypeLine(t.TypeLine)
		},
	}.Apply(effects.NewContext(g, item))
})

// Robby, Another Dwarf — Legendary Creature — Dwarf Warrior {2}{W}, 3/3
// (Unknown Event playtest, S82 GAP9 seam S9-16, #6479):
//
//	"Dwarf creature spells, legendary creature spells, and Equipment
//	 spells you cast have squad {2}. Tokens created this way aren't
//	 legendary. (As an additional cost to cast one of those spells, you
//	 may pay {2} any number of times. When that permanent enters, create
//	 that many tokens that are copies of it.)"
//
// Squad (CR 702.157a) is two abilities. The cost is a granted optional
// cost paid any number of times (the multikicker shape; capped at 20 per
// announcement, as SquadMana caps a printed squad, since an announcement
// is not unbounded), under a key of its own so a card that prints squad
// keeps its own beside it. The trigger is the permanent's own, derived
// from its cast record (game.RegisterGrantedOptionalEntryTriggerOnce):
// ONE trigger that counts the payments, as printed squad is, and it is
// made even if Robby has left (CR 610.5).
func init() {
	game.RegisterGrantedOptionalEntryTriggerOnce(RobbySquadKey, game.TriggeredAbility{
		Keyword: effects.KeywordSquad,
		Watches: []game.EventKind{game.EventETB},
		Enters:  true,
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.CardID == source.InstanceID && game.GrantedOptionalKeyTimesOn(*source, RobbySquadKey) > 0
		},
		Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
			return game.NewKeyedTriggeredItem(source, source.Name+" — squad: create that many token copies of it that aren't legendary",
				robbySquadTokens, game.EffectParams{Amount: game.GrantedOptionalKeyTimesOn(*source, RobbySquadKey)})
		},
	})
	gr := effects.SpellsYouCastHave("Dwarf creature spells, legendary creature spells, and Equipment spells you cast have squad {2}. Tokens created this way aren't legendary.",
		effects.Or(
			effects.And(effects.Creature(), effects.HasSubtype("Dwarf")),
			effects.And(effects.Creature(), effects.Legendary()),
			effects.HasSubtype("Equipment"),
		),
		game.AdditionalCost{
			Optional: true,
			Key:      RobbySquadKey,
			ManaCost: "{2}",
			Repeat:   20,
			Label:    "Squad {2}",
		})
	effects.Register(effects.Spec{
		OracleID:             RobbyAnotherDwarfOracle,
		Name:                 "Robby, Another Dwarf",
		Completeness:         effects.CompletenessFull,
		GrantedOptionalCosts: []game.GrantedOptionalCost{gr},
	})
}
