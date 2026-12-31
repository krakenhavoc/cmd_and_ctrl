package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f194_helpers.go — shapes the Unknown Event playtest planes of GAP7
// batches f194–f196 (seam S7-02, #6479) share. Append-only.

// GreatestCountersOnAPermanent is "the greatest number of counters on a
// permanent you control": the largest total of counters of every kind on one
// permanent `you` control, 0 with none. Read as the effect resolves.
func GreatestCountersOnAPermanent(g *game.Game, you uuid.UUID) int {
	best := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller != you {
			continue
		}
		n := 0
		for _, v := range c.Counters {
			n += v
		}
		best = max(best, n)
	}
	return best
}

// F194CatToken is Cat Café's "X/X red Cat creature token with haste". No such
// token card was printed; the template follows the card's text. It has no
// ability of its own, so it needs no catalog key. X is set as it is created.
func F194CatToken(x int) game.Card {
	return game.Card{
		Name:      "Cat",
		TypeLine:  "Token Creature — Cat",
		Colors:    []string{"R"},
		Keywords:  []string{"haste"},
		Power:     x,
		Toughness: x,
	}
}

// EvokeForCreatureSpellsYouCastReducedBy is Flamekin Village Square's "Each
// creature spell you cast has evoke. Its evoke cost is equal to its mana cost
// reduced by {N}": a granted alternative cost (ADR 0118 §3) priced at the
// spell's own mana cost less N generic mana (never below {0}, never touching
// a coloured symbol, CR 118.7), from every zone the spell is cast from, that
// carries evoke's sacrifice (CR 702.74a). A card that prints its own evoke
// keeps it as a second offer.
func EvokeForCreatureSpellsYouCastReducedBy(n int) game.GrantedAlternativeCost {
	return game.GrantedAlternativeCost{
		Offer: game.AlternativeCost{
			Key:              GrantedAltCostEvoke,
			Label:            "Evoke",
			SacrificeOnEntry: true,
		},
		Spells:            game.PermissionFilter{CreatureOnly: true},
		SpellsText:        "Each creature spell you cast",
		PricedAtManaCost:  true,
		ManaCostReducedBy: n,
	}
}

// WhenYouPlaneswalkToThisAndWheneverChaosEnsues is "When you planeswalk here
// and whenever chaos ensues, <effect>" (Crime Scene): ONE ability that
// triggers on either event, so the planeswalk and a chaos roll each put it on
// the stack once.
func WhenYouPlaneswalkToThisAndWheneverChaosEnsues(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventPlaneswalkTo, game.EventRollDie, game.EventChaosEnsues},
		func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			if ev.Kind == game.EventPlaneswalkTo {
				return ev.CardID == source.InstanceID && ev.Actor == source.Controller
			}
			return chaosEnsued(ev, source, lki, g)
		}, label, effect)
}

// WheneverChaosEnsuesOrYouPlaneswalkAwayFromThis is "Whenever chaos ensues and
// when you planeswalk away from here, <effect>" (Cola Bottling Plant): ONE
// ability that triggers on either event. The planeswalk-away half looks back at
// the plane as it left the face-up set (CR 901.11b).
func WheneverChaosEnsuesOrYouPlaneswalkAwayFromThis(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventPlaneswalkFrom, game.EventRollDie, game.EventChaosEnsues},
		func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			if ev.Kind == game.EventPlaneswalkFrom {
				return ev.CardID == source.InstanceID && ev.Actor == source.Controller
			}
			return chaosEnsued(ev, source, lki, g)
		}, label, effect)
}

// WhenYouPlaneswalkToThisAndWheneverALandYouControlEnters is "When you
// planeswalk here and whenever a land you control enters, <effect>" (Cola
// Bottling Plant): ONE ability that triggers on either event.
func WhenYouPlaneswalkToThisAndWheneverALandYouControlEnters(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventPlaneswalkTo, game.EventETB},
		func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			if ev.Kind == game.EventPlaneswalkTo {
				return ev.CardID == source.InstanceID && ev.Actor == source.Controller
			}
			return LandEnteredUnderYourControl(ev, source, lki, g)
		}, label, effect)
}

// BottleTopCard is the keyword action "bottle" (Cola Bottling Plant): "Exile
// the top card of your library. You may play it this turn." The card is exiled
// "with" the ability's source object (CR 607.2a), which is what makes it a
// bottled card for that plane until it leaves exile; the plane's controller may
// play it until end of turn, and one not played stays bottled in exile. An empty
// library bottles nothing.
func BottleTopCard(ctx *Context) error {
	me := ctx.Controller()
	perm := ExileTopWithPermission{From: me, GrantTo: me, N: 1}.Permission()
	ids, err := ctx.Game.ExileTopWithPermissionForEffect(me, me, 1, perm)
	if err != nil {
		return err
	}
	if ref, ok := ctx.SourceRef(); ok {
		for _, id := range ids {
			ctx.Game.RelinkExiledWithForEffect(id, game.PermissionCardRef(ref))
		}
	}
	return nil
}

// BottledCards are the cards still in exile that were bottled by the source
// object of the resolving ability, as IDs with their owners, in exile order.
// When the ability looks back at a plane that has been planeswalked away from
// (CR 901.11b) its object is no longer the one the cards were linked to, so the
// cards linked to that plane card by identity are the ones read: nothing of an
// earlier appearance can remain, since each appearance's own planeswalk-away
// ability put them into the graveyard.
func BottledCards(ctx *Context) (ids []uuid.UUID, owners []uuid.UUID) {
	if ref, ok := ctx.SourceRef(); ok {
		for _, c := range ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref)) {
			ids = append(ids, c.InstanceID)
			owners = append(owners, c.Owner)
		}
		if len(ids) > 0 {
			return ids, owners
		}
	}
	plane := ctx.Source()
	for _, c := range ctx.Game.Exile.Cards {
		if c.ExiledWith.ID == plane {
			ids = append(ids, c.InstanceID)
			owners = append(owners, c.Owner)
		}
	}
	return ids, owners
}

// EverythingCounterKind is the "everything" counter's kind (Omo, Queen of
// Vesuva; Bagel Valley).
const EverythingCounterKind = "everything"

// EverythingCounterStatics are the two layer-4 statics that give the
// "everything" counter its meaning ("It has all creature types or all land
// types", CR 205.3i, 205.3m): a land with one is every land type in addition to
// its other types, and a nonland creature with one is every creature type, as a
// changeling is. The source of the statics carries the rule (Omo, a face-up
// Bagel Valley); the counters stay on their permanents whoever controls them.
func EverythingCounterStatics() []game.StaticAbility {
	return []game.StaticAbility{
		{
			Label:           "Each land with an everything counter on it is every land type in addition to its other types.",
			Layer:           game.Layer4Type,
			OnlyWithCounter: EverythingCounterKind,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsLand() && target.Counters[EverythingCounterKind] > 0
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				for _, t := range game.LandTypes {
					if !slices.Contains(c.Subtypes, t) {
						c.Subtypes = append(c.Subtypes, t)
					}
				}
			},
		},
		{
			Label:           "Each nonland creature with an everything counter on it is every creature type.",
			Layer:           game.Layer4Type,
			OnlyWithCounter: EverythingCounterKind,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && !target.IsLand() && target.Counters[EverythingCounterKind] > 0
			},
			Apply: ApplyAllCreatureTypes,
		},
	}
}
