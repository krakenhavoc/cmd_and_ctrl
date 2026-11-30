package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldB878BlockRoleFoe is the other creature of a block pair when the source
// plays the named part: blocker true is "this creature blocks" (the event's
// CardID), false is "this creature becomes blocked" (its Target); CR 509.3b,
// 509.3d. The foe must pass ok as it stands, read through the source's text.
func OldB878BlockRoleFoe(ev game.Event, source *game.Card, g *game.Game, blocker bool, ok func(foe game.Card) bool) bool {
	if blocker && ev.CardID != source.InstanceID || !blocker && ev.Target != source.InstanceID {
		return false
	}
	return S82OldB810BlockPairFoe(ev, source, g, ok)
}

// OldB878DestroyFoeAtEndOfCombat is one printed "Whenever this creature blocks
// a creature / becomes blocked by <foe> creature, destroy that creature at end
// of combat" (Infernal Medusa's two abilities): Rock Basilisk's recording of
// the foe as the object it was and its delayed destruction at the beginning of
// the end of combat step, narrowed to one role of the pair.
func OldB878DestroyFoeAtEndOfCombat(label string, blocker bool, ok func(foe game.Card) bool) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventBlock},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			return OldB878BlockRoleFoe(ev, source, g, blocker, ok)
		},
		Key: label,
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Object = DamagedCreatureRef(g, SkewerSlingerFoe(ev, source.InstanceID))
			return item
		},
		Effect: ScheduleDestroyRecordedObjectAtEndOfCombat(label),
	}
}

// OldB878GainControlOfBlockers is The Wretched's "At end of combat, gain
// control of all creatures blocking this creature for as long as you control
// this creature": every creature blocking it as the end of combat step begins
// is taken (CR 506.4, a blocker stays one until the step ends), each for as
// long as the Wretched stays under the controller's control. A Wretched that
// left or changed hands before the trigger resolved takes nothing (CR 611.2b).
func OldB878GainControlOfBlockers(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, c := range g.BattlefieldCardsForEffect() {
			if !c.IsCreature() || !c.IsBlockingAttacker(item.SourceCardID) {
				continue
			}
			d, ok := DurationWhileYouControlSource(ctx, item.SourceCardID, item.Controller)
			if !ok {
				return nil
			}
			if err := (GainControl{Target: c.InstanceID, Controller: item.Controller, Duration: d, Label: label}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
		return nil
	}
}

// OldB878BlockPairBecomesGreen is Aisling Leprechaun's "Whenever this creature
// blocks or becomes blocked by a creature, that creature becomes green": a
// layer 5 colour change with no end (CR 613.1e, 611.2a).
func OldB878BlockPairBecomesGreen(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil {
			return nil
		}
		foe := SkewerSlingerFoe(item.Trigger.Event, item.SourceCardID)
		if foe == uuid.Nil {
			return nil
		}
		if _, ok := g.LookupCardForEffect(foe); !ok {
			return nil
		}
		ctx := NewContext(g, item)
		return ScopedEffectFor{
			Target:   foe,
			Mods:     []game.Mod{game.SetColorsMod(ctx.TextColors("G")...)},
			Duration: game.IndefiniteDuration(),
			Label:    label,
		}.Apply(ctx)
	}
}

// OldB878HalfdaneCopiesStats is Halfdane's upkeep trigger: its base power and
// toughness become equal to those of the target creature (read once, as the
// trigger resolves, CR 611.2c) until the end of its controller's next upkeep.
func OldB878HalfdaneCopiesStats(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		t, ok := ctx.ClauseTarget(0)
		if !ok || !ctx.IsTargetLegal(t) || t.Kind != game.TargetCard {
			return nil
		}
		target, found := g.LookupCardForEffect(t.ID)
		if !found {
			return nil
		}
		if _, alive := g.LookupCardForEffect(item.SourceCardID); !alive || SourceIsNewObject(g, item) {
			return nil
		}
		return ScopedEffectFor{
			Target:   item.SourceCardID,
			Mods:     game.SetBasePTMods(target.PowerForComparison(), target.CurrentToughness()),
			Duration: DurationUntilEndOfYourNextUpkeep(ctx, item.Controller),
			Label:    label,
		}.Apply(ctx)
	}
}
