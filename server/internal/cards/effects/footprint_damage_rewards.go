package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_damage_rewards.go — combat-damage closures of #8848 as Do steps
// that declare their footprints (game/damage_reward_footprints.go). Each
// does what the closure it replaces did.

// DamagedPlayerExilesTopWithPermission is "exile the top N cards of that
// player's library. You may cast (or play) them", for the player the
// triggering damage was dealt to (Ramirez DePietro, Pillager; Breeches,
// Brazen Plunderer; Edward Kenway; Rev, Tithe Extractor). Grant says how
// many and on what terms; its From and GrantTo are filled in here. Its
// footprint is game.FootprintDamagedPlayerExilesTop.
type DamagedPlayerExilesTopWithPermission struct {
	Grant ExileTopWithPermission
}

func (s DamagedPlayerExilesTopWithPermission) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	e := s.Grant
	e.From, e.GrantTo = ctx.Item.Trigger.Event.Target, ctx.Controller()
	return e.Apply(ctx)
}

// A budgeted grant casts its spells while the ability resolves, so it is not
// described.
func (s DamagedPlayerExilesTopWithPermission) Footprint() (game.FootprintStep, bool) {
	e := s.Grant
	return game.FootprintStep{Kind: game.FootprintDamagedPlayerExilesTop, N: e.N},
		e.N > 0 && !e.GrantToOwner && e.From == uuid.Nil && e.GrantTo == uuid.Nil && e.TotalManaValueAtMost == nil && e.EachManaValueAtMost == nil
}

// CreateTokenSizedByTheDamage is "create an X/X <Template> token, where X is
// the damage dealt" (Quartzwood Crasher), X the settled damage total. Its
// footprint is game.FootprintTokenSizedByDamage.
type CreateTokenSizedByTheDamage struct {
	Template game.Card
}

func (s CreateTokenSizedByTheDamage) Apply(ctx *Context) error {
	tmpl := s.Template
	tmpl.Power = SettledEventAmount(ctx.Item)
	tmpl.Toughness = tmpl.Power
	return CreateToken{Template: tmpl, N: 1}.Apply(ctx)
}

func (s CreateTokenSizedByTheDamage) Footprint() (game.FootprintStep, bool) {
	return game.FootprintTokenStep(game.FootprintTokenSizedByDamage, 1, s.Template), s.Template.IsCreature()
}

// ManifestThatPlayersTopCard is "manifest the top card of that player's
// library", for the player dealt the triggering damage (Orochi Soul-Reaver)
// or the one whose upkeep it is (Thieving Amalgam). The item's controller
// controls the 2/2. Its footprint is game.FootprintManifestThatPlayersTop.
type ManifestThatPlayersTopCard struct{}

func (ManifestThatPlayersTopCard) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	owner := ctx.Item.Trigger.Event.Target
	if ctx.Item.Trigger.Event.Kind == game.EventBeginUpkeep {
		owner = ctx.Item.Trigger.Event.Actor
	}
	return ManifestTopOfLibrary{LibraryOwner: owner}.Apply(ctx)
}

func (ManifestThatPlayersTopCard) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintManifestThatPlayersTop, N: 1}, true
}

// ExileCardForRogueTreasureOrLife is Misfortune Teller's "exile target card
// from a graveyard. If it was a creature card, create a 2/2 black Rogue
// creature token. If it was a land card, create a Treasure token.
// Otherwise, you gain 3 life" (Cmdr2S33MisfortuneTellerExile). Its footprint
// is game.FootprintExileGraveyardCardByType with the three rewards.
type ExileCardForRogueTreasureOrLife struct{}

func (ExileCardForRogueTreasureOrLife) Apply(ctx *Context) error {
	return Cmdr2S33MisfortuneTellerExile(ctx.Game, ctx.Item)
}

func (ExileCardForRogueTreasureOrLife) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintStep{Kind: game.FootprintExileGraveyardCardByType}
	for _, reward := range []footprinter{
		CreateToken{Template: TokenCard("2/2 black Rogue"), N: 1},
		CreateToken{Template: TreasureToken(), N: 1},
		GainLife{Amount: 3},
	} {
		o, ok := reward.Footprint()
		if !ok {
			return game.FootprintStep{}, false
		}
		step.Options = append(step.Options, o)
	}
	return step, true
}

// MayPutGraveyardTargetUnderYou is "you may put target creature card from
// that player's graveyard onto the battlefield under your control", asked as
// it resolves (Ink-Eyes, Servant of Oni). Choice is the question, and its
// Then must do that and nothing else (MoseoInfusion). Its footprint is
// game.FootprintMayPutGraveyardTargetUnderYou.
type MayPutGraveyardTargetUnderYou struct {
	Choice MayChoice
}

func (s MayPutGraveyardTargetUnderYou) Apply(ctx *Context) error {
	return s.Choice.Apply(ctx)
}

func (s MayPutGraveyardTargetUnderYou) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintMayPutGraveyardTargetUnderYou}, s.Choice.Question != ""
}

// ExileGraveyardCreatureForToken is "exile target creature card from a
// graveyard. If you do, create a <Template> token. Put a +1/+1 counter on
// it if the exiled card's mana value is CounterAtManaValue or greater"
// (Summoner's Sending, #8461). Exile is the card's own resolution, whose
// keyed tails are on-disk identities, so the step runs it unchanged. Its
// footprint is game.FootprintExileGraveyardCardByType with the token as
// its one option.
type ExileGraveyardCreatureForToken struct {
	Template           game.Card
	CounterAtManaValue int
	Exile              Effect
}

func (s ExileGraveyardCreatureForToken) Apply(ctx *Context) error {
	if s.Exile == nil {
		return nil
	}
	return s.Exile(ctx.Game, ctx.Item)
}

func (s ExileGraveyardCreatureForToken) Footprint() (game.FootprintStep, bool) {
	o, ok := CreateToken{Template: s.Template, N: 1}.Footprint()
	if !ok || s.Exile == nil || !s.Template.IsCreature() {
		return game.FootprintStep{}, false
	}
	return game.FootprintStep{Kind: game.FootprintExileGraveyardCardByType, Options: []game.FootprintStep{o}, CounterAtManaValue: s.CounterAtManaValue}, true
}
