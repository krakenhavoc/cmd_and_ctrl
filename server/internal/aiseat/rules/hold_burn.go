package rules

import (
	"encoding/json"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// HoldBurnMaxDamage and HoldBurnSafeLife bound a burn spell at an
// opponent's face for RuleHoldBurn: at most this much damage, leaving
// the opponent above this much life. Far from dead, a burn spell is
// worth more in hand. tiers.holdsIdleBurn checks a heuristic Config
// against them.
const (
	HoldBurnMaxDamage = 5
	HoldBurnSafeLife  = 10
)

// holdBurn is RuleHoldBurn's test (#7533): a quiet window of another
// player's turn in which every move but the pass and floating mana
// casts a plain burn instant at something that does not call for it.
//
// Nothing is lost by the pass. The stack is empty and nobody is
// fighting, so there is nothing to answer, and an instant that stays in
// hand is on offer again in the next window (CR 117.1a). That covers
// what a player would say. The filter's contract is stricter: the
// heuristic has to pass for every board this function lets through. It
// does, move by move:
//
//   - Burn at an opposing creature is removal the heuristic holds for a
//     better moment whatever its price (holdsRemoval), and a held cast
//     is never taken. It releases one for a creature in combat with the
//     bot, one whose marked damage makes the kill, and a token maker
//     about to win through a creature-enters payoff. Any attacker or
//     blocker, marked damage on a target, and any such payoff escalate,
//     and so does a permanent whose drains outside combat took the seat's
//     life over the last round (#10034).
//   - Burn at an opponent's face is worth DamageToOpponent a point,
//     weighed by the opposition weights, less the card. Below
//     HoldBurnMaxDamage points that is under the bar for an instant at
//     any table size. The premiums that lift it are for a seat in danger
//     (HoldBurnSafeLife) and for a kill, so a target the damage would
//     leave at or under that line escalates.
//   - Burn at the bot itself or its own creature is a loss on top of the
//     card. A creature whose control passes each upkeep is the exception
//     and escalates.
//
// "Plain" is what keeps those three complete: an instant from the seat's
// own hand for mana alone, whose declared purpose is a fixed amount of
// damage to one target and nothing else. X, modes, kicker, any other
// cost, flashback and an undeclared card all escalate, since each adds a
// term to the price.
//
// The heuristic also remembers things between windows, and a window it
// is not asked about is one it does not remember. In a window let
// through here that is only the held card (heldMemo), read when an
// opponent's tax trigger resolves. That trigger was on the stack first,
// where this rule never applies, so the heuristic has been asked again
// by then. The bot's own turn, where it notes its library count, is left
// out for this reason, and so are the creature-enters payoffs it notes
// for later.
//
// It reads the seat's own filtered view only.
func holdBurn(in aiseat.Input) bool {
	v := &in.View
	me := in.Seat.String()
	if !quietWindow(v, me) {
		return false
	}
	seats := make(map[string]*protocol.PlayerView, len(v.Seats))
	hand := map[string]*protocol.CardView{}
	for i := range v.Seats {
		s := &v.Seats[i]
		seats[s.ID] = s
		for j := range s.Hand.Cards {
			// An opponent's hand holds only what is revealed to the seat.
			c := &s.Hand.Cards[j]
			if paysOnCreatureEnter(c) {
				return false
			}
			if s.ID == me {
				hand[c.InstanceID] = c
			}
		}
	}
	if seats[me] == nil {
		return false
	}
	// #10034 (aiseat/seen_loss.go): a permanent whose drains took the
	// seat's life last round is one the heuristic releases a held kill at.
	seen := aiseat.SeenLossBySource(v, seats[me].Seat)
	bf := make(map[string]*protocol.CardView, len(v.Battlefield.Cards))
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.AttackingTarget != "" || c.BlockingTarget != "" || len(c.BlockingTargets) > 0 || paysOnCreatureEnter(c) {
			return false
		}
		if c.Controller != me && seats[me].Life > 0 && seen[c.InstanceID] >= seats[me].Life {
			return false
		}
		bf[c.InstanceID] = c
	}
	casts := 0
	for i := range in.Moves {
		m := &in.Moves[i]
		switch m.Kind {
		case legal.KindPass, legal.KindMana:
			continue
		case legal.KindCast:
		default:
			return false
		}
		t, card, ok := plainCast(m, hand)
		if !ok {
			return false
		}
		damage, ok := plainBurn(card)
		if !ok || !waitsFor(t, damage, me, seats, bf) {
			return false
		}
		casts++
	}
	return casts > 0
}

// quietWindow reports whether v is a window of another player's turn
// with an empty stack, outside the combat steps, and not the end step
// before the seat's own turn, when an instant's mana is free to spend. A
// team's shared turn is each teammate's own (CR 805.4a, ADR 0248 §7).
func quietWindow(v *protocol.GameView, me string) bool {
	as := v.Turn.ActiveSeat
	if as < 0 || as >= len(v.Seats) || takesTurnOf(v, me, as) {
		return false
	}
	if len(v.StackItems) > 0 || len(v.Stack.Cards) > 0 || len(v.PendingChoices) > 0 {
		return false
	}
	// The safe life total is stated for a game of 40 life or less.
	if v.Settings != nil && v.Settings.StartingLife > 40 {
		return false
	}
	switch v.Turn.Step {
	case "upkeep", "draw", "precombat_main", "begin_combat", "end_combat", "postcombat_main":
		return true
	case "end":
		next := v.Turn.NextSeat
		return next != nil && *next >= 0 && *next < len(v.Seats) && !takesTurnOf(v, me, *next)
	}
	return false
}

// takesTurnOf reports whether the turn of the seat at index turnSeat is
// also me's: its own, or its team's shared one.
func takesTurnOf(v *protocol.GameView, me string, turnSeat int) bool {
	for i := range v.Seats {
		if v.Seats[i].ID == me {
			return v.TakesTurnOf(i, turnSeat)
		}
	}
	return false
}

// burnTarget is a cast's one target.
type burnTarget struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Slot int    `json:"slot"`
	Mode int    `json:"mode"`
}

// plainCast is the hand card and the one target of a cast that names
// nothing else and costs only mana.
func plainCast(m *legal.Move, hand map[string]*protocol.CardView) (burnTarget, *protocol.CardView, bool) {
	if m.ResolutionCast != "" || m.ControlledPlay != "" || !costsManaOnly(m.Cost) {
		return burnTarget{}, nil, false
	}
	var params map[string]json.RawMessage
	if json.Unmarshal(m.Params, &params) != nil {
		return burnTarget{}, nil, false
	}
	var id, zone string
	var targets []burnTarget
	for k, raw := range params {
		var err error
		switch k {
		case "instance_id":
			err = json.Unmarshal(raw, &id)
		case "targets":
			err = json.Unmarshal(raw, &targets)
		case "from_zone":
			err = json.Unmarshal(raw, &zone)
		case "auto_tap", "strict":
		default:
			// Anything else the cast announces is a choice or a cost.
			return burnTarget{}, nil, false
		}
		if err != nil {
			return burnTarget{}, nil, false
		}
	}
	card := hand[id]
	if card == nil || (zone != "" && zone != "hand") || len(targets) != 1 || targets[0].Slot != 0 || targets[0].Mode != 0 {
		return burnTarget{}, nil, false
	}
	return targets[0], card, true
}

// costsManaOnly reports whether a move charges nothing but mana.
func costsManaOnly(c *legal.MoveCost) bool {
	if c == nil {
		return true
	}
	return c.Life == 0 && c.PhyrexianLife == 0 && c.TargetTaxLife == 0 && c.Loyalty == 0 && len(c.Counters) == 0 &&
		c.Hand == 0 && c.Energy == 0 && !c.Exert && !c.RevealHand && c.Mill == 0 && c.LibraryExile == 0 &&
		c.Poison == 0 && c.Blight == nil
}

// plainBurn is the damage of an instant whose declared purpose is a
// fixed amount of damage to its one target and nothing else.
func plainBurn(c *protocol.CardView) (int, bool) {
	t := strings.ToLower(c.TypeLine)
	if !strings.Contains(t, "instant") {
		return 0, false
	}
	for _, permanent := range []string{"creature", "artifact", "enchantment", "planeswalker", "battle", "land"} {
		if strings.Contains(t, permanent) {
			return 0, false
		}
	}
	if c.Purpose == nil || c.Purpose.Targets == nil || len(*c.Purpose.Targets) != 1 || c.Modes != nil || c.IsCommander || c.Unimplemented ||
		c.ExilePlay != nil || c.FlashbackCost != "" || c.JumpStartCost != "" || c.RetraceCost != "" || len(c.ManaAbilities) > 0 {
		return 0, false
	}
	p := *c.Purpose
	if p.Answers != nil && (len(*p.Answers) != 1 || (*p.Answers)[0] != "remove") {
		return 0, false
	}
	e := (*p.Targets)[0]
	p.Targets, p.Answers = nil, nil
	if p != (protocol.PurposeView{}) || e.Slot != 0 || e.Damage <= 0 || e != (protocol.TargetPurposeView{Damage: e.Damage}) {
		return 0, false
	}
	return e.Damage, true
}

// waitsFor reports whether damage at t can wait.
func waitsFor(t burnTarget, damage int, me string, seats map[string]*protocol.PlayerView, bf map[string]*protocol.CardView) bool {
	switch t.Kind {
	case "player":
		if t.ID == me {
			return true
		}
		s := seats[t.ID]
		return s != nil && damage <= HoldBurnMaxDamage && s.Life-damage > HoldBurnSafeLife
	case "card":
		c := bf[t.ID]
		if c == nil || !strings.Contains(strings.ToLower(c.TypeLine), "creature") {
			// A planeswalker or a battle has no hold to wait for.
			return false
		}
		if c.Controller == me {
			// #7840: an Alexios the bot owns can't attack it, so it
			// waits like any creature of the bot's.
			return c.Purpose == nil || !c.Purpose.ControlPassesEachUpkeep || c.Owner == me
		}
		return c.DamageMarked == 0
	}
	return false
}

// paysOnCreatureEnter reports whether c has a row that pays its
// controller when a creature enters.
func paysOnCreatureEnter(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if p := c.AbilityRows[i].Purpose; p != nil && p.CreatureEnterPayoff != nil {
			return true
		}
	}
	return false
}
