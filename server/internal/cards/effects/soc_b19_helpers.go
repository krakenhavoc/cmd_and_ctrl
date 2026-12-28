package effects

import (
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// soc_b19_helpers.go — shared pieces for the nineteenth Secrets of
// Strixhaven batch, the first of the main set (#4456).

// KeywordIncrement is the printed keyword the Increment trigger row
// carries.
const KeywordIncrement = "increment"

// incrementLabel is the label (and effect key) of every increment row.
const incrementLabel = "Increment — put a +1/+1 counter on this creature"

// Increment is the keyword on the card that has it (CR 702.191a):
//
//	"Whenever you cast a spell, if this permanent is a creature and the
//	 amount of mana spent to cast that spell is greater than this
//	 creature's power or this creature's toughness, put a +1/+1 counter
//	 on this creature."
//
// The mana spent is read off the spell's payment record as it is cast
// (Aetherflux Conduit's Build) and carried on the item, so a spell
// countered in response still counts. The "if" is an intervening if
// (CR 603.4): asked as the spell is cast, with the creature's power and
// toughness as they are then (counters and pumps included), and again as
// the ability resolves, against the same amount and the creature as it is
// by then. The counter goes on this permanent, not on a creature that
// left and came back (CR 400.7). Two instances trigger separately
// (CR 702.191b), each its own row.
func Increment() game.TriggeredAbility {
	t := On(game.EventCast, incrementTriggers, incrementLabel,
		Do(If{Cond: CondManaSpentExceedsThis{}, Then: []Applier{CounterOnThis{Kind: game.CounterPlusOne, N: 1}}}))
	t.Keyword = KeywordIncrement
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, incrementLabel)
		item.Params.Amount = g.StackItemPaidForEffect(ev.CardID).Spent().Total()
		return item
	}
	return t
}

// incrementExceeds is the increment condition on a permanent as it is
// now: a creature whose power or toughness is less than the mana spent.
func incrementExceeds(c game.Card, spent int) bool {
	return c.IsCreature() && (spent > c.PowerForComparison() || spent > c.CurrentToughness())
}

// incrementTriggers is "whenever you cast a spell, if this permanent is a
// creature and the mana spent is greater than its power or toughness".
func incrementTriggers(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != source.Controller {
		return false
	}
	self, ok := g.LookupCardForEffect(source.InstanceID)
	if !ok {
		return false
	}
	return incrementExceeds(self, g.StackItemPaidForEffect(ev.CardID).Spent().Total())
}

// socB19FractalWithTheDeadsCounters is "create a 0/0 green and blue
// Fractal creature token, then put this creature's counters on that
// token" (Ambitious Augmenter): every counter the creature had as it died,
// of every kind (its last-known information, CR 603.10a, 608.2h), put on
// the new Fractal. The token is created first and the counters are then
// PUT on every token that entered, whatever it is called and whoever
// controls it. The second step only finishes a game saved between the two
// before #9531 (createThenCountersSteps); `key` is its step record, an
// on-disk identity.
//
// Both steps declare a footprint (footprint.go), because the printed line
// is one sentence: the creation, and the counters as a counter-placement
// event, the conservative reading. The counters come from the dead
// creature's frozen record and land on the new token, so they read and
// change nothing another trigger in the batch can reach.
func SocB19FractalWithTheDeadsCounters(key string) Effect {
	return Do(
		socB19CreateFractal{CreateToken: CreateToken{Template: TokenCard("0/0 green and blue Fractal"), N: 1}},
		socB19PutDeadCounters{CounterOnThis: CounterOnThis{Kind: game.CounterPlusOne, N: 1}, key: key},
	)
}

// socB19CreateFractal is the first step: create the Fractal, and put the
// counters on it. It embeds CreateToken for the footprint the
// printed one-sentence line needs: the Apply below makes the same token
// with the same events.
type socB19CreateFractal struct{ CreateToken }

func (s socB19CreateFractal) Apply(ctx *Context) error {
	then := ctx.ItemTail(thenPutTheDeadsCounters)
	if dead, ok := ctx.TriggeringPermanent(); ok {
		for _, kind := range SocB9CounterKinds(game.Card{Counters: dead.Counters}) {
			then.Words = append(then.Words, kind)
			then.Nums = append(then.Nums, dead.Counters[kind])
		}
	}
	return CreateToken{Template: s.Template, N: s.N, Then: then}.Apply(ctx)
}

// thenPutTheDeadsCounters puts Nums[i] counters of kind Words[i] on each
// token that entered. An on-disk key: never renamed, never reused.
var thenPutTheDeadsCounters = CardTail("then/put-the-deads-counters-on-the-tokens", func(ctx *Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		for i, kind := range o.Tail.Words {
			if err := (AddCounter{Target: id, Kind: kind, N: o.Tail.Nums[i]}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
	}
	return nil
})

// socB19PutDeadCounters is the second step, for a game saved before #9531:
// every counter the triggering permanent had, put on the Fractal the first
// step made. It embeds
// CounterOnThis for the footprint: a counter-placement event, the
// conservative reading of counters put on the new token. The counters come
// from the dead creature's frozen record and land on that token, so they
// read and change nothing another trigger in the batch can reach.
type socB19PutDeadCounters struct {
	CounterOnThis
	key string
}

func (s socB19PutDeadCounters) Apply(ctx *Context) error {
	rec := ctx.StepRecord(s.key)
	if len(rec.Ns) < 1 {
		return nil
	}
	dead, ok := ctx.TriggeringPermanent()
	if !ok || len(dead.Counters) == 0 {
		return nil
	}
	kinds := make([]string, 0, len(dead.Counters))
	for kind, n := range dead.Counters {
		if n > 0 {
			kinds = append(kinds, kind)
		}
	}
	sort.Strings(kinds)
	for _, id := range B27TokensCreatedByAfter(ctx.Game, ctx.Controller(), uint64(rec.Ns[0])) {
		if !OnBattlefield(ctx.Game, id) {
			continue
		}
		for _, kind := range kinds {
			if err := (AddCounter{Target: id, Kind: kind, N: dead.Counters[kind]}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
	}
	return nil
}

// socB19WithCreatureAndSubtypeInAddition is a type line gaining the
// creature card type and `subtype`, both "in addition to its other types"
// (CR 707.9b, Applied Geometry): a copy of an artifact is an Artifact
// Creature with the new subtype added to its own.
func SocB19WithCreatureAndSubtypeInAddition(printed, subtype string) string {
	super, types, subs := game.ParseTypeLine(printed)
	hasCreature := false
	for _, t := range types {
		if t == "Creature" {
			hasCreature = true
		}
	}
	head := make([]string, 0, len(super))
	head = append(head, super...)
	head = append(head, types...)
	if !hasCreature {
		head = append(head, "Creature")
	}
	hasSub := false
	for _, s := range subs {
		if strings.EqualFold(s, subtype) {
			hasSub = true
		}
	}
	if !hasSub {
		subs = append(append([]string(nil), subs...), subtype)
	}
	line := strings.Join(head, " ")
	if len(subs) == 0 {
		return line
	}
	return line + " — " + strings.Join(subs, " ")
}

// SocB19PutCountersOnNewTokens is the second half of a "create ... put N
// +1/+1 counters on it" pair in a game saved before #9531, which files the
// cursor; a creation now carries the counters itself (WithTheTokens). The
// counters go on the tokens the controller created after the event cursor
// filed under key, the ones still on the battlefield.
func SocB19PutCountersOnNewTokens(ctx *Context, key string, n int) error {
	rec := ctx.StepRecord(key)
	if len(rec.Ns) < 1 || n <= 0 {
		return nil
	}
	var ids []uuid.UUID
	for _, id := range B27TokensCreatedByAfter(ctx.Game, ctx.Controller(), uint64(rec.Ns[0])) {
		if OnBattlefield(ctx.Game, id) {
			ids = append(ids, id)
		}
	}
	for _, id := range ids {
		if err := (AddCounter{Target: id, Kind: game.CounterPlusOne, N: n}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}
