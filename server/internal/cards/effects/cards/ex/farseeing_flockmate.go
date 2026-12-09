package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Farseeing Flockmate — Creature — Bird Wizard {3}{U}, 3/2 (Unknown Event, S82
// gap7 batch f057, #6479):
//
//	"Flying
//	 Flying backup (When this creature enters the battlefield, put a flying
//	 counter on target creature. If that's another creature, it also gains the
//	 following ability until end of turn.)
//	 Whenever this creature deals combat damage to a player, planeswalker, or
//	 battle, surveil 1."
//
// Backup (CR 702.165a) with a flying counter in place of the +1/+1 counter: the
// counter goes on whichever creature was chosen and is still legal as the
// ability resolves (CR 608.2b); only another creature also gains the surveil
// trigger below the keyword, until end of turn, from a bundle the card carries.
// The backup row carries game.KeywordBackup, so Huge Truck sees it targeted.
//
// No simplification.
const farseeingFlockmateGrant = "farseeing-flockmate/combat-damage-surveil"

func farseeingFlockmateSurveil() game.TriggeredAbility {
	return effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToAPlayerPlaneswalkerOrBattle,
		"Farseeing Flockmate — surveil 1", effects.Do(effects.Surveil{N: 1}))
}

func init() {
	backup := effects.Targeting(effects.WhenThisEnters("Farseeing Flockmate — flying backup", func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		for _, t := range ctx.LegalTargets() {
			if t.Kind != game.TargetCard {
				continue
			}
			if err := (effects.AddCounter{Target: t.ID, Kind: game.CounterFlying, N: 1}).Apply(ctx); err != nil {
				return err
			}
			if t.ID == item.SourceCardID || !effects.OnBattlefield(g, t.ID) {
				return nil
			}
			return effects.GrantAbilitiesFor{Target: t.ID, Keys: []string{farseeingFlockmateGrant},
				Label: "Farseeing Flockmate — backup: the creature gains the surveil ability until end of turn"}.Apply(ctx)
		}
		return nil
	}), effects.TargetCreature("target creature"))
	backup.Keyword = game.KeywordBackup
	backup.BackupShares = &game.BackupShare{GrantKey: farseeingFlockmateGrant}
	effects.Register(effects.Spec{
		OracleID:        "17c125b7-3c1c-4e44-98cb-11ea79e282c8",
		Name:            "Farseeing Flockmate",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Grants: []effects.AbilityGrant{{
			Key:       farseeingFlockmateGrant,
			Triggered: []game.TriggeredAbility{farseeingFlockmateSurveil()},
			Text:      "Whenever this creature deals combat damage to a player, planeswalker, or battle, surveil 1.",
		}},
		Triggered: []game.TriggeredAbility{backup, farseeingFlockmateSurveil()},
	})
}
