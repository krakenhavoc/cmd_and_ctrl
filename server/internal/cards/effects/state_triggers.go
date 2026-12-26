package effects

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// state_triggers.go — the constructors for CR 603.8 state triggers
// (ADR 0107 §1, #1858): "When you control no Islands, sacrifice this
// creature", "When there are no creatures on the battlefield, sacrifice
// this enchantment", "When there are five or more plot counters on this
// enchantment, sacrifice it".
//
// A state trigger watches no event. Its row declares a condition over
// the board (game.TriggeredAbility.State) and its Effect, and the engine
// asks the condition after every event and in each pass of the CR 704.3
// loop, latching the ability while an item of it is waiting or on the
// stack (game/state_triggers.go). A card file names the condition and
// the effect, and nothing else.
//
// Never approximate one with an event trigger (watching a land leave, a
// counter being removed): that triggers once per event instead of once
// per state, and misses every way the state can arise that the card file
// did not think of.

// StateCondition is a state trigger's condition: is the game in the
// printed state, for this permanent and its controller? A pure read of
// the board, under the game lock.
type StateCondition = game.StateCondition

// WhenState is the general state-trigger constructor: the ability
// triggers whenever `cond` holds and it is not already waiting or on the
// stack, and resolves as `label` with `effect`. Reach for it when the
// printed condition has no named helper below.
//
// The row carries the condition's KEY, not the condition: WhenState
// files `cond` with game.RegisterStateCondition under StateKeyFor(label)
// and puts the key in TriggeredAbility.State, so the declaration holds
// no func and the ADR 0041 closure ratchet gains no route. The label is
// already the ability's unique name on the stack, so it names the
// condition too; a second card declaring the same label panics at boot.
// Call it at init (from a Spec literal), never inside a test body.
func WhenState(label string, cond StateCondition, effect Effect) game.TriggeredAbility {
	key := StateKeyFor(label)
	game.RegisterStateCondition(key, cond)
	return game.TriggeredAbility{State: key, Key: label, Effect: effect}
}

// StateKeyFor is the state-condition key WhenState files a row's
// condition under.
func StateKeyFor(label string) string { return "state:" + label }

// WhenYouControlNo is "When you control no <permanents matching q>":
// Barbarian Outcast's Swamps, Covetous Dragon's artifacts, Serendib
// Djinn's lands, the serpents' Islands. The query is ADR 0107's shared
// game.PermanentQuery, the one the serpents' attack clause reads
// (QuerySubtype("Island")), so the two halves of a Sea Serpent ask one
// question the same way.
//
// Every query below names its words through the source's text
// (PermanentQuery.ThroughTextOf, CR 612.2): Seasinger's "no Islands"
// under a Magical Hack is "no Forests".
//
// The row declares what its condition reads (game.StateWatch, #8153), so a
// batch that touches none of its controller's permanents is read past it.
func WhenYouControlNo(q game.PermanentQuery, label string, effect Effect) game.TriggeredAbility {
	t := WhenState(label, func(g *game.Game, source *game.Card, controller uuid.UUID) bool {
		return !g.ControlsMatchingForEffect(controller, uuid.Nil, q.ThroughTextOf(source))
	}, effect)
	t.StateWatch = &game.StateWatch{ControlsNo: q}
	return t
}

// WhenYouControlNoOther is "When you control no OTHER <permanents
// matching q>" — the source itself does not count: Emperor Crocodile's
// creatures, Synod Centurion's artifacts.
func WhenYouControlNoOther(q game.PermanentQuery, label string, effect Effect) game.TriggeredAbility {
	t := WhenState(label, func(g *game.Game, source *game.Card, controller uuid.UUID) bool {
		return !g.ControlsMatchingForEffect(controller, source.InstanceID, q.ThroughTextOf(source))
	}, effect)
	t.StateWatch = &game.StateWatch{ControlsNo: q, Other: true}
	return t
}

// SacrificeWhenYouControlNo is "When you control no <permanents matching
// q>, sacrifice this creature", with what it needs to stay declared
// (Purpose.SacrificedWithout, #7617), so a bot doesn't cast one that dies
// as it lands. q names card types, supertypes and subtypes and nothing
// else.
func SacrificeWhenYouControlNo(q game.PermanentQuery, label string) game.TriggeredAbility {
	return sacrificedWithout(q, WhenYouControlNo(q, label, SacrificeThisIfStillOnBattlefield))
}

// SacrificeWhenYouControlNoOther is SacrificeWhenYouControlNo for "no
// OTHER <permanents matching q>".
func SacrificeWhenYouControlNoOther(q game.PermanentQuery, label string) game.TriggeredAbility {
	return sacrificedWithout(q, WhenYouControlNoOther(q, label, SacrificeThisIfStillOnBattlefield))
}

// sacrificedWithout declares q's words, in type-line order, on t.
func sacrificedWithout(q game.PermanentQuery, t game.TriggeredAbility) game.TriggeredAbility {
	rest := q
	rest.Types, rest.Supertypes, rest.Subtypes = nil, nil, nil
	words := slices.Concat(q.Supertypes, q.Types, q.Subtypes)
	if len(words) == 0 || len(q.Types) > 1 || len(q.Subtypes) > 1 || !reflect.DeepEqual(rest, game.PermanentQuery{}) {
		panic(fmt.Sprintf("effects: %q sacrifices its source without a permanent that is not named by its type line alone (#7617)", t.Key))
	}
	t.Purpose.SacrificedWithout = strings.ToLower(strings.Join(words, " "))
	return t
}

// WhenThereAreNo is "When there are no <permanents matching q> on the
// battlefield" — anyone's: Task Mage Assembly's creatures, Mana
// Vortex's lands.
func WhenThereAreNo(q game.PermanentQuery, label string, effect Effect) game.TriggeredAbility {
	return WhenState(label, func(g *game.Game, source *game.Card, _ uuid.UUID) bool {
		return !g.AnyPermanentMatchingForEffect(q.ThroughTextOf(source))
	}, effect)
}

// WhenYouControlAtLeast is "When you control N or more <permanents
// matching q>": Endrek Sahr's seven Thrulls.
func WhenYouControlAtLeast(n int, q game.PermanentQuery, label string, effect Effect) game.TriggeredAbility {
	return WhenState(label, func(g *game.Game, source *game.Card, controller uuid.UUID) bool {
		return g.CountControlledMatchingForEffect(controller, q.ThroughTextOf(source)) >= n
	}, effect)
}

// QueryType is "a permanent of this card type": an artifact, a land, a
// creature. The card-type sibling of QuerySubtype.
func QueryType(cardType string) game.PermanentQuery {
	return game.PermanentQuery{Types: []string{cardType}}
}

// WhenThisHasAtLeast is "When there are N or more <kind> counters on
// this permanent" (Deadly Designs, Mazemind Tome) and its
// "this has N or more <kind> counters on it" wording (Darksteel Reactor,
// Plague Boiler).
func WhenThisHasAtLeast(kind string, n int, label string, effect Effect) game.TriggeredAbility {
	return WhenState(label, func(_ *game.Game, source *game.Card, _ uuid.UUID) bool {
		return source.Counters[kind] >= n
	}, effect)
}

// WhenThisHasNo is "When this has no <kind> counters on it": Dark
// Depths' ice counters, Afiya Grove's +1/+1 counters.
func WhenThisHasNo(kind string, label string, effect Effect) game.TriggeredAbility {
	return WhenState(label, func(_ *game.Game, source *game.Card, _ uuid.UUID) bool {
		return source.Counters[kind] == 0
	}, effect)
}

// WhenStateEach is the constructor for a state trigger about each of
// several objects (#1858): "Whenever a creature has four or more fuse
// counters on it, …". `cond` is asked once for each permanent on the
// battlefield, and the ability triggers once for each permanent it
// accepts. CR 603.8's latch is per permanent: an instance about one
// creature waiting on the stack does not stop the ability triggering for
// another, and the ability triggers again for the same creature once its
// instance has left the stack, if that creature is still in the state.
//
// The effect reads the permanent through ctx.TriggeringPermanent (live,
// or by last-known information once it has gone, CR 608.2h) and its
// object through ctx.Trigger().Object.Ref(). Registered like WhenState:
// the row carries the key, never the func.
func WhenStateEach(label string, cond game.StateEachCondition, effect Effect) game.TriggeredAbility {
	key := StateKeyFor(label)
	game.RegisterStateEachCondition(key, cond)
	return game.TriggeredAbility{State: key, Key: label, Effect: effect}
}

// WheneverACreatureHasAtLeast is "Whenever a creature has N or more
// <kind> counters on it": Bomb Squad's fuse counters. Any creature on
// the battlefield, whoever controls it, the source included.
func WheneverACreatureHasAtLeast(kind string, n int, label string, effect Effect) game.TriggeredAbility {
	return WhenStateEach(label, func(_ *game.Game, _ *game.Card, _ uuid.UUID, obj *game.Card) bool {
		return obj.IsCreature() && obj.Counters[kind] >= n
	}, effect)
}

// controlsAnyCard reports whether `controller` controls a permanent pred
// accepts, for a state whose permanents no PermanentQuery describes
// (Endangered Armodon's "a creature with toughness 2 or less"). pred is
// asked with the controller as its "caster", which is what every
// relative predicate reads.
func ControlsAnyCard(g *game.Game, controller uuid.UUID, pred CardPredicate) bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == controller && pred(g, controller, *c) {
			return true
		}
	}
	return false
}

// SacrificeThisThen is "sacrifice it. If you do, <then>": the state
// trigger's sacrifice of its own source, with the follow-up run only when
// the permanent really left (SacrificePermanent.ThenTail). A source that
// is no longer on the battlefield, or is a new object (CR 400.7), is not
// sacrificed, and `then` does not run.
//
// #4253 slice 10a: `then` is registered under key as a tail (ledgered
// "tail <key>", an on-disk identity), which runs against the asking item,
// so a table waiting on the sacrifice's prompt is a restore point. Call it
// once, from a package-level var or a Spec literal built in init: never
// from a resolution.
func SacrificeThisThen(key string, then func(ctx *Context) error) Effect {
	ref := IfItWentTail(key, then)
	return func(g *game.Game, item *game.StackItem) error {
		if !OnBattlefield(g, item.SourceCardID) {
			return nil
		}
		ctx := NewContext(g, item)
		return SacrificePermanent{Target: item.SourceCardID, ThenTail: ctx.ItemTail(ref)}.Apply(ctx)
	}
}

// ExileThisThen is "exile it. If you do, <then>" for a state trigger's
// own source (Mazemind Tome); a plain "exile it" passes "" and nil. Keyed
// as SacrificeThisThen is (#4253 slice 10a).
func ExileThisThen(key string, then func(ctx *Context) error) Effect {
	var ref game.TailRef
	if key != "" && then != nil {
		ref = IfItWentTail(key, then)
	}
	return func(g *game.Game, item *game.StackItem) error {
		if !OnBattlefield(g, item.SourceCardID) {
			return nil
		}
		ctx := NewContext(g, item)
		if ref.Key() == "" {
			return ExileTarget{Target: item.SourceCardID}.Apply(ctx)
		}
		return ExileTarget{Target: item.SourceCardID, ThenTail: ctx.ItemTail(ref)}.Apply(ctx)
	}
}

// ifItWentTail registers "if you do, <then>" after a single-card door:
// `then` runs only when the card went this way (oneWentThisWay).
func IfItWentTail(key string, then func(ctx *Context) error) game.TailRef {
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		if !OneWentThisWay(o) || then == nil {
			return nil
		}
		return then(ctx)
	})
}

// checkStateTrigger is Register's part of the contract: a state trigger
// watches nothing, declares its Effect (so its stack item is keyed and a
// table with one waiting is a restore point, ADR 0041 P9), and lives on
// the battlefield, the only zone the engine asks.
func checkStateTrigger(name string, t game.TriggeredAbility) {
	if t.State == "" {
		return
	}
	switch {
	case !stateConditionKnown(t.State):
		panic(fmt.Sprintf("effects.Register: %q declares state condition %q, which nothing registered — build the row with WhenState", name, t.State))
	case len(t.Watches) > 0:
		panic(fmt.Sprintf("effects.Register: %q declares a state trigger that also watches events — a CR 603.8 state trigger watches no event", name))
	case t.Effect == nil:
		panic(fmt.Sprintf("effects.Register: %q declares a state trigger with no Effect — declare it on the row (ADR 0041 P9)", name))
	case t.Build != nil:
		panic(fmt.Sprintf("effects.Register: %q declares a state trigger with a Build — the engine builds a state trigger's item from its Key and Effect", name))
	case t.Key == "":
		panic(fmt.Sprintf("effects.Register: %q declares a state trigger with no Key — the label names the ability on the stack and in the CR 603.8 latch", name))
	case len(t.Zones) > 0:
		panic(fmt.Sprintf("effects.Register: %q declares a state trigger outside the battlefield — the engine asks state triggers on permanents only", name))
	case t.OncePerBatch || t.FromStack:
		panic(fmt.Sprintf("effects.Register: %q declares a state trigger with an event-batch or cast-from-stack flag — neither means anything for a state", name))
	}
}

func stateConditionKnown(key string) bool {
	return game.StateConditionKnown(key)
}
