package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f094_helpers.go — S82 GAP7 batch f094 (#6479): Alchemy cards of
// Dominaria United, Duskmourn, Eldraine, Kamigawa, Brothers' War and
// Aetherdrift.

// OldF094WasStartingPlayer is "you were the starting player": the seat that
// took the game's first turn is `player`'s.
func OldF094WasStartingPlayer(g *game.Game, player uuid.UUID) bool {
	id := startingSeatPlayer(g)
	return id != uuid.Nil && id == player
}

// OldF094NotStartingPlayerCost is "If you weren't the starting player, this
// spell costs {1} less to cast", a SelfCostModifiers entry.
func OldF094NotStartingPlayerCost() game.CostModifier {
	return CostsLess(1, "If you weren't the starting player, this spell costs {1} less to cast",
		func(q game.CostQuery) bool { return !OldF094WasStartingPlayer(q.Game, q.Controller) })
}

// OldF094BoonCreatureEntersWithPlusOne is the boon "When you cast a creature
// spell, that creature enters with a +1/+1 counter on it" (Benalish
// Knight-Counselor): the trigger marks the creature spell it watched, as
// Tenacious Pup's boon does, so the counter rides the creature's entry and
// every entry replacement sees it; the boon is spent whether or not the
// spell resolves.
func OldF094BoonCreatureEntersWithPlusOne(cardName string) game.TriggeredAbility {
	label := cardName + " boon — that creature enters with a +1/+1 counter on it"
	t := On(game.EventCast, YouCast(Creature()), label, func(g *game.Game, item *game.StackItem) error {
		g.MarkSpellEntersWithCountersForEffect(item.Params.Object, game.PromisedCounter{
			Kind:       game.CounterPlusOne,
			Count:      1,
			Source:     item.SourceCardID,
			SourceName: cardName,
		})
		return nil
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}

// OldF094EthrimikCantAttackOrBlock is "As long as you control another
// creature, Ethrimik can't attack or block": a layer-6 restriction on the
// creature itself, applied while its controller controls any other creature.
func OldF094EthrimikCantAttackOrBlock() game.StaticAbility {
	return game.StaticAbility{
		Label: "As long as you control another creature, this creature can't attack or block.",
		Layer: game.Layer6Ability,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			if target == nil || source == nil || target.InstanceID != source.InstanceID {
				return false
			}
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.InstanceID != source.InstanceID && c.Controller == source.Controller && c.IsCreature() {
					return true
				}
			}
			return false
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Restrictions |= game.CantAttack | game.CantBlock
		},
	}
}

// OldF094WelcomeTheDarkness is the whole resolution of Welcome the
// Darkness: draw X cards, create an X/X black Demon creature token with
// flying, your life total becomes X, and you can't gain life for the rest of
// the game (CR 119.5, 119.7).
func OldF094WelcomeTheDarkness(ctx *Context, x int) error {
	if x <= 0 {
		return nil
	}
	if err := (DrawCards{N: x}).Apply(ctx); err != nil {
		return err
	}
	demon := TokenCard("5/5 black Demon with flying")
	demon.Power, demon.Toughness = x, x
	if err := (CreateToken{Controller: ctx.Controller(), Template: demon, N: 1}).Apply(ctx); err != nil {
		return err
	}
	if err := B31LifeBecomes(ctx, ctx.Controller(), x); err != nil {
		return err
	}
	ctx.Game.PlayerCantGainLifeForEffect(ctx.Source(), ctx.Controller(), game.IndefiniteDuration(),
		"Welcome the Darkness — you can't gain life for the rest of the game")
	return nil
}

// OldF094SwitchEachCreature is Mangled Soulrager's "switch the power and
// toughness of each creature on the battlefield": layer 7d (CR 613.4d), the
// set locked as the ability resolves (CR 611.2c), with no stated duration
// (CR 611.2a).
func OldF094SwitchEachCreature(ctx *Context) error {
	return ScopedEffectFor{
		Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.IsCreature() },
		Mods:     []game.Mod{game.SwitchPTMod()},
		Duration: game.IndefiniteDuration(),
		Label:    "Mangled Soulrager — switch the power and toughness of each creature",
	}.Apply(ctx)
}

// OldF094SwitchEnteredCreature is the boon's effect: "switch its power and
// toughness" for the creature that entered, only while it is still that
// object (CR 400.7).
func OldF094SwitchEnteredCreature(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if _, ok := ctx.TriggeringPermanent(); !ok {
		return nil
	}
	return ScopedEffectFor{
		Target:   ctx.Trigger().Object.Ref().ID,
		Mods:     []game.Mod{game.SwitchPTMod()},
		Duration: game.IndefiniteDuration(),
		Label:    "Mangled Soulrager boon — switch its power and toughness",
	}.Apply(ctx)
}

// Harrowing Swarm (S82 GAP7 f094): "Manifest dread. Then each face-down
// creature you control gains "This permanent costs {2} less to turn face
// up" and "When this permanent is turned face up, if it's a creature, put a
// +1/+1 counter on it."" Keys are on-disk identities: never renamed, never
// reused.
const oldF094HarrowingSwarmGrant = "harrowing-swarm/face-down-bundle"

var oldF094HarrowingSwarmTail = CardTail("then/harrowing-swarm-grant-face-down", func(ctx *Context, _ game.TailOutcome) error {
	you := ctx.Controller()
	return GrantAbilitiesFor{
		Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
			return c.FaceDown && c.IsCreature() && c.Controller == you
		},
		Keys: []string{oldF094HarrowingSwarmGrant},
		// No stated duration (CR 611.2a).
		Duration: game.IndefiniteDuration(),
		Label:    "Harrowing Swarm — each face-down creature you control gains a cheaper turn-face-up and a +1/+1 counter when turned face up",
	}.Apply(ctx)
})

// OldF094HarrowingSwarmBundle is the granted bundle's body: the recipient's
// own turn-face-up discount and its turned-face-up trigger.
func OldF094HarrowingSwarmBundle() AbilityGrant {
	return AbilityGrant{
		Key: oldF094HarrowingSwarmGrant,
		CostModifiers: []game.CostModifier{
			SpecialActionCostsLess(2, "This permanent costs {2} less to turn face up.",
				ASpecialActionOfKind(game.SpecialActionTurnFaceUp),
				func(q game.CostQuery) bool { return q.Card.InstanceID == q.Source.InstanceID }),
		},
		Triggered: []game.TriggeredAbility{
			WhenThisIsTurnedFaceUp("Harrowing Swarm — if it's a creature, put a +1/+1 counter on it",
				func(g *game.Game, item *game.StackItem) error {
					c, ok := g.LookupCardForEffect(item.SourceCardID)
					if !ok || !c.IsCreature() || !OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 1}.Apply(NewContext(g, item))
				}),
		},
		Text: "This permanent costs {2} less to turn face up. When this permanent is turned face up, if it's a creature, put a +1/+1 counter on it.",
	}
}

// OldF094HarrowingSwarmResolve is the spell: manifest dread, then the grant.
func OldF094HarrowingSwarmResolve(_ *game.StackItem, ctx *Context) error {
	return ManifestDread{ThenTail: ctx.Tail(oldF094HarrowingSwarmTail)}.Apply(ctx)
}
