package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Huge Truck — {2} Artifact — Vehicle 3/3 (Unknown Event, S82 seam S11-01,
// #6479):
//
//	"Beeeeeeep, Beeeeeeep, Beeeeeeep — Whenever another creature you
//	 control becomes the target of a backup ability, Huge Truck
//	 permanently gains all of the backup abilities shared this way.
//	 Crew 1"
//
// "A backup ability" is Event.TargeterKeyword (#5651); what it shares is
// the row's own data (game.BackupSharesOf on Event.TargeterAbility, S11-01),
// the abilities printed below backup that it gives ANOTHER creature (CR
// 702.165a). A backup ability that targets its own creature shares nothing,
// so the Truck gains nothing from it. The share is read from the catalog
// row the event names, so it does not matter whether the backup ability is
// still on the stack when the Truck's trigger resolves.
//
// "Permanently" is an effect with no duration pinned to this Truck object:
// it lasts for as long as the Truck stays on the battlefield (CR 611.2a,
// 400.7). The Truck gains the abilities whether or not it is a creature;
// they do something only while it is one (crewed). The ability word has no
// rules meaning (CR 207.2c).
//
// No simplification.
func init() {
	const name = "Huge Truck"
	effects.Register(effects.Spec{
		OracleID:     "1fc6eb23-45ab-42fd-820e-b5dd5dbaef80",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 1",
			Cost:    effects.CrewCost(1),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect(name),
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesTarget, hugeTruckAnotherCreatureTargetedByBackup,
				name+" — permanently gains all of the backup abilities shared this way", hugeTruckGains),
		},
	})
}

// hugeTruckAnotherCreatureTargetedByBackup is "another creature you
// control becomes the target of a backup ability".
func hugeTruckAnotherCreatureTargetedByBackup(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventBecomesTarget || ev.CardID == uuid.Nil || ev.TargeterKeyword != game.KeywordBackup ||
		ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && c.Controller == source.Controller
}

func hugeTruckGains(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ev := ctx.Trigger().Event
	// Shared only with ANOTHER creature than the backup creature itself.
	if ev.Source == ev.CardID {
		return nil
	}
	share, ok := game.BackupSharesOf(ev.TargeterAbility)
	if !ok || effects.SourceIsNewObject(g, item) || !effects.OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	mods := append([]game.Mod(nil), share.Mods...)
	if len(share.Keywords) > 0 {
		mods = append(mods, game.AddKeywordsMod(share.Keywords...))
	}
	duration := g.PinnedTo(game.IndefiniteDuration(), item.SourceCardID)
	const label = "Huge Truck — the backup abilities shared this way"
	if share.GrantKey == "" {
		return effects.ScopedEffectFor{Target: item.SourceCardID, Mods: mods, Duration: duration, Label: label}.Apply(ctx)
	}
	return effects.GrantAbilitiesFor{Target: item.SourceCardID, Keys: []string{share.GrantKey}, Also: mods,
		Duration: duration, Label: label}.Apply(ctx)
}
