package legal

import (
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// choiceParams is the resolve_choice wire payload. The dispatcher
// routes on which optional field is present, so each kind below
// fills exactly the field(s) its resolver reads.
type choiceParams struct {
	ChoiceID string   `json:"choice_id"`
	CardIDs  []string `json:"card_ids,omitempty"`
	Color    string   `json:"color,omitempty"`
	Call     string   `json:"call,omitempty"`
	Order    []string `json:"order,omitempty"`
	Apply    *bool    `json:"apply,omitempty"`
	// SearchZones answers an and/or search's zone question (#4519): the
	// zones the searcher searches, asked before any card is shown.
	SearchZones []string `json:"search_zones,omitempty"`
	// Remember rides an agent seat's trigger_order answer that keeps
	// the order for the batch (ADR 0018's eighth amendment, #3016).
	Remember *bool `json:"remember,omitempty"`
	// TapIDs rides a pay_unless "pay" whose cost is a waterbend cost
	// (#1311): the permanents tapped for part of the generic.
	TapIDs []string `json:"tap_ids,omitempty"`
	// PhyrexianLife rides a pay_unless "pay" that spends 2 life on each
	// of that many symbols of the cost (ADR 0131 §2).
	PhyrexianLife int `json:"phyrexian_life,omitempty"`
	// PayOption rides a pay_unless "pay" to an either payment (ADR 0187
	// §5): the index of the branch taken. A pointer, because 0 is the
	// first branch.
	PayOption   *int          `json:"pay_option,omitempty"`
	Assignments []assignParam `json:"assignments,omitempty"`
	TrampleTo   int           `json:"trample_to_player,omitempty"`
	Target      *targetWire   `json:"target,omitempty"`
	Targets     []targetWire  `json:"targets"`
	// Distribution rides a pick_target answer whose clause divides
	// (#1563): game.PickTargetDefaultDistribution, the even split.
	Distribution map[string]int `json:"distribution,omitempty"`
	Bottom       []string       `json:"bottom"`
	TopOrder     []string       `json:"top_order"`
	// LifeFrom answers a redistribute_life (#5537): life_from[i] is the
	// player whose life total the prompt's i-th player receives.
	LifeFrom []string `json:"life_from,omitempty"`
	// Graveyard is the surveil answer's bin leg. No omitempty, for
	// the same reason Bottom/TopOrder have none: "keep all on top"
	// is the empty slice, and omitempty would erase it into absent,
	// which is how the dispatcher tells a surveil from a scry.
	Graveyard []string `json:"graveyard"`
	// Iterations answers a loop_shortcut prompt (CR 732): how many
	// more times the loop's controller wants the repeating ability to
	// resolve. omitempty is safe here where it would be wrong on the
	// scry keys: the dispatcher routes this kind by the choice's KIND,
	// and the value that goes missing — zero — is the one the
	// resolver reads as "stop here" anyway.
	Iterations int `json:"iterations,omitempty"`
	// OptionIndex answers an option_pick prompt (#568): which of the
	// prompt's branches the chooser took. A POINTER, for the reason
	// Apply is one — the meaningful value is zero (the first option),
	// so an int field with omitempty would erase the commonest answer
	// and a plain int would be sent on every other kind. The
	// dispatcher still routes this kind by KIND, not by presence.
	OptionIndex *int `json:"option_index,omitempty"`
	// Modes answers a mode_pick prompt (#764, CR 603.3c): the chosen
	// OPTION indexes in the order chosen, repeats allowed when the
	// ability says so. No omitempty, and the dispatcher routes this
	// kind by the choice's KIND — "choose up to one, and I choose
	// none" is the empty slice, which omitempty would erase into
	// absent, and an index list of zeroes is a perfectly ordinary
	// answer ([0, 0, 0] is Mystic Confluence drawing three cards).
	Modes []int `json:"modes"`
	// Amount answers a pay_amount prompt (ADR 0129 §3): the energy
	// paid. A pointer, for OptionIndex's reason: paying nothing is
	// zero. Routed by KIND.
	Amount *int `json:"amount,omitempty"`
	// CreatureType answers a choose_creature_type prompt (CR 614.12).
	// omitempty because the dispatcher routes on its PRESENCE: an
	// empty string sent on every other kind would be read as "this is
	// a creature-type answer".
	CreatureType string `json:"creature_type,omitempty"`
	// CardName answers a choose_card_name prompt (CR 614.12, #1210).
	// omitempty for CreatureType's reason: the dispatcher routes on
	// its PRESENCE.
	CardName string `json:"card_name,omitempty"`
	// Word answers a choose_word prompt (S82 seam S8-35): an artist or a
	// letters-only word. omitempty for CardName's reason.
	Word string `json:"word,omitempty"`
	// CardNames answers an outside_collection prompt (ADR 0198): the
	// cards taken from the database, by name. Routed by KIND, so
	// omitempty is safe: an absent list is the decline it would carry.
	CardNames []string `json:"card_names,omitempty"`
}

type assignParam struct {
	BlockerID string `json:"blocker_id"`
	Amount    int    `json:"amount"`
}

// choiceMoves enumerates answers to every pending choice owed by
// this seat. Returns true when at least one choice is owed — the
// caller then offers nothing else, because the engine refuses
// pass_priority while a blocking choice is open, and because a
// question already in front of a seat is the one thing it should be
// answering. That holds for a NON-blocking prompt too (#794): a bot
// owing a Rhystic tax is offered pay / decline, not the rest of its
// turn — one dispatch clears it and the next window has everything.
//
// Ordering choices (replacement_order, trigger_order) and scry are
// permutation-shaped; they are offered as a small canonical set
// rather than every permutation: the declared order, its reverse,
// and for scry each "bottom exactly this card" plus keep-all and
// bottom-all. Damage assignment is offered as the canonical
// most-kills split (plus trample overflow) first, which is what a
// player does almost every time, then one split per maximal set of
// blockers that can all take lethal damage (#3620, DamageSplits).
func (e *enumerator) choiceMoves() bool {
	g := e.g
	owed := false
	for _, c := range g.PendingChoices {
		if c == nil || c.Chooser != e.seat {
			continue
		}
		// #7468: not asked until the players before this one in turn
		// order have announced their triggers (CR 101.4b).
		if g.ChoiceWaitsFor(c) != uuid.Nil {
			continue
		}
		owed = true
		// ADR 0122 §6.2: the prompt a cut is filed against, and what a
		// Choice (or Source, for a prompt a card raised) filter asks
		// about. The seat still owes it, filtered or not.
		if !e.enter(scope{source: c.Source, choice: c.ID.String()}) {
			continue
		}
		base := func() choiceParams { return choiceParams{ChoiceID: c.ID.String()} }
		reason := c.Reason
		if reason == "" {
			reason = string(c.Kind)
		}
		switch c.Kind {
		case game.PendingChoiceDiscardFromHand:
			from := playerByID(g, c.FromPlayer)
			if from == nil || from.Hand == nil {
				continue
			}
			// ADR 0116 §8: only the cards the card lets you choose
			// ("a nonland card"), still in the hand. A nil list is a
			// restore point from before the filter: the whole hand.
			var pool []uuid.UUID
			for _, h := range from.Hand.Cards {
				if c.DiscardOptions != nil && !slices.Contains(c.DiscardOptions, h.InstanceID) {
					continue
				}
				pool = append(pool, h.InstanceID)
			}
			for _, set := range e.combos(pool, c.Count, c.Count, e.opts.MaxExpansionPerSource, CapPerSource) {
				p := base()
				p.CardIDs = idStrings(set)
				label := reason + ": discard"
				for _, id := range set {
					// cardNameFor, not cardName: the pool is
					// FromPlayer's hand, which is only this seat's to
					// read when an effect revealed it (ADR 0033 §3).
					label += " " + cardNameFor(g, id, e.seat)
				}
				e.addChoice(c, label, p)
			}
			if c.Count == 0 {
				p := base()
				p.CardIDs = []string{}
				e.addChoice(c, reason+": discard nothing", p)
			}

		case game.PendingChoiceControlledPlay:
			// ADR 0166 §4: Word of Command's forced play.
			e.controlledPlayMoves(c)
		case game.PendingChoiceResolutionCast:
			// #2947, CR 608.2g: casting a copy during the resolution.
			e.resolutionCastMoves(c)
		case game.PendingChoiceRevealedHandPick:
			// #2115: the variants. The pool is what the prompt offered,
			// still where it was offered — the hand, or a graveyard the
			// prompt opens (RevealedPickCandidateLocked, the resolver's
			// own test). "You may choose" adds the empty answer, which
			// nothing can refuse, so it is this kind's AlwaysLegal move.
			var pool []uuid.UUID
			for _, id := range c.DiscardOptions {
				if _, ok := g.RevealedPickCandidateLocked(c, id); ok {
					pool = append(pool, id)
				}
			}
			verb := "discard"
			if c.PickDestination == game.PickExile {
				verb = "exile"
			}
			if c.PickOptional || c.PickUpTo {
				p := base()
				p.CardIDs = []string{}
				e.addAlwaysLegalChoice(c, reason+": choose nothing", p)
			}
			minPick := c.Count
			if c.PickUpTo {
				minPick = 1
			}
			for _, set := range e.combos(pool, minPick, c.Count, e.opts.MaxExpansionPerSource, CapPerSource) {
				// #6271: one card per filter of an EachOf pick.
				if !g.RevealedPickSlotsFitLocked(c, set) {
					continue
				}
				p := base()
				p.CardIDs = idStrings(set)
				label := reason + ": " + verb
				for _, id := range set {
					// The hand was revealed to this seat; a graveyard
					// is public. cardNameFor all the same (ADR 0033 §3).
					label += " " + cardNameFor(g, id, e.seat)
				}
				e.addChoice(c, label, p)
			}

		case game.PendingChoiceMana, game.PendingChoiceManaForPlayer:
			// #6101: a mana_pick_for_player is answered the same way,
			// with the colour the chosen seat adds to its own pool.
			for _, color := range c.ColorOptions {
				p := base()
				p.Color = color
				// #742: a one-pick-N-mana choice names every token it
				// adds, so "add {G}{G}{G}" and "add {G}" are told apart.
				n := 1
				if v, ok := c.ManaAmounts[color]; ok {
					n = v
				}
				// #2558: one colour of "N mana of different colors" adds
				// nothing on its own until the last is named.
				if c.ManaDifferent > 0 {
					e.addChoice(c, reason+": name {"+color+"}", p)
					continue
				}
				e.addChoice(c, reason+": add "+strings.Repeat("{"+color+"}", n), p)
			}

		case game.PendingChoiceColor:
			// #742. "Choose a color" (CR 105.4), stored ("as this
			// enters") or at resolution. ResolveColorChoice accepts
			// every colour on the choice's own option list and treats
			// a departed source as "nowhere to land", so every answer
			// is always legal and the seat is never handed an empty
			// list — at least one colour is always on offer, since the
			// narrowest printed list ("other than blue") has four.
			//
			// Ordered by the prompt's own ColorPurpose (#986):
			// `harm` by what the OPPOSITION loses net of what this
			// seat does, `filter` by what the opposition has shown,
			// `protect` by the biggest threat pointed this way, and
			// `mana` / `benefit` / undeclared by what this seat
			// already has — which is what a player choosing for
			// Coldsteel Heart or Heraldic Banner does. Battlefield
			// counts only, so the ranking reads nothing hidden, and
			// every option is still offered whatever the order: a
			// policy that wants a different colour still sees all
			// five. The same function orders the human's buttons.
			//
			// A ColorMulti prompt ("the color or colors of your
			// choice", #6146) accepts any non-empty set, and a single
			// colour is one: the move list offers the one-colour sets,
			// in the same order, because the policy prices a colour and
			// not a set, and none of the printed uses wants more than
			// one colour to win (a protection dodge, a colour a card
			// cares about). A human sends any set off the same prompt.
			for _, color := range e.colorAnswers(c) {
				p := base()
				p.Color = color
				e.addAlwaysLegalChoice(c, reason+": "+game.ColorName(color), p)
			}

		case game.PendingChoiceReplacementOrder:
			ids := c.ReplacementEffectIDs
			for _, order := range canonicalOrders(len(ids)) {
				p := base()
				for _, i := range order {
					p.Order = append(p.Order, strconv.FormatUint(uint64(ids[i]), 10))
				}
				e.addChoice(c, fmt.Sprintf("%s: apply replacements in order %v", reason, order), p)
			}

		case game.PendingChoiceTriggerOrder:
			ids := c.TriggerOrderIDs
			// Copies of one trigger can still differ in what they read
			// (#3021's Valkyries), so every ordering stays a move.
			names := triggerOrderNames(g, ids)
			// #9310: the view keeps one of these, so it is offered one,
			// the first (Options.foldTriggerOrdersOver).
			fold := e.opts.foldTriggerOrdersOver > 0 && triggerOrderCount(len(ids)) > e.opts.foldTriggerOrdersOver
			// #9519 (ADR 0122's fourth amendment): an agent seat reads
			// every order by its label and pays for the list in tokens,
			// so past agentTriggerOrderFull triggers it is offered each
			// row's copies moved together, not each trigger.
			agent := e.p != nil && e.p.Agent && !e.p.IsBot
			var grouped *triggerOrderGroups
			if agent && !fold && len(ids) > agentTriggerOrderFull {
				grouped = groupTriggerOrder(g, c, ids)
			}
			var orders [][]int
			var labels []string
			switch {
			case fold:
				orders = canonicalOrders(len(ids))[:1]
				e.folded = append(e.folded, e.seat)
			case grouped != nil:
				orders, labels = grouped.orders(reason)
			default:
				orders = triggerOrders(len(ids))
			}
			for k, order := range orders {
				var label string
				if labels != nil {
					label = labels[k]
				} else {
					label = triggerOrderLabelOf(reason, names, order)
				}
				p := base()
				for _, i := range order {
					p.Order = append(p.Order, ids[i].String())
				}
				e.addChoice(c, label, p)
			}
			if fold {
				break
			}
			// ADR 0018's eighth amendment (I1): an agent seat pays for
			// every prompt in tokens, so a keyed batch also offers the
			// order shown, each card's triggers kept together, with
			// "use it again". A bot answers from its heuristic for
			// free and is never offered it.
			if order := rememberableTriggerOrder(g, c); order != nil && e.p != nil && e.p.Agent && !e.p.IsBot {
				remember := true
				p := base()
				p.Remember = &remember
				for _, i := range order {
					p.Order = append(p.Order, ids[i].String())
				}
				label := triggerOrderLabelOf(reason, names, order)
				if grouped != nil {
					label = grouped.runLabel(reason, order)
				}
				e.addChoice(c, label+", and use this order again", p)
			}

		case game.PendingChoiceOptionalReplacement, game.PendingChoiceTriggerPrompt,
			// ADR 0115 decision 4: CR 903.9a's question, yes and no.
			game.PendingChoiceCommanderReturn:
			for _, apply := range []bool{true, false} {
				a := apply
				p := base()
				p.Apply = &a
				verb := "yes"
				if !apply {
					verb = "no"
				}
				e.addChoice(c, reason+": "+verb, p)
			}

		case game.PendingChoicePayUnless:
			// ADR 0108 §5: a payment that is not mana — "discard a
			// card", "sacrifice two lands". Each way of paying is a
			// move naming the cards it pays with; there is none when
			// the seat cannot pay (CR 118.3), and the decline is
			// always there.
			// ADR 0129 §3: an energy payment names nothing. "Pay" is
			// a move only when the seat has the energy (CR 118.3),
			// through the predicate the engine pays with, and it
			// carries the energy it spends; the decline is always
			// there.
			// ADR 0150 §3: life, damage and nothing name nothing
			// either, and "Pay" is a move exactly when the engine
			// would take it as a payment (CR 119.4, 119.8 for life).
			if action := c.PayAction(); action != nil && action.Kind == game.PayActionEither {
				// ADR 0187 §5: one offer, several ways to pay. Each
				// payable branch is its own move naming it by index
				// (pay_option), and a card branch adds one move per
				// combination, as a plain card payment does. A branch
				// the seat cannot pay is not offered (CR 118.3); the
				// decline always is.
				for i := range action.Either {
					branch := action.Either[i]
					if branch.Kind == game.PayActionMana {
						// #4566: a mana branch is affordable as a plain
						// mana pay-unless is (an effect's cost, #352,
						// #8371), through the one probe every mana move asks.
						cost, err := game.ParseCost(branch.Mana)
						if err != nil || !e.canPay(cost, 0, game.EffectCostSpend(game.SpendPurposeUnknown)) {
							continue
						}
					} else if !g.PayActionCanPayForEffect(c.Chooser, &branch) {
						continue
					}
					option := i
					payVerb, _ := anyPlayerVerbs(g, c, game.PayActionPhrase(branch), e.seat)
					if branch.NamesNothing() {
						a := true
						p := base()
						p.Apply = &a
						p.PayOption = &option
						var price *MoveCost
						switch branch.Kind {
						case game.PayActionEnergy:
							price = withEnergy(nil, branch.Count)
						case game.PayActionLife:
							if branch.Count > 0 {
								price = &MoveCost{Life: branch.Count}
							}
						}
						e.add(Move{
							Type:   TypeResolveChoice,
							Player: e.seat,
							Kind:   KindChoice,
							Label:  reason + ": " + payVerb,
							Source: c.Source,
							Params: mustJSON(p),
							Cost:   price,
						})
						continue
					}
					pool := g.PayActionOptionsForEffect(c.Chooser, &branch)
					if branch.Kind == game.PayActionExileFromGraveyard {
						pool = e.cheapestFuelFirst(pool)
					}
					for _, set := range e.combos(pool, branch.Count, branch.Count, e.opts.MaxExpansionPerSource, CapPerSource) {
						a := true
						p := base()
						p.Apply = &a
						p.PayOption = &option
						p.CardIDs = idStrings(set)
						label := reason + ": " + payVerb + " —"
						for _, id := range set {
							label += " " + cardNameFor(g, id, e.seat)
						}
						e.addChoice(c, label, p)
					}
				}
				_, declineVerb := anyPlayerVerbs(g, c, c.PayCost, e.seat)
				a := false
				p := base()
				p.Apply = &a
				e.addChoice(c, reason+": "+declineVerb, p)
				continue
			}
			if action := c.PayAction(); action.NamesNothing() {
				payVerb, declineVerb := payNamingNothingVerbs(g, c, action, e.seat)
				if g.PayActionPayableForEffect(c.Chooser, action) {
					a := true
					p := base()
					p.Apply = &a
					var price *MoveCost
					switch action.Kind {
					case game.PayActionEnergy:
						price = withEnergy(nil, action.Count)
					case game.PayActionLife:
						if action.Count > 0 {
							price = &MoveCost{Life: action.Count}
						}
					}
					e.add(Move{
						Type:   TypeResolveChoice,
						Player: e.seat,
						Kind:   KindChoice,
						Label:  reason + ": " + payVerb,
						Source: c.Source,
						Params: mustJSON(p),
						Cost:   price,
					})
				}
				a := false
				p := base()
				p.Apply = &a
				e.addChoice(c, reason+": "+declineVerb, p)
				continue
			}
			if action := c.PayAction(); action != nil {
				pool := g.PayActionOptionsForEffect(c.Chooser, action)
				if action.Kind == game.PayActionExileFromGraveyard {
					// ADR 0187 §7: the cards the seat would miss least go
					// first, as delve and escape do, so the payments the
					// expansion cap keeps are the cheapest ones.
					pool = e.cheapestFuelFirst(pool)
				}
				// ADR 0150 §6: an any-player sacrifice or discard says
				// whose effect it stops, as a mana link does.
				payVerb, declineVerb := anyPlayerVerbs(g, c, c.PayCost, e.seat)
				sets := [][]uuid.UUID(nil)
				switch action.Kind {
				case game.PayActionSacrificeTotalPower:
					// #6187: any number adding up to the total. The
					// payments offered are the ones that stop as soon as
					// the total is reached: in the payment order (the
					// permanents the seat would miss least first), and
					// biggest first (the fewest permanents).
					sets = totalPowerPayments(g, pool, action.TotalPower)
				case game.PayActionGraveyardToLibraryBottom:
					// #6121: whole groups from single graveyards, the
					// opponents' first (their recursion is the bot's
					// problem, its own graveyard is its resource).
					sets = graveyardGroupPayments(g, e.seat, pool, action.Count, action.GroupSize)
				default:
					sets = e.combos(pool, action.Count, action.Count, e.opts.MaxExpansionPerSource, CapPerSource)
				}
				if action.Repeats {
					// #6189, CR 702.24a: each choice is made separately
					// for each age counter, so one option may pay every
					// pick. Those are the payments the combos miss.
					sets = append(repeatedPayments(pool, action.Count), sets...)
				}
				for _, set := range sets {
					a := true
					p := base()
					p.Apply = &a
					p.CardIDs = idStrings(set)
					label := reason + ": " + payVerb + " —"
					for _, id := range set {
						// #6189: a payment whose picks are players
						// names seats, not cards.
						if action.PicksPlayers {
							label += " " + playerName(g, id)
							continue
						}
						label += " " + cardNameFor(g, id, e.seat)
					}
					e.addChoice(c, label, p)
				}
				a := false
				p := base()
				p.Apply = &a
				e.addChoice(c, reason+": "+declineVerb, p)
				continue
			}
			// Paying is only a move if the cost is payable; the engine
			// would silently treat an unpayable "yes" as a decline.
			canPay := false
			var taps []uuid.UUID
			payLife := 0
			if cost, err := game.ParseCost(c.PayCost); err == nil {
				if c.PayTapCost().Empty() {
					// The prompt's own spend context, matching
					// payCostLocked: a pay-unless cost is neither a
					// cast nor an activation, so mana restricted to
					// either cannot fund it (#352), while mana that
					// only may not cast something can (#8371,
					// Powerstone); a cumulative upkeep's has the
					// purpose Snowfall's mana names (#6189).
					spend := game.EffectCostSpend(c.PaySpendPurpose)
					// #9749: with the life beside it, as the engine plans.
					canPay = e.canPay(cost, 0, spend.WithLifeOwed(c.LifeCost))
					if !canPay {
						// ADR 0131 §2: a printed {B/P}, or a {B} under
						// K'rrik, may be paid with 2 life. Mana first;
						// then the fewest symbols paid with life that
						// make the cost payable, bounded by the
						// engine's own life predicate (CR 119.4, CR
						// 119.8) so an offered payment is one the
						// answer accepts (#544).
						lifeCost := g.LifeGrantedCostForEffect(e.seat, cost)
						for n := 1; n <= lifeCost.PhyrexianSymbols(); n++ {
							reduced, life := game.PhyrexianLifePlan(lifeCost, e.p.ManaPool, spend, n)
							if !g.CanPayLifeLocked(e.p, life+c.LifeCost) {
								break
							}
							if e.canPay(reduced, 0, spend.WithLifeOwed(life+c.LifeCost)) {
								canPay, payLife = true, n
								break
							}
						}
					}
				} else {
					// #1311, "Ward—Waterbend {4}": the payment may tap
					// artifacts and creatures for the generic, so
					// "can I pay" is asked with the taps the move will
					// carry — see waterbend.go.
					taps, canPay = e.waterbendPayUnlessPayment(c, cost)
				}
			}
			canPay = canPay && g.CanPayLifeLocked(e.p, c.LifeCost+payLife*game.PhyrexianLifePerSymbol)
			for _, apply := range []bool{true, false} {
				if apply && !canPay {
					continue
				}
				a := apply
				p := base()
				p.Apply = &a
				payment := "pay " + c.PayCost
				if c.LifeCost > 0 {
					payment += fmt.Sprintf(" and %d life", c.LifeCost)
				}
				payVerb, verb := anyPlayerVerbs(g, c, payment, e.seat)
				if apply {
					verb = payVerb
					if len(taps) > 0 {
						verb += fmt.Sprintf(" (waterbending with %d)", len(taps))
						p.TapIDs = idStrings(taps)
					}
					if payLife > 0 {
						verb += phyrexianLifeLabel(payLife)
						p.PhyrexianLife = payLife
					}
				}
				var price *MoveCost
				if apply {
					price = withPhyrexianLife(moveCost(c.LifeCost, 0), payLife)
				}
				e.addChoiceCost(c, reason+": "+verb, p, price)
			}

		case game.PendingChoicePayAmount:
			// ADR 0129 §3 (owner decision 3): nothing, the smallest
			// payment, the card's own threshold, its marks and the
			// ceiling, so a 50-energy prompt is at most four moves and
			// not 51, and a number with no ceiling (ADR 0129's
			// amendment of 2026-10-09) is a handful rather than
			// unbounded. Every one is within the bounds the engine
			// validates against.
			pa := c.PayAmount
			if pa == nil {
				continue
			}
			for i, n := range payAmountOffers(pa) {
				amount := n
				p := base()
				p.Amount = &amount
				label, cost := payAmountMove(reason, pa, amount)
				m := Move{
					Type:   TypeResolveChoice,
					Player: e.seat,
					Kind:   KindChoice,
					Label:  label,
					Source: c.Source,
					Params: mustJSON(p),
					Cost:   cost,
					// The first offer is nothing for a payment, which
					// the engine can never refuse, and the floor for a
					// number that is not paid, which it can't either.
					AlwaysLegal: i == 0,
				}
				e.add(m)
			}

		case game.PendingChoiceDamageAssignment:
			// #3620: the canonical split first (the bots' answer and the
			// engine's own suggestion), then the other meaningful
			// divisions, so a text seat can pick which blockers die.
			for _, ds := range DamageSplits(e.g, c) {
				m := base()
				m.TrampleTo = ds.Split.TrampleTo
				assigns := make([]assignParam, 0, len(ds.Split.Assignments))
				for _, a := range ds.Split.Assignments {
					assigns = append(assigns, assignParam{BlockerID: a.BlockerID.String(), Amount: a.Amount})
				}
				m.Assignments = assigns
				e.addChoice(c, reason+": assign combat damage — "+ds.Label, m)
			}

		// ADR 0108 §7 decision 6, CR 615.7: divide a charged shield
		// among one instance's damage. Two answers: the protective one
		// first (the player, then the creatures closest to dying), and
		// the engine's order, which is always legal.
		case game.PendingChoiceDivideShield:
			p := c.DivideShield
			if p == nil {
				continue
			}
			def := game.DefaultShieldDivision(p)
			if prot := e.protectiveShieldDivision(p); !sameShieldDivision(prot, def) {
				m := base()
				m.Distribution = distributionWire(prot)
				e.addChoice(c, reason+": "+shieldDivisionLabel(p, prot), m)
			}
			m := base()
			m.Distribution = distributionWire(def)
			e.addAlwaysLegalChoice(c, reason+": "+shieldDivisionLabel(p, def), m)

		// S27's two non-targeting prompts answer with exactly the
		// pick_target payload — a single {kind, id} ref out of a
		// server-computed set, min 1 max 1 — and actions.go routes
		// them apart on the choice KIND rather than on the shape.
		// They belong on this case for the same reason they reused
		// that payload, and leaving them off it was a bot hang of the
		// #544 class in the other direction: not an enumerated move
		// the engine refuses, but a prompt with NO enumerated answer,
		// which stops the seat dead because the engine also refuses
		// pass_priority while a choice is open. Any seat that cast a
		// battle, or that controlled two legends, was stuck.
		// #3158: CR 303.4f's aura_host is the same single {kind, id}
		// pick out of a server-computed set, min 1 max 1, so one answer
		// per candidate host.
		case game.PendingChoicePickTarget, game.PendingChoiceChooseProtector, game.PendingChoiceLegendRule,
			game.PendingChoiceAuraHost:
			cands := make([]game.TargetRef, 0, len(c.PickTargetPlayers))
			for _, id := range c.PickTargetPlayers {
				cands = append(cands, game.TargetRef{Kind: game.TargetPlayer, ID: id})
			}
			for _, id := range c.PickTargetCards {
				cands = append(cands, game.TargetRef{Kind: game.TargetCard, ID: id})
			}
			lo, hi := c.PickTargetMin, c.PickTargetMax
			if hi <= 0 || hi > len(cands) {
				hi = len(cands)
			}
			// #1563: a divided clause assigns each target at least 1,
			// so it cannot take more targets than its amount — sets
			// past that are answers the engine refuses (#544).
			if d := game.PickTargetDivideForEffect(c); d != nil && hi > d.TotalFor(0) {
				hi = d.TotalFor(0)
			}
			// #1559: a clause with a set rule offers only the sets the
			// engine accepts, pruned inside the expansion so the budget
			// is never spent on a refused set.
			// #1807: a sameness rule too.
			_, diffKeys := g.PickTargetSetRuleForEffect(c)
			_, sameKeys := g.PickTargetSameRuleForEffect(c)
			// #4616: and a total rule, which judges even a lone pick (a
			// card over the ceiling fits no set), so a prompt with one
			// candidate takes the set walk below rather than the
			// single-slot answers, and keeps its "choose nothing".
			totalRule, totalValues := g.PickTargetTotalRuleForEffect(c)
			setKeys := setRuleKeys{different: diffKeys, same: sameKeys, total: totalBudgetOf(totalRule, totalValues)}
			if (lo == 0 && hi == 1 || lo == 1 && hi == 1) && setKeys.total == nil {
				// Single-slot prompt: the resolver reads `target`.
				for _, t := range cands {
					p := base()
					tw := targetWire{Kind: string(t.Kind), ID: t.ID.String()}
					p.Target = &tw
					e.addChoice(c, reason+targetLabel(g, []game.TargetRef{t}, e.seat), p)
				}
				if lo == 0 {
					// #7651: "up to one" can name nobody. Last, so a seat
					// that takes the first answer, or breaks a tie by it,
					// still picks. The engine checks nothing about it but
					// the count, so it is the prompt's always-legal answer.
					p := base()
					p.Targets = []targetWire{}
					e.addAlwaysLegalChoice(c, reason+": choose no target", p)
				}
				continue
			}
			// #8113: when the sets don't all fit in the cap, the walk keeps
			// the first candidates, and the engine lists them in
			// battlefield order: Strixhaven Rivalry's "any number of target
			// permanents you control" offered eleven lands and early drops
			// and never Nelly Borca, the one with counters to double. Rank
			// them first, as a cast's targets are (orderCandidates), so the
			// biggest permanents survive the cap. A harmful clause keeps the
			// engine's order: ranking would cut what the seat loses least.
			// A prompt whose sets all fit is untouched.
			if !c.PickTargetHarmful && subsetCount(len(cands), lo, hi) > e.opts.MaxExpansionPerSource {
				e.orderCandidates(cands, c.PickTargetBeneficial, modeStepFacts{})
			}
			for _, set := range e.refCombos(cands, lo, hi, e.opts.MaxExpansionPerSource, setKeys) {
				p := base()
				p.Targets = wireTargets(set)
				if p.Targets == nil {
					p.Targets = []targetWire{}
				}
				dist, ok := game.PickTargetDefaultDistribution(c, set)
				if !ok {
					continue
				}
				dist = lethalFirstDistribution(g, e.seat, set, dist)
				p.Distribution = distributionWire(dist)
				e.addChoice(c, reason+targetLabel(g, set, e.seat), p)
			}

		// #1196 CR 115.7: "choose the new target for …". One slot of
		// an item already on the stack, so the answer is one ref (or
		// none, when the prompt allows declining) and never a
		// combination — which is why it is its own case rather than
		// another kind on the pick_target one above.
		//
		// Ordered through #1014's Options.OrderTargets, and the
		// DECLINE comes first when it is legal: a bot that has to
		// choose between moving a removal spell and leaving it where
		// it is should have "leave it" in the list at all, and it is
		// also the answer that always terminates.
		case game.PendingChoiceRetarget:
			cands := make([]game.TargetRef, 0, len(c.PickTargetPlayers))
			for _, id := range c.PickTargetPlayers {
				cands = append(cands, game.TargetRef{Kind: game.TargetPlayer, ID: id})
			}
			for _, id := range c.PickTargetCards {
				cands = append(cands, game.TargetRef{Kind: game.TargetCard, ID: id})
			}
			e.orderCandidates(cands, false, modeStepFacts{})
			if c.PickTargetMin == 0 {
				p := base()
				p.Targets = []targetWire{}
				// #10009: the decline is the answer the runner falls back
				// on when the engine refuses its picks, so it is marked
				// AlwaysLegal wherever ResolveRetarget takes an empty
				// answer unconditionally: a plain, pinned or change-all
				// prompt. The relation walk (RetargetNext without
				// change-all) re-checks the rest of the list on a
				// decline too, so it is not promised there.
				if c.RetargetNext == nil || c.RetargetPolicy == game.RetargetChangeAll {
					e.addAlwaysLegalChoice(c, reason+": leave the target unchanged", p)
				} else {
					e.addChoice(c, reason+": leave the target unchanged", p)
				}
			}
			for _, t := range cands {
				p := base()
				p.Targets = wireTargets([]game.TargetRef{t})
				e.addChoice(c, reason+targetLabel(g, []game.TargetRef{t}, e.seat), p)
			}

		// #764 CR 603.3c: a modal trigger's mode, chosen as the
		// ability is put on the stack. Every legal selection, bounded
		// by MaxExpansionPerSource and ordered by ADR 0065 §6 — the
		// all-one-option selections first, so a repeatable prompt
		// whose only legal option is one mode is not crowded out by
		// mixed multisets it cannot take.
		case game.PendingChoiceModePick:
			for _, sel := range e.modePicks(c) {
				p := base()
				p.Modes = sel
				if p.Modes == nil {
					p.Modes = []int{}
				}
				e.addChoice(c, reason+modeLabel(c, sel), p)
			}

		case game.PendingChoiceSacrifice:
			for _, id := range c.SacrificeOptions {
				if card := findBattlefield(g, id); card == nil || card.Controller != e.seat {
					continue
				}
				p := base()
				p.CardIDs = []string{id.String()}
				e.addChoice(c, reason+": sacrifice "+cardName(g, id), p)
			}

		case game.PendingChoiceCopyTarget:
			// CR 614.1c: every printed "enters as a copy" says "you
			// may", so declining is always a legal answer — and for
			// a bot it is the one that always terminates, which is
			// why it is enumerated first.
			p := base()
			p.CardIDs = []string{}
			e.addChoice(c, reason+": don't copy anything", p)
			// A candidate is on the battlefield, or a creature card in
			// a graveyard (Body Double, Superior Spider-Man, Voq; #4797).
			// One that has since left both is not offered.
			for _, id := range c.CopyOptions {
				if findBattlefield(g, id) == nil && findGraveyard(g, id) == nil {
					continue
				}
				p := base()
				p.CardIDs = []string{id.String()}
				e.addChoice(c, reason+": copy "+visibleCardName(g, id, e.seat), p)
			}

		case game.PendingChoiceSearchLibrary:
			// CR 701.23: take up to SearchMax of the matching cards.
			// Failing to find (an empty list) is legal for a search
			// for a stated quality (CR 701.23b, #3053) — which is what
			// makes it this choice's AlwaysLegal answer — and NOT for
			// an unconditional one (CR 701.23d), whose floor the
			// resolver enforces. The floor is read from the engine,
			// not re-derived here.
			floor := g.SearchFloorLocked(c)
			// #4134: a "you may search" is asked before it looks, with a
			// way out that is not "fail to find": not searching at all,
			// which skips the shuffle and the search event. The engine
			// decides whether it is on the table: only while the prompt
			// is undecided (once the searcher has looked there is no way
			// back). It is the AlwaysLegal answer when offered.
			declineOK := g.SearchDeclineLegalLocked(c)
			addDecline := func() {
				if declineOK {
					no := false
					p := base()
					p.Apply = &no
					e.addAlwaysLegalChoice(c, reason+": don't search", p)
				}
			}
			if c.SearchIsUndecided() {
				// The searcher has not said yes yet: no card can be
				// taken until they do (an Opposition Agent's control
				// begins then).
				yes := true
				p := base()
				p.Apply = &yes
				e.addChoice(c, reason+": search", p)
				addDecline()
				break
			}
			if c.SearchZonesPending() {
				// #4519: an and/or search asks which zones before it shows
				// anything, and the zones are what shuffle the library. No
				// card can be taken until it is answered. Searching both is
				// the always-legal answer (and the sensible default: it
				// leaves nothing out; the library is shuffled, as it is
				// for most searches).
				other := c.SearchOtherZone()
				if other == game.SearchZoneGraveyardAndHand {
					// #5408: "your graveyard, hand, and/or library". Every
					// non-empty subset of the three zones, all three the
					// always-legal answer.
					e.addSearchZoneSubsets(c, reason, base)
					break
				}
				both := []string{game.SearchZoneLibrary, other}
				p := base()
				p.SearchZones = both
				e.addAlwaysLegalChoice(c, reason+": search your library and "+other, p)
				p = base()
				p.SearchZones = []string{game.SearchZoneLibrary}
				e.addChoice(c, reason+": search your library only", p)
				p = base()
				p.SearchZones = []string{other}
				e.addChoice(c, reason+": search your "+other+" only", p)
				break
			}
			if floor == 0 {
				p := base()
				p.CardIDs = []string{}
				if declineOK {
					e.addChoice(c, reason+": fail to find", p)
				} else {
					e.addAlwaysLegalChoice(c, reason+": fail to find", p)
				}
			}
			// Every offered pick is run past the engine's own
			// acceptance check first. A search may carry a Validate
			// hook for a clause no per-card predicate can express —
			// Myriad Landscape's "two basic lands that SHARE a land
			// type" — and enumerating a pick the resolver will reject
			// breaks this package's one promise (#544). The rule is
			// not re-derived here; the engine is asked.
			pool, keyOf := interchangeableSearchPool(g, c.SearchCards, max(c.SearchMax, 1))
			// #8154: the cards the seat wants most first, so the cap
			// keeps them (search_order.go).
			pool = e.bestSearchFirst(pool)
			picks := e.filteredCombos(pool, max(floor, 1), c.SearchMax, e.opts.MaxExpansionPerSource,
				func(set []uuid.UUID) bool { return g.SearchPickLegalLocked(c, set) })
			seenPick := map[string]bool{}
			for _, set := range picks {
				if k := pickKey(set, keyOf); seenPick[k] {
					continue
				} else {
					seenPick[k] = true
				}
				p := base()
				p.CardIDs = idStrings(set)
				label := reason + ": take"
				for _, id := range set {
					// Library cards: named only because the search
					// marked this seat a knower of every match.
					label += " " + cardNameFor(g, id, e.seat)
				}
				e.addChoice(c, label, p)
			}
			addDecline()

		case game.PendingChoiceOutsideCollection:
			// ADR 0198: "a card you own from outside the game", chosen
			// from the card database. There is no closed candidate set
			// (a human searches the whole database), so the answers
			// offered are the prompt's own suggestions: cards the
			// filter accepts, the ones the engine automates first.
			// Declining is legal whenever the floor is zero, and is
			// this choice's AlwaysLegal answer. Every offered set is
			// put to the engine's own acceptance check first (#544).
			// The labels name database cards, which hide nothing.
			if c.ChooseMin == 0 {
				p := base()
				e.addAlwaysLegalChoice(c, reason+": take nothing", p)
			}
			for _, set := range e.collectionAnswers(g, c) {
				p := base()
				p.CardNames = set
				e.addChoice(c, reason+": take "+strings.Join(set, " and "), p)
			}

		case game.PendingChoiceCoinCall:
			for _, call := range []string{"heads", "tails"} {
				p := base()
				p.Call = call
				if call == "heads" {
					e.addAlwaysLegalChoice(c, reason+": call "+call, p)
				} else {
					e.addChoice(c, reason+": call "+call, p)
				}
			}
			if c.CoinAllowStop {
				p := base()
				p.Call = "stop"
				e.addChoice(c, reason+": stop flipping", p)
			}

		case game.PendingChoiceConfirm:
			// The chained-choice two-way prompt. Both branches are
			// offered and ResolveConfirm validates nothing about the
			// board — a confirm is a choice between two consequences
			// the card already committed to, not a payment the engine
			// can refuse. So the decline is this kind's AlwaysLegal
			// answer: a seat whose every other answer keeps bouncing
			// has somewhere to go instead of going to sleep (#544).
			//
			// Marked on the DECLINE rather than the accept because the
			// accept branch is the one a card hangs a cost on.
			for _, apply := range []bool{true, false} {
				a := apply
				p := base()
				p.Apply = &a
				verb := c.DeclineLabel
				if apply {
					verb = c.AcceptLabel
				}
				if verb == "" {
					verb = "no"
					if apply {
						verb = "yes"
					}
				}
				if apply {
					// The accept branch carries whatever the card
					// charges for it (#547's MoveCost), so a policy
					// holding only the wire payload does not price
					// "pay 4 life to keep this" like "shuffle".
					e.add(Move{
						Type:   TypeResolveChoice,
						Player: e.seat,
						Kind:   KindChoice,
						Label:  reason + ": " + verb,
						Source: c.Source,
						Params: mustJSON(p),
						Cost:   confirmAcceptCost(c),
					})
					continue
				}
				e.addAlwaysLegalChoice(c, reason+": "+verb, p)
			}

		case game.PendingChoiceOptionPick:
			// #568. "Choose one of the following", addressed to any
			// seat — Torment of Hailfire's three-way question, and
			// the pile a Fact or Fiction chooser takes.
			//
			// ResolveOptionPick validates the INDEX and, for an option
			// that costs mana (#2854), the payment; nothing else. So
			// every free option is an answer the engine will accept.
			// The legality lives at queue time: an effect
			// builds the list out of what this seat can actually do.
			// So every option is offered, in the card's printed order,
			// and the FIRST is the always-legal way out — the kind's
			// contract is that a queuing effect puts a branch that
			// always works there ("lose 3 life" on Torment, which needs
			// no permanent and no card in hand).
			//
			// Each answer carries the branch's declared life cost as
			// MoveCost, for #547's reason: a policy holding only the
			// wire payload otherwise prices "lose 3 life" exactly like
			// "discard a card", and a bot at 3 life answers with the
			// life and dies. Cheapest-by-cost is then the policy's
			// decision, not the enumerator's. See docs/bot.md.
			for i, opt := range c.PickOptions {
				p := base()
				idx := i
				p.OptionIndex = &idx
				label := opt.Label
				if label == "" {
					label = "option " + strconv.Itoa(i+1)
				}
				label += sameNameOptionNote(g, c.PickOptions, i, e.seat)
				if i == 0 {
					e.addAlwaysLegalChoice(c, reason+": "+label, p)
					continue
				}
				// #2854: an option that costs mana is paid by the
				// engine when it is chosen, and refused if it cannot
				// be. The queue offered only the ones the chooser could
				// pay, but the board can move before the answer, so
				// each is asked again here through the probe every
				// pay_unless move asks (an effect's cost, matching
				// payCostLocked, #8371) and left out when it can no longer be
				// paid (#544). It carries its price as MoveCost.Mana.
				price := moveCost(opt.LifeCost, 0)
				if opt.ManaCost != "" {
					cost, err := game.ParseCost(opt.ManaCost)
					if err != nil || !e.canPay(cost, 0, game.EffectCostSpend(game.SpendPurposeUnknown)) {
						continue
					}
					if price == nil {
						price = &MoveCost{}
					}
					price.Mana = opt.ManaCost
				}
				e.add(Move{
					Type:   TypeResolveChoice,
					Player: e.seat,
					Kind:   KindChoice,
					Label:  reason + ": " + label,
					Source: c.Source,
					Params: mustJSON(p),
					Cost:   price,
				})
			}

		case game.PendingChoiceEntryController:
			// ADR 0102, CR 614.12a: "enters under the control of an
			// opponent of your choice". One answer per offered seat.
			// ResolveEntryController accepts every one of them — the
			// options are the chooser's opponents still in the game, and
			// the seat prune takes a departed one off the open prompt —
			// so each is legal, and the first is marked always-legal as
			// option_pick's is. Which seat is right is the policy's
			// decision, read off the prompt's control_purpose.
			for i, opt := range c.PickOptions {
				p := base()
				idx := i
				p.OptionIndex = &idx
				label := opt.Label
				if label == "" {
					label = "seat " + strconv.Itoa(i+1)
				}
				if i == 0 {
					e.addAlwaysLegalChoice(c, reason+": "+label, p)
					continue
				}
				e.add(Move{
					Type:   TypeResolveChoice,
					Player: e.seat,
					Kind:   KindChoice,
					Label:  reason + ": " + label,
					Source: c.Source,
					Params: mustJSON(p),
				})
			}

		case game.PendingChoiceChooseCards, game.PendingChoiceUntapChoice,
			game.PendingChoiceEntryRevealFromHand, game.PendingChoiceEntryDiscardFromHand,
			game.PendingChoiceEntrySacrifice, game.PendingChoiceRevealPick,
			game.PendingChoiceTheirPermanents, game.PendingChoiceOwnPermanents,
			game.PendingChoiceChooseSource, game.PendingChoiceRingBearer,
			game.PendingChoiceProliferate, game.PendingChoiceEntryChoosePermanents,
			game.PendingChoiceEntryExileToGraveyard, game.PendingChoiceEntryExileFromGraveyard,
			game.PendingChoiceEntryExileFromGraveyardOrHand:
			// "Choose N of these cards." The bounds ride on the
			// choice, and a prompt may also carry a set-level
			// Validate hook ("discard two unless you discard a
			// creature card") that lives on the unexported
			// continuation frame. So every set is run past the
			// engine's own acceptance check before it is offered —
			// ChooseCardsPickLegalLocked, the same window search
			// gets — rather than enumerating a superset the
			// enumerator cannot see the constraint on, which is the
			// hole #544 fell into.
			//
			// The empty answer is offered first when the floor is
			// zero, for the same reason search offers "fail to find"
			// first: it is the answer that always terminates, and the
			// engine skips both the zone re-check and Validate for
			// it, so it is this kind's AlwaysLegal answer.
			//
			// A prompt with a floor above zero has NO unconditional
			// answer — every set it accepts is a set of cards that
			// must still be where the prompt found them and must pass
			// the card's rule — and is deliberately left unmarked
			// rather than given a synthesised fallback the resolver
			// would refuse.
			// ADR 0187 §2: one leg of a per-object any-player offer
			// (Cleansing). The answer is the objects the chooser pays
			// life for; its moves are priced in life and named for the
			// card, and the suggested set is always reachable.
			offerLeg := c.Kind == game.PendingChoiceChooseCards && c.AnyPlayerOffer != nil && c.AnyPlayerOffer.EachLife > 0
			offerName := reason
			if offerLeg {
				offerName = cardNameFor(g, c.Source, e.seat)
			}
			if c.ChooseMin == 0 {
				p := base()
				p.CardIDs = []string{}
				if offerLeg {
					e.addAlwaysLegalChoice(c, offerName+": pay for none", p)
				} else {
					e.addAlwaysLegalChoice(c, reason+": choose nothing", p)
				}
			}
			// filteredCombinations, not combinations() plus a filter:
			// it spreads the budget across set sizes, so a "choose one
			// or two" prompt whose rule rejects most single cards
			// still reaches the valid pairs instead of spending the
			// whole budget on singles (#544, and
			// TestChooseCardsReachesValidPairsPastTheBudget).
			sets := e.filteredCombos(e.cardSetPickPool(c), c.ChooseMin, c.ChooseMax, e.openingBottomLimit(c, e.opts.MaxExpansionPerSource),
				func(set []uuid.UUID) bool { return g.ChooseCardsPickLegalLocked(c, set) })
			if c.ChooseMin > 0 && len(sets) == 0 {
				// #7521: the walk ran out of budget before it met a set
				// the rule accepts. With no empty answer either, that is
				// a seat with no move at all, so look again in an order
				// that meets different kinds of card first.
				sets = e.coveringCombos(c)
			}
			// #8408: and, for a bot, the smallest set holding each of the
			// best candidates, which a walk in pool order never reaches.
			sets = e.smallestSetsPerCard(c, sets)
			// #826: untap_choice shares every line of this branch —
			// the same payload, the same bounds and the same
			// engine-side acceptance check, which is where the cap
			// solver lives (ADR 0070 Decision 3). Only the verb the
			// seat reads differs.
			//
			// #1198: and so does entry_reveal_from_hand, CR 614.1c's
			// "you may reveal an Island or Swamp card from your
			// hand". Its floor is always zero, so the empty answer
			// above is this kind's AlwaysLegal move and the prompt
			// can never leave a seat without one — which matters
			// more here than anywhere else on this branch, because
			// the seat owing it is holding a permanent halfway onto
			// the battlefield.
			//
			// #1214's three resolution-time picks join on exactly the
			// same terms, and add one thing of their own: the ORDER
			// the pool is walked in, which is what decides which sets
			// survive MaxExpansionPerSource (see cardSetPickPool).
			verb := ": choose"
			switch c.Kind {
			case game.PendingChoiceUntapChoice:
				verb = ": untap"
			case game.PendingChoiceEntryRevealFromHand:
				verb = ": reveal"
			case game.PendingChoiceEntryDiscardFromHand:
				// ADR 0098: Mox Diamond. Floor zero, so "choose
				// nothing" (the Mox goes to the graveyard) is the
				// AlwaysLegal answer above.
				verb = ": discard"
			case game.PendingChoiceEntrySacrifice:
				// ADR 0098 Decision 11: Heart of Yavimaya, Lotus
				// Vale. Floor N: the offer only asks when N
				// candidates exist, and an open prompt blocks the
				// table, so they are still there to be named.
				verb = ": sacrifice"
			case game.PendingChoiceEntryExileToGraveyard:
				// ADR 0170 amendment 2026-11-30: Ulamog's Despoiler.
				// None or exactly two: the partial set is refused by
				// ChooseCardsPickLegalLocked, so it is never offered.
				verb = ": put into graveyards"
			case game.PendingChoiceEntryExileFromGraveyardOrHand:
				// S82 GAP12: Werewhat. Floor zero, so declining is the
				// AlwaysLegal answer above.
				verb = ": exile"
			case game.PendingChoiceEntryExileFromGraveyard:
				// ADR 0170 amendment 2026-12-01: Frankenstein's Monster.
				// Floor and ceiling X: the offer only asks when X
				// candidates exist, as a sacrifice's does.
				verb = ": exile"
			case game.PendingChoiceTheirPermanents:
				// The label says WHOSE board is on offer, because a
				// run of these is one prompt per player and four
				// identical "choose Grizzly Bears" lines is a move
				// list a human reading a bot's log cannot follow.
				verb = ": choose from " + choiceSeatName(g, c.FromPlayer)
			case game.PendingChoiceChooseSource:
				// ADR 0107 §6 decision 4: the model tiers see each
				// source with its controller (sourceControllerSuffix).
				verb = ": choose source"
			case game.PendingChoiceRingBearer:
				// ADR 0114 §4: one move per creature, floor one. The
				// prompt is only asked with two or more candidates, so
				// it always has an answer.
				verb = ": choose Ring-bearer"
			}
			if c.Kind == game.PendingChoiceProliferate {
				sets = withSuggestedFirst(g, c, sets)
				verb = ": proliferate"
			}
			if offerLeg {
				sets = withSuggestedFirst(g, c, sets)
			}
			if c.Kind == game.PendingChoiceEntryChoosePermanents {
				// ADR 0170: Phylactery Lich's artifact, Sin's any
				// number of permanents. The declaration's suggested
				// set is always offered, for proliferate's reason: an
				// "any number" walk stops at the cap long before the
				// large set a policy wants.
				sets = withSuggestedFirst(g, c, sets)
			}
			for _, set := range sets {
				p := base()
				p.CardIDs = idStrings(set)
				if offerLeg {
					e.addChoiceCost(c, offerLegLabel(g, c, set, offerName, e.seat), p,
						moveCost(len(set)*c.AnyPlayerOffer.EachLife, 0))
					continue
				}
				label := reason + verb
				for _, id := range set {
					if playerByID(g, id) != nil {
						// A proliferate names seats too (CR 701.34a).
						label += " " + choiceSeatName(g, id)
						continue
					}
					// cardNameFor, not cardName: the candidates are
					// as often cards in a hand as cards on the
					// battlefield, and only a seat the effect made a
					// knower may read them (ADR 0033 §3).
					if c.Kind == game.PendingChoiceChooseSource {
						label += " " + damageSourceName(g, id, e.seat) + sourceControllerSuffix(g, id)
						continue
					}
					label += " " + cardNameFor(g, id, e.seat)
				}
				e.addChoice(c, label, p)
			}
			if c.ChooseMin > 0 && len(sets) == 0 {
				// Nothing to answer with and nothing safe to invent:
				// the prompt's rule, or a board that moved under it,
				// accepts no set this enumerator could find. Say so in
				// the default branch's words rather than hand the seat
				// an empty list in silence.
				slog.Warn("legal: no moves enumerated for a pending choice kind — the seat owing it has no legal move",
					"kind", c.Kind,
					"chooser", c.Chooser,
					"reason", reason,
				)
			}

		case game.PendingChoiceEntryPayLife:
			// "As this enters, you may pay N life." The engine only
			// asks when the payer can afford it, and a pay it can no
			// longer afford degrades to a decline; both answers are
			// always accepted.
			for _, apply := range []bool{true, false} {
				a := apply
				p := base()
				p.Apply = &a
				if !apply {
					e.addChoice(c, reason+": enter tapped", p)
					continue
				}
				// #2390: the pay branch carries its life as #547's
				// MoveCost, as a confirm's accept branch does, so a
				// policy prices the 2 life instead of paying it blind —
				// at 2 life, paying is the game.
				e.add(Move{
					Type:   TypeResolveChoice,
					Player: e.seat,
					Kind:   KindChoice,
					Label:  reason + ": pay " + c.PayCost,
					Source: c.Source,
					Params: mustJSON(p),
					Cost:   moveCost(c.LifeCost, 0),
				})
			}

		case game.PendingChoiceEntryAttackTarget:
			// CR 508.4: what a creature entering tapped and attacking
			// attacks (Kira Nerys, Firebrand). One answer per offered
			// defender; ResolveEntryAttackTarget accepts every one (a
			// defender gone since the prompt opened is CR 508.4a's
			// "enters, not attacking"). The first is what the chooser is
			// already attacking, and the always-legal answer.
			for i, opt := range c.PickOptions {
				p := base()
				idx := i
				p.OptionIndex = &idx
				label := opt.Label
				if label == "" {
					label = "defender " + strconv.Itoa(i+1)
				}
				if i == 0 {
					e.addAlwaysLegalChoice(c, reason+": "+label, p)
					continue
				}
				e.addChoice(c, reason+": "+label, p)
			}

		case game.PendingChoiceEntryCounterKind:
			// ADR 0170 amendment 2026-12-01: the counter one exiled card
			// buys (Frankenstein's Monster). One answer per counter kind;
			// ResolveEntryCounterKind accepts every one, and the first,
			// the kind an entry that cannot ask takes, is the always-legal
			// answer.
			for i, opt := range c.PickOptions {
				p := base()
				idx := i
				p.OptionIndex = &idx
				label := "a " + opt.Label + " counter"
				if i == 0 {
					e.addAlwaysLegalChoice(c, reason+": "+label, p)
					continue
				}
				e.addChoice(c, reason+": "+label, p)
			}

		case game.PendingChoiceEntryReadAhead:
			// Read ahead (CR 702.155b, #2123): the chapter the Saga
			// starts on, one answer per chapter. ResolveEntryReadAhead
			// accepts every one, and chapter I — the lore count an entry
			// that cannot ask takes, and the one that skips nothing — is
			// the always-legal answer.
			for i, opt := range c.PickOptions {
				p := base()
				idx := i
				p.OptionIndex = &idx
				label := opt.Label
				if label == "" {
					label = "chapter " + strconv.Itoa(i+1)
				}
				if i == 0 {
					e.addAlwaysLegalChoice(c, reason+": "+label, p)
					continue
				}
				e.addChoice(c, reason+": "+label, p)
			}

		case game.PendingChoiceTurnSkipOrder:
			// ADR 0188 Decision 12, CR 616.1: which skip takes the
			// extra turn. Both answers are always accepted; "use my
			// skip" is the recommended one, and the one a seat that
			// cannot be asked gets, so it is the always-legal answer and
			// comes first.
			useSkip, letOther := true, false
			p := base()
			p.Apply = &useSkip
			e.addAlwaysLegalChoice(c, "which skip takes your extra turn: "+c.AcceptLabel, p)
			p = base()
			p.Apply = &letOther
			e.addChoice(c, "which skip takes your extra turn: "+c.DeclineLabel, p)

		case game.PendingChoiceEntryRiot:
			// Riot (CR 702.136a, ADR 0109 §10): a +1/+1 counter or
			// haste. Mandatory and both always accepted, so the
			// counter — the answer an entry that cannot ask takes — is
			// the always-legal one.
			counter, haste := true, false
			p := base()
			p.Apply = &counter
			e.addAlwaysLegalChoice(c, reason+": a +1/+1 counter", p)
			p = base()
			p.Apply = &haste
			e.addChoice(c, reason+": haste", p)

		case game.PendingChoiceScry:
			cards := g.LiveLookedAtCardsLocked(c)
			all := idStrings(cards)
			// Keep all, in order.
			p := base()
			p.TopOrder = all
			p.Bottom = []string{}
			e.addChoice(c, reason+": keep all on top", p)
			if len(cards) > 0 {
				// Bottom all.
				p = base()
				p.Bottom = all
				p.TopOrder = []string{}
				e.addChoice(c, reason+": bottom all", p)
			}
			if len(cards) > 1 {
				// Bottom exactly one, keep the rest in order.
				for i, id := range cards {
					p = base()
					p.Bottom = []string{id.String()}
					for j, other := range cards {
						if j != i {
							p.TopOrder = append(p.TopOrder, other.String())
						}
					}
					e.addChoice(c, reason+": bottom "+cardName(g, id), p)
				}
			}
			// #9141: the seat's ranked answers (scry_order.go).
			e.rankedScryAnswers(c, reason, cards, base)

		case game.PendingChoiceSurveil:
			// Same permutation shape as scry, with "bottom" replaced
			// by "graveyard" — and the canonical set matters more
			// here, because "bin all" and "keep all" are the two
			// answers a surveil deck actually gives.
			cards := g.LiveLookedAtCardsLocked(c)
			all := idStrings(cards)
			p := base()
			p.TopOrder = all
			p.Graveyard = []string{}
			e.addChoice(c, reason+": keep all on top", p)
			if len(cards) > 0 {
				p = base()
				p.Graveyard = all
				p.TopOrder = []string{}
				e.addChoice(c, reason+": all to graveyard", p)
			}
			if len(cards) > 1 {
				for i, id := range cards {
					p = base()
					p.Graveyard = []string{id.String()}
					for j, other := range cards {
						if j != i {
							p.TopOrder = append(p.TopOrder, other.String())
						}
					}
					e.addChoice(c, reason+": "+cardName(g, id)+" to graveyard", p)
				}
			}
			// #9141: the seat's ranked answers (scry_order.go).
			e.rankedScryAnswers(c, reason, cards, base)

		case game.PendingChoiceRedistributeLife:
			// #5537: "redistribute any number of players' life totals".
			// The answer space is permutations of the players, so offer
			// the ones that matter: nobody's total changes (always
			// accepted, so it comes first), the engine's suggestion, and
			// the chooser trading totals with each other player. Each is
			// offered only when CR 119.7 / 119.8 allow it, as the
			// resolver checks.
			players := c.ChoosePlayers
			p := base()
			p.LifeFrom = idStrings(players)
			e.addAlwaysLegalChoice(c, reason+": every player keeps their own life total", p)
			offered := map[string]bool{strings.Join(p.LifeFrom, ","): true}
			offer := func(from []uuid.UUID, label string) {
				key := strings.Join(idStrings(from), ",")
				if offered[key] || !g.RedistributeLifeAllowedForEffect(players, from) {
					return
				}
				offered[key] = true
				p := base()
				p.LifeFrom = idStrings(from)
				e.addChoice(c, label, p)
			}
			if len(c.ChooseSuggested) == len(players) {
				offer(c.ChooseSuggested, reason+": the suggested redistribution")
			}
			me := slices.Index(players, c.Chooser)
			for j, other := range players {
				if me < 0 || j == me {
					continue
				}
				from := append([]uuid.UUID(nil), players...)
				from[me], from[j] = players[j], players[me]
				offer(from, reason+": trade life totals with "+playerName(g, other))
			}

		case game.PendingChoiceGraveyardOrder:
			// #5458: "reorder your graveyard as you choose". The answer
			// space is permutations of the pile, so offer look_at_top's
			// two that matter: leave it alone (always accepted, so it
			// comes first), and pull each card to the top.
			cards := g.LiveLookedAtCardsLocked(c)
			p := base()
			p.TopOrder = idStrings(cards)
			e.addAlwaysLegalChoice(c, reason+": leave the order alone (top to bottom: "+pileOrder(g, cards, -1)+")", p)
			for i, id := range cards {
				if i == 0 {
					continue
				}
				p = base()
				p.TopOrder = []string{id.String()}
				for j, other := range cards {
					if j != i {
						p.TopOrder = append(p.TopOrder, other.String())
					}
				}
				e.addChoice(c, reason+": put "+cardName(g, id)+" on top (top to bottom: "+pileOrder(g, cards, i)+")", p)
			}

		case game.PendingChoiceLookAtTop:
			// No away lane, so the answer space is permutations of
			// the looked-at cards. Offer the two that matter — leave
			// it alone, and pull each card to the front — rather
			// than N! entries.
			cards := g.LiveLookedAtCardsLocked(c)
			p := base()
			p.TopOrder = idStrings(cards)
			// Each label names the whole pile, top first: until
			// 2026-10-14 "leave the order alone" never named the card
			// already on top, so a seat reading text could not see it.
			e.addChoice(c, reason+": leave the order alone (top to bottom: "+pileOrder(g, cards, -1)+")", p)
			for i, id := range cards {
				if i == 0 {
					continue
				}
				p = base()
				p.TopOrder = []string{id.String()}
				for j, other := range cards {
					if j != i {
						p.TopOrder = append(p.TopOrder, other.String())
					}
				}
				e.addChoice(c, reason+": put "+cardName(g, id)+" on top (top to bottom: "+pileOrder(g, cards, i)+")", p)
			}

		case game.PendingChoicePutInLibrary:
			// ADR 0088. The answer is a permutation of the pile in the
			// lane(s) the placement opens, so offer the answers that
			// matter rather than N! of them: leave the order alone, and
			// pull each card to the front of its lane — plus, when the
			// choice is top OR bottom, bury all and bury each one. The
			// first entry is always "leave it alone", which every
			// placement accepts.
			cards := g.LiveLookedAtCardsLocked(c)
			all := idStrings(cards)
			if n := c.LibraryTopCount; n > 0 && n < len(cards) {
				// #1298: EXACTLY n on top (Cream of the Crop). "Leave
				// it alone" is not an answer here, so the canonical
				// set is: the first n on top and the rest under, then
				// each card pulled to the top of the top lane with the
				// first n-1 of the others beside it. Every one holds
				// exactly n on top; the first is always offered.
				for i := range cards {
					p := base()
					p.TopOrder = []string{cards[i].String()}
					p.Bottom = []string{}
					for j, other := range cards {
						if j == i {
							continue
						}
						if len(p.TopOrder) < n {
							p.TopOrder = append(p.TopOrder, other.String())
						} else {
							p.Bottom = append(p.Bottom, other.String())
						}
					}
					e.addChoice(c, reason+": "+cardName(g, cards[i])+" on top", p)
				}
				break
			}
			lane := func(p *choiceParams, ids []string) {
				if c.LibraryPlacement == game.LibraryPlaceBottom {
					p.Bottom = ids
					p.TopOrder = []string{}
				} else {
					p.TopOrder = ids
					p.Bottom = []string{}
				}
			}
			p := base()
			lane(&p, all)
			e.addChoice(c, reason+": leave the order alone (in this order: "+pileOrder(g, cards, -1)+")", p)
			for i, id := range cards {
				if i == 0 {
					continue
				}
				p = base()
				ids := []string{id.String()}
				for j, other := range cards {
					if j != i {
						ids = append(ids, other.String())
					}
				}
				lane(&p, ids)
				e.addChoice(c, reason+": put "+cardName(g, id)+" first", p)
			}
			// An exact top count no bigger than the pile left (#8910)
			// takes every card, so nothing may go under.
			if c.LibraryPlacement == game.LibraryPlaceTopOrBottom && c.LibraryTopCount == 0 {
				p = base()
				p.Bottom = all
				p.TopOrder = []string{}
				e.addChoice(c, reason+": all on the bottom", p)
				if len(cards) > 1 {
					for i, id := range cards {
						p = base()
						p.Bottom = []string{id.String()}
						for j, other := range cards {
							if j != i {
								p.TopOrder = append(p.TopOrder, other.String())
							}
						}
						e.addChoice(c, reason+": "+cardName(g, id)+" on the bottom", p)
					}
				}
			}

		case game.PendingChoiceMayCast:
			// #499. Cascade's "you may cast it without paying its mana
			// cost". ResolveMayCast refuses neither answer — a failing
			// branch is logged as an effect error, not returned — so
			// both are offered, and the decline is the always-legal
			// way out: it is the answer that commits the seat to
			// nothing.
			// #3801: a looked-at land is played, not cast.
			verb := "cast"
			if game.IsFreePlayLandKeyword(c.MayCastKeyword) {
				verb = "play"
			}
			accept := true
			p := base()
			p.Apply = &accept
			e.addChoice(c, reason+": "+verb+" it", p)

			decline := false
			d := base()
			d.Apply = &decline
			e.addAlwaysLegalChoice(c, reason+": don't "+verb+" it", d)

		case game.PendingChoiceCreatureType:
			// #499. "As this enters, choose a creature type" — Cavern
			// of Souls, Door of Destinies, Adaptive Automaton. The
			// legal set is all ~345 CR 205.3m types, and offering
			// every one would bury a bot's list under names no deck
			// cares about.
			//
			// So the answers are the creature types of the creatures
			// this seat already controls, most common first, capped —
			// what a player naming a tribe for Door of Destinies does.
			// Read off the BATTLEFIELD only: it is public, so the
			// labels leak nothing the visibility guard would object
			// to, where the hand or library would.
			//
			// Every answer is always legal: ResolveCreatureTypeChoice
			// accepts any canonical type and treats a departed source
			// as "nowhere to land", not an error. A board with no
			// creatures still gets one answer, so the seat is never
			// handed an empty list — the wedge this case exists to end.
			for _, t := range e.creatureTypeAnswersFor(c) {
				p := base()
				p.CreatureType = t
				e.addAlwaysLegalChoice(c, reason+": "+t, p)
			}

		case game.PendingChoiceCardName:
			// #1210, CR 614.12. "As this enters, choose a card name"
			// — Pithing Needle, Phyrexian Revoker, Sorcerous
			// Spyglass. There is NO legal set (CR 201.2 admits any
			// card name at all), so this is not "offer the legal
			// answers, capped" the way the creature-type case is; it
			// is "offer the answers worth taking".
			//
			// Those are the names on the OPPONENTS' battlefield that
			// actually have an activated ability, most threatening
			// first, which is what a player points a Needle at. Read
			// off public zones only, so the labels leak nothing.
			//
			// Every answer is always legal: ResolveCardNameChoice
			// accepts any non-empty name and treats a departed source
			// as "nowhere to land", not an error. A board with
			// nothing worth naming still gets one answer, so the seat
			// is never handed an empty list — the wedge this case
			// exists to end.
			//
			// ADR 0122 §6.2: and each answer says so. `value` marks the
			// move as one whose card_name may be ANY name — the server
			// validates a free one exactly as it does a person's
			// (trimmed, non-empty, at most 200 characters) — so a
			// client that wants a name the list does not suggest may
			// send it in this move's params.
			//
			// #6097: a prompt that asks for a creature card name
			// (Psychic Paper) offers creature card names, each one the
			// card database accepts, and its `value` is the narrower
			// set ValueCreatureCardName.
			valueKind := ValueCardName
			if c.CreatureCardName {
				valueKind = ValueCreatureCardName
			}
			// S8-03: a closed vocabulary is not an open set; each
			// answer is one point of it and carries no `value`.
			closed := len(c.NameVocabulary) > 0
			for _, n := range e.cardNameAnswers(c) {
				p := base()
				p.CardName = n
				e.add(Move{
					Type:        TypeResolveChoice,
					Player:      e.seat,
					Kind:        KindChoice,
					Label:       reason + ": " + n,
					Source:      c.Source,
					Params:      mustJSON(p),
					AlwaysLegal: true,
					Value:       cardNameMoveValue(closed, valueKind),
				})
			}

		case game.PendingChoiceWord:
			// S82 seam S8-35: "choose an artist" / "choose a word". The
			// set is open (every credited artist, every word of the
			// right length), so the answers are suggestions the prompt
			// accepts and the move's `value` says the rest may be sent.
			for _, w := range e.wordAnswers(c) {
				p := base()
				p.Word = w
				e.add(Move{
					Type:        TypeResolveChoice,
					Player:      e.seat,
					Kind:        KindChoice,
					Label:       reason + ": " + w,
					Source:      c.Source,
					Params:      mustJSON(p),
					AlwaysLegal: true,
					Value:       &MoveValue{Kind: ValueWord},
				})
			}

		case game.PendingChoiceLoopProposal:
			// ADR 0193 §4, CR 732.2b: accept or shorten (loop.go).
			e.loopProposalMoves(c)

		case game.PendingChoiceLoopShortcut:
			// #804, CR 732. "<card> — <ability> has resolved N times
			// this turn. Resolve it K more times, then stop?" The
			// answer is a number, so the enumerator's job is to pick
			// the handful of numbers worth offering a policy — a human
			// types whatever they like into the client's field.
			//
			// The list is also where a bot-only table is made to
			// terminate, and it is here rather than in a policy on
			// purpose. A policy that ranks answers can rank "100 more"
			// top every time, and a random policy will eventually; the
			// loop then runs for as long as anything is willing to
			// keep saying yes. So the SECOND ask of a turn for the
			// same loop (LoopShortcutRepeat) offers one answer, stop,
			// and every policy at the table terminates because there
			// is nothing else to pick. A human is never in this list:
			// their client renders the number field from the prompt.
			//
			// First ask: 10, then 100, then stop. A bot takes the
			// first offer, which is why 10 leads. See docs/bot.md.
			//
			// #810 adds the second case that offers only stop: a loop
			// the chooser is DRIVING, by activating an ability of
			// their own permanent once per iteration. "Resolve it ten
			// more times" is an answer about a loop that runs itself;
			// for one the seat feeds by hand it buys nothing but ten
			// more turns of the crank, and the crank is the thing the
			// breaker is trying to stop. So a self-activated loop gets
			// the termination answer on the FIRST ask.
			offers := []int{
				game.DefaultLoopShortcutIterations,
				100,
				0,
			}
			if c.LoopShortcutRepeat || e.loopIsSelfActivated(c) {
				offers = []int{0}
			}
			for _, k := range offers {
				if k > game.MaxLoopShortcutIterations {
					continue
				}
				p := base()
				p.Iterations = k
				if k == 0 {
					// Stop is the always-legal way out: it commits the
					// seat to nothing and leaves the table exactly
					// where the breaker put it.
					e.addAlwaysLegalChoice(c, reason+": stop here", p)
					continue
				}
				e.addChoice(c, fmt.Sprintf("%s: resolve %d more times", reason, k), p)
			}

		default:
			// #499: a kind with no case above is enumerated NOTHING,
			// and `owed` is already true, so the seat gets an empty
			// move list — no answer and no pass either, because the
			// engine refuses pass_priority while a choice is open. A
			// bot runner reads that as "nothing to do" and sleeps
			// forever; a human client's legal_moves goes empty.
			//
			// The silence is the bug. A kind added to game/ ends up
			// here by default, and nothing anywhere says so until a
			// table wedges. Logging it does not un-wedge the seat, but
			// it turns "the game stopped" into a line naming the kind,
			// which is the difference between an hour and a minute.
			//
			// No live kind lands here today. The four #499 named all
			// have cases now; this branch is for the next one.
			slog.Warn("legal: no moves enumerated for a pending choice kind — the seat owing it has no legal move",
				"kind", c.Kind,
				"chooser", c.Chooser,
				"reason", reason,
			)
		}
	}
	return owed
}

// modeLabel renders a mode selection for the move list: the chosen
// bullets in order, so a bot's log says what it picked rather than
// which indexes it picked.
// interchangeableSearchPool trims a search's matches to at most `keep`
// copies of each interchangeable card (the same name and oracle, read
// off the card and not the seat's view of it, so hidden cards are never
// merged) and returns, for every card kept, its interchangeability key.
// A Commander library repeats only its basics, so an Evolving Wilds
// search was twelve "take Swamp" moves, and Cultivate's pairs spent
// the expansion budget on interchangeable Forest pairs. Any copy of a
// card answers the search the same way.
func interchangeableSearchPool(g *game.Game, cards []uuid.UUID, keep int) ([]uuid.UUID, map[uuid.UUID]string) {
	keyOf := make(map[uuid.UUID]string, len(cards))
	kept := map[string]int{}
	pool := make([]uuid.UUID, 0, len(cards))
	for _, id := range cards {
		key := id.String()
		if card, ok := g.LookupCardForEffect(id); ok && card.Name != "" && !card.FaceDown {
			// The zone too: a search of the library and the graveyard
			// offers the same card from each.
			zone := ""
			if z := g.FindCardZoneForEffect(id); z != nil {
				zone = string(z.Kind)
			}
			key = zone + "|" + card.OracleID + "|" + card.Name
		}
		if kept[key] >= keep {
			continue
		}
		kept[key]++
		keyOf[id] = key
		pool = append(pool, id)
	}
	return pool, keyOf
}

// pickKey is a search pick as a multiset of interchangeability keys, so
// two picks of the same kinds of card are one move.
func pickKey(set []uuid.UUID, keyOf map[uuid.UUID]string) string {
	keys := make([]string, len(set))
	for i, id := range set {
		keys[i] = keyOf[id]
	}
	sort.Strings(keys)
	return strings.Join(keys, "\x00")
}

// pileOrder names a pile in the order an answer leaves it, with the card
// at index first pulled to the front (-1 leaves it as it is): "A, B, C".
func pileOrder(g *game.Game, cards []uuid.UUID, first int) string {
	names := make([]string, 0, len(cards))
	if first >= 0 {
		names = append(names, cardName(g, cards[first]))
	}
	for i, id := range cards {
		if i != first {
			names = append(names, cardName(g, id))
		}
	}
	return strings.Join(names, ", ")
}

// triggerOrderLabel names one ordering of a CR 603.3b prompt by its
// triggers, in resolution order (the answer's order: first resolves
// first, Game.ResolveTriggerOrder): "Order your triggers: resolve A
// first, then B". A move list read as text (the MCP seat, a model bot)
// has no other way to tell which trigger is which; until 2026-10-14 the
// label was the bare index permutation "[1 0]". A trigger no longer in
// the queue keeps its index as its name.
// rememberableTriggerOrder is the order an agent seat's "use this order
// again" move resolves a keyed trigger-order prompt in (ADR 0018's
// eighth amendment, I1): the order shown, with each row's copies moved
// up beside its first, so it is a ranking the engine can remember. Nil
// for an unkeyed prompt.
func rememberableTriggerOrder(g *game.Game, c *game.PendingChoice) []int {
	rows := g.TriggerOrderRowsLocked(c)
	if len(rows) == 0 || len(rows) != len(c.TriggerOrderIDs) {
		return nil
	}
	order := make([]int, 0, len(rows))
	for row := 1; len(order) < len(rows); row++ {
		found := false
		for i, r := range rows {
			if r == row {
				order = append(order, i)
				found = true
			}
		}
		if !found {
			return nil
		}
	}
	return order
}

// triggerOrderNames names each trigger of a prompt for its order labels:
// its pending label, or "trigger N", with "(trigger N)" added to copies
// that read alike. A prompt offers about two orders per trigger, so the
// names are worked out once for all of them: looked up per order, 320
// triggers cost 320 × 320 lookups for each of 642 orders (trig119).
func triggerOrderNames(g *game.Game, ids []uuid.UUID) []string {
	byIndex := triggerOrderBaseNames(g, ids)
	count := map[string]int{}
	for _, n := range byIndex {
		count[n]++
	}
	// Copies of one trigger read alike; their place in the collected
	// order (the log's order) tells them apart.
	for i := range byIndex {
		if count[byIndex[i]] > 1 {
			byIndex[i] += fmt.Sprintf(" (trigger %d)", i+1)
		}
	}
	return byIndex
}

// triggerOrderBaseNames is each trigger's pending label, or "trigger N",
// without triggerOrderNames' copy numbers.
func triggerOrderBaseNames(g *game.Game, ids []uuid.UUID) []string {
	labels := make(map[uuid.UUID]string, len(ids))
	for _, t := range g.PendingTriggers {
		if t == nil || t.Label == "" {
			continue
		}
		if _, ok := labels[t.ID]; !ok {
			labels[t.ID] = t.Label
		}
	}
	byIndex := make([]string, len(ids))
	for i, id := range ids {
		byIndex[i] = fmt.Sprintf("trigger %d", i+1)
		if l, ok := labels[id]; ok {
			byIndex[i] = l
		}
	}
	return byIndex
}

// triggerOrderLabelOf is a trigger_order move's label: the order, by
// the names triggerOrderNames made, first resolves first.
func triggerOrderLabelOf(reason string, byIndex []string, order []int) string {
	names := make([]string, len(order))
	for n, i := range order {
		names[n] = byIndex[i]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: resolve %s first", reason, names[0])
	for _, n := range names[1:] {
		b.WriteString(", then " + n)
	}
	return b.String()
}

func modeLabel(c *game.PendingChoice, sel []int) string {
	if len(sel) == 0 {
		return ": none"
	}
	pos := make(map[int]int, len(c.ModeOptionIndex))
	for i, idx := range c.ModeOptionIndex {
		pos[idx] = i
	}
	out := ""
	for _, m := range sel {
		label := ""
		if i, ok := pos[m]; ok && i < len(c.ModeOptionLabel) {
			label = c.ModeOptionLabel[i]
		}
		if label == "" {
			label = "mode " + strconv.Itoa(m)
		}
		if out != "" {
			out += "; "
		}
		out += label
	}
	return ": " + out
}

// loopIsSelfActivated reports whether the loop a CR 732 shortcut
// prompt names is one its controller drives themselves, by activating
// an ability once per iteration, rather than a trigger loop that runs
// on its own once it starts (#810).
//
// Read off the ability the notice names: the prompt carries the
// source permanent and the stack label the repeating item announced
// with, and an ACTIVATED ability's stack label is its printed label
// (ActivateCatalogAbility), so a label that matches one of the
// source's activated abilities is an activation loop. A triggered
// ability's label never does — the catalog's convention for one is
// "<card> — <what happens>".
//
// No new state on the prompt for a fact the board already answers.
func (e *enumerator) loopIsSelfActivated(c *game.PendingChoice) bool {
	if c.Source == uuid.Nil || c.Reason == "" {
		return false
	}
	src := findBattlefield(e.g, c.Source)
	if src == nil {
		return false
	}
	for _, ab := range game.ActivatedAbilitiesForCard(*src) {
		if ab.Label == c.Reason {
			return true
		}
	}
	return false
}

func (e *enumerator) addChoice(c *game.PendingChoice, label string, p choiceParams) {
	e.addChoiceCost(c, label, p, nil)
}

// addChoiceCost is addChoice for an answer that charges something the
// params do not show — a pay_unless "pay" that spends life on symbols
// (ADR 0131 §2), which the heuristic prices through Move.Cost.
func (e *enumerator) addChoiceCost(c *game.PendingChoice, label string, p choiceParams, cost *MoveCost) {
	e.add(Move{
		Type:   TypeResolveChoice,
		Player: e.seat,
		Kind:   KindChoice,
		Label:  label,
		Source: c.Source,
		Cost:   cost,
		Params: mustJSON(p),
	})
}

// addAlwaysLegalChoice is addChoice for the one answer a choice kind
// can promise the engine will never refuse — see Move.AlwaysLegal. A
// kind that has such an answer should mark exactly one of them, and
// a kind that has none should mark nothing rather than guess.
func (e *enumerator) addAlwaysLegalChoice(c *game.PendingChoice, label string, p choiceParams) {
	e.add(Move{
		Type:        TypeResolveChoice,
		Player:      e.seat,
		Kind:        KindChoice,
		Label:       label,
		Source:      c.Source,
		Params:      mustJSON(p),
		AlwaysLegal: true,
	})
}

// filteredCombinations picks the answers a card-set prompt is offered
// — a search, or a choose-cards pick — out of `pool`: subsets of size
// lo..hi (lo raised to 1; the empty answer is the caller's to offer)
// that `allow` accepts, at most `limit` of them. It is combinations()
// with two differences that matter (#544).
//
// It FILTERS through `allow`, which is the engine's own acceptance
// check (SearchPickLegalLocked, ChooseCardsPickLegalLocked), so a pick
// the resolver would reject is never offered.
//
// And it SPREADS `limit` across pick sizes instead of spending it on
// the small ones first. That second half is not a refinement of the
// first; without it the filter is not enough. combinations() walks
// the smallest size to exhaustion before it reaches the next, so for a
// "search for up to two" prompt:
//
//   - with `limit` or more candidates the budget was gone before the
//     first pair, no pair was offered at all, and Myriad Landscape
//     quietly fetched one land off a card that prints two — for
//     every seat reading this list, bot or client;
//   - with fewer, exactly one or two pairs squeezed in, always the
//     first in pool order. Filtering an invalid one out of THAT list
//     leaves a legal list that still never offers a valid pair.
//
// A choose-cards prompt with a set-level rule is the same trap from
// the other side: "one creature card, or two cards" rejects every
// non-creature single. combinations() capped at `limit` and filtered
// afterwards hands out only singles once there are `limit` candidates,
// and filtering those leaves a hand with no creature in it an EMPTY
// list — no pair, no pass, the wedge itself.
//
// The budget has to reach the valid picks, not merely skip the
// invalid ones. Round-robin by size does that; ties in pool order
// are preserved within each size, so the first answer offered is
// still the first smallest subset in pool order.
func filteredCombinations(pool []uuid.UUID, lo, hi, limit int, allow func([]uuid.UUID) bool) [][]uuid.UUID {
	return filteredCombinationsWalk(pool, lo, hi, limit, allow, nil)
}

// subsetWalk is what a filtered subset walk learned past its limit, for
// the cut report (ADR 0122 §6.2). Nil asks for nothing and walks
// exactly as before.
type subsetWalk struct {
	// spare counts allowed subsets found but not offered: a size's list
	// the round-robin did not reach, or the one extra a probe found.
	spare int
	// untested is set when the scan budget stopped a walk with subsets
	// it never tested.
	untested bool
}

// filteredCombos is filteredCombinations with its cut filed: allowed
// subsets left over are a per-source cut (a lower bound — the walk does
// not count past one extra per size), and a scan the budget stopped is
// a subset_scan cut of unknown size.
func (e *enumerator) filteredCombos(pool []uuid.UUID, lo, hi, limit int, allow func([]uuid.UUID) bool) [][]uuid.UUID {
	if !e.report {
		return filteredCombinations(pool, lo, hi, limit, allow)
	}
	w := &subsetWalk{}
	out := filteredCombinationsWalk(pool, lo, hi, limit, allow, w)
	if w.spare > 0 {
		e.noteCut(CapPerSource, w.spare, true)
	}
	if w.untested {
		e.noteCut(CapSubsetScan, 0, true)
	}
	return out
}

func filteredCombinationsWalk(pool []uuid.UUID, lo, hi, limit int, allow func([]uuid.UUID) bool, w *subsetWalk) [][]uuid.UUID {
	if hi > len(pool) {
		hi = len(pool)
	}
	if lo < 1 {
		lo = 1
	}
	if hi < lo || limit <= 0 {
		return nil
	}
	bySize := make([][][]uuid.UUID, hi+1)
	found := 0
	for k := lo; k <= hi; k++ {
		bySize[k] = allowedSubsetsWalk(pool, k, limit, allow, w)
		found += len(bySize[k])
	}
	out := make([][]uuid.UUID, 0, limit)
	for i := 0; len(out) < limit; i++ {
		before := len(out)
		for k := lo; k <= hi && len(out) < limit; k++ {
			if i < len(bySize[k]) {
				out = append(out, bySize[k][i])
			}
		}
		if len(out) == before {
			break
		}
	}
	if w != nil {
		w.spare += found - len(out)
	}
	return out
}

// subsetScanBudget bounds, per unit of `limit`, how many candidate
// subsets of one size allowedSubsets will test before giving up. A
// prompt whose rule rejects most sets (Myriad Landscape on a
// five-colour mana base) must not turn enumeration into a walk of
// every C(n,k).
const subsetScanBudget = 64

// allowedSubsets returns up to `limit` k-subsets of pool, in pool
// order, keeping only those `allow` accepts.
//
// The walk never extends a prefix that can no longer reach k cards:
// the loop stops while there are still enough cards left in the pool
// to finish the set. Without that, `scanned` (which counts only
// finished subsets) bounds nothing at the sizes where few subsets
// exist — k = n or n-1 — and the recursion visits every prefix, about
// 2^n nodes, all under the read lock. With it, every node leads to at
// least one finished subset, so the scan budget bounds the walk.
func allowedSubsets(pool []uuid.UUID, k, limit int, allow func([]uuid.UUID) bool) [][]uuid.UUID {
	return allowedSubsetsWalk(pool, k, limit, allow, nil)
}

// allowedSubsetsWalk is allowedSubsets that, given a subsetWalk, goes
// on past `limit` — under the same scan budget — until it finds one
// more allowed subset (filed as spare, not returned) or runs out, and
// says whether the budget stopped it with subsets untested. What it
// returns is exactly what allowedSubsets returns.
func allowedSubsetsWalk(pool []uuid.UUID, k, limit int, allow func([]uuid.UUID) bool, w *subsetWalk) [][]uuid.UUID {
	if k > len(pool) || limit <= 0 {
		return nil
	}
	want := limit
	if w != nil {
		want = limit + 1
	}
	var out [][]uuid.UUID
	scanned, budget := 0, limit*subsetScanBudget
	finished := true
	var rec func(start int, cur []uuid.UUID)
	rec = func(start int, cur []uuid.UUID) {
		if len(out) >= want {
			return
		}
		if scanned >= budget {
			finished = false
			return
		}
		if len(cur) == k {
			scanned++
			if allow == nil || allow(cur) {
				out = append(out, append([]uuid.UUID(nil), cur...))
			}
			return
		}
		last := len(pool) - (k - len(cur)) // the last index that can still finish a k-set
		for i := start; i <= last && len(out) < want; i++ {
			if scanned >= budget {
				finished = false
				return
			}
			rec(i+1, append(cur, pool[i]))
		}
	}
	rec(0, nil)
	if w != nil {
		if len(out) > limit {
			w.spare += len(out) - limit
			out = out[:limit]
		} else if !finished {
			w.untested = true
		}
	}
	return out
}

// coveringScanBudget is how many sets, of every size together,
// coveringCombos tests in one pool order before it gives up. It is above
// subsetScanBudget's share because the walk runs only when the seat would
// otherwise have no move; 8192 is every set of up to six out of 14 cards.
const coveringScanBudget = 8192

// coveringCombos is the second look for a prompt with a floor above zero
// whose ordinary walk found no acceptable set (#7521). The rules that
// starve that walk ask for one card of each of several kinds: Liliana,
// Dreadhorde General's "a permanent of each permanent type" over 25
// creatures and one artifact, where every set in the first few thousand is
// all creatures.
//
// The rule is opaque here, so the pool is reordered instead: one card of
// each kind first, then a second of each, and so on, and every set within
// the first m cards is tested before any set that uses card m+1. A kind is
// first the card types, which is what most such rules read, then the power
// (Celestial Judgment's "for each different power"), and then the types,
// subtypes and colours together (Global Ruin's basic land types, Noxious
// Vapors' colours). Each set is still the engine's to accept.
func (e *enumerator) coveringCombos(c *game.PendingChoice) [][]uuid.UUID {
	allow := func(set []uuid.UUID) bool { return e.g.ChooseCardsPickLegalLocked(c, set) }
	pool := e.cardSetPickPool(c)
	for _, kind := range []func(game.Card) string{
		func(card game.Card) string { return kindKey(card.Effective().Types) },
		func(card game.Card) string { return strconv.Itoa(card.CurrentPower()) },
		func(card game.Card) string {
			ch := card.Effective()
			return kindKey(ch.Types, ch.Subtypes, ch.Colors)
		},
	} {
		order := oneOfEachKindFirst(pool, func(id uuid.UUID) string {
			card, ok := e.g.LookupCardForEffect(id)
			if !ok {
				card, ok = e.g.LookupOutsideCardForEffect(id)
			}
			if !ok {
				return ""
			}
			return kind(card)
		})
		if sets := prefixSubsets(order, c.ChooseMin, c.ChooseMax, e.opts.MaxExpansionPerSource, coveringScanBudget, allow); len(sets) > 0 {
			return sets
		}
	}
	return nil
}

// smallestSetScanBudget is how many sets smallestSetsPerCard tests for one
// candidate before it gives up on it. Every set of up to four cards out of
// the first eight in the covering order is under it.
const smallestSetScanBudget = 512

// smallestSetsPerCard is Options.SmallestSetPerCard (#8408). An optional
// choose_cards prompt with a set rule ("exile any number of cards from your
// graveyard with four or more card types among them") is offered by the
// ordinary walk the first accepted set of each size in pool order, which
// for a rule most prefixes meet is one prefix of the graveyard per size: a
// card deep in the pool is on offer only with every card before it. With a
// ranking, the best-ranked candidates each get, first and inside the cap,
// the smallest set the rule accepts that holds them: the candidate, then
// the rest of the pool one card of each card type first, so that the walk
// meets a covering set within its first few cards. A candidate the rule
// accepts on its own adds nothing, so a rule that only bars some sets
// (Eerie Ultimatum's "with different names") keeps the walk's big sets.
// Up to half the cap goes
// to these sets, and the walk's own fill the rest. The sets are legal ones
// a walk with a big enough cap would reach; they only move inside it.
// Without the option or a ranking, sets is returned as it is.
func (e *enumerator) smallestSetsPerCard(c *game.PendingChoice, sets [][]uuid.UUID) [][]uuid.UUID {
	limit := e.opts.MaxExpansionPerSource
	if !e.opts.SmallestSetPerCard || e.opts.OrderTargets == nil || c.ChooseMin != 0 || limit < 2 ||
		!e.g.ChooseCardsHasSetRuleLocked(c) || len(c.ChooseCards) < 2 {
		return sets
	}
	typeKey := func(id uuid.UUID) string {
		card, ok := e.g.LookupCardForEffect(id)
		if !ok {
			card, ok = e.g.LookupOutsideCardForEffect(id)
		}
		if !ok {
			return ""
		}
		return kindKey(card.Effective().Types)
	}
	hi := c.ChooseMax
	if hi <= 0 || hi > len(c.ChooseCards) {
		hi = len(c.ChooseCards)
	}
	var out [][]uuid.UUID
	for _, want := range e.mostValuableFirst(c.ChooseCards) {
		if len(out) >= limit/2 {
			break
		}
		rest := make([]uuid.UUID, 0, len(c.ChooseCards)-1)
		for _, id := range c.ChooseCards {
			if id != want {
				rest = append(rest, id)
			}
		}
		order := append([]uuid.UUID{want}, oneOfEachKindFirst(rest, typeKey)...)
		found := prefixSubsets(order, 1, hi, 1, smallestSetScanBudget, func(set []uuid.UUID) bool {
			return slices.Contains(set, want) && e.g.ChooseCardsPickLegalLocked(c, set)
		})
		// A card the rule accepts alone is left to the walk: there the
		// rule ("with different names", "one of each permanent type")
		// rewards a big set, and the walk's own sets are the big ones.
		if len(found) == 1 && len(found[0]) > 1 && !holdsSameSet(out, found[0]) {
			out = append(out, found[0])
		}
	}
	if len(out) == 0 {
		return sets
	}
	for _, set := range sets {
		if len(out) >= limit {
			break
		}
		if !holdsSameSet(out, set) {
			out = append(out, set)
		}
	}
	return out
}

// holdsSameSet reports whether sets holds set's cards in any order.
func holdsSameSet(sets [][]uuid.UUID, set []uuid.UUID) bool {
	for _, s := range sets {
		if len(s) != len(set) {
			continue
		}
		same := true
		for _, id := range set {
			if !slices.Contains(s, id) {
				same = false
				break
			}
		}
		if same {
			return true
		}
	}
	return false
}

// kindKey is the word lists as one key, whatever order each is in.
func kindKey(lists ...[]string) string {
	var b strings.Builder
	for _, words := range lists {
		words = slices.Clone(words)
		slices.Sort(words)
		b.WriteString(strings.Join(words, ","))
		b.WriteByte('|')
	}
	return b.String()
}

// oneOfEachKindFirst reorders pool so that the first card of every kind
// comes before the second card of any. Ties keep pool order.
func oneOfEachKindFirst(pool []uuid.UUID, kind func(uuid.UUID) string) []uuid.UUID {
	seen := make(map[string]int)
	rank := make(map[uuid.UUID]int, len(pool))
	for _, id := range pool {
		k := kind(id)
		rank[id] = seen[k]
		seen[k]++
	}
	out := slices.Clone(pool)
	slices.SortStableFunc(out, func(a, b uuid.UUID) int { return rank[a] - rank[b] })
	return out
}

// prefixSubsets returns up to `limit` subsets of size lo..hi that `allow`
// accepts, testing every subset of the pool's first m cards before any that
// uses card m+1, and at most `budget` subsets in all.
func prefixSubsets(pool []uuid.UUID, lo, hi, limit, budget int, allow func([]uuid.UUID) bool) [][]uuid.UUID {
	var out [][]uuid.UUID
	scanned := 0
	done := func() bool { return len(out) >= limit || scanned >= budget }
	// rec fills cur[:k] from pool[:m]; cur[k:] is already chosen.
	var rec func(m, k int, cur []uuid.UUID)
	rec = func(m, k int, cur []uuid.UUID) {
		if k == 0 {
			scanned++
			if allow(cur) {
				out = append(out, slices.Clone(cur))
			}
			return
		}
		for i := k - 1; i < m && !done(); i++ {
			cur[k-1] = pool[i]
			rec(i, k-1, cur)
		}
	}
	for m := range pool {
		for k := max(lo, 1); k <= min(hi, m+1) && !done(); k++ {
			cur := make([]uuid.UUID, k)
			cur[k-1] = pool[m]
			rec(m, k-1, cur)
		}
	}
	return out
}

// canonicalOrders returns the identity permutation and, when there
// is more than one element, its reverse. Enough for a bot; a human
// keeps the drag-to-reorder UI.
func canonicalOrders(n int) [][]int {
	if n == 0 {
		return [][]int{{}}
	}
	id := make([]int, n)
	for i := range id {
		id[i] = i
	}
	if n == 1 {
		return [][]int{id}
	}
	rev := make([]int, n)
	for i := range rev {
		rev[i] = n - 1 - i
	}
	return [][]int{id, rev}
}

// triggerOrders is the CR 603.3b orderings a seat is offered: every
// permutation of three triggers or fewer, and for a longer batch the
// collected order, its reverse, and each trigger moved first and moved
// last (at most 2n+2), which is the choice that usually matters. The
// collected order stays first, so a bot that takes the first ordering
// is unchanged. canonicalOrders' two were "enough for a bot", but an
// agent seat (ADR 0122) plays as a player and has no drag-to-reorder:
// an arena agent with three landfall triggers could not put the one it
// wanted first.
//
// For n of 4 or more the only repeats are the first trigger moved first
// and the last moved last, which are the collected order, so they are
// left out as they are built (#9310: the list was deduplicated by
// formatting every order, which was half of a 320-trigger prompt's
// view). TestTriggerOrdersMatchTheDeduplicatedList pins the list.
func triggerOrders(n int) [][]int {
	if n <= 3 {
		return permutations(n)
	}
	out := canonicalOrders(n)
	for i := 0; i < n; i++ {
		if i > 0 {
			first := make([]int, 0, n)
			first = append(first, i)
			for j := 0; j < n; j++ {
				if j != i {
					first = append(first, j)
				}
			}
			out = append(out, first)
		}
		if i < n-1 {
			last := make([]int, 0, n)
			for j := 0; j < n; j++ {
				if j != i {
					last = append(last, j)
				}
			}
			out = append(out, append(last, i))
		}
	}
	return out
}

// triggerOrderCount is len(triggerOrders(n)), without building them.
func triggerOrderCount(n int) int {
	if n <= 3 {
		c := 1
		for i := 2; i <= n; i++ {
			c *= i
		}
		return c
	}
	return 2 * n
}

// permutations lists every ordering of 0..n-1, the identity first.
func permutations(n int) [][]int {
	if n == 0 {
		return [][]int{{}}
	}
	var out [][]int
	var rec func(cur []int, used []bool)
	rec = func(cur []int, used []bool) {
		if len(cur) == n {
			out = append(out, append([]int(nil), cur...))
			return
		}
		for i := 0; i < n; i++ {
			if !used[i] {
				used[i] = true
				rec(append(cur, i), used)
				used[i] = false
			}
		}
	}
	rec(nil, make([]bool, n))
	return out
}

// protectiveShieldDivision is the division a player protecting
// themselves makes (ADR 0108 §7 decision 6): the damage to the player
// first, then to each creature that would die of its event, the one that
// needs the least to survive first, given just enough to survive; what
// is left goes to the rest in the order the events were opened. It
// always adds up to the charge, so the engine accepts it.
func (e *enumerator) protectiveShieldDivision(p *game.DivideShieldPrompt) map[uuid.UUID]int {
	out := make(map[uuid.UUID]int, len(p.Entries))
	left := p.Charge
	give := func(id uuid.UUID, want, cap int) {
		n := min(want, cap-out[id], left)
		if n > 0 {
			out[id] += n
			left -= n
		}
	}
	type dying struct {
		id   uuid.UUID
		need int
		cap  int
	}
	var creatures []dying
	for _, en := range p.Entries {
		if en.TargetIsPlayer {
			give(en.ID, en.Amount, en.Amount)
			continue
		}
		if c := findBattlefield(e.g, en.Target); c != nil && c.IsCreature() {
			if need := en.Amount - (c.LethalDamageThreshold() - c.DamageMarked) + 1; need > 0 {
				creatures = append(creatures, dying{id: en.ID, need: need, cap: en.Amount})
			}
		}
	}
	sort.SliceStable(creatures, func(i, j int) bool { return creatures[i].need < creatures[j].need })
	for _, d := range creatures {
		if d.need <= left {
			give(d.id, d.need, d.cap)
		}
	}
	for _, en := range p.Entries {
		give(en.ID, en.Amount, en.Amount)
	}
	return out
}

// sameShieldDivision reports whether two divisions give every entry the
// same share.
func sameShieldDivision(a, b map[uuid.UUID]int) bool {
	for id, n := range a {
		if b[id] != n {
			return false
		}
	}
	for id, n := range b {
		if a[id] != n {
			return false
		}
	}
	return true
}

// shieldDivisionLabel says what a division prevents: "3 of Goblin
// Guide's to you, 1 of Pyroclasm's to Grizzly Bears".
func shieldDivisionLabel(p *game.DivideShieldPrompt, dist map[uuid.UUID]int) string {
	var parts []string
	for _, en := range p.Entries {
		n := dist[en.ID]
		if n == 0 {
			continue
		}
		to := en.TargetName
		if en.TargetIsPlayer {
			to = "player " + to
		}
		parts = append(parts, fmt.Sprintf("%d of %s's to %s", n, en.SourceName, to))
	}
	if len(parts) == 0 {
		return "prevent nothing"
	}
	return "prevent " + strings.Join(parts, ", ")
}

// DamageShare is one blocker's share of a DamageSplit.
type DamageShare struct {
	BlockerID uuid.UUID
	Amount    int
}

// DamageSplit is the canonical answer to a damage-assignment prompt.
type DamageSplit struct {
	// Assignments is every blocker's share: the killed blockers first,
	// then the survivor that takes what is left over, then the rest at
	// 0. Every blocker of the frame appears once.
	Assignments []DamageShare
	// TrampleTo is what goes on to the player or permanent the
	// attacker is attacking (CR 702.19b).
	TrampleTo int
	// Lethal is the damage the split counts as lethal for each blocker,
	// indexed like the frame's BlockerIDs: 1 from deathtouch (CR
	// 702.2c), else toughness less the damage already marked, never
	// below 1.
	Lethal []int
	// CoversLethal is true when the power is enough to assign lethal
	// damage to every blocker. The split then has no real choice left
	// in it (#2956): every blocker gets its lethal damage, and the rest
	// goes over with trample, or onto the last blocker without.
	CoversLethal bool
}

// CanonicalDamageSplit is the first split the enumerator offers for a
// damage-assignment prompt: the one that kills the most the attacker's
// power can buy (#2692). The bots answer with it, and the view ships it
// to the chooser as the prompt's pre-filled answer and, when it covers
// lethal for every blocker, as the answer the client may send for them
// (#2956, ADR 0147). DamageSplits adds the other meaningful divisions
// after it (#3620).
//
// CR 510.1c divides a blocked creature's damage among its blockers "as
// its controller chooses among them", and CR 510.1d does the same for
// a blocker dividing among the attackers it blocks. Neither has an
// order, so which of them die is the chooser's pick: any set whose
// lethal damage (1 from deathtouch, CR 702.2c, else toughness less the
// damage already marked) adds up to no more than the power.
// KillingSet picks that set. Power enough to assign lethal to every
// blocker does so (#2956): a trampler puts the rest on the player it is
// attacking (CR 702.19b), and anything else puts it on the last
// blocker.
//
// The killed blockers come first, then the survivor that takes what is
// left over, then the rest at 0, so the answer is also lethal down its
// own order.
//
// Caller must hold g's lock (read or write).
func CanonicalDamageSplit(g *game.Game, c *game.PendingChoice) (DamageSplit, bool) {
	pl, ok := planDamage(g, c)
	if !ok {
		return DamageSplit{}, false
	}
	return pl.canonical()
}

// maxDamageSplitBlockers is the most blockers whose kill sets
// DamageSplits enumerates (2^n masks); a bigger block keeps the
// canonical split alone, as KillingSet falls back to the declared order
// past killingSetExact.
const maxDamageSplitBlockers = 8

// maxDamageSplits bounds the moves one damage-assignment prompt offers.
const maxDamageSplits = 12

// OfferedDamageSplit is one answer to a damage-assignment prompt with
// a label that says who takes what.
type OfferedDamageSplit struct {
	Split DamageSplit
	Label string
}

// DamageSplits is every split the enumerator offers for a
// damage-assignment prompt (#3620), the canonical one first. CR
// 510.1c-d let the chooser divide the damage however they like, so
// which blockers die is a real choice, but the space is a partition of
// the power, not a list, so the offer is the meaningful divisions: each
// MAXIMAL set of blockers that can all be assigned lethal damage at
// once (no further blocker fits in what is left), with the remainder on
// one survivor. Survivors that are the same creature to the attacker
// (equal lethal damage and equal kill value) count once.
//
// Power enough to assign lethal to every blocker has nothing left to
// choose (#2956): there is one split, and a trampler's remainder goes
// over. Past maxDamageSplitBlockers blockers, or maxDamageSplits
// answers, the rest are dropped.
//
// Caller must hold g's lock (read or write).
func DamageSplits(g *game.Game, c *game.PendingChoice) []OfferedDamageSplit {
	// S10-19, Butcher Orgg: the damage it would assign anyway first, then
	// all of it to the defending player, then lethal on one creature with
	// the rest to that player.
	if pl, ok := planDamage(g, c); ok && pl.f.AmongDefender {
		return pl.amongDefenderSplits()
	}
	// #6192, Cunning Giant: all of it to what it attacks (the canonical
	// answer, what it would do anyway), or all of it to one creature.
	if pl, ok := planDamage(g, c); ok && pl.f.OneCreature {
		un := pl.unblocked()
		out := []OfferedDamageSplit{{Split: un, Label: pl.label(un)}}
		for i := range pl.f.BlockerIDs {
			s := DamageSplit{Lethal: pl.cost}
			for j, other := range pl.f.BlockerIDs {
				share := DamageShare{BlockerID: other}
				if j == i {
					share.Amount = pl.f.AttackerPower
				}
				s.Assignments = append(s.Assignments, share)
			}
			out = append(out, OfferedDamageSplit{Split: s, Label: pl.label(s)})
		}
		return out
	}
	out := damageSplitsAmongBlockers(g, c)
	pl, ok := planDamage(g, c)
	if !ok || !pl.f.AsThoughUnblocked || len(out) == 0 {
		return out
	}
	// CR 510.1c, Wolverine, Claws Out: "as though it weren't blocked" is
	// one more answer, the whole power on what the attacker attacks.
	un := pl.unblocked()
	for _, o := range out {
		if splitKey(o.Split) == splitKey(un) {
			return out
		}
	}
	return append(out, OfferedDamageSplit{Split: un, Label: pl.label(un)})
}

// damageSplitsAmongBlockers is DamageSplits' divisions among the blockers.
func damageSplitsAmongBlockers(g *game.Game, c *game.PendingChoice) []OfferedDamageSplit {
	pl, ok := planDamage(g, c)
	if !ok {
		return nil
	}
	canon, ok := pl.canonical()
	if !ok {
		return nil
	}
	out := []OfferedDamageSplit{{Split: canon, Label: pl.label(canon)}}
	n := len(pl.f.BlockerIDs)
	if pl.covers || n < 2 || n > maxDamageSplitBlockers {
		return out
	}
	seen := map[string]bool{splitKey(canon): true}
	type cand struct {
		split DamageSplit
		value int
	}
	type sig struct{ cost, value int }
	var cands []cand
	for mask := 0; mask < 1<<n; mask++ {
		sum, val := 0, 0
		okMask := true
		for i := 0; i < n && okMask; i++ {
			if mask&(1<<i) != 0 {
				if pl.value[i] == 0 {
					okMask = false
				}
				sum += pl.cost[i]
				val += pl.value[i]
			}
		}
		if !okMask || sum > pl.f.AttackerPower {
			continue
		}
		maximal := true
		for i := 0; i < n; i++ {
			if mask&(1<<i) == 0 && pl.value[i] > 0 && sum+pl.cost[i] <= pl.f.AttackerPower {
				maximal = false
				break
			}
		}
		if !maximal {
			continue
		}
		kill := make([]bool, n)
		for i := range kill {
			kill[i] = mask&(1<<i) != 0
		}
		sinks := map[sig]bool{}
		for i := 0; i < n; i++ {
			if kill[i] || sinks[sig{pl.cost[i], pl.value[i]}] {
				continue
			}
			sinks[sig{pl.cost[i], pl.value[i]}] = true
			if sp, ok := pl.build(kill, i); ok {
				cands = append(cands, cand{sp, val})
			}
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].value > cands[j].value })
	for _, cd := range cands {
		if len(out) >= maxDamageSplits {
			break
		}
		k := splitKey(cd.split)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, OfferedDamageSplit{Split: cd.split, Label: pl.label(cd.split)})
	}
	return out
}

// splitKey identifies a split by what each blocker takes, ignoring the
// order the shares are listed in.
func splitKey(s DamageSplit) string {
	parts := make([]string, 0, len(s.Assignments))
	for _, a := range s.Assignments {
		parts = append(parts, fmt.Sprintf("%s=%d", a.BlockerID, a.Amount))
	}
	sort.Strings(parts)
	return strings.Join(parts, ",") + fmt.Sprintf("|%d", s.TrampleTo)
}

// splitPlan is what a damage-assignment prompt costs: each blocker's
// lethal damage and what killing it is worth.
type splitPlan struct {
	g       *game.Game
	f       *game.DamageAssignmentFrame
	cost    []int
	value   []int
	covers  bool
	trample bool
	// chooser is the seat the split's labels are written for: a
	// face-down blocker it may not look at is not named (#7407).
	chooser uuid.UUID
}

func planDamage(g *game.Game, c *game.PendingChoice) (splitPlan, bool) {
	if c == nil || c.DamageAssignment == nil {
		return splitPlan{}, false
	}
	f := c.DamageAssignment
	n := len(f.BlockerIDs)
	attacker := findBattlefield(g, f.AttackerID)
	pl := splitPlan{g: g, f: f, cost: make([]int, n), value: make([]int, n), chooser: c.Chooser}
	need := 0
	for i, id := range f.BlockerIDs {
		pl.cost[i] = 1
		if b := findBattlefield(g, id); b != nil {
			if !f.HasDeathtouch {
				// #3665, CR 702.19b: lethal counts the damage other
				// creatures have been assigned to it in this step,
				// which is held, not marked, until the step is dealt.
				pl.cost[i] = max(b.LethalDamageThreshold()-b.DamageMarked-g.HeldCombatDamageToForEffect(id), 1)
			}
			pl.value[i] = killValue(g, b, attacker)
		}
		need += pl.cost[i]
	}
	pl.covers = n > 0 && need <= f.AttackerPower
	pl.trample = f.AllowTrample && !f.BlockerDivides
	// ADR 0224: a banding division is the receiving side's own choice
	// (CR 702.22j-k), and which of its own creatures dies is never
	// decided for it: no "covers lethal", so the client never sends the
	// suggestion unasked.
	if f.Banding {
		pl.covers = false
	}
	// #6192: Cunning Giant's choice is a real one (a creature or the
	// player), so it is never sent unasked either.
	if f.OneCreature {
		pl.covers = false
	}
	// S10-19: so is Butcher Orgg's (a creature or the player, blocked or
	// not).
	if f.AmongDefender {
		pl.covers = false
		pl.trample = false
	}
	return pl, true
}

// amongDefenderUsual is, for Butcher Orgg's prompt (S10-19), the damage
// the attacker would assign without its ability: all of it to the
// attacked planeswalker or battle (UsualTarget) or to the player it
// attacks when unblocked; when blocked, lethal on each live blocker in
// order and the rest on the attacked permanent when it is listed (a
// trampler), else on the last blocker.
func (pl splitPlan) amongDefenderUsual() DamageSplit {
	f := pl.f
	out := DamageSplit{Lethal: pl.cost}
	amount := make([]int, len(f.BlockerIDs))
	var live []int
	usual := -1
	for i, id := range f.BlockerIDs {
		if f.UsualTarget != uuid.Nil && id == f.UsualTarget {
			usual = i
			continue
		}
		if b := findBattlefield(pl.g, id); b != nil && b.IsBlockingAttacker(f.AttackerID) {
			live = append(live, i)
		}
	}
	switch {
	case len(live) == 0 && usual >= 0:
		amount[usual] = f.AttackerPower
	case len(live) == 0:
		out.TrampleTo = f.AttackerPower
	default:
		remaining := f.AttackerPower
		for _, i := range live {
			give := min(pl.cost[i], remaining)
			amount[i] = give
			remaining -= give
		}
		if remaining > 0 {
			sink := live[len(live)-1]
			if usual >= 0 {
				sink = usual
			}
			amount[sink] += remaining
		}
	}
	out.Assignments = make([]DamageShare, 0, len(f.BlockerIDs))
	for i, id := range f.BlockerIDs {
		out.Assignments = append(out.Assignments, DamageShare{BlockerID: id, Amount: amount[i]})
	}
	return out
}

// amongDefenderSplits is every answer offered for Butcher Orgg's prompt
// (S10-19): the usual one, all of it to the defending player, and lethal
// on one creature with the rest to the defending player, each once.
func (pl splitPlan) amongDefenderSplits() []OfferedDamageSplit {
	f := pl.f
	var out []OfferedDamageSplit
	seen := map[string]bool{}
	add := func(s DamageSplit) {
		if k := splitKey(s); !seen[k] && len(out) < maxDamageSplits {
			seen[k] = true
			out = append(out, OfferedDamageSplit{Split: s, Label: pl.label(s)})
		}
	}
	add(pl.amongDefenderUsual())
	add(pl.unblocked())
	for i, id := range f.BlockerIDs {
		if f.UsualTarget != uuid.Nil && id == f.UsualTarget {
			continue
		}
		s := DamageSplit{Lethal: pl.cost}
		give := min(pl.cost[i], f.AttackerPower)
		for j, other := range f.BlockerIDs {
			share := DamageShare{BlockerID: other}
			if j == i {
				share.Amount = give
			}
			s.Assignments = append(s.Assignments, share)
		}
		s.TrampleTo = f.AttackerPower - give
		add(s)
	}
	return out
}

// canonical is the split that kills the most the power can buy, or,
// for a banding division (ADR 0224), the one that loses the chooser the
// least (protective).
func (pl splitPlan) canonical() (DamageSplit, bool) {
	if pl.f.Banding {
		return pl.protective()
	}
	// #6192: an unblocked Cunning Giant's damage goes where it would
	// anyway unless its controller says otherwise.
	if pl.f.OneCreature {
		return pl.unblocked(), true
	}
	// S10-19: so does Butcher Orgg's.
	if pl.f.AmongDefender {
		return pl.amongDefenderUsual(), true
	}
	n := len(pl.f.BlockerIDs)
	if n == 0 && pl.f.AsThoughUnblocked && pl.f.AttackerPower > 0 {
		// Every blocker has left combat: nothing to divide among, so the
		// damage Wolverine may still assign is all of it to the player.
		return pl.unblocked(), true
	}
	kill := KillingSet(pl.cost, pl.value, pl.f.AttackerPower)
	if pl.covers {
		for i := range kill {
			kill[i] = true
		}
	}
	// sink takes whatever is left: the survivor worth most, else the
	// last blocker killed.
	sink := -1
	for i := 0; i < n; i++ {
		if !kill[i] && (sink < 0 || pl.value[i] > pl.value[sink]) {
			sink = i
		}
	}
	if sink < 0 {
		sink = n - 1
	}
	return pl.build(kill, sink)
}

// protective is the banding chooser's split (CR 702.22j-k, ADR 0224):
// the damage lands on the chooser's own creatures, so the split that
// loses the least. One creature the damage cannot destroy (worth 0 to
// the source: indestructible, or protected from it) takes all of it.
// Otherwise, when every creature can take a share short of lethal, the
// damage is spread so none dies; and when it can't, all of it goes on
// the one creature worth least, which is the only one lost. Killing one
// creature absorbs any amount, so no answer loses fewer.
func (pl splitPlan) protective() (DamageSplit, bool) {
	f := pl.f
	n := len(f.BlockerIDs)
	if n == 0 {
		return DamageSplit{}, false
	}
	amount := make([]int, n)
	sink := -1
	for i := 0; i < n; i++ {
		if pl.value[i] == 0 {
			sink = i
			break
		}
	}
	if sink < 0 {
		spare := 0
		for i := 0; i < n; i++ {
			spare += pl.cost[i] - 1
		}
		if f.AttackerPower <= spare {
			left := f.AttackerPower
			for i := 0; i < n && left > 0; i++ {
				take := min(pl.cost[i]-1, left)
				amount[i] = take
				left -= take
			}
		} else {
			for i := 0; i < n; i++ {
				if sink < 0 || pl.value[i] < pl.value[sink] {
					sink = i
				}
			}
		}
	}
	if sink >= 0 {
		amount[sink] = f.AttackerPower
	}
	out := DamageSplit{Lethal: pl.cost, CoversLethal: false}
	out.Assignments = make([]DamageShare, 0, n)
	for i, id := range f.BlockerIDs {
		out.Assignments = append(out.Assignments, DamageShare{BlockerID: id, Amount: amount[i]})
	}
	return out, true
}

// unblocked is the split that assigns the whole power as though the
// attacker weren't blocked (CR 510.1c): nothing on any blocker, all of
// it on the player or permanent it is attacking.
func (pl splitPlan) unblocked() DamageSplit {
	out := DamageSplit{Lethal: pl.cost, CoversLethal: pl.covers, TrampleTo: pl.f.AttackerPower}
	out.Assignments = make([]DamageShare, 0, len(pl.f.BlockerIDs))
	for _, id := range pl.f.BlockerIDs {
		out.Assignments = append(out.Assignments, DamageShare{BlockerID: id})
	}
	return out
}

// build is the split that assigns lethal damage to each blocker in
// kill and the rest to sink (or, for a trampler that covers every
// blocker, to the player or permanent it is attacking).
func (pl splitPlan) build(kill []bool, sink int) (DamageSplit, bool) {
	f := pl.f
	n := len(f.BlockerIDs)
	remaining := f.AttackerPower
	amount := make([]int, n)
	for i := range f.BlockerIDs {
		if kill[i] {
			amount[i] = pl.cost[i]
			remaining -= pl.cost[i]
		}
	}
	out := DamageSplit{Lethal: pl.cost, CoversLethal: pl.covers}
	if remaining > 0 {
		switch {
		case pl.trample && pl.covers:
			out.TrampleTo = remaining
		case n > 0:
			amount[sink] += remaining
		default:
			return DamageSplit{}, false
		}
	}
	out.Assignments = make([]DamageShare, 0, n)
	add := func(i int) {
		out.Assignments = append(out.Assignments, DamageShare{BlockerID: f.BlockerIDs[i], Amount: amount[i]})
	}
	for i := range f.BlockerIDs {
		if kill[i] {
			add(i)
		}
	}
	if sink >= 0 && !kill[sink] {
		add(sink)
	}
	for i := range f.BlockerIDs {
		if !kill[i] && i != sink {
			add(i)
		}
	}
	if len(out.Assignments) == 0 && out.TrampleTo == 0 && f.AttackerPower > 0 {
		return DamageSplit{}, false
	}
	return out, true
}

// label says who takes what, so a seat choosing between splits sees
// the difference: "3 to Tidus (lethal), 3 to Gatta".
func (pl splitPlan) label(s DamageSplit) string {
	if pl.f.AsThoughUnblocked && s.TrampleTo == pl.f.AttackerPower && !slices.ContainsFunc(s.Assignments, func(a DamageShare) bool { return a.Amount != 0 }) {
		return fmt.Sprintf("%d to what it is attacking, as though unblocked", s.TrampleTo)
	}
	idx := make(map[uuid.UUID]int, len(pl.f.BlockerIDs))
	for i, id := range pl.f.BlockerIDs {
		idx[id] = i
	}
	var parts []string
	for _, a := range s.Assignments {
		if a.Amount == 0 {
			continue
		}
		name := "a blocker"
		if b := findBattlefield(pl.g, a.BlockerID); b != nil {
			name = visibleName(pl.g, b, pl.chooser)
		}
		part := fmt.Sprintf("%d to %s", a.Amount, name)
		if i, ok := idx[a.BlockerID]; ok && a.Amount >= pl.cost[i] && pl.value[i] > 0 {
			part += " (lethal)"
		}
		parts = append(parts, part)
	}
	if s.TrampleTo > 0 && pl.f.AmongDefender {
		parts = append(parts, fmt.Sprintf("%d to the defending player", s.TrampleTo))
	} else if s.TrampleTo > 0 {
		parts = append(parts, fmt.Sprintf("%d trample over", s.TrampleTo))
	}
	if len(parts) == 0 {
		return "no damage"
	}
	return strings.Join(parts, ", ")
}

// killValue is what destroying blocker b is worth to the attacker's
// controller when deciding which blockers to kill: one for the kill,
// plus its power and toughness. Zero when the damage cannot destroy
// it: an indestructible creature, or one with protection from the
// attacker, whose damage is prevented (CR 702.16e).
// heuristic.orderedKills prices a kill the same way from the view, so
// a bot's combat plan and the split it is offered agree.
func killValue(g *game.Game, b, attacker *game.Card) int {
	if game.IsIndestructible(b) {
		return 0
	}
	if attacker != nil && game.HasProtection(b) && game.ProtectedFrom(g, b, game.SourceCharacteristics(attacker)) {
		return 0
	}
	return 1 + b.CurrentPower() + max(b.CurrentToughness(), 0)
}

// killingSetExact is the most blockers KillingSet searches exactly;
// past it, it falls back to the declared order.
const killingSetExact = 16

// KillingSet is the 0/1 knapsack behind a damage assignment: the set
// of blockers, by index, whose costs fit in power with the most total
// value. Ties go to the cheaper set, then to the one that kills the
// earlier-declared blockers, so the answer is deterministic. A blocker
// worth nothing is never in it. Past killingSetExact blockers it
// kills down the declared order while the power lasts. Exported for
// heuristic.orderedKills, which must predict the same kills.
func KillingSet(cost, value []int, power int) []bool {
	n := len(cost)
	out := make([]bool, n)
	if n > killingSetExact {
		for i := range cost {
			if value[i] > 0 && cost[i] <= power {
				out[i] = true
				power -= cost[i]
			}
		}
		return out
	}
	best, bestValue, bestCost, bestKey := 0, 0, 0, 0
	for mask := 1; mask < 1<<n; mask++ {
		v, c, key := 0, 0, 0
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				v += value[i]
				c += cost[i]
				key |= 1 << (n - 1 - i)
			}
		}
		if c > power || v == 0 {
			continue
		}
		if v > bestValue || (v == bestValue && (c < bestCost || (c == bestCost && key > bestKey))) {
			best, bestValue, bestCost, bestKey = mask, v, c, key
		}
	}
	for i := 0; i < n; i++ {
		out[i] = best&(1<<i) != 0
	}
	return out
}

// combinationsRefs is combinations over TargetRefs, including the
// empty set when lo is 0. `keys` is a clause's set-rule keys: no set
// with two picks sharing a difference key (#1559), holding two
// sameness keys (#1807) or totalling more than a total rule allows
// (#4616) is built. Zero for every clause without a rule.
func combinationsRefs(cands []game.TargetRef, lo, hi, limit int, keys setRuleKeys) [][]game.TargetRef {
	var out [][]game.TargetRef
	if lo == 0 {
		out = append(out, nil)
	}
	start := lo
	if start < 1 {
		start = 1
	}
	if hi > len(cands) {
		hi = len(cands)
	}
	for k := start; k <= hi && len(out) < limit; k++ {
		var rec func(s int, cur []game.TargetRef)
		rec = func(s int, cur []game.TargetRef) {
			if len(out) >= limit {
				return
			}
			if len(cur) == k {
				out = append(out, append([]game.TargetRef(nil), cur...))
				return
			}
			for i := s; i < len(cands); i++ {
				if keys.breaks(cur, cands[i]) {
					continue
				}
				rec(i+1, append(cur, cands[i]))
			}
		}
		rec(0, nil)
	}
	return out
}

// colorAnswers orders a colour prompt's options by what the card said
// it will DO with the answer (#986). One ordering function, shared with
// the `choose_color` projection so a bot's move list and a human's
// buttons are in the same order; see color_order.go for the arms and
// for why this is a function rather than an Options hook.
func (e *enumerator) colorAnswers(c *game.PendingChoice) []string {
	return OrderColorOptionsLocked(e.g, e.seat, c.ColorOptions, c.ColorPurpose)
}

// creatureTypeAnswersCap bounds the creature types offered for one
// prompt. Enough to name every tribe a real Commander board runs, few
// enough that a random policy still lands on a sensible one.
const creatureTypeAnswersCap = 5

// creatureTypeFallback answers a creature-type prompt on a board with
// no creatures on it. Any canonical type is accepted; Human is the
// most-printed, so it is the likeliest to matter later.
const creatureTypeFallback = "Human"

// creatureTypeAnswers ranks the creature types among the creatures
// this seat controls on the battlefield, most common first and then
// alphabetically so the list is stable across calls.
//
// Changelings count for nothing here: every type is theirs, so they
// say nothing about which tribe the board is.
func (e *enumerator) creatureTypeAnswers() []string {
	counts := map[string]int{}
	for i := range e.g.Battlefield.Cards {
		c := &e.g.Battlefield.Cards[i]
		if c.Controller != e.seat || !c.IsCreature() || game.HasAllCreatureTypes(c) {
			continue
		}
		for _, t := range game.CreatureTypesOf(c) {
			if canon, ok := game.CanonicalCreatureType(t); ok {
				counts[canon]++
			}
		}
	}
	types := make([]string, 0, len(counts))
	for t := range counts {
		types = append(types, t)
	}
	sort.Slice(types, func(i, j int) bool {
		if counts[types[i]] != counts[types[j]] {
			return counts[types[i]] > counts[types[j]]
		}
		return types[i] < types[j]
	})
	// ADR 0122 §6.2: every canonical type is a legal answer, so a
	// request for this prompt alone lists the vocabulary after the
	// board's own — about 300 types, under ExpandCeiling.
	if e.opts.expanding() {
		seen := make(map[string]bool, len(types))
		for _, t := range types {
			seen[t] = true
		}
		for _, t := range game.AllCreatureTypes {
			if !seen[t] {
				seen[t] = true
				types = append(types, t)
			}
		}
	}
	if limit := e.capOr(creatureTypeAnswersCap); len(types) > limit {
		types = types[:limit]
	}
	if len(types) == 0 {
		types = []string{creatureTypeFallback}
	}
	// Every canonical type the list does not offer is an answer the
	// cap left out, and the count is exact: the resolver accepts each.
	if left := len(game.AllCreatureTypes) - creatureTypesOffered(types); left > 0 {
		e.noteCut(CapCreatureTypes, left, false)
	}
	return types
}

// creatureTypeAnswersFor is creatureTypeAnswers less the types the
// prompt refuses (ADR 0160's 2026-10-15 amendment: Artificial
// Evolution's "can't be Wall", and the word being replaced). Never
// empty: with every board answer refused it offers the first canonical
// type the prompt allows, so the seat always has a move.
func (e *enumerator) creatureTypeAnswersFor(c *game.PendingChoice) []string {
	var types []string
	if harmed, ok := e.chosenTypeHarms(c); ok {
		types = e.harmedCreatureTypeAnswers(harmed)
	} else {
		types = e.creatureTypeAnswers()
	}
	if len(c.ExcludedTypes) == 0 {
		return types
	}
	out := types[:0:0]
	for _, t := range types {
		if !slices.Contains(c.ExcludedTypes, t) {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		for _, t := range game.AllCreatureTypes {
			if !slices.Contains(c.ExcludedTypes, t) {
				out = append(out, t)
				break
			}
		}
	}
	return out
}

// chosenTypeHarms reports whether the prompt's source removes the
// creatures of the type named (#7757, game.Sweep.OfChosenType:
// Extinction, Witch's Vengeance, Outbreak, Tsabo's Decree), and whose
// creatures it reaches: the players the asking item targets (Tsabo's
// Decree), or else every player. False for every other source: Door of
// Destinies, Cavern of Souls and Kindred Dominance want the chooser's
// own tribe.
func (e *enumerator) chosenTypeHarms(c *game.PendingChoice) (reached []uuid.UUID, ok bool) {
	if c.Source == uuid.Nil {
		return nil, false
	}
	src := findCardAnywhere(e.g, c.Source)
	if src == nil || !game.CardPurposeOfPtr(src).Sweep.OfChosenType {
		return nil, false
	}
	return c.AskedPlayerTargets(), true
}

// harmedTypeWeight is what one creature counts for when a type is ranked
// by what naming it removes: one for the body and one per mana value, so
// a commander outweighs a token.
func harmedTypeWeight(c *game.Card) int {
	return 1 + c.ManaValue()
}

// harmedCreatureTypeAnswers ranks the answers to a prompt whose source
// removes the chosen type's creatures (#7757). The candidates are the
// types among the opponents' creatures that the effect reaches (reached
// names the players it reaches; nil is every player), each scored by
// the weight of the opponents' creatures of it it removes less the
// weight of the chooser's own, best first and then alphabetically.
// A type that hits nothing of the chooser's own and none of theirs is
// offered after the types that gain, so a seat with no good answer can
// name one that costs it nothing; types that cost more than they take
// come last. Changelings are of every type (CR 702.73a), so each one is
// counted against every candidate.
func (e *enumerator) harmedCreatureTypeAnswers(reached []uuid.UUID) []string {
	reaches := func(p uuid.UUID) bool { return len(reached) == 0 || slices.Contains(reached, p) }
	score := map[string]int{}
	onBoard := map[string]bool{}
	changelings := 0
	for i := range e.g.Battlefield.Cards {
		c := &e.g.Battlefield.Cards[i]
		if !c.IsCreature() || !reaches(c.Controller) {
			continue
		}
		w := harmedTypeWeight(c)
		if c.Controller == e.seat {
			w = -w
		}
		if game.HasAllCreatureTypes(c) {
			changelings += w
			continue
		}
		for _, t := range game.CreatureTypesOf(c) {
			canon, ok := game.CanonicalCreatureType(t)
			if !ok {
				continue
			}
			onBoard[canon] = true
			if c.Controller != e.seat {
				if _, seen := score[canon]; !seen {
					score[canon] = 0
				}
			}
		}
	}
	// Score only the opponents' types, but count every creature of each.
	for t := range score {
		score[t] = changelings
	}
	for i := range e.g.Battlefield.Cards {
		c := &e.g.Battlefield.Cards[i]
		if !c.IsCreature() || !reaches(c.Controller) || game.HasAllCreatureTypes(c) {
			continue
		}
		w := harmedTypeWeight(c)
		if c.Controller == e.seat {
			w = -w
		}
		seen := map[string]bool{}
		for _, t := range game.CreatureTypesOf(c) {
			if canon, ok := game.CanonicalCreatureType(t); ok && !seen[canon] {
				seen[canon] = true
				if _, cand := score[canon]; cand {
					score[canon] += w
				}
			}
		}
	}
	types := make([]string, 0, len(score)+1)
	for t := range score {
		types = append(types, t)
	}
	sort.Slice(types, func(i, j int) bool {
		if score[types[i]] != score[types[j]] {
			return score[types[i]] > score[types[j]]
		}
		return types[i] < types[j]
	})
	// The harmless answer: the first canonical type no reached creature
	// has, worth the changelings alone (nothing at all without them),
	// placed after every type worth more.
	for _, t := range game.AllCreatureTypes {
		if onBoard[t] {
			continue
		}
		at := sort.Search(len(types), func(i int) bool { return score[types[i]] < changelings })
		types = slices.Insert(types, at, t)
		break
	}
	if e.opts.expanding() {
		seen := make(map[string]bool, len(types))
		for _, t := range types {
			seen[t] = true
		}
		for _, t := range game.AllCreatureTypes {
			if !seen[t] {
				types = append(types, t)
			}
		}
	}
	if limit := e.capOr(creatureTypeAnswersCap); len(types) > limit {
		types = types[:limit]
	}
	if left := len(game.AllCreatureTypes) - creatureTypesOffered(types); left > 0 {
		e.noteCut(CapCreatureTypes, left, false)
	}
	return types
}

// creatureTypesOffered counts the canonical types among the answers.
func creatureTypesOffered(types []string) int {
	n := 0
	for _, t := range types {
		if _, ok := game.CanonicalCreatureType(t); ok {
			n++
		}
	}
	return n
}

// cardNameAnswersCap bounds the card names offered for one
// choose_card_name prompt. Small for the reason the creature-type cap
// is small, and smaller: the list is a judgement call ("what is worth
// naming") rather than a vocabulary, and a random policy taking the
// first offer should be taking a good one.
const cardNameAnswersCap = 5

// cardNameFallback answers a card-name prompt on a board with nothing
// worth naming. CR 201.2 accepts any card name, and a Needle that
// named the card it is stapled to restricts nothing — which is the
// honest answer to "there was nothing to point this at" and keeps the
// list non-empty, so the prompt can always be cleared.
const cardNameFallback = "Pithing Needle"

// cardNameAnswers ranks the card names worth naming for a
// choose_card_name prompt (#1210): the names on OPPONENTS'
// battlefields that actually have an activated ability, because that
// is the only thing a Pithing Needle or a Phyrexian Revoker does
// anything about.
//
// Ordered by how many such permanents carry the name (a table with
// two copies of one thing is saying something) and then
// alphabetically, so the list is stable across calls.
//
// PUBLIC zones only, and the battlefield is the only one that matters
// — a name in a hand is hidden, and a name in a graveyard has no
// ability anybody can activate.
func (e *enumerator) cardNameAnswers(c *game.PendingChoice) []string {
	if c != nil && len(c.NameVocabulary) > 0 {
		// S8-03: a closed vocabulary. Every name in it is legal and no
		// other is; the cap keeps the move list short.
		names := append([]string(nil), c.NameVocabulary...)
		if limit := e.capOr(cardNameAnswersCap); len(names) > limit {
			e.noteCut(CapCardNames, len(names)-limit, false)
			names = names[:limit]
		}
		return names
	}
	if c != nil && c.CreatureCardName {
		return e.creatureCardNameAnswers(c)
	}
	chooser := e.seat
	if c != nil && c.Chooser != uuid.Nil {
		chooser = c.Chooser
	}
	counts := map[string]int{}
	for i := range e.g.Battlefield.Cards {
		card := &e.g.Battlefield.Cards[i]
		if card.Controller == chooser || card.FaceDown || card.Name == "" {
			continue
		}
		// #1997: a prompt that refuses a basic land card's name (Null
		// Chamber, CR 201.4a) is never offered one. A basic has a mana
		// ability, so it would otherwise rank here.
		if c != nil && c.NotBasicLandName && game.IsBasicLandCardName(card.Name) {
			continue
		}
		// S8-12: a prompt that asks for a nonland card name (Mise) is never
		// offered a land's.
		if c != nil && c.NonlandCardName && !game.CardNameChoiceAccepts(c, card.Name) {
			continue
		}
		if len(game.ActivatedAbilitiesForCard(*card)) == 0 &&
			len(game.ManaAbilitiesForCard(*card)) == 0 {
			continue
		}
		counts[card.Name]++
	}
	names := make([]string, 0, len(counts))
	for n := range counts {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if counts[names[i]] != counts[names[j]] {
			return counts[names[i]] > counts[names[j]]
		}
		return names[i] < names[j]
	})
	if limit := e.capOr(cardNameAnswersCap); len(names) > limit {
		// ADR 0122 §6.2: exact — each ranked name was a suggestion the
		// cap dropped. The open set past them is the move's `value`.
		e.noteCut(CapCardNames, len(names)-limit, false)
		names = names[:limit]
	}
	if len(names) == 0 {
		return []string{cardNameFallback}
	}
	return names
}

// creatureCardNameFallback answers a "choose a creature card name"
// prompt on a board with no creature card to name: a creature card
// every card database has.
const creatureCardNameFallback = "Grizzly Bears"

// creatureCardNameAnswers is cardNameAnswers for a prompt that asks for a
// creature card name (#6097, Psychic Paper): the names of the creature
// cards on the battlefield, the chooser's own first (the name Psychic
// Paper gives is most often one the table already reads as harmless),
// then alphabetically, each one the prompt accepts
// (game.CardNameChoiceAccepts). PUBLIC zones only, like the general list.
func (e *enumerator) creatureCardNameAnswers(c *game.PendingChoice) []string {
	chooser := e.seat
	if c.Chooser != uuid.Nil {
		chooser = c.Chooser
	}
	own := map[string]bool{}
	seen := map[string]bool{}
	var names []string
	for i := range e.g.Battlefield.Cards {
		card := &e.g.Battlefield.Cards[i]
		if card.FaceDown || card.Name == "" || card.IsToken() || !card.IsCreature() {
			continue
		}
		if card.Controller == chooser {
			own[card.Name] = true
		}
		if seen[card.Name] || !game.CardNameChoiceAccepts(c, card.Name) {
			continue
		}
		seen[card.Name] = true
		names = append(names, card.Name)
	}
	sort.Slice(names, func(i, j int) bool {
		if own[names[i]] != own[names[j]] {
			return own[names[i]]
		}
		return names[i] < names[j]
	})
	if limit := e.capOr(cardNameAnswersCap); len(names) > limit {
		e.noteCut(CapCardNames, len(names)-limit, false)
		names = names[:limit]
	}
	if len(names) == 0 {
		return []string{creatureCardNameFallback}
	}
	return names
}

// collectionAnswers is the answers an outside_collection prompt offers
// (ADR 0198): sets of the prompt's suggested card names, of every size
// from the floor (at least one) to the ceiling, each one the engine
// accepts (CollectionPickLegalLocked), at most MaxExpansionPerSource of
// them. A suggestion list holds a few names, so the expansion is small;
// sets of more than two are not offered (no card asks for more than
// two, and the human picker reaches any set).
func (e *enumerator) collectionAnswers(g *game.Game, c *game.PendingChoice) [][]string {
	names := c.CollectionSuggestions
	lo, hi := max(c.ChooseMin, 1), min(c.ChooseMax, 2)
	limit := e.capOr(e.opts.MaxExpansionPerSource)
	var out [][]string
	try := func(set []string) bool {
		if len(out) >= limit {
			return false
		}
		if g.CollectionPickLegalLocked(c, set) {
			out = append(out, set)
		}
		return true
	}
	if lo <= 1 && hi >= 1 {
		for _, n := range names {
			if !try([]string{n}) {
				return out
			}
		}
	}
	if lo <= 2 && hi >= 2 {
		for i := range names {
			for j := i + 1; j < len(names); j++ {
				if !try([]string{names[i], names[j]}) {
					return out
				}
			}
		}
	}
	// "Any number" (Spawnsire of Ulamog's cast, #3955): the whole
	// suggestion list is one more answer, which is the set a bot that
	// paid {20} wants and the pairs above would never reach.
	if hi = min(c.ChooseMax, len(names)); hi > 2 && lo <= hi {
		try(append([]string(nil), names[:hi]...))
	}
	return out
}

// sourceControllerSuffix is a choose_source candidate's controller, for
// the move label: " (Bob's)". The controller of a permanent, a spell or a
// card in a public zone is public. Empty when the card cannot be found.
func sourceControllerSuffix(g *game.Game, id uuid.UUID) string {
	c := findCardAnywhere(g, id)
	if c == nil {
		obj, ok := g.DamageSourceObjectLocked(id)
		if !ok {
			return ""
		}
		c = &obj
	}
	return " (" + choiceSeatName(g, c.Controller) + "'s)"
}

// damageSourceName is a choose_source candidate's name for the seat: an
// emblem or a token that has ceased to exist is in no zone cardNameFor
// reads (#9707).
func damageSourceName(g *game.Game, id, seat uuid.UUID) string {
	if findCardAnywhere(g, id) == nil {
		if obj, ok := g.DamageSourceObjectLocked(id); ok {
			return obj.Name
		}
	}
	return cardNameFor(g, id, seat)
}

// choiceSeatName names a seat for a prompt label, falling back to
// "another player" for a seat the table no longer carries. Seat names
// are public (they are on every GameView), so a label may say one.
func choiceSeatName(g *game.Game, id uuid.UUID) string {
	if p := playerByID(g, id); p != nil && p.Name != "" {
		return p.Name
	}
	return "another player"
}

// cardSetPickPool is a card-set prompt's candidate list in the ORDER
// the enumerator should spend its expansion budget on — #1014's
// ordering hooks, reaching the three resolution-time picks (#1214).
//
// It matters because `allowedSubsets` walks the pool by index and
// stops at MaxExpansionPerSource: what the pool starts with is what
// survives the cap, and what survives the cap is the whole move list a
// policy gets to choose between. On a four-permanent board nothing is
// lost; on a real one, the set containing the card that matters simply
// is not offered, and no policy can pick a move it was never shown.
//
// WHICH HOOK, per kind — and the two hooks point OPPOSITE ways
// (legal.Options):
//
//   - their_permanents ranks somebody ELSE's board by what matters on
//     it, which is exactly Options.OrderTargets' question: "the part
//     of the board that matters" first, so the top of it reaches the
//     cap. reveal_pick is the same question about cards rather than
//     permanents — an opponent deciding which of your four tutored
//     cards you get is reading them the way they would read a board to
//     aim a removal spell.
//   - own_permanents ranks the seat's OWN permanents by what it would
//     miss least, which is Options.OrderCostFuel's question. Scapeshift
//     sacrificing any number of lands is a seat spending its own
//     board, and a policy handed OrderTargets there would keep its
//     worst land and sacrifice its best. The exception is an optional
//     pick that also offers permanents that are not the seat's at all
//     (Duneblast), which spends nothing it names: anyonesPermanentsPool.
//
// choose_cards and untap_choice are deliberately left in engine order.
// Neither hook asks their question — one is usually a hand, and the
// other is CR 502.3's own determination, where the cap solver in the
// engine has already decided what is legal. The exception is a
// choose_cards over cards still in the seat's own library, a look
// (Dig Through Time): which of them the seat wants is OrderSearch's
// question (#8264).
//
// A caller with neither hook set — every caller but a bot seat — gets
// the engine's own order back, byte for byte.
func (e *enumerator) cardSetPickPool(c *game.PendingChoice) []uuid.UUID {
	switch c.Kind {
	case game.PendingChoiceTheirPermanents, game.PendingChoiceRevealPick, game.PendingChoiceChooseSource:
		// choose_source (ADR 0107 §6) asks which source is the threat,
		// which is OrderTargets' question about somebody else's board.
		return e.mostValuableFirst(c.ChooseCards)
	case game.PendingChoiceOwnPermanents, game.PendingChoiceEntryDiscardFromHand, game.PendingChoiceEntrySacrifice:
		if c.Kind == game.PendingChoiceOwnPermanents && c.ChooseMin == 0 {
			if pool, ok := e.anyonesPermanentsPool(c); ok {
				return pool
			}
		}
		// ADR 0098: a discard or a sacrifice SPENDS what it names, so
		// the cheapest cards come first and survive the budget.
		return e.cheapestFuelFirst(c.ChooseCards)
	case game.PendingChoiceRingBearer:
		// ADR 0114 §7: the seat's own creatures, best Ring-bearer
		// first — the opposite end from own_permanents'.
		return e.bestRingBearerFirst(c.ChooseCards)
	case game.PendingChoiceChooseCards:
		if c.AnyPlayerOffer != nil && c.AnyPlayerOffer.EachLife > 0 {
			return e.offerLegPool(c)
		}
		if c.ChooseDestination == game.ChooseUntap {
			return e.bestUntapFirst(c.ChooseCards)
		}
		if c.ChooseDestination == game.ChoosePhaseOut {
			// #8313: what is threatened first (phase_out_order.go).
			return e.threatenedFirst(c.ChooseCards)
		}
		if e.seatLibraryLook(c.ChooseCards) {
			// #8264: a look at the seat's own library (Dig Through Time's
			// seven, two taken) asks a search's question, which cards the
			// seat wants most, so OrderSearch ranks it and the best pairs
			// survive the cap.
			return e.bestSearchFirst(c.ChooseCards)
		}
	case game.PendingChoiceProliferate, game.PendingChoiceEntryChoosePermanents:
		// #2525: permanents AND seats, the engine's suggestion first so
		// its members survive MaxExpansionPerSource (and withSuggestedFirst
		// offers the whole suggested set regardless). ADR 0170's entry
		// choice has no seats and the same suggestion.
		return proliferatePool(c)
	}
	return c.ChooseCards
}

// anyonesPermanentsPool orders an optional own_permanents pick that ranges
// over other players' permanents too: Duneblast's "choose up to one
// creature; destroy the rest" (#7485). Such a pick is not a cost, so
// cheapest first is the wrong end: twelve opposing tokens filled the cap
// and the chooser's own best creature was never offered. The most valuable
// of the chooser's and of everyone else's take turns, the chooser's first,
// so the best of both survive the cap.
//
// ok is false when no candidate belongs to somebody else. A permanent the
// chooser owns under another player's control does not count as one:
// Phenomenon Investigators' "return a nonland permanent you own to your
// hand" offers those and is still a cost.
func (e *enumerator) anyonesPermanentsPool(c *game.PendingChoice) ([]uuid.UUID, bool) {
	var own, others []uuid.UUID
	foreign := false
	for _, id := range c.ChooseCards {
		card := findBattlefield(e.g, id)
		if card != nil && card.Controller == e.seat {
			own = append(own, id)
			continue
		}
		others = append(others, id)
		foreign = foreign || (card != nil && card.Owner != e.seat)
	}
	if !foreign {
		return nil, false
	}
	if e.opts.OrderTargets == nil {
		return c.ChooseCards, true
	}
	own, others = e.mostValuableFirst(own), e.mostValuableFirst(others)
	out := make([]uuid.UUID, 0, len(c.ChooseCards))
	for i := range max(len(own), len(others)) {
		if i < len(own) {
			out = append(out, own[i])
		}
		if i < len(others) {
			out = append(out, others[i])
		}
	}
	return out, true
}

// offerLegPool is a per-object any-player offer leg's candidates in the
// order the expansion budget should be spent on (ADR 0187 §7): the
// chooser's own objects that no earlier seat chose, then their own that
// someone already did, then everyone else's. Within a group the most
// valuable come first (OrderTargets), so the cap keeps the objects worth
// paying for.
func (e *enumerator) offerLegPool(c *game.PendingChoice) []uuid.UUID {
	chosen := make(map[uuid.UUID]bool)
	for _, earlier := range c.EarlierPermanentChoicesForEffect() {
		for _, id := range earlier.Cards {
			chosen[id] = true
		}
	}
	var fresh, taken, others []uuid.UUID
	for _, id := range c.ChooseCards {
		card := findBattlefield(e.g, id)
		switch {
		case card == nil || card.Controller != e.seat:
			others = append(others, id)
		case chosen[id]:
			taken = append(taken, id)
		default:
			fresh = append(fresh, id)
		}
	}
	out := make([]uuid.UUID, 0, len(c.ChooseCards))
	for _, group := range [][]uuid.UUID{fresh, taken, others} {
		out = append(out, e.mostValuableFirst(group)...)
	}
	return out
}

// offerLegLabel names one answer of a per-object any-player offer leg:
// "Cleansing: pay 3 life for Forest, Island, Plains". A land an earlier
// seat already pays for is called out, because paying for it too is
// paying twice for nothing: "(Alice also pays for Forest)".
func offerLegLabel(g *game.Game, c *game.PendingChoice, set []uuid.UUID, name string, seat uuid.UUID) string {
	names := make([]string, 0, len(set))
	for _, id := range set {
		names = append(names, cardNameFor(g, id, seat))
	}
	label := name + ": pay " + strconv.Itoa(len(set)*c.AnyPlayerOffer.EachLife) + " life for " + strings.Join(names, ", ")
	for _, earlier := range c.EarlierPermanentChoicesForEffect() {
		var also []string
		for _, id := range set {
			if slices.Contains(earlier.Cards, id) {
				also = append(also, cardNameFor(g, id, seat))
			}
		}
		if len(also) > 0 {
			label += " (" + choiceSeatName(g, earlier.Seat) + " also pays for " + strings.Join(also, ", ") + ")"
		}
	}
	return label
}

// proliferatePool is a proliferate prompt's candidates, permanents then
// seats, with the engine's suggested members leading each group.
func proliferatePool(c *game.PendingChoice) []uuid.UUID {
	suggested := make(map[uuid.UUID]bool, len(c.ChooseSuggested))
	for _, id := range c.ChooseSuggested {
		suggested[id] = true
	}
	out := make([]uuid.UUID, 0, len(c.ChooseCards))
	for _, want := range []bool{true, false} {
		for _, group := range [][]uuid.UUID{c.ChooseCards, c.ChoosePlayers} {
			for _, id := range group {
				if suggested[id] == want {
					out = append(out, id)
				}
			}
		}
	}
	return out
}

// withSuggestedFirst puts a proliferate prompt's suggested set at the
// head of its offered sets, whatever the subset walk reached (#2525).
//
// Every subset of the candidates is an acceptable answer, so what the
// move list has to guarantee is not legality but REACH: on a board with
// a dozen countered permanents the walk stops at the expansion cap
// long before it builds the large set a policy wants, and a bot that
// cannot name the suggested pick would be choosing between a handful of
// small ones. The set is run past the engine's own acceptance check
// like any other, and an empty suggestion offers nothing here (the
// empty answer is already the AlwaysLegal move above).
func withSuggestedFirst(g *game.Game, c *game.PendingChoice, sets [][]uuid.UUID) [][]uuid.UUID {
	if len(c.ChooseSuggested) == 0 || !g.ChooseCardsPickLegalLocked(c, c.ChooseSuggested) {
		return sets
	}
	same := func(a, b []uuid.UUID) bool {
		if len(a) != len(b) {
			return false
		}
		in := make(map[uuid.UUID]bool, len(a))
		for _, id := range a {
			in[id] = true
		}
		for _, id := range b {
			if !in[id] {
				return false
			}
		}
		return true
	}
	out := make([][]uuid.UUID, 0, len(sets))
	out = append(out, append([]uuid.UUID(nil), c.ChooseSuggested...))
	for _, set := range sets {
		if !same(set, c.ChooseSuggested) {
			out = append(out, set)
		}
	}
	return out
}

// bestRingBearerFirst orders a ring_bearer prompt's candidates by the
// seat's Options.OrderRingBearer, highest first, on a fresh slice. A
// no-op without the hook.
func (e *enumerator) bestRingBearerFirst(pool []uuid.UUID) []uuid.UUID {
	if e.opts.OrderRingBearer == nil || len(pool) < 2 {
		return pool
	}
	out := append([]uuid.UUID(nil), pool...)
	score := make(map[uuid.UUID]float64, len(out))
	for _, id := range out {
		score[id] = e.opts.OrderRingBearer(TargetCandidate{ID: id})
	}
	sort.SliceStable(out, func(i, j int) bool { return score[out[i]] > score[out[j]] })
	return out
}

// mostValuableFirst is orderCandidates for a plain ID list: the same
// hook, the same stable descending sort, on a fresh slice because the
// pool comes from the engine and must not be reordered under it.
func (e *enumerator) mostValuableFirst(pool []uuid.UUID) []uuid.UUID {
	if e.opts.OrderTargets == nil || len(pool) < 2 {
		return pool
	}
	out := append([]uuid.UUID(nil), pool...)
	score := make(map[uuid.UUID]float64, len(out))
	for _, id := range out {
		score[id] = e.opts.OrderTargets(TargetCandidate{ID: id})
	}
	sort.SliceStable(out, func(i, j int) bool { return score[out[i]] > score[out[j]] })
	return out
}

// anyPlayerVerbs are a pay_unless's two move words, `pay` (the payment
// itself: "pay {2}", "take 6 damage") and "decline". On a link of an
// any-player offer (ADR 0150 §6) both say whose effect the payment is
// about, so a model can price it: "pay {2} to stop Bob's Rhystic
// Tutor", "decline (let Bob's Rhystic Tutor happen)".
func anyPlayerVerbs(g *game.Game, c *game.PendingChoice, pay string, seat uuid.UUID) (string, string) {
	offer := c.AnyPlayerOffer
	if offer == nil {
		return pay, "decline"
	}
	whose := playerName(g, offer.Controller) + "'s " + cardNameFor(g, c.Source, seat)
	if offer.HelpsController {
		return pay + " to keep " + whose, "decline (" + whose + " goes)"
	}
	return pay + " to stop " + whose, "decline (let " + whose + " happen)"
}

// payNamingNothingVerbs are anyPlayerVerbs for a payment that names no
// cards: energy, life, damage (ADR 0150 §3: "take 6 damage", since the
// payer is dealt it rather than paying it) or nothing, where the card's
// own words name the answer ("let them have the card").
func payNamingNothingVerbs(g *game.Game, c *game.PendingChoice, a *game.PayAction, seat uuid.UUID) (string, string) {
	pay := "pay " + c.PayCost
	switch a.Kind {
	case game.PayActionDamage:
		pay = "take " + c.PayCost
	case game.PayActionNothing:
		pay = "yes"
		if c.AcceptLabel != "" {
			pay = strings.ToLower(c.AcceptLabel[:1]) + c.AcceptLabel[1:]
		}
	}
	return anyPlayerVerbs(g, c, pay, seat)
}

// addSearchZoneSubsets answers the zone question of "search your graveyard,
// hand, and/or library" (#5408, CR 701.23): every non-empty subset of the
// three zones. Searching all three is the always-legal answer; a subset
// without the library is the one that leaves it unshuffled.
func (e *enumerator) addSearchZoneSubsets(c *game.PendingChoice, reason string, base func() choiceParams) {
	zones := []string{game.SearchZoneLibrary, game.SearchZoneGraveyard, game.SearchZoneHand}
	for mask := 7; mask >= 1; mask-- {
		var picked []string
		for i, z := range zones {
			if mask&(1<<i) != 0 {
				picked = append(picked, z)
			}
		}
		p := base()
		p.SearchZones = picked
		label := reason + ": search your " + strings.Join(picked, ", ")
		if mask == 7 {
			e.addAlwaysLegalChoice(c, label, p)
			continue
		}
		e.addChoice(c, label+" only", p)
	}
}

// repeatedPayments are the payments that name one option for every pick
// (#6189, CR 702.24a): one set per option, that option `count` times.
// None for count < 2, where the plain combinations already cover it.
func repeatedPayments(pool []uuid.UUID, count int) [][]uuid.UUID {
	if count < 2 {
		return nil
	}
	out := make([][]uuid.UUID, 0, len(pool))
	for _, id := range pool {
		set := make([]uuid.UUID, count)
		for i := range set {
			set[i] = id
		}
		out = append(out, set)
	}
	return out
}

// totalPowerPayments are the total-power sacrifices (#6187) the
// enumerator offers from `pool` (in the engine's payment order): the
// first permanents in that order until their powers reach `total`, and
// the most powerful first until they do. Duplicates are dropped, and
// none is offered when the whole pool falls short (CR 118.3).
func totalPowerPayments(g *game.Game, pool []uuid.UUID, total int) [][]uuid.UUID {
	take := func(order []uuid.UUID) []uuid.UUID {
		sum := 0
		var out []uuid.UUID
		for _, id := range order {
			p := g.AltTappedPowerForEffect(id)
			if p <= 0 {
				continue
			}
			out = append(out, id)
			if sum += p; sum >= total {
				return out
			}
		}
		return nil
	}
	first := take(pool)
	if first == nil {
		return nil
	}
	biggest := append([]uuid.UUID(nil), pool...)
	sort.SliceStable(biggest, func(i, j int) bool {
		return g.AltTappedPowerForEffect(biggest[i]) > g.AltTappedPowerForEffect(biggest[j])
	})
	second := take(biggest)
	out := [][]uuid.UUID{first}
	if !sameIDSet(first, second) {
		out = append(out, second)
	}
	return out
}

// sameIDSet reports whether a and b hold the same ids, in any order.
func sameIDSet(a, b []uuid.UUID) bool {
	if len(a) != len(b) {
		return false
	}
	in := make(map[uuid.UUID]bool, len(a))
	for _, id := range a {
		in[id] = true
	}
	for _, id := range b {
		if !in[id] {
			return false
		}
	}
	return true
}

// cardNameMoveValue is a card-name answer's `value`: the open set it is one
// point of, or none for a closed vocabulary (S8-03), whose answers are only
// the names the move list offers.
func cardNameMoveValue(closed bool, kind string) *MoveValue {
	if closed {
		return nil
	}
	return &MoveValue{Kind: kind}
}
