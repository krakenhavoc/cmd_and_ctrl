package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Snarlfang Vermin — Creature — Rat {B}, 2/1 (Alchemy: Innistrad:
// Midnight Hunt; S82 GAP7 batch f127, #6479):
//
//	"Whenever Snarlfang Vermin deals combat damage to a creature, if that
//	 creature is still on the battlefield, suspect that creature. It
//	 perpetually gains this ability.
//	 Whenever a suspected creature an opponent controls dies while
//	 Snarlfang Vermin is in your graveyard, that opponent loses 1 life."
//
// "It" is the creature just suspected, which perpetually gains the first
// ability (S7-04): a bundle this card registers (ADR 0093) holding the same
// trigger, so the creature in its turn suspects what it damages and passes
// the ability on. The intervening "if" is checked as the damage is dealt
// (the predicate) and as the ability resolves (the same object, still on
// the battlefield, CR 603.4). A creature that already has the bundle is not
// given a second copy. The second ability works from the graveyard (Zones),
// reads the creature as it last existed (suspected, and who controlled it:
// an opponent of the Vermin's owner), and makes that player lose 1 life.
//
// No simplification.
const snarlfangVerminBundle = "snarlfang-vermin/combat-damage-suspect"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "000d8291-d6a8-436e-9e17-7531333686a8",
		Name:         "Snarlfang Vermin",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       snarlfangVerminBundle,
			Triggered: []game.TriggeredAbility{snarlfangVerminSuspect()},
			Text:      "Whenever this creature deals combat damage to a creature, if that creature is still on the battlefield, suspect that creature. It perpetually gains this ability.",
		}},
		Triggered: []game.TriggeredAbility{snarlfangVerminSuspect(), snarlfangVerminDrain()},
	})
}

func snarlfangVerminSuspect() game.TriggeredAbility {
	const label = "Snarlfang Vermin — suspect that creature; it perpetually gains this ability"
	t := effects.OnCombatDamage(effects.ThisDealtCombatDamageToACreature, label, func(g *game.Game, item *game.StackItem) error {
		ref := item.Params.Object
		c, ok := g.LookupCardForEffect(ref.ID)
		if !ok || c.ObjectEpoch != ref.Epoch {
			return nil
		}
		if z := g.FindCardZoneForEffect(ref.ID); z == nil || z.Kind != game.ZoneBattlefield {
			return nil
		}
		ctx := effects.NewContext(g, item)
		if err := (effects.Suspect{Target: ref.ID}).Apply(ctx); err != nil {
			return err
		}
		for _, p := range c.Perpetual {
			if p.Mod.Kind == game.ModGrantAbilities {
				for _, k := range p.Mod.Grants {
					if k == game.GrantKey(snarlfangVerminBundle) {
						return nil
					}
				}
			}
		}
		return g.PerpetuallyModifyForEffect(ref.ID, "Snarlfang Vermin", game.GrantAbilitiesMod(snarlfangVerminBundle))
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = effects.DamagedCreatureRef(g, ev.Target)
		return item
	}
	return t
}

func snarlfangVerminDrain() game.TriggeredAbility {
	const label = "Snarlfang Vermin — that opponent loses 1 life"
	t := effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		dead, ok := effects.DiedCreature(ev, g)
		if !ok {
			return false
		}
		info, ok := g.LastKnownPermanentForEffect(ev.CardID)
		return ok && info.Suspected && g.IsOpponent(source.Controller, effects.LeftUnderControlOf(ev, dead))
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		if item.Params.Player == uuid.Nil {
			return nil
		}
		return g.LoseLifeEachKeyedForEffect(ctx.Source(), []uuid.UUID{item.Params.Player}, 1, game.KeyedTail{})
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		if dead, ok := g.LookupCardForEffect(ev.CardID); ok {
			item.Params.Player = effects.LeftUnderControlOf(ev, dead)
		}
		return item
	}
	// "While Snarlfang Vermin is in your graveyard": the ability works from
	// the graveyard only.
	return effects.InGraveyard(t)
}
