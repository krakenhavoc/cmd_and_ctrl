package effects

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cumulative_upkeep.go — CR 702.24, the keyword whose cost grows every
// turn (#567).
//
//	702.24a  Cumulative upkeep is a triggered ability that imposes an
//	         increasing cost on a permanent. "Cumulative upkeep [cost]"
//	         means "At the beginning of your upkeep, if this permanent
//	         is on the battlefield, put an age counter on this
//	         permanent, then sacrifice it unless you pay its upkeep
//	         cost for each age counter on it."
//
// One constructor, built out of primitives that already exist: an
// AtYourUpkeep trigger (triggers_common.go), the counter primitive
// (AddCounter), and the "unless that player pays" prompt (PayUnless,
// the same one Rhystic Study raises). Nothing about this keyword is a
// new pipeline — what it needed was a cost that is not fixed when the
// card is written, and that is one strings.Repeat at resolution
// because the age count is known by then.
//
// Three details the rule pins that a looser reading gets wrong:
//
//   - The counter goes on FIRST, then the cost is counted. The first
//     upkeep after the permanent enters already charges once.
//   - The cost is the printed one PER COUNTER, not the printed one
//     times a number: three age counters on a "cumulative upkeep {1}{U}"
//     permanent is {1}{U}{1}{U}{1}{U}, which ParseCost accumulates into
//     {3}{U}{U}{U}. A Phyrexian or hybrid cumulative upkeep would be
//     three separate symbols to pay, which is what repeating the string
//     produces and what multiplying a number could not express.
//   - "Unless you pay" is the CONTROLLER's decision, so declining
//     sacrifices. The prompt therefore BLOCKS the table, unlike every
//     other pay_unless — see UpkeepPayUnless and ADR 0018 §6.
//
// Not a canonical keyword token. `canonicalKeywords`
// (server/internal/game/keywords.go) is a CLOSED set of keywords the
// engine enforces from the bare string the deck importer stamps on
// Card.Keywords, and cumulative upkeep carries a COST, which a bare
// token has nowhere to put — the same reason ward is deliberately
// absent (ward.go). A cumulative-upkeep card with no catalog entry
// still flags as unimplemented, which is the honest answer; the cost
// lives on the Spec, as the argument to this constructor.

// CumulativeUpkeep builds the CR 702.24 triggered ability for one
// card. `label` is the whole stack label, as every constructor in
// triggers_common.go takes it; `cost` is the printed cumulative upkeep
// cost, charged once per age counter.
//
// A mana cost. "Cumulative upkeep—Sacrifice a land", "—Discard a card"
// and "—Pay 1 life" are CumulativeUpkeepPaying (ADR 0108 §5; the life
// payment is LifePayment, #3869).
func CumulativeUpkeep(label, cost string) game.TriggeredAbility {
	return CumulativeUpkeepPaying(label, UpkeepPayment{Mana: cost}, "", "")
}

// CumulativeUpkeepPaying is CumulativeUpkeep for any payment the upkeep
// prompt takes, including the two that are not mana (ADR 0108 §5, owner
// decision 3): Polar Kraken's "Cumulative upkeep—Sacrifice a land" is
//
//	CumulativeUpkeepPaying(label, SacrificePayment(1, "land", "lands", game.PermanentQuery{Types: []string{"land"}}), "land", "lands")
//
// With three age counters that is "Sacrifice three lands", chosen and
// paid all at once or not at all (CR 702.24a: "either the entire set of
// costs is paid, or none of them is paid"). `noun` and `plural` name a
// sacrifice's permanents in the prompt; a mana, discard or life payment
// ignores them.
//
// The trigger carries game.KeywordCumulativeUpkeep (#3869), which is
// how game.HasCumulativeUpkeep finds an instance, printed or granted.
func CumulativeUpkeepPaying(label string, each UpkeepPayment, noun, plural string) game.TriggeredAbility {
	ref := cumulativeUpkeepTail(label, each, noun, plural)
	t := cumulativeUpkeepTrigger(label, ref)
	if each.Mana != "" && each.Action == nil && each.Words == "" && each.Flips == 0 && each.Life == 0 {
		// #9493: a payment of mana alone is one the trigger-order
		// check can read (CumulativeUpkeepStep's footprint).
		t.Effect = Do(CumulativeUpkeepStep{Tail: ref, Mana: each.Mana})
	}
	if a := each.Action; a != nil && a.Kind == game.PayActionLife && a.Count > 0 && reflect.DeepEqual(*a, game.PayAction{Kind: game.PayActionLife, Count: a.Count}) &&
		each.Mana == "" && each.Flips == 0 && each.Life == 0 {
		// #9493: so is a payment of life alone (Morinfen's "Pay 1
		// life").
		t.Effect = Do(CumulativeUpkeepStep{Tail: ref, Life: a.Count})
	}
	return t
}

// cumulativeUpkeepTrigger is the trigger every cumulative upkeep shares: age
// counter on, then the tail `ref` charges for the counters that landed.
func cumulativeUpkeepTrigger(label string, ref game.TailRef) game.TriggeredAbility {
	t := AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
		return cumulativeUpkeepResolve(g, item, ref)
	})
	t.Keyword = game.KeywordCumulativeUpkeep
	return t
}

// CumulativeUpkeepStep is a cumulative upkeep's resolution as a Do step
// (#9493): an age counter on the source, then the tail Tail charges Mana
// once for each age counter there, or sacrifices the source.
//
// Its footprint is the steps the trigger-order check already reads, as
// #9282's "sacrifice it unless you pay" rows declare theirs: the age
// counter (game.FootprintCounterOnSource), the payment
// (game.FootprintMayPayMana, which makes the item one its controller
// decides; the amount is the printed cost per counter, and what the check
// reads of a payment is whether its controller's mana can change, not how
// much), the sacrifice for a decline (game.FootprintSacrificeSource), and
// the announcement either answer makes
// (game.FootprintAnnounceCumulativeUpkeep). A cumulative upkeep's own
// mana (Snowfall's, CR 106.6) is mana the payment can spend like any other.
//
// Life is the other payment it reads (#9493): Life life for each age
// counter, declared as game.FootprintMayPayLife over the source's age
// counters in place of the mana step. A step has one of Mana and Life.
type CumulativeUpkeepStep struct {
	Tail game.TailRef
	Mana string
	Life int
}

func (s CumulativeUpkeepStep) Apply(ctx *Context) error {
	return cumulativeUpkeepResolve(ctx.Game, ctx.Item, s.Tail)
}

func (s CumulativeUpkeepStep) footprints() ([]game.FootprintStep, bool) {
	if (s.Mana == "") == (s.Life <= 0) || s.Tail.Key() == "" {
		return nil, false
	}
	pay := game.FootprintStep{Kind: game.FootprintMayPayMana, ManaCost: s.Mana}
	if s.Life > 0 {
		pay = game.FootprintStep{Kind: game.FootprintMayPayLife, N: s.Life, Counter: game.CounterAge}
	}
	return []game.FootprintStep{
		{Kind: game.FootprintCounterOnSource, Counter: game.CounterAge, N: 1},
		pay,
		{Kind: game.FootprintSacrificeSource},
		{Kind: game.FootprintAnnounceCumulativeUpkeep},
	}, true
}

// cumulativeUpkeepResolve is every cumulative upkeep's resolution: the age
// counter, then the tail ref.
func cumulativeUpkeepResolve(g *game.Game, item *game.StackItem, ref game.TailRef) error {
	source := item.SourceCardID
	// CR 702.24a's "if this permanent is on the battlefield": a
	// permanent that left in response has nothing to age and
	// nothing to sacrifice, and its controller is not billed.
	// Left and came back is the same answer (#1432, CR 400.7).
	if !OnBattlefield(g, source) || SourceIsNewObject(g, item) {
		return nil
	}
	// #1290: what the rule charges for is the counters that are
	// actually there once the placement LANDS, via
	// AddCounterByKeyedForEffect's continuation — not on the next
	// line. The counter may be replaced or doubled on the way in
	// (a Doubling Season / Hardened Scales board), which can pause
	// it on a CR 616 prompt; reading before that resumes would
	// charge for the pre-placement age count.
	return g.AddCounterByKeyedForEffect(uuid.Nil, source, game.CounterAge, 1, NewContext(g, item).ItemTail(ref))
}

// cumulativeUpkeepPrints is the payment each registered cumulative upkeep
// tail was made for, by key, so two abilities that share a label cannot
// silently share a body that charges them differently. Written only at
// package initialisation.
var (
	cumulativeUpkeepMu     sync.Mutex
	cumulativeUpkeepPrints = map[string]string{}
)

// cumulativeUpkeepTail registers the continuation of a cumulative upkeep
// trigger (#4253 slice 7): once the age counter has landed, charge for the
// counters that are there. The payment is the ability's own printed data, so
// the tail is keyed by the ability's label as a slug, "cumulative-upkeep/<slug>"
// (ledgered "tail <key>": never renamed, never reused); abilities that print
// the same label and payment (a quoted "Cumulative upkeep {1}" granted by
// several cards) share one. Call it once per ability, from a card's init.
func cumulativeUpkeepTail(label string, each UpkeepPayment, noun, plural string) game.TailRef {
	key := "cumulative-upkeep/" + wardSlug(label)
	fp := fmt.Sprintf("%s|%s|%d|%t|%s|%s|%d", each.Mana, each.Words, each.Flips, each.Action != nil, noun, plural, each.Life)
	cumulativeUpkeepMu.Lock()
	if prev, ok := cumulativeUpkeepPrints[key]; ok {
		if prev != fp {
			panic("effects: cumulative upkeep label " + label + " is used for two different payments")
		}
	}
	cumulativeUpkeepPrints[key] = fp
	cumulativeUpkeepMu.Unlock()
	return CardTail(key, func(ctx *Context, _ game.TailOutcome) error {
		source := ctx.Item.SourceCardID
		age := CounterCountOn(ctx.Game, source, game.CounterAge)
		if age <= 0 {
			return nil
		}
		owed := each.times(age, noun, plural)
		cost, action := owed.Prompt()
		prompt := UpkeepPayUnless{
			Chooser:  ctx.Controller(),
			Cost:     cost,
			Action:   action,
			Question: label,
			// #6189: "Pay {B} and 1 life" is one payment, both halves
			// multiplied by the age counters.
			LifeCost: owed.Life,
			// #6189, CR 106.6: mana restricted to cumulative upkeep
			// costs (Snowfall, Adarkar Unicorn) may pay this one.
			SpendPurpose: game.SpendPurposeCumulativeUpkeep,
		}
		if action != nil && action.Kind == game.PayActionCountersOnSource {
			// #6189: Aboroth's counters go on the asking permanent,
			// read as the trigger resolves.
			a := *action
			a.OnSource = source
			prompt.Action = &a
		}
		if owed.Flips > 0 {
			// The flips are the payment, queued once it is made
			// (cumulativeUpkeepFlipCoins).
			prompt.Else = CumulativeUpkeepFlipCoins
		} else {
			// #4264: keyed, so a table waiting on the payer is a
			// restore point. #6188: each answer announces itself.
			prompt.Else = CumulativeUpkeepPaidOrSacrificed
		}
		return prompt.Apply(ctx)
	})
}

// cumulativeUpkeepFlipCoins is the two answers of "Cumulative upkeep—Flip
// a coin" (#4063, Karplusan Minotaur), keyed (#4264): saying yes costs
// nothing to say, and the flips are the payment, queued once it is made,
// under one call for the age counters' worth (CR 705.2); a decline
// sacrifices the permanent. A coin per age counter is the Minotaur's
// payment; the coins and the words are worked out from the counters when
// the answer arrives, which is what the prompt was queued with, because the
// upkeep holds the table until it is answered. The question is the asking
// trigger's label.
var CumulativeUpkeepFlipCoins = PayUnlessBranches("pay-unless/cumulative-upkeep-flip-coins",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		age := CounterCountOn(ctx.Game, r.Source, game.CounterAge)
		ctx.Game.AnnounceCumulativeUpkeepPaidForEffect(r.Source, r.Chooser, age, nil)
		owed := FlipCoinsPayment(1).times(age, "", "")
		ctx.Game.FlipCoinForEffect(game.CoinFlipSpec{
			Flipper:  ctx.Controller(),
			Source:   r.Source,
			Question: ctx.Item.Label + ": " + strings.ToLower(owed.Words[:1]) + owed.Words[1:],
			Coins:    owed.Flips,
		})
		return nil
	},
	func(ctx *Context, r game.PayUnlessAnswer) error {
		ctx.Game.AnnounceCumulativeUpkeepNotPaidForEffect(r.Source, r.Chooser, CounterCountOn(ctx.Game, r.Source, game.CounterAge))
		return SacrificePermanent{Target: r.Source}.Apply(ctx)
	})

// CumulativeUpkeepPaidOrSacrificed is the two answers of every other
// cumulative upkeep (#6188), keyed: a payment announces that the
// permanent's cumulative upkeep was paid, with the age counters it was
// paid for and the mana it spent (Balduvian Fallen, Hibernation's End);
// a decline announces that it was not paid (Heart of Bogardan, Thought
// Lash) and then sacrifices the permanent, as UpkeepSacrificeSource does
// (CR 702.24a: "If you don't, sacrifice it"). The announcement comes
// first, so a "when a player doesn't pay" trigger sees its source still
// on the battlefield.
var CumulativeUpkeepPaidOrSacrificed = PayUnlessBranches("pay-unless/cumulative-upkeep-paid-or-sacrificed",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		ctx.Game.AnnounceCumulativeUpkeepPaidForEffect(r.Source, r.Chooser, CounterCountOn(ctx.Game, r.Source, game.CounterAge), r.ManaSpent)
		return nil
	},
	func(ctx *Context, r game.PayUnlessAnswer) error {
		ctx.Game.AnnounceCumulativeUpkeepNotPaidForEffect(r.Source, r.Chooser, CounterCountOn(ctx.Game, r.Source, game.CounterAge))
		return SacrificePermanent{Target: r.Source}.Apply(ctx)
	})

// WhenCumulativeUpkeepIsPaid is "Whenever this permanent's cumulative
// upkeep is paid" (Balduvian Fallen; "Whenever you pay this
// enchantment's cumulative upkeep", Hibernation's End, reads the same:
// only its controller is asked). The trigger's event carries the age
// counters (Amount) and the mana spent (game.SpentSymbolsOf).
func WhenCumulativeUpkeepIsPaid(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventCumulativeUpkeepPaid, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.CardID == source.InstanceID
	}, label, effect)
}

// WhenCumulativeUpkeepIsNotPaid is "When a player doesn't pay this
// permanent's cumulative upkeep" (Heart of Bogardan, Thought Lash). It
// triggers before the sacrifice, so the trigger's event names the player
// (Actor) and the age counters (Amount) the source had; the effect reads
// the source by last-known information once it has gone (CR 608.2h).
func WhenCumulativeUpkeepIsNotPaid(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventCumulativeUpkeepNotPaid, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.CardID == source.InstanceID
	}, label, effect)
}

// CumulativeUpkeepGrant is the ADR 0093 bundle for a QUOTED cumulative
// upkeep that another effect gives a permanent (#3869): Mana Chains'
// "Enchanted creature has 'Cumulative upkeep {1}.'", Balduvian Shaman's
// "That enchantment gains 'Cumulative upkeep {1}.'". `key` is the
// catalog-wide bundle key and `cost` the quoted mana cost, charged once
// per age counter.
//
// Nothing about the trigger changes when it is granted. A granted
// trigger's source is the HOST (ADR 0093 Decision 4), so the age
// counter goes on the host, the host's controller is asked, and a
// decline sacrifices the host. A permanent with several instances (its
// own and a granted one, or two grants) triggers once per instance, and
// each instance counts every age counter on the permanent as it
// resolves (CR 702.24b), which is what reading the counters at
// resolution already does.
func CumulativeUpkeepGrant(key, cost string) AbilityGrant {
	return CumulativeUpkeepGrantPaying(key, UpkeepPayment{Mana: cost}, "Cumulative upkeep "+cost)
}

// CumulativeUpkeepGrantPaying is CumulativeUpkeepGrant for a payment
// that is not mana. Decomposition's "Cumulative upkeep—Pay 1 life." is
//
//	CumulativeUpkeepGrantPaying(key, LifePayment(1), "Cumulative upkeep—Pay 1 life")
//
// `text` is the quoted ability as printed, without its closing period;
// it is also the trigger's stack label.
func CumulativeUpkeepGrantPaying(key string, each UpkeepPayment, text string) AbilityGrant {
	return AbilityGrant{
		Key:       key,
		Triggered: []game.TriggeredAbility{CumulativeUpkeepPaying(text, each, "", "")},
		Text:      text + ".",
	}
}

// DoesNotHaveCumulativeUpkeep is the target clause "that doesn't have
// cumulative upkeep" (Balduvian Shaman, #3869): no instance of CR
// 702.24 on the object, printed or granted, as the layers leave it.
func DoesNotHaveCumulativeUpkeep() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return !game.HasCumulativeUpkeep(c) }
}

// counterCountOn reads one counter kind off a card in any zone.
func CounterCountOn(g *game.Game, id uuid.UUID, kind string) int {
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return 0
	}
	return c.Counters[kind]
}
