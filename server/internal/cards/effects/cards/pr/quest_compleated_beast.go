package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quest Compleated Beast — Legendary Creature — Phyrexian Beast {2}{B}{B}, 4/4
// (Unknown Event playtest, S9-21 #6479):
//
//	"Menace, Lifelink, Toxic 2
//	 Quest Compleated Beast can't be blocked by tokens.
//	 Your opponent can't gain life or remove poison counters.
//	 Whenever Quest Compleated Beast deals combat damage to an opponent, it
//	 deals that much damage to target battle that player is protecting."
//
// "Your opponent" is read as each opponent: the singular is the two-player
// wording of the static, and at a multiplayer table every opponent is one the
// sentence would name in a two-player game (CR 102.3). The life half is
// OpponentsCantGainLife (Erebos's static); the poison half is
// game.CardDef.OpponentsCantRemovePoisonCounters (game/poison_removal_gate.go):
// an effect that would remove poison counters from an opponent removes none.
//
// The trigger targets a battle whose protector is the damaged player
// (Card.ProtectorPlayerID), chosen as it goes on the stack; with no such battle
// it has no target and does nothing (CR 603.3d). The damage is the combat
// damage's amount, dealt by the Beast as a new, noncombat instance (its last
// known information if it has left, CR 608.2h), so lifelink applies again and
// toxic does not (CR 702.164c: combat damage only).
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:                          "3af5fc37-4ffa-446d-9239-9c2ea8bd7ec9",
		Name:                              "Quest Compleated Beast",
		Completeness:                      effects.CompletenessFull,
		PrintedKeywords:                   []string{"menace", "lifelink", "toxic 2"},
		CantGainLife:                      effects.OpponentsCantGainLife(),
		OpponentsCantRemovePoisonCounters: true,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), effects.IsTokenPredicate(), "tokens"),
		},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			AppliesTo:   effects.ThisDealtCombatDamageToAnOpponent,
			TargetsFrom: questCompleatedBeastBattleThatPlayerProtects,
			Key:         "Quest Compleated Beast — deal that much damage to target battle that player is protecting",
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil {
					return nil
				}
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					return effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: item.Trigger.Event.Amount}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}

// questCompleatedBeastBattleThatPlayerProtects is "target battle that player
// is protecting": a battle on the battlefield whose protector is the player
// the combat damage was dealt to, judged as the trigger is put on the stack
// and again as it resolves.
func questCompleatedBeastBattleThatPlayerProtects(tc game.TriggerContext, _ *game.Card, _ *game.Game) *game.TargetSpec {
	player := tc.Event.Target
	if player == uuid.Nil {
		return nil
	}
	return &game.TargetSpec{
		Mode: "permanent", Label: "target battle that player is protecting",
		Zones: []game.ZoneKind{game.ZoneBattlefield},
		CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool {
			return c.IsBattle() && c.ProtectorPlayerID == player
		},
		Min: 1, Max: 1,
	}
}
