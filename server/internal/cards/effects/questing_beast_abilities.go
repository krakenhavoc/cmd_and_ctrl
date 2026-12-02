package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// questing_beast_abilities.go — Questing Beast's abilities, in one place,
// for the card itself and for Questing Cosplayer's Questing Role, whose
// enchanted creature "has all the abilities of Questing Beast" (a Mystery
// Booster 2 playtest card, S82 #5465).
//
//	Vigilance, deathtouch, haste
//	Questing Beast can't be blocked by creatures with power 2 or less.
//	Combat damage that would be dealt by creatures you control can't be
//	prevented.
//	Whenever Questing Beast deals combat damage to an opponent, it deals
//	that much damage to target planeswalker that player controls.
//
// Every ability is written about the object that has it, so the same rows
// serve the printed card and a creature granted them: "Questing Beast" is
// that object and "you" its controller.

// QuestingBeastKeywords are its three keyword abilities.
var QuestingBeastKeywords = []string{"vigilance", "deathtouch", "haste"}

// QuestingBeastBlockRule is "can't be blocked by creatures with power 2 or
// less".
func QuestingBeastBlockRule() game.BlockRule {
	return CantBeBlockedBy(OnSelf(), PowerLE(2), "creatures with power 2 or less")
}

// QuestingBeastTrigger is "Whenever Questing Beast deals combat damage to an
// opponent, it deals that much damage to target planeswalker that player
// controls". The target clause is built from the trigger's own event
// (CR 603.3d): a planeswalker controlled by the opponent it damaged.
func QuestingBeastTrigger() game.TriggeredAbility {
	t := On(game.EventDealDamage, questingBeastHitAnOpponent,
		"Questing Beast — that much damage to target planeswalker that player controls", questingBeastRedirect)
	t.TargetsFrom = questingBeastPlaneswalkerClause
	return t
}

// QuestingBeastAbilities is every ability of Questing Beast but its
// keywords, as one granted bundle keyed `key`. A granter adds the keywords
// beside it (QuestingBeastKeywords).
func QuestingBeastAbilities(key string) AbilityGrant {
	return AbilityGrant{
		Key:                   key,
		BlockRules:            []game.BlockRule{QuestingBeastBlockRule()},
		DamageCantBePrevented: CombatDamageByYourCreaturesCantBePrevented(),
		Triggered:             []game.TriggeredAbility{QuestingBeastTrigger()},
		Text: "This creature can't be blocked by creatures with power 2 or less.\n" +
			"Combat damage that would be dealt by creatures you control can't be prevented.\n" +
			"Whenever this creature deals combat damage to an opponent, it deals that much damage to target planeswalker that player controls.",
	}
}

func questingBeastHitAnOpponent(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	return ThisDealtCombatDamageToAPlayer(ev, source, lki, g) && ev.Target != source.Controller
}

func questingBeastPlaneswalkerClause(tc game.TriggerContext, _ *game.Card, _ *game.Game) *game.TargetSpec {
	player := tc.Event.Target
	if player == uuid.Nil {
		return nil
	}
	return &game.TargetSpec{
		Mode: "permanent", Label: "target planeswalker that player controls",
		Zones: []game.ZoneKind{game.ZoneBattlefield},
		CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool {
			return c.IsPlaneswalker() && c.Controller == player
		},
		Min: 1, Max: 1,
	}
}

func questingBeastRedirect(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := NewContext(g, item)
	targets := ctx.LegalTargets()
	if len(targets) == 0 {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: targets[0].ID, Amount: item.Trigger.Event.Amount}.Apply(ctx)
}
