package effects

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// echo.go — CR 702.30, ADR 0108 §5 (#1888).
//
//	702.30a Echo is a triggered ability. "Echo [cost]" means "At the
//	        beginning of your upkeep, if this permanent came under your
//	        control since the beginning of your last upkeep, sacrifice it
//	        unless you pay [cost]."
//
// One trigger built out of what exists: an AtYourUpkeep-shaped row, the
// engine's one fact for "came under your control since the beginning of
// your last upkeep" (game.CameUnderControlSinceLastUpkeepForEffect,
// game/echo.go), and the upkeep pay-unless prompt, which holds the
// table in the step until it is answered (#997).
//
//   - The "if" is an intervening if (CR 603.4): AppliesTo checks it as
//     the upkeep begins, and the effect checks it again as the trigger
//     resolves. A permanent that left (or left and came back, CR 400.7)
//     or changed controller in response is not charged.
//   - "Sacrifice it unless you pay" is CR 118.12a: the controller
//     chooses on resolution, and declining (or a "yes" they cannot
//     fund) sacrifices it.
//   - Paying emits EventEchoPaid, which Shah of Naar Isle's "When this
//     creature's echo cost is paid" watches.
//   - The cost is read on resolution, so Volcano Hellion's "echo {X},
//     where X is your life total" charges the life total the controller
//     has then (its ruling).
//
// Not a canonical keyword token, for cumulative upkeep's reason: echo
// carries a cost, and a bare token has nowhere to put it. The trigger
// carries game.KeywordEcho in TriggeredAbility.Keyword, which is how the
// table's "Echo due" marker and the coverage probe find it.

// UpkeepPayment is what an upkeep pay-unless charges: mana, or a payment
// that is not mana (ADR 0108 §5). Exactly one of Mana and Action is set.
type UpkeepPayment struct {
	// Mana is a mana cost ("{1}{G}").
	Mana string
	// Action is "discard N cards" or "sacrifice N permanents of a type".
	Action *game.PayAction
	// Words is how the prompt names an Action ("Discard a card",
	// "Sacrifice two lands"). Unused for Mana.
	Words string
	// Flips is the number of coins a "flip a coin" payment flips once it
	// is paid (FlipCoinsPayment, #4063). Zero for every other payment.
	Flips int
	// Life is life paid WITH Mana as one payment (#6189): Infernal
	// Darkness' "Cumulative upkeep—Pay {B} and 1 life". Zero for every
	// other payment.
	Life int
	// Noun and Plural name a card-pick payment's permanents in the
	// prompt when the payment carries them itself (#6189: the payments
	// whose words `times` rebuilds). Empty for every other payment.
	Noun, Plural string
}

// prompt is the payment's Cost string and Action for UpkeepPayUnless.
func (p UpkeepPayment) Prompt() (string, *game.PayAction) {
	if p.Action != nil {
		return p.Words, p.Action
	}
	return p.Mana, nil
}

// DiscardPayment is "Discard N cards" as a payment.
func DiscardPayment(n int) UpkeepPayment {
	words := "Discard a card"
	if n != 1 {
		words = "Discard " + NumberWord(n) + " cards"
	}
	return UpkeepPayment{Action: &game.PayAction{Kind: game.PayActionDiscard, Count: n}, Words: words}
}

// FlipCoinsPayment is "Flip a coin" as a payment (#4063, Karplusan
// Minotaur's "Cumulative upkeep—Flip a coin"): saying yes costs nothing to
// pay and then flips n coins under one call (CR 705.2), each a won or lost
// flip that the controller's flip triggers see. The flipping is the cost,
// so once the player has said yes none of it can be stopped (the 2006-07-15
// ruling), and saying no is the only way out.
func FlipCoinsPayment(n int) UpkeepPayment {
	words := "Flip a coin"
	if n != 1 {
		words = "Flip " + NumberWord(n) + " coins"
	}
	return UpkeepPayment{Action: &game.PayAction{Kind: game.PayActionNothing}, Words: words, Flips: n}
}

// SacrificePayment is "Sacrifice N <noun>" as a payment: `noun` and
// `plural` are the printed words ("land", "lands"), `of` the permanents
// that may pay.
func SacrificePayment(n int, noun, plural string, of game.PermanentQuery) UpkeepPayment {
	words := "Sacrifice " + articleFor(noun) + " " + noun
	if n != 1 {
		words = "Sacrifice " + NumberWord(n) + " " + plural
	}
	return UpkeepPayment{Action: &game.PayAction{Kind: game.PayActionSacrifice, Count: n, Of: of}, Words: words}
}

// TapPayment is "Tap N untapped <noun> you control" as a payment (#1997,
// Koskun Falls): `noun` and `plural` are the printed words ("creature",
// "creatures"), `of` the permanents that may pay. Only untapped ones can
// (CR 701.26a), which the engine checks.
func TapPayment(n int, noun, plural string, of game.PermanentQuery) UpkeepPayment {
	words := "Tap an untapped " + noun + " you control"
	if n != 1 {
		words = "Tap " + NumberWord(n) + " untapped " + plural + " you control"
	}
	return UpkeepPayment{Action: &game.PayAction{Kind: game.PayActionTap, Count: n, Of: of}, Words: words}
}

// times is the payment made `n` times over, all at once: a cumulative
// upkeep's cost for each age counter (CR 702.24a). A mana cost repeats
// its symbols; a discard, sacrifice or life payment (LifePayment,
// any_player_pays.go — Decomposition's granted "Cumulative upkeep—Pay 1
// life", #3869) multiplies its count.
func (p UpkeepPayment) times(n int, noun, plural string) UpkeepPayment {
	if p.Flips > 0 {
		return FlipCoinsPayment(p.Flips * n)
	}
	if p.Action == nil {
		// #6189: a mana cost repeats its symbols — a hybrid one
		// ("{W/U}") repeats as a hybrid, which is CR 702.24a's "each
		// choice is made separately for each age counter" — and life
		// paid beside it multiplies.
		return UpkeepPayment{Mana: strings.Repeat(p.Mana, n), Life: p.Life * n}
	}
	count := p.Action.Count * n
	switch p.Action.Kind {
	case game.PayActionDiscard:
		return DiscardPayment(count)
	case game.PayActionLife:
		return LifePayment(count)
	case game.PayActionCounterOnOpponentCreature:
		// #6189, CR 702.24a: one choice per age counter, so one
		// creature may be named more than once.
		return CounterOnOpponentCreaturePayment(count, p.Action.CounterKind, p.Noun, p.Plural, p.Action.Of)
	case game.PayActionCountersOnSource:
		return CountersOnThisPayment(count, p.Action.CounterKind, p.Action.OnSource)
	case game.PayActionOpponentGainsLife:
		return OpponentGainsLifePayment(count, p.Action.Amount)
	case game.PayActionOpponentCreatesToken:
		return OpponentCreatesTokenPayment(count, p.Action.TokenKey, p.Noun)
	case game.PayActionGainControlOfLand:
		return GainControlOfLandPayment(count, p.Noun, p.Plural, p.Action.Of)
	case game.PayActionDraw:
		return DrawPayment(count)
	case game.PayActionExileLibraryTop:
		return ExileLibraryTopPayment(count)
	case game.PayActionLandDrop:
		return LandDropPayment(count)
	case game.PayActionGraveyardToLibraryBottom:
		// #6121: the group stays the printed one; only the total grows.
		return GraveyardToLibraryBottomPayment(count, p.Action.GroupSize)
	}
	return SacrificePayment(count, noun, plural, p.Action.Of)
}

// articleFor is "a" or "an" before a noun.
func articleFor(noun string) string {
	if noun != "" {
		switch noun[0] {
		case 'a', 'e', 'i', 'o', 'u':
			return "an"
		}
	}
	return "a"
}

// Echo is "Echo [cost]" for a mana cost on the card `name`:
// Echo("Acridian", "{1}{G}").
func Echo(name, cost string) game.TriggeredAbility {
	t := EchoPaying(name+" — echo "+cost, func(*Context) UpkeepPayment { return UpkeepPayment{Mana: cost} })
	// #9493: a fixed mana cost is one the trigger-order check can read.
	t.Effect = Do(EchoStep{Label: t.Key, Mana: cost})
	return t
}

// EchoStep is a fixed-mana echo's resolution as a Do step (#9493): pay
// Mana, or sacrifice the source.
//
// Its footprint is #9282's "sacrifice it unless you pay" shape: the
// payment (game.FootprintMayPayMana), the sacrifice for a decline
// (game.FootprintSacrificeSource, which reads the source, as the
// intervening "if" over its control history does: only a step that
// writes the source can change who has controlled it), and the
// announcement a payment makes (game.FootprintAnnounceEchoPaid). Thick-
// Skinned Goblin's {0} spends less than the printed cost, never more.
type EchoStep struct {
	Label string
	Mana  string
}

func (s EchoStep) Apply(ctx *Context) error {
	return echoResolve(ctx.Game, ctx.Item, s.Label, func(*Context) UpkeepPayment { return UpkeepPayment{Mana: s.Mana} })
}

func (s EchoStep) footprints() ([]game.FootprintStep, bool) {
	if s.Mana == "" {
		return nil, false
	}
	return []game.FootprintStep{
		{Kind: game.FootprintMayPayMana, ManaCost: s.Mana},
		{Kind: game.FootprintSacrificeSource},
		{Kind: game.FootprintAnnounceEchoPaid},
	}, true
}

// EchoPayment is "Echo—<payment>" for a fixed payment that is not mana:
// EchoPayment("Deepcavern Imp", DiscardPayment(1)) is "Echo—Discard a
// card".
func EchoPayment(name string, p UpkeepPayment) game.TriggeredAbility {
	return EchoPaying(name+" — echo: "+strings.ToLower(p.Words[:1])+p.Words[1:],
		func(*Context) UpkeepPayment { return p })
}

// EchoX is "echo {X}, where X is <where>", the amount read as the
// trigger resolves: Volcano Hellion's "where X is your life total". A
// negative amount is zero (CR 107.1b).
func EchoX(name, where string, amount func(ctx *Context) int) game.TriggeredAbility {
	return EchoPaying(name+" — echo {X}, where X is "+where, func(ctx *Context) UpkeepPayment {
		x := amount(ctx)
		if x < 0 {
			x = 0
		}
		return UpkeepPayment{Mana: "{" + strconv.Itoa(x) + "}"}
	})
}

// EchoPaying is the one echo trigger, with its payment computed as it
// resolves. `label` is the stack label.
func EchoPaying(label string, price func(ctx *Context) UpkeepPayment) game.TriggeredAbility {
	return game.TriggeredAbility{
		Keyword: game.KeywordEcho,
		Watches: []game.EventKind{game.EventBeginUpkeep},
		Key:     label,
		// CR 603.4, as the upkeep begins: your upkeep, and this
		// permanent came under your control since the beginning of
		// your last one.
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			return ev.Actor == source.Controller &&
				g.CameUnderControlSinceLastUpkeepForEffect(source.InstanceID, source.Controller)
		},
		Effect: func(g *game.Game, item *game.StackItem) error {
			return echoResolve(g, item, label, price)
		},
	}
}

// echoResolve is every echo trigger's resolution.
func echoResolve(g *game.Game, item *game.StackItem, label string, price func(ctx *Context) UpkeepPayment) error {
	source := item.SourceCardID
	// CR 603.4, again on resolution: the same object, still
	// yours, still charged. One that left, came back as a new
	// object (CR 400.7) or changed hands is not.
	if SourceIsNewObject(g, item) || !g.CameUnderControlSinceLastUpkeepForEffect(source, item.Controller) {
		return nil
	}
	ctx := NewContext(g, item)
	payment := price(ctx)
	if EchoCostWaived(g, item.Controller) {
		// Thick-Skinned Goblin (#5596): "You may pay {0} rather than pay the echo cost".
		payment = UpkeepPayment{Mana: "{0}"}
	}
	cost, action := payment.Prompt()
	return UpkeepPayUnless{
		Chooser:  item.Controller,
		Cost:     cost,
		Action:   action,
		Question: label + ": pay it, or sacrifice it?",
		Else:     EchoPaidOrSacrificed,
	}.Apply(ctx)
}

// WhenEchoIsPaid is "When this creature's echo cost is paid" (Shah of
// Naar Isle).
func WhenEchoIsPaid(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventEchoPaid, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.CardID == source.InstanceID
	}, label, effect)
}

// echoPaidOrSacrificed is echo's two answers, keyed (#4264): a payment
// announces that the echo cost was paid, and a decline sacrifices the
// permanent unless it is a new object by then (CR 400.7). The asking item
// carries the permanent's object (SourceObject, with its epoch), so a
// table waiting on the payer is a restore point and a permanent that left
// and came back is not sacrificed in its old self's place.
var EchoPaidOrSacrificed = PayUnlessBranches("pay-unless/echo-sacrifice-or-announce",
	func(ctx *Context, _ game.PayUnlessAnswer) error {
		ctx.Game.AnnounceEchoPaidForEffect(ctx.Source(), ctx.Controller())
		return nil
	},
	func(ctx *Context, _ game.PayUnlessAnswer) error {
		if SourceIsNewObject(ctx.Game, ctx.Item) {
			return nil
		}
		return SacrificeThisIfStillOnBattlefield(ctx.Game, ctx.Item)
	})
