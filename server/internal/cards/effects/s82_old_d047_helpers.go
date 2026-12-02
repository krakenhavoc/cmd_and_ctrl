package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d047_helpers.go — gap batch d047 (S82 OLD, #5610): the Mistform cards and
// Mana Echoes.

// MistformBecomesAType is "<this creature> becomes the creature type of your choice
// until end of turn" (Mistform Dreamer, Shrieker, Skyreaver, Stalker, Wall and,
// through the Aura, Mistform Mask): the type is chosen as the ability resolves
// (CR 608.2d), any creature type, and it sets the creature types of the creature
// (CR 205.1a, 613.1d) until end of turn (CR 611.2c). `host` names the creature that
// changes when the ability resolves: the source itself, or the enchanted creature.
func MistformBecomesAType(name string, host func(ctx *Context) uuid.UUID) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id := host(ctx)
		if id == uuid.Nil || !OnBattlefield(g, id) {
			return nil
		}
		g.QueueCreatureTypeChoiceThenForEffect(game.CreatureTypePrompt{
			Chooser:  item.Controller,
			Source:   item.SourceCardID,
			Question: name + " — choose a creature type",
			ThenTail: WithCarry(ctx.ItemTail(oldD047TypeChosen), id),
		})
		return nil
	}
}

// MistformSelf is the host of a creature's own "this creature becomes ...".
func MistformSelf(ctx *Context) uuid.UUID { return ctx.Source() }

// oldD047TypeChosen makes the carried creature the chosen type until end of turn. An
// on-disk key: never renamed, never reused.
var oldD047TypeChosen = CreatureTypeChosen("then/old-d047-becomes-the-chosen-type", func(ctx *Context, t string, o game.TailOutcome) error {
	target := TailCarry0(o)
	if c, ok := ctx.Game.LookupCardForEffect(target); !ok || !OnBattlefield(ctx.Game, c.InstanceID) {
		return nil
	}
	return UntilEndOfTurn(ctx, target, nil, "becomes a "+t+" until end of turn", game.SetCreatureTypesMod(t))
})

// MistformTypeAbility is the shared "{1}: This creature becomes the creature type of
// your choice until end of turn." activated ability of the Mistform creatures.
func MistformTypeAbility(name string) ActivatedAbility {
	return ActivatedAbility{
		Label:   "{1}: This creature becomes the creature type of your choice until end of turn.",
		Purpose: game.Purpose{Answers: game.AnswerValue},
		Cost:    ManaCost("{1}"),
		Effect:  MistformBecomesAType(name, MistformSelf),
	}
}

// OtherThanWallBecomes is "choose a creature type other than Wall. Target creature
// becomes that type until end of turn" (Mistform Mutant): the type is chosen as the
// ability resolves, Wall is not offered, and a target that has left is not affected.
func OtherThanWallBecomes(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id, ok := B16FirstLegalTargetCard(ctx)
		if !ok {
			return nil
		}
		g.QueueCreatureTypeChoiceThenForEffect(game.CreatureTypePrompt{
			Chooser:  item.Controller,
			Source:   item.SourceCardID,
			Question: name + " — choose a creature type other than Wall",
			Except:   []string{"Wall"},
			ThenTail: WithCarry(ctx.ItemTail(oldD047TypeChosen), id),
		})
		return nil
	}
}

// ManaEchoesAmount is how much {C} Mana Echoes adds for the creature that entered:
// the creatures its controller controls that share a creature type with it (the
// entered creature itself included when they control it), read through the layered
// view (CR 702.73a). The entered creature is read as it last existed if it has left.
func ManaEchoesAmount(ctx *Context) int {
	g := ctx.Game
	info, ok := ctx.TriggeringPermanent()
	if !ok {
		return 0
	}
	var entered []string
	if info.Characteristic.AllCreatureTypes {
		entered = game.AllCreatureTypes
	} else {
		for _, s := range info.Characteristic.Subtypes {
			if game.IsCreatureType(s) {
				entered = append(entered, s)
			}
		}
	}
	if len(entered) == 0 {
		return 0
	}
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != ctx.Controller() || !c.IsCreature() {
			continue
		}
		shares := false
		for _, t := range game.CreatureTypesOf(&c) {
			for _, e := range entered {
				if t == e {
					shares = true
				}
			}
		}
		if shares {
			n++
		}
	}
	return n
}

// AnyCreatureEntered is "whenever a creature enters": the event names a creature,
// whoever controls it.
func AnyCreatureEntered(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature()
}
