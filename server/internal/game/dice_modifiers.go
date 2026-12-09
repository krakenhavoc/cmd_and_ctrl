package game

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/google/uuid"
)

// dice_modifiers.go — the window between a die being rolled and its result
// being final, in which a permanent's printed modifier may reroll the die or
// change its result (#6479 S8-04, CR 706.2, 706.2a, 706.2b).
//
// CR 706.2: "After considering all applicable modifiers, the final number is
// the result of the die roll." CR 706.2a: "Modifiers may be optional and/or
// have associated costs." CR 706.2b: rerolls are considered first, then
// increases and decreases by a specified amount.
//
// # The cards
//
// Monitor Monitor ("Once each turn, you may pay {1} to reroll one or more
// dice you rolled"), Clam-I-Am ("If you roll a 3 on a six-sided die, you may
// reroll that die"), Wall of Fortune ("You may tap an untapped Wall you
// control to have any player reroll a die that player rolled"), Snickering
// Squirrel ("You may tap this creature to increase the result of a die any
// player rolled by 1"), Night Shift of the Living Dead ("After you roll a
// die, you may pay 1 life. If you do, increase or decrease the result by 1.
// Do this only once each turn.") and Xenosquirrels ("After you roll a die,
// you may remove a +1/+1 counter from this creature. If you do, increase or
// decrease the result by 1.").
//
// # The shape
//
// A modifier is DATA on the card's definition (DiceModifier, read off the
// battlefield through CatalogDiceModifiers keyed by CatalogAbilityKey, as
// CoinFlipRules are), so it ends with the permanent or its abilities and
// adds no route from Game to a func. The window is a step of the one dice
// door (dice_roll.go): after the dice are rolled and every chosen ignore has
// been answered, and before the card's own "ignore the lowest" and the
// announcement. It runs in two stages (CR 706.2b): rerolls, then increases
// and decreases. In each stage every player with a usable modifier is asked
// in turn, starting with the roller and going on in seat order, with one
// keyed option pick ("dice/modify") whose first option passes. A use resets
// the round, so a player who passed is asked again once a die has changed
// (a reroll can show Clam-I-Am's 3 again). The stage ends when every player
// with a usable modifier has passed since the last change.
//
// A modifier's cost is part of the option: mana as ChoiceOption.ManaCost
// (paid by the option pick, pool first then the auto-tapper, which is the
// CR 706.2a chance to activate mana abilities), life as LifeCost and paid by
// the answer, and a tap or a counter removal paid by the answer. A modifier
// that rerolls "one or more dice" for one payment (Monitor Monitor) asks a
// follow-up question ("dice/modify-more") for the other dice before they are
// rerolled together.
//
// Each use is announced as EventDieModified, naming the modifier permanent
// with its object epoch; "once each turn" reads the turn's log for one by
// the same object. A rerolled die's earlier result was never a result of the
// roll: only the final results are announced as EventRollDie, so "whenever
// you roll a 6" sees the 6 a reroll or an increase made, and never the
// result a reroll replaced. An increase or decrease is a modifier, not the
// natural result (CR 706.2): the die is announced with its natural result and
// the instruction's modifier plus the window's change beside it
// (EventRollDie.Modifier), and the roll's tail is told the change per die
// (TailOutcome.RollAdjust). The planar die has no numerical result (CR
// 706.7): it may be rerolled by a modifier that reads no number, and nothing
// increases or decreases it.

// EventDieModified is one use of a DiceModifier during a roll: Actor is the
// modifier's controller, CardID and CauseSource the permanent (with its
// object epoch), Target the player who rolled, Source the roll's source,
// Label the modifier's label, Sides the die's kind, Amount the die's new
// result and Modifier the change (0 for a reroll). Public; the roll's own
// LogRoll line is the fact the log shows.
const EventDieModified EventKind = "die_modified"

// DiceModifier is one printed "you may ... to reroll / increase / decrease a
// die" over the dice rolled while its permanent is on the battlefield.
type DiceModifier struct {
	// Label names the modifier on the prompt and in the log ("Monitor
	// Monitor"). Required.
	Label string
	// Reroll rerolls the die (CR 706.2b's first kind); otherwise the
	// modifier changes the result by Amount (the second kind).
	Reroll bool
	// Amount is the increase, at least 1, for a modifier that is not a
	// reroll. OrDecrease also offers the decrease by the same amount
	// ("increase or decrease the result by 1").
	Amount     int
	OrDecrease bool
	// AnyPlayer reaches a die any player rolled; otherwise only the dice
	// the modifier's controller rolled.
	AnyPlayer bool
	// Sides limits the modifier to one kind of die (Clam-I-Am's six-sided
	// die); 0 is any. Result limits it to a die showing that result (its
	// 3); 0 is any. A modifier with either reads a number, so it never
	// reaches the planar die (CR 706.7).
	Sides, Result int
	// Several is "reroll one or more dice" for one payment.
	Several bool
	// OncePerTurn is "do this only once each turn" (or "once each turn").
	OncePerTurn bool

	// The cost (CR 706.2a), every part paid together:
	// Mana is a mana cost ("{1}"), with no {X}.
	Mana string
	// Life is life paid (CR 119.4).
	Life int
	// TapSelf is "tap this creature" (not the {T} symbol, so summoning
	// sickness does not matter, CR 302.6): the permanent must be untapped.
	TapSelf bool
	// TapSubtype is "tap an untapped <subtype> you control" (Wall of
	// Fortune's Wall): one option per such permanent.
	TapSubtype string
	// RemoveCounter is "remove a <kind> counter from this creature".
	RemoveCounter string
	// TapSymbol is the {T} symbol (S10-07, Pippa, Duchess of Dice and
	// Goblin Bookie): the permanent must be untapped and, if it is a
	// creature, not summoning-sick (CR 302.6); it is tapped as the
	// modifier is used.
	TapSymbol bool
	// ReflipCoin is "reflip any coin" (S10-07, Goblin Bookie): the
	// modifier is offered in a coin flip's reflip window
	// (coin_flip_door.go), one option per coin, and never in a dice
	// roll's. Its cost is read as a dice modifier's.
	ReflipCoin bool
	// Activated marks a modifier that is an activated ability "Activate
	// only any time it makes sense" (S10-07, the Q27 reading: it is used
	// in this window): it is refused whenever an activation of the
	// permanent's abilities would be (CR 602.5, ActivationGateLocked,
	// Arrest and its kin).
	Activated bool

	// UseStored is "you may uninstall a result from this creature to use
	// it for a die you rolled" (Socketed Sprocketer, S9-03,
	// dice_stored.go): one of the permanent's stored results is removed
	// and becomes the die's natural result. Considered with the rerolls
	// (CR 706.2b's first kind: it replaces what the die shows, it does
	// not add to it). The cost is the stored result itself.
	UseStored bool

	// Exchange is "if you would roll one or more <Sides>-sided dice,
	// instead roll them and you may exchange one result with this
	// creature's base power or base toughness" (Vedalken Squirrel-Whacker,
	// S9-03, dice_exchange.go): a replacement of its controller's roll, so
	// it is answered once per roll and permanent, before the modify window
	// (CR 614.1a, 706.2b), and it is never offered as a modifier.
	Exchange bool
}

// CatalogDiceModifiers returns the dice modifiers a permanent with the
// catalog key carries, or nil. Set from CardDef at boot like every other
// per-slot hook.
var CatalogDiceModifiers func(key string) []DiceModifier

// The window's keyed prompts. On-disk identities: never renamed, never
// reused.
const (
	diceModifyKey     = "dice/modify"
	diceModifyMoreKey = "dice/modify-more"
)

var (
	diceModifyThen     OptionPickThen
	diceModifyMoreThen OptionPickThen
)

func init() {
	diceModifyThen = RegisterOptionPickThen(diceModifyKey, diceModifyAnswered)
	diceModifyMoreThen = RegisterOptionPickThen(diceModifyMoreKey, diceModifyMoreAnswered)
}

// The window's stages (diceRollPause.Stage). The zero value is a roll whose
// window has not opened.
const (
	diceStageReroll = 1
	diceStageAdjust = 2
	diceStageDone   = 3
)

// diceSeveral is a "reroll one or more dice" already paid for: the modifier
// permanent and slot, and the dice chosen so far (indices into Rolls).
type diceSeveral struct {
	Card uuid.UUID `json:"card"`
	Slot int       `json:"slot"`
	Dice []int     `json:"dice"`
}

// diceOffer is one way a player may use a modifier on one die now.
type diceOffer struct {
	card  uuid.UUID
	slot  int
	die   int
	delta int
	tap   uuid.UUID
	m     DiceModifier
}

// diceValue is die i's result as the window reads it: the natural result,
// the instruction's modifier and the window's changes so far.
func (p *diceRollPause) diceValue(i int) int {
	v := p.Rolls[i] + p.Roll.Modifier
	if i < len(p.Adjust) {
		v += p.Adjust[i]
	}
	return v
}

// modifyDiceLocked runs the window: it asks the next player who has a usable
// modifier, or finishes the roll when nobody has one left.
//
// Caller must hold g.mu (write).
func (g *Game) modifyDiceLocked(p diceRollPause) error {
	// A settled roll (DiceRoll.Settle: an entry that cannot pause, a mana
	// ability, CR 605.3a) asks nobody, so no optional modifier is used.
	if CatalogDiceModifiers == nil || len(p.Rolls) == 0 || p.Roll.Settle {
		return g.finishDiceRollPauseLocked(p)
	}
	if p.Stage == 0 {
		// S9-03: an exchange replaces the roll itself, so it is answered
		// before any modifier is considered.
		if offers := g.diceExchangeOffersLocked(&p); len(offers) > 0 {
			return g.askDiceExchangeLocked(p, offers)
		}
		p.Stage = diceStageReroll
	}
	if p.Several != nil {
		return g.askDiceModifyMoreLocked(p)
	}
	for p.Stage < diceStageDone {
		for _, id := range g.diceAskOrderLocked(p.Roll.Player) {
			if slices.Contains(p.Passed, id) {
				continue
			}
			if offers := g.diceOffersLocked(&p, id); len(offers) > 0 {
				return g.askDiceModifyLocked(p, id, offers)
			}
		}
		p.Stage++
		p.Passed = nil
	}
	return g.finishDiceRollPauseLocked(p)
}

// finishDiceRollPauseLocked is finishDiceRollLocked with the window's
// per-die changes.
func (g *Game) finishDiceRollPauseLocked(p diceRollPause) error {
	return g.finishDiceRollFlippedLocked(p.Roll, p.Rolls, p.Adjust, p.Flipped)
}

// diceAskOrderLocked is the players asked in the window: the roller first,
// then every other player in seat order after them, each still in the game.
func (g *Game) diceAskOrderLocked(roller uuid.UUID) []uuid.UUID {
	n := len(g.Seats)
	start := 0
	for i, s := range g.Seats {
		if s != nil && s.ID == roller {
			start = i
			break
		}
	}
	out := make([]uuid.UUID, 0, n)
	for k := 0; k < n; k++ {
		s := g.Seats[(start+k)%n]
		if s != nil && g.playerInGameLocked(s.ID) {
			out = append(out, s.ID)
		}
	}
	return out
}

// diceModifierUsedThisTurnLocked reports whether the modifier object (with
// its epoch) has been used this turn under that label.
func (g *Game) diceModifierUsedThisTurnLocked(ref ObjectRef, label string) bool {
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == EventDieModified && ev.CauseSource != nil && *ev.CauseSource == ref && ev.Label == label {
			return true
		}
	}
	return false
}

// diceOffersLocked lists every use `player` may make of a modifier now, in
// battlefield order, then slot, then die, then option.
//
// Caller must hold g.mu.
func (g *Game) diceOffersLocked(p *diceRollPause, player uuid.UUID) []diceOffer {
	if CatalogDiceModifiers == nil || g.Battlefield == nil {
		return nil
	}
	pl := g.playerByIDLocked(player)
	if pl == nil {
		return nil
	}
	var out []diceOffer
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		if src.Controller != player {
			continue
		}
		key := catalogAbilityKeyOf(src)
		if key == "" {
			continue
		}
		for slot, m := range CatalogDiceModifiers(key) {
			if m.Exchange || m.ReflipCoin {
				continue
			}
			if (m.Reroll || m.UseStored) != (p.Stage == diceStageReroll) {
				continue
			}
			if !m.AnyPlayer && p.Roll.Player != player {
				continue
			}
			if m.OncePerTurn && g.diceModifierUsedThisTurnLocked(ObjectRef{ID: src.InstanceID, Epoch: src.ObjectEpoch}, m.Label) {
				continue
			}
			if !g.diceModifierCostPayableLocked(pl, src, m) {
				continue
			}
			taps := []uuid.UUID{uuid.Nil}
			if m.TapSubtype != "" {
				taps = g.untappedSubtypeLocked(player, m.TapSubtype)
			}
			var deltas []int
			switch {
			case m.UseStored:
				// S9-03: one option per different stored result; the
				// number carried is the result used.
				deltas = distinctStoredDice(src.StoredDice)
			case m.Reroll:
				deltas = []int{0}
			default:
				if m.Amount <= 0 {
					continue
				}
				deltas = []int{m.Amount}
				if m.OrDecrease {
					deltas = append(deltas, -m.Amount)
				}
			}
			for die := range p.Rolls {
				if p.flipped(die) {
					// S10-07: a coin flip, not a die.
					continue
				}
				if p.Roll.Planar && (!m.Reroll || m.UseStored || m.Sides != 0 || m.Result != 0) {
					continue
				}
				if m.Sides != 0 && p.Roll.Sides != m.Sides {
					continue
				}
				if m.Result != 0 && p.diceValue(die) != m.Result {
					continue
				}
				for _, tap := range taps {
					for _, d := range deltas {
						out = append(out, diceOffer{card: src.InstanceID, slot: slot, die: die, delta: d, tap: tap, m: m})
					}
				}
			}
		}
	}
	return out
}

// diceModifierCostPayableLocked reports CR 118.3 for a modifier's cost.
func (g *Game) diceModifierCostPayableLocked(pl *Player, src *Card, m DiceModifier) bool {
	if m.Mana != "" {
		cost, err := ParseCost(m.Mana)
		if err != nil || cost.XSlots > 0 || !g.canPayCostLocked(pl, cost, src.InstanceID) {
			return false
		}
	}
	if m.Life > 0 && !g.CanPayLifeLocked(pl, m.Life) {
		return false
	}
	if m.TapSelf && !g.tappableLocked(src) {
		return false
	}
	if m.TapSymbol && (!g.tappableLocked(src) || g.ActivationSummoningSickLocked(src, pl.ID)) {
		return false
	}
	if m.Activated && (!CanActivateAbilities(src) || g.ActivationGateLocked(pl.ID, *src, ZoneBattlefield, ActivationAbility{Label: m.Label}) != nil) {
		return false
	}
	if m.TapSubtype != "" && len(g.untappedSubtypeLocked(pl.ID, m.TapSubtype)) == 0 {
		return false
	}
	if m.RemoveCounter != "" && src.Counters[m.RemoveCounter] < 1 {
		return false
	}
	if m.UseStored && len(src.StoredDice) == 0 {
		return false
	}
	return true
}

// untappedSubtypeLocked lists the untapped permanents `player` controls with
// `subtype` (effective subtypes, so a changeling counts).
func (g *Game) untappedSubtypeLocked(player uuid.UUID, subtype string) []uuid.UUID {
	var out []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == player && g.tappableLocked(c) && hasSubtype(c, subtype) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// diceShown is die i as a prompt shows it.
func (g *Game) diceShown(p *diceRollPause, i int) string {
	if p.Roll.Planar {
		return planarFaceOf(p.Rolls[i])
	}
	return strconv.Itoa(p.diceValue(i))
}

// askDiceModifyLocked asks `player` whether to use one of `offers`.
// Every option past the first is affordable (diceOffersLocked checked the
// cost through the payer the option pick uses), so the index the answer
// carries is the offer's index plus one.
func (g *Game) askDiceModifyLocked(p diceRollPause, player uuid.UUID, offers []diceOffer) error {
	options := make([]ChoiceOption, 0, len(offers))
	options = append(options, ChoiceOption{Label: "Don't change the dice"})
	carry := make([]uuid.UUID, 0, len(offers))
	nums := make([]int, 0, len(offers))
	roller := g.playerNameLocked(p.Roll.Player)
	for _, o := range offers {
		var what string
		switch {
		case o.m.UseStored:
			what = fmt.Sprintf("use the stored %d for %s's %s (die %d)", o.delta, roller, g.diceShown(&p, o.die), o.die+1)
		case o.delta == 0:
			what = fmt.Sprintf("reroll %s's %s (die %d)", roller, g.diceShown(&p, o.die), o.die+1)
		case o.delta > 0:
			what = fmt.Sprintf("increase %s's %s (die %d) to %d", roller, g.diceShown(&p, o.die), o.die+1, p.diceValue(o.die)+o.delta)
		default:
			what = fmt.Sprintf("decrease %s's %s (die %d) to %d", roller, g.diceShown(&p, o.die), o.die+1, p.diceValue(o.die)+o.delta)
		}
		label := o.m.Label + ": " + what
		cards := []uuid.UUID{o.card}
		if o.tap != uuid.Nil {
			label += " (tap " + g.cardNameLocked(o.tap) + ")"
			if o.tap != o.card {
				cards = append(cards, o.tap)
			}
		}
		if o.m.RemoveCounter != "" {
			label += " (remove a " + o.m.RemoveCounter + " counter)"
		}
		if o.m.TapSelf || o.m.TapSymbol {
			label += " (tap it)"
		}
		options = append(options, ChoiceOption{Label: label, Cards: cards, ManaCost: o.m.Mana, LifeCost: o.m.Life})
		carry = append(carry, o.card, o.tap)
		nums = append(nums, o.slot, o.die, o.delta)
	}
	pause := p
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  player,
		Source:   offers[0].card,
		Question: fmt.Sprintf("%s rolled a %s. You may change the result.", roller, diceKindWord(p.Roll)),
		Options:  options,
		ThenKey:  diceModifyThen,
		Carry:    carry,
		Nums:     nums,
		dice:     &pause,
	})
	return nil
}

// diceKindWord is "d6", or "planar die".
func diceKindWord(r DiceRoll) string {
	if r.Planar {
		return "planar die"
	}
	return "d" + strconv.Itoa(r.Sides)
}

// diceModifyAnswered applies the chosen use, or records the pass, and goes
// on with the window.
func diceModifyAnswered(g *Game, r OptionPicked) error {
	if r.dice == nil {
		return nil
	}
	p := *r.dice
	i := r.Index - 1
	if r.Index <= 0 || 2*i+1 >= len(r.Carry) || 3*i+2 >= len(r.Nums) {
		p.Passed = append(append([]uuid.UUID(nil), p.Passed...), r.Chooser)
		return g.modifyDiceLocked(p)
	}
	card, tap := r.Carry[2*i], r.Carry[2*i+1]
	slot, die, delta := r.Nums[3*i], r.Nums[3*i+1], r.Nums[3*i+2]
	src := g.diceBattlefieldCardLocked(card)
	if src == nil || die < 0 || die >= len(p.Rolls) {
		p.Passed = append(append([]uuid.UUID(nil), p.Passed...), r.Chooser)
		return g.modifyDiceLocked(p)
	}
	mods := CatalogDiceModifiers(catalogAbilityKeyOf(src))
	if slot < 0 || slot >= len(mods) {
		p.Passed = append(append([]uuid.UUID(nil), p.Passed...), r.Chooser)
		return g.modifyDiceLocked(p)
	}
	m := mods[slot]
	ref := ObjectRef{ID: src.InstanceID, Epoch: src.ObjectEpoch}
	if !g.payDiceModifierRestLocked(r.Chooser, src, m, tap) {
		p.Passed = append(append([]uuid.UUID(nil), p.Passed...), r.Chooser)
		return g.modifyDiceLocked(p)
	}
	p.Passed = nil
	if m.Reroll && m.Several {
		p.Several = &diceSeveral{Card: card, Slot: slot, Dice: []int{die}}
		g.emitDieModifiedLocked(&p, r.Chooser, ref, m.Label, die, 0)
		return g.modifyDiceLocked(p)
	}
	if m.UseStored {
		// S9-03: the stored result is uninstalled and is the die's
		// natural result now.
		if !g.uninstallStoredDieLocked(src, delta) {
			p.Passed = append(append([]uuid.UUID(nil), p.Passed...), r.Chooser)
			return g.modifyDiceLocked(p)
		}
		p.setNatural(die, delta)
		g.emitDieModifiedLocked(&p, r.Chooser, ref, m.Label, die, 0)
		return g.modifyDiceLocked(p)
	}
	if m.Reroll {
		p.Rolls = g.rerollDiceLocked(&p, []int{die})
	} else {
		adjust := make([]int, len(p.Rolls))
		copy(adjust, p.Adjust)
		adjust[die] += delta
		p.Adjust = adjust
	}
	g.emitDieModifiedLocked(&p, r.Chooser, ref, m.Label, die, delta)
	return g.modifyDiceLocked(p)
}

// payDiceModifierRestLocked pays the parts of a modifier's cost the option
// pick does not (its mana was paid as the option was chosen): life, a tap, a
// counter. False, with nothing paid, when one can no longer be paid.
func (g *Game) payDiceModifierRestLocked(player uuid.UUID, src *Card, m DiceModifier, tap uuid.UUID) bool {
	pl := g.playerByIDLocked(player)
	if pl == nil || src.Controller != player {
		return false
	}
	if m.Life > 0 && !g.CanPayLifeLocked(pl, m.Life) {
		return false
	}
	if m.TapSelf && !g.tappableLocked(src) {
		return false
	}
	if m.TapSymbol && (!g.tappableLocked(src) || g.ActivationSummoningSickLocked(src, player)) {
		return false
	}
	if m.Activated && (!CanActivateAbilities(src) || g.ActivationGateLocked(player, *src, ZoneBattlefield, ActivationAbility{Label: m.Label}) != nil) {
		return false
	}
	if m.RemoveCounter != "" && src.Counters[m.RemoveCounter] < 1 {
		return false
	}
	if m.TapSubtype != "" {
		t := g.diceBattlefieldCardLocked(tap)
		if !g.tappableLocked(t) || t.Controller != player || !hasSubtype(t, m.TapSubtype) {
			return false
		}
	}
	id := src.InstanceID
	if m.Life > 0 {
		if err := g.PayLifeForEffect(id, player, m.Life); err != nil {
			return false
		}
	}
	if m.TapSelf || m.TapSymbol {
		if err := g.setTapStateLocked(id, true); err != nil {
			return false
		}
	}
	if m.TapSubtype != "" {
		if err := g.setTapStateLocked(tap, true); err != nil {
			return false
		}
	}
	if m.RemoveCounter != "" {
		if err := g.applyCounterLocked(id, m.RemoveCounter, -1); err != nil {
			return false
		}
	}
	return true
}

// diceBattlefieldCardLocked is the battlefield permanent with that ID, or
// nil.
func (g *Game) diceBattlefieldCardLocked(id uuid.UUID) *Card {
	c, ok := g.battlefieldCardLocked(id)
	if !ok {
		return nil
	}
	return c
}

// rerollDiceLocked draws a new result for each of the dice from the roll's
// own stream (the planar die's from its own, ADR 0216 §4) and returns the
// new rolls. Nothing is announced: only the final results are.
func (g *Game) rerollDiceLocked(p *diceRollPause, dice []int) []int {
	kind := rngStreamRoll
	if p.Roll.Planar {
		kind = rngStreamPlanarDie
	}
	rolls := append([]int(nil), p.Rolls...)
	r := g.randForLocked(rngStream{kind: kind, player: p.Roll.Player, source: p.Roll.Source})
	for _, d := range dice {
		if d >= 0 && d < len(rolls) {
			rolls[d] = r.IntN(p.Roll.Sides) + 1
			if d < len(p.Pairs) && p.Pairs[d] {
				// S9-03: a die that is two dice summed is rerolled as
				// what it replaced, two dice and their total.
				rolls[d] += r.IntN(p.Roll.Sides) + 1
			}
		}
	}
	return rolls
}

// emitDieModifiedLocked announces one use of a modifier.
func (g *Game) emitDieModifiedLocked(p *diceRollPause, player uuid.UUID, ref ObjectRef, label string, die, delta int) {
	cause := ref
	g.EmitEvent(Event{
		Kind: EventDieModified, Actor: player, CardID: ref.ID, CauseSource: &cause,
		Target: p.Roll.Player, Source: p.Roll.Source, Label: label, Sides: p.Roll.Sides,
		Amount: p.diceValue(die), Modifier: delta,
	})
}

// askDiceModifyMoreLocked asks the payer of a "reroll one or more dice"
// which other dice to reroll with the one already chosen.
func (g *Game) askDiceModifyMoreLocked(p diceRollPause) error {
	s := p.Several
	src := g.diceBattlefieldCardLocked(s.Card)
	chooser := uuid.Nil
	if src != nil {
		chooser = src.Controller
	}
	var more []int
	if src != nil && g.playerInGameLocked(chooser) {
		mods := CatalogDiceModifiers(catalogAbilityKeyOf(src))
		if s.Slot >= 0 && s.Slot < len(mods) {
			m := mods[s.Slot]
			for die := range p.Rolls {
				if slices.Contains(s.Dice, die) || p.flipped(die) {
					continue
				}
				if m.Sides != 0 && p.Roll.Sides != m.Sides {
					continue
				}
				if m.Result != 0 && (p.Roll.Planar || p.diceValue(die) != m.Result) {
					continue
				}
				more = append(more, die)
			}
		}
	}
	if len(more) == 0 {
		return g.rerollSeveralLocked(p)
	}
	options := []ChoiceOption{{Label: "Reroll the chosen dice now"}}
	nums := make([]int, 0, len(more))
	for _, die := range more {
		options = append(options, ChoiceOption{Label: fmt.Sprintf("Also reroll the %s (die %d)", g.diceShown(&p, die), die+1)})
		nums = append(nums, die)
	}
	pause := p
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  chooser,
		Source:   s.Card,
		Question: "Choose another die to reroll, or reroll the chosen dice now.",
		Options:  options,
		ThenKey:  diceModifyMoreThen,
		Nums:     nums,
		dice:     &pause,
	})
	return nil
}

// diceModifyMoreAnswered adds a die to the reroll, or rerolls them.
func diceModifyMoreAnswered(g *Game, r OptionPicked) error {
	if r.dice == nil {
		return nil
	}
	p := *r.dice
	if p.Several == nil {
		return g.modifyDiceLocked(p)
	}
	if r.Index <= 0 || r.Index-1 >= len(r.Nums) {
		return g.rerollSeveralLocked(p)
	}
	s := *p.Several
	s.Dice = append(append([]int(nil), s.Dice...), r.Nums[r.Index-1])
	p.Several = &s
	return g.modifyDiceLocked(p)
}

// rerollSeveralLocked rerolls the dice a paid "reroll one or more dice"
// chose, together, and goes on with the window.
func (g *Game) rerollSeveralLocked(p diceRollPause) error {
	s := p.Several
	p.Several = nil
	p.Rolls = g.rerollDiceLocked(&p, s.Dice)
	return g.modifyDiceLocked(p)
}
