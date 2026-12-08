package game

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// dice_exchange.go — "If you would roll one or more six-sided dice, instead
// roll them and you may exchange one result with this creature's base power
// or base toughness." (Vedalken Squirrel-Whacker, #6479 S9-03; CR 614.1a,
// 613.4b, 706.2.)
//
// The replacement is data on the card's definition (DiceModifier.Exchange,
// read off the battlefield through CatalogDiceModifiers), so it ends with the
// permanent and adds no route from Game to a func. It is answered in the
// dice door after the dice are rolled and every chosen ignore is answered,
// and before the modify window: it is part of the roll, not a modifier of
// its result (CR 706.2b considers modifiers after it).
//
// The roller is asked once for every such permanent they control (one
// question lists each permanent's exchanges, so the roller orders them,
// CR 616.1). Choosing one exchanges that die's natural result with the
// creature's base power or base toughness as it stands after layer 7b (CR
// 208.4b): the die's natural result becomes that number, and a new layer-7b
// effect, pinned to the creature for as long as it is that object, sets the
// base power or toughness to the die's old natural result (CR 613.4b,
// 613.7: it has its own timestamp, so a later set effect or a counter lands
// on top). "Don't exchange" answers every permanent still waiting. The
// answered permanents ride the paused roll (diceRollPause.Exchanged), so a
// table waiting on the question is a restore point.

// The keyed prompt. An on-disk identity: never renamed, never reused.
const diceExchangeKey = "dice/exchange"

var diceExchangeThen OptionPickThen

func init() {
	diceExchangeThen = RegisterOptionPickThen(diceExchangeKey, diceExchangeAnswered)
}

// diceExchange is one exchange the roller may make.
type diceExchange struct {
	card      uuid.UUID
	die       int
	toughness bool
}

// diceExchangeOffersLocked lists the exchanges the roller may still make:
// every permanent they control with an unanswered Exchange for this kind
// of die, every die, power then toughness. None for the planar die (CR
// 706.7: it has no numerical result).
//
// Caller must hold g.mu.
func (g *Game) diceExchangeOffersLocked(p *diceRollPause) []diceExchange {
	if CatalogDiceModifiers == nil || g.Battlefield == nil || p.Roll.Planar || len(p.Rolls) == 0 || !g.playerInGameLocked(p.Roll.Player) {
		return nil
	}
	var out []diceExchange
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != p.Roll.Player || slices.Contains(p.Exchanged, c.InstanceID) || !IsCreaturePtr(c) {
			continue
		}
		key := catalogAbilityKeyOf(c)
		if key == "" {
			continue
		}
		if !slices.ContainsFunc(CatalogDiceModifiers(key), func(m DiceModifier) bool {
			return m.Exchange && (m.Sides == 0 || m.Sides == p.Roll.Sides)
		}) {
			continue
		}
		for die := range p.Rolls {
			if p.flipped(die) {
				continue
			}
			out = append(out, diceExchange{card: c.InstanceID, die: die}, diceExchange{card: c.InstanceID, die: die, toughness: true})
		}
	}
	return out
}

// askDiceExchangeLocked asks the roller which exchange to make, if any.
//
// Caller must hold g.mu (write).
func (g *Game) askDiceExchangeLocked(p diceRollPause, offers []diceExchange) error {
	g.RecomputeLayersIfStaleLocked()
	options := []ChoiceOption{{Label: "Don't exchange a result"}}
	carry := make([]uuid.UUID, 0, len(offers))
	nums := make([]int, 0, len(offers))
	for _, o := range offers {
		c := g.diceBattlefieldCardLocked(o.card)
		if c == nil {
			continue
		}
		what, base := "base power", c.BasePower()
		if o.toughness {
			what, base = "base toughness", c.BaseToughness()
		}
		options = append(options, ChoiceOption{
			Label: fmt.Sprintf("%s: exchange the %d (die %d) with its %s %d", c.Name, p.Rolls[o.die], o.die+1, what, base),
			Cards: []uuid.UUID{o.card},
		})
		carry = append(carry, o.card)
		t := 0
		if o.toughness {
			t = 1
		}
		nums = append(nums, o.die, t)
	}
	pause := p
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  p.Roll.Player,
		Source:   offers[0].card,
		Question: fmt.Sprintf("You rolled %s. You may exchange one result with a creature's base power or base toughness.", diceKindWord(p.Roll)),
		Options:  options,
		ThenKey:  diceExchangeThen,
		Carry:    carry,
		Nums:     nums,
		dice:     &pause,
	})
	return nil
}

// diceExchangeAnswered makes the chosen exchange, or answers every waiting
// permanent with "no", and goes on with the roll.
func diceExchangeAnswered(g *Game, r OptionPicked) error {
	if r.dice == nil {
		return nil
	}
	p := *r.dice
	i := r.Index - 1
	if r.Index <= 0 || i >= len(r.Carry) || 2*i+1 >= len(r.Nums) {
		exchanged := append([]uuid.UUID(nil), p.Exchanged...)
		for _, o := range g.diceExchangeOffersLocked(&p) {
			if !slices.Contains(exchanged, o.card) {
				exchanged = append(exchanged, o.card)
			}
		}
		p.Exchanged = exchanged
		return g.modifyDiceLocked(p)
	}
	card, die, toughness := r.Carry[i], r.Nums[2*i], r.Nums[2*i+1] == 1
	p.Exchanged = append(append([]uuid.UUID(nil), p.Exchanged...), card)
	c := g.diceBattlefieldCardLocked(card)
	if c == nil || die < 0 || die >= len(p.Rolls) || c.Controller != r.Chooser {
		return g.modifyDiceLocked(p)
	}
	g.RecomputeLayersIfStaleLocked()
	result := p.Rolls[die]
	mod, label := SetBasePowerMod(result), "base power"
	base := c.BasePower()
	if toughness {
		mod, label, base = SetBaseToughnessMod(result), "base toughness", c.BaseToughness()
	}
	g.registerScopedEffectLocked(card,
		[]AffectedObject{PinObject(card, c.EnteredBattlefieldAt)},
		[]Mod{mod}, g.PinnedTo(IndefiniteDuration(), card),
		fmt.Sprintf("%s — its %s became %d (exchanged with a die)", c.Name, label, result), timeNowUnixNano())
	p.setNatural(die, base)
	return g.modifyDiceLocked(p)
}
