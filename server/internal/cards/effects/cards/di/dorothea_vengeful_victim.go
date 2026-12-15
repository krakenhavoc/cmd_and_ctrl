package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dorothea, Vengeful Victim // Dorothea's Retribution (#1855, ADR 0107
// §4) — a disturb card whose back face is an Aura.
//
// Front face, Legendary Creature — Spirit {W}{U}, 4/4:
//
//	"Flying
//	 When Dorothea attacks or blocks, sacrifice it at end of combat.
//	 Disturb {1}{W}{U} (You may cast this card from your graveyard
//	 transformed for its disturb cost.)"
//
// Back face, Enchantment — Aura:
//
//	"Enchant creature
//	 Enchanted creature has "Whenever this creature attacks, create a
//	 4/4 white Spirit creature token with flying that's tapped and
//	 attacking. Sacrifice that token at end of combat."
//	 If Dorothea's Retribution would be put into a graveyard from
//	 anywhere, exile it instead."
//
// "Attacks or blocks" is one trigger with two conditions, and it
// triggers once however many creatures she blocks (CR 509.3a). Its
// resolution schedules a delayed trigger at the beginning of this
// combat's end of combat step (CR 511.2) that sacrifices Dorothea —
// the same object (CR 400.7): a Dorothea flickered in the meantime is
// not sacrificed.
//
// The Aura grants its quoted ability as a bundle (ADR 0093). The token
// is put onto the battlefield attacking, never declared (CR 508.4), and
// a delayed trigger sacrifices it at end of combat.
//
// CR 508.4 lets the token's controller choose what it attacks, and
// CreateTokensAttackingYourChoice asks (what the enchanted creature
// attacked first). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         DorotheaOracleID,
		Name:             "Dorothea, Vengeful Victim",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Disturb("{1}{W}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclared(ev, source) || effects.SelfBlocksOnce(ev, source)
			}, "Dorothea, Vengeful Victim — sacrifice it at end of combat",
				effects.SacrificeThisAtEndOfCombat("Dorothea, Vengeful Victim — sacrifice it")),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     DorotheaOracleID + "#1",
		Name:         "Dorothea's Retribution",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: dorotheasRetributionGrant,
			Triggered: []game.TriggeredAbility{{
				Watches: []game.EventKind{game.EventAttack},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.AttackDeclared(ev, source)
				},
				Key:    dorotheasRetributionLabel,
				Effect: effects.DorotheasRetributionSpirit,
			}},
			Text: "Whenever this creature attacks, create a 4/4 white Spirit creature token with flying that's tapped and attacking. Sacrifice that token at end of combat.",
		}},
		Static:       []game.StaticAbility{effects.GrantAbilitiesToAttached(dorotheasRetributionGrant)},
		Replacements: []game.ReplacementEffect{effects.DisturbedExile("Dorothea's Retribution")},
	})
}

const (
	DorotheaOracleID          = "2cef4171-8151-4ee9-83a7-bcb5116451bf"
	dorotheasRetributionGrant = "dorotheas-retribution/spirit"
	dorotheasRetributionLabel = "Dorothea's Retribution — a 4/4 Spirit, tapped and attacking"
)
