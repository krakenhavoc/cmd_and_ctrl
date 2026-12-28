package game

import (
	"slices"

	"github.com/google/uuid"
)

// departed_prompts.go — a survivor's open prompt that lists something a
// player took with them when they left the game (CR 800.4a), for the kinds
// the general prunes don't reach (#9497's audit). An open prompt stops
// priority, so one with no legal answer left holds the table.
//
// Each kind is trimmed to what is left, and settled the way its own offer
// settles it when there is nothing to choose:
//
//   - the as-enters card choices (entry_sacrifice, entry_choose_permanents
//     and their siblings): the "you didn't" branch, and the entry goes on;
//   - aura_host: the Aura stays where it is (CR 303.4g);
//   - untap_choice: the rest of the untap step;
//   - retarget: that target stays (CR 115.7a), and the walk goes on;
//   - choose_protector: only the seats left are offered;
//   - a card pick with no live zone (choose_source, reveal_pick, some
//     choose_cards): the kind's drop action, as in pruneCardSetChoicesLocked.
//
// Every other kind either lists nothing, is trimmed by another sweep, or
// re-reads the board when it is answered; TestEveryChoiceKindSaysWhatADepartureLeaves
// holds the list.

// settleDepartedPromptsLocked looks at every open prompt after a player's
// objects have left the game. `gone` is every card that went. Runs once per
// player who leaves.
//
// Caller must hold g.mu, with the layers fresh.
func (g *Game) settleDepartedPromptsLocked(gone map[uuid.UUID]bool) {
	// Over a copy: settling one can queue, answer or withdraw another.
	for _, c := range slices.Clone(g.PendingChoices) {
		if c == nil || !slices.Contains(g.PendingChoices, c) {
			continue
		}
		var err error
		switch {
		case c.replacementResume != nil && g.pausedZoneChangeStaleLocked(c.replacementResume):
			// The entering card itself has gone:
			// pruneStaleZoneChangeChoicesLocked abandons the entry.
		case isEntryCardChoiceKind(c.Kind):
			err = g.settleDepartedEntryChoiceLocked(c)
		case c.Kind == PendingChoiceAuraHost:
			err = g.settleDepartedAuraHostLocked(c, gone)
		case c.Kind == PendingChoiceUntapChoice:
			err = g.settleDepartedUntapChoiceLocked(c, gone)
		case c.Kind == PendingChoiceRetarget:
			g.settleDepartedRetargetLocked(c, gone)
		case c.Kind == PendingChoiceChooseProtector:
			if left := g.seatsLeftLocked(c.PickTargetPlayers); len(left) > 0 {
				c.PickTargetPlayers = left
			}
		case isCardSetPickKind(c.Kind) && c.liveZone() == "" && len(c.ChooseCards) > 0:
			left := cardsLeft(c.ChooseCards, gone)
			if len(left) == 0 {
				g.withdrawDepartedPromptLocked(c)
				g.runChoiceDropActionLocked(c)
			} else if len(left) < len(c.ChooseCards) {
				setCardSetCandidates(c, left)
			}
		}
		if err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, Source: c.Source, ErrorMsg: err.Error()})
		}
	}
}

// withdrawDepartedPromptLocked takes a prompt out of the queue and says so.
// The caller settles what it was holding up.
func (g *Game) withdrawDepartedPromptLocked(c *PendingChoice) {
	g.EmitEvent(Event{
		Kind:   EventPendingChoiceDropped,
		Actor:  c.Chooser,
		Source: c.Source,
		Label:  string(c.Kind),
	})
	if i := slices.Index(g.PendingChoices, c); i >= 0 {
		g.removeChoiceAtLocked(i)
	}
}

func cardsLeft(ids []uuid.UUID, gone map[uuid.UUID]bool) []uuid.UUID {
	var left []uuid.UUID
	for _, id := range ids {
		if !gone[id] {
			left = append(left, id)
		}
	}
	return left
}

func (g *Game) seatsLeftLocked(ids []uuid.UUID) []uuid.UUID {
	var left []uuid.UUID
	for _, id := range ids {
		if p := g.playerByIDLocked(id); p != nil && !p.Eliminated {
			left = append(left, id)
		}
	}
	return left
}

// settleDepartedEntryChoiceLocked: offerEntryCardChoiceLocked's own test for
// whether there is still something to ask, on the candidates left.
//
// Caller must hold g.mu.
func (g *Game) settleDepartedEntryChoiceLocked(c *PendingChoice) error {
	frame := c.replacementResume
	if frame == nil || frame.ev == nil || len(frame.applicable) == 0 {
		return nil
	}
	var left []uuid.UUID
	for _, id := range c.ChooseCards {
		if g.pickStillInPickZoneLocked(c, c.liveZone(), id) {
			left = append(left, id)
		}
	}
	if len(left) == len(c.ChooseCards) {
		return nil
	}
	chosen := frame.applicable[0]
	if spec := chosen.effect.EntryCardChoice; spec != nil && len(left) > 0 {
		lo, hi := spec.bounds(len(left))
		if spec.CountIsX {
			lo, hi = c.ChooseMin, c.ChooseMax
		}
		if len(left) >= lo && (!spec.AllOrNone || len(left) >= spec.maxOrOne()) {
			c.ChooseCards, c.ChooseMin, c.ChooseMax, c.Count = left, lo, hi, hi
			c.ChooseSuggested = keepCandidates(c.ChooseSuggested, left)
			return nil
		}
	}
	g.withdrawDepartedPromptLocked(c)
	g.markReplacementAppliedLocked(frame.ev, chosen.id)
	g.runEntryChoiceDeclineLocked(frame.ev, chosen)
	return g.continueEntryAfterChoiceLocked(frame.ev)
}

// Caller must hold g.mu.
func (g *Game) settleDepartedAuraHostLocked(c *PendingChoice, gone map[uuid.UUID]bool) error {
	if len(cardsLeft(c.PickTargetCards, gone)) == len(c.PickTargetCards) &&
		len(g.seatsLeftLocked(c.PickTargetPlayers)) == len(c.PickTargetPlayers) ||
		c.replacementResume == nil || c.replacementResume.ev == nil {
		return nil
	}
	ev := c.replacementResume.ev
	if aura, spec, ok := g.enteringAuraLocked(ev); ok {
		if now := g.auraHostCandidatesLocked(ev, aura, spec); len(now.Players)+len(now.Cards) > 0 {
			c.PickTargetPlayers, c.PickTargetCards = now.Players, now.Cards
			return nil
		}
	}
	g.withdrawDepartedPromptLocked(c)
	ev.Cancel()
	return g.resumeAuraHostEventLocked(ev)
}

// settleDepartedUntapChoiceLocked takes the permanents that have gone out of
// the determination the prompt carries, so its set rule stops asking for
// them, and finishes the step when none is left to decide.
//
// Caller must hold g.mu.
func (g *Game) settleDepartedUntapChoiceLocked(c *PendingChoice, gone map[uuid.UUID]bool) error {
	left := cardsLeft(c.ChooseCards, gone)
	if len(left) == len(c.ChooseCards) {
		return nil
	}
	if len(left) == 0 {
		g.withdrawDepartedPromptLocked(c)
		return g.runKeyedChooseCardsLocked(c, nil, true)
	}
	plan, deferred := untapChoicePromptPlan(c.PickThen, c.OptionCarry, c.PickNums)
	if plan == nil {
		return nil
	}
	next := &untapChoicePlan{settled: plan.settled, capMax: plan.capMax, members: make([][]bool, len(plan.capMax))}
	for i, id := range plan.candidates {
		if gone[id] {
			continue
		}
		next.candidates = append(next.candidates, id)
		next.optional = append(next.optional, plan.optional[i])
		for k := range plan.capMax {
			next.members[k] = append(next.members[k], plan.members[k][i])
		}
	}
	c.ChooseCards = left
	c.ChooseMin, c.ChooseMax = next.bounds()
	c.Count = c.ChooseMax
	c.OptionCarry, c.PickNums = next.carried()
	if len(deferred) > 0 {
		c.OptionCarry, c.PickNums, _ = carryDeferredUntaps(c.OptionCarry, c.PickNums, deferred)
	}
	return nil
}

// Caller must hold g.mu.
func (g *Game) settleDepartedRetargetLocked(c *PendingChoice, gone map[uuid.UUID]bool) {
	if g.StackMeta[c.RetargetItem] == nil {
		// The spell or ability left with its controller.
		g.withdrawDepartedPromptLocked(c)
		return
	}
	players, cards := g.seatsLeftLocked(c.PickTargetPlayers), cardsLeft(c.PickTargetCards, gone)
	if len(players)+len(cards) > 0 {
		c.PickTargetPlayers, c.PickTargetCards = players, cards
		return
	}
	g.withdrawDepartedPromptLocked(c)
	if pinnedRetarget(c.RetargetTo) || c.RetargetNext != nil || c.RetargetPolicy == RetargetChangeAll {
		return
	}
	g.queueRetargetStepLocked(RetargetOffer{
		ItemID: c.RetargetItem, Chooser: c.Chooser, Policy: c.RetargetPolicy, Optional: c.RetargetOptional,
		Source: c.Source, Reason: c.RetargetReason,
		NewTargetCreature: c.RetargetNewCreature, NewTargetPlayer: c.RetargetNewPlayer,
	}, c.RetargetSlot+1)
}
