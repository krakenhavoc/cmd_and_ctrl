package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Aetherspark — Legendary Artifact Planeswalker — Equipment {4},
// starting loyalty 4:
//
//	"As long as The Aetherspark is attached to a creature, The
//	 Aetherspark can't be attacked and has 'Whenever equipped creature
//	 deals combat damage during your turn, put that many loyalty
//	 counters on The Aetherspark.'
//	 +1: Attach The Aetherspark to up to one target creature you
//	     control. Put a +1/+1 counter on that creature.
//	 −5: Draw two cards.
//	 −10: Add ten mana of any one color."
//
// The catalog's first permanent that is a planeswalker and an
// Equipment at once, and the surprise is how little of that needed
// new machinery: both halves are ordinary and they do not touch.
// CR 606 asks "is the source a planeswalker" and the type line says
// yes; CR 301.5c and the CR 704.5n state-based action ask "is this an
// Equipment attached to a creature" and the subtype says yes. One
// permanent answers both questions without either answer knowing
// about the other.
//
// THE +1 IS THE CARD AND IT IS COMPLETE. A free, repeatable, sorcery-
// speed attach that also grows the creature it lands on: the target
// clause is "up to one target creature you control", so Min is 0 and
// the picker's confirm button is live with nothing selected — a
// Aetherspark with no creature to hold it still ticks up, exactly as
// printed. When a creature IS picked the attach and the +1/+1 counter
// both happen, in that order.
//
// The counter is deliberately NOT conditional on the attach
// succeeding. "Attach … to up to one target creature you control.
// Put a +1/+1 counter on that creature" is two sentences, and if The
// Aetherspark itself has left the battlefield in response the attach
// simply does not happen (CR 701.3b) while the creature still gets
// its counter. game.AttachSourceForEffect owns that check and reports
// it as a quiet skip rather than an error, so there is nothing to
// branch on here.
//
// A target that became illegal between announce and resolution — the
// creature died, or changed controller — is skipped whole (CR 608.2b,
// through Context.LegalTargets), which also means neither half
// happens for it. That is the rule, not a shortcut: the ability's
// only target is gone, so there is no "that creature" to put a
// counter on.
//
// THE GRANTED TRIGGER IS AN ORDINARY TRIGGER ON THIS CARD. The
// printed text grants it conditionally — "as long as The Aetherspark
// is attached to a creature, [it] has '…'" — but the ability it
// grants is on The Aetherspark itself, not on another permanent, so
// this is not the "ability granted to another permanent" seam (#754).
// A plain Spec.Triggered entry whose condition asks "am I attached to
// the creature that just dealt this damage" says the same thing: an
// unattached Aetherspark matches nothing, and it starts matching the
// instant the +1 attaches it.
//
// "That many" is read off the event as the trigger is built, so a
// pump or a shrink afterwards does not change the number of loyalty
// counters. "During your turn" is the active-player check and it is a
// real restriction — the equipped creature blocking on somebody
// else's turn deals combat damage and The Aetherspark gains nothing.
// Damage to a blocker or to a planeswalker counts the same as damage
// to a player: the printed text says "deals combat damage", with no
// recipient named.
//
// It is ONE trigger per combat damage step for the whole of what the
// creature dealt in it (#5760; CR 510.2, CR 603.2c): a trampler that
// puts 1 into its blocker and 2 into the player has dealt combat damage
// once, for three. The engine opens one damage event per recipient, so
// the trigger settles at the end of its batch on the creature's total
// (ThatMuchDamageDealtAtLeast(1), Quilled Greatwurm's reading), and
// "that many" is that total. A double striker triggers in each step.
//
// THE −10 IS A LOYALTY ABILITY, NOT A MANA ABILITY. CR 605.1a
// excludes an ability with a loyalty cost from the mana-ability
// definition, so it uses the stack, it can be responded to, and the
// mana arrives when it resolves. That is why it is an ActivatedAbility
// applying AddMana rather than an entry in Spec.ManaAbilities — the
// same call Ugin, the Spirit Dragon's sibling batch makes. "Ten mana
// of any ONE color" is one colour pick worth ten tokens
// (OneColorOfAmount), never ten separate picks, which would be a
// strictly better card.
//
// "CAN'T BE ATTACKED" is a layer 6 static on the Aetherspark itself that
// sets Characteristic.CantBeAttacked while it is attached to a creature.
// canAttackTargetLocked reads it, so the declaration verbs refuse the
// walker, the legal-move enumerator and the view's attack targets drop
// it, and it is attackable again the moment it is unattached (the attach
// events wake the layer cache).
//
// Printed loyalty reaches the card through deck import (ADR 0032 §1),
// so Spec.StartingLoyalty is deliberately unset: it is printed card
// data, not card-effect data.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "483c747a-b602-4747-95bc-72c2c17ed509",
		Name:         "The Aetherspark",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Layer: game.Layer6Ability,
			Label: "Can't be attacked while attached to a creature.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && source.AttachedTo.Kind == game.TargetCard
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.CantBeAttacked = true
			},
		}},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			AppliesTo:   equippedCreatureDealtCombatDamageOnYourTurn,
			AtBatchEnd:  effects.ThatMuchDamageDealtAtLeast(1),
			Key:         "The Aetherspark — put that many loyalty counters on it",
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.AddCounter{
					Target: item.SourceCardID,
					Kind:   game.CounterLoyalty,
					N:      item.Trigger.Event.Amount,
				}.Apply(effects.NewContext(g, item))
			},
		}},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Attach The Aetherspark to up to one target creature you control. Put a +1/+1 counter on that creature.",
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetCreature("up to one target creature you control", effects.YouControl()).WithCount(0, 1),
				Effect:  theAethersparkPlusOne,
			},
			{
				Label:   "−5: Draw two cards.",
				Cost:    effects.LoyaltyCost(-5),
				Purpose: game.Purpose{Draws: 2},
				Effect:  effects.Do(effects.DrawCards{N: 2}),
			},
			{
				Label:  "−10: Add ten mana of any one color.",
				Cost:   effects.LoyaltyCost(-10),
				Effect: effects.Do(effects.AddMana{Produced: effects.OneColorOfAmount(10)}),
			},
		},
	})
}

// equippedCreatureDealtCombatDamageOnYourTurn is the granted
// trigger's condition: the creature this Equipment is attached to
// dealt combat damage, on its controller's turn.
//
// The attachment test does double duty. It is the "as long as The
// Aetherspark is attached to a creature" clause AND the "equipped
// creature" in the granted ability, because the only creature that
// can satisfy the second is the one the first is asking about.
func equippedCreatureDealtCombatDamageOnYourTurn(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 {
		return false
	}
	if !source.IsAttachedTo(ev.Source) {
		return false
	}
	return effects.IsActivePlayer(g, source.Controller)
}

// theAethersparkPlusOne is the +1: attach the source to the chosen
// creature, then put a +1/+1 counter on it. No target chosen is a
// legal, complete resolution — the loyalty counter was the whole
// point of that activation.
func theAethersparkPlusOne(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := g.AttachSourceForEffect(item, t); err != nil {
			return err
		}
		return effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
	}
	return nil
}
