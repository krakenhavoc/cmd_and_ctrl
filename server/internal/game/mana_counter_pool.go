package game

import (
	"github.com/google/uuid"
)

// mana_counter_pool.go — S82 GAP12 (#6479): The Snapstone Wielder's
// rest-of-game rule.
//
//	"If The Snapstone Wielder is your commander and your deck contains no
//	 land cards, your starting hand size is four and for the rest of the
//	 game, at the beginning of your upkeep, you get a mana counter. During
//	 each of your turns, you can spend mana of any color equal to the
//	 number of mana counters you have."
//
// The condition and the hand size are a commander's start-of-game rule
// (ConspiracyPregame.CommanderNoLandCards, conspiracy_pregame.go). What it
// installs as the opening hand is dealt is two things, both plain data:
//
//   - THE COUNTERS. A delayed triggered ability with a stated duration,
//     "for the rest of the game" (CR 603.7b; IndefiniteDuration), at the
//     beginning of its controller's upkeep: the owner gets a mana counter
//     (CR 122.1, a counter on a player). It is the upkeep-trigger shape
//     delayed_recast.go already queues, so it goes on the stack, clones and
//     snapshots with every other delayed trigger.
//
//   - THE POOL. The owner's answer to Q35 (2026-12-10,
//     docs/rulings/un-readings.md): at the start of each of your turns you
//     have a pool of N mana of any color, N being your mana counters,
//     spendable during that turn; what is not spent is lost at the end of
//     the turn; the counters are not removed. It is a PlayerStatic
//     (ManaCounterPool) for an indefinite duration, and the amount spent
//     this turn is Player.ManaCounterPoolSpent, stamped with the Turn.Seq
//     it was spent in, so a new turn starts at zero with nothing to reset
//     (the LifeAsTurnBegan pattern). N is the number of mana counters the
//     player has, read live, so the counter the upkeep trigger gives is in
//     that turn's pool.
//
// HOW IT IS SPENT. The pool is offered as a player mana ability (#4885,
// player_mana_ability.go): "add one mana of any color", usable only during
// its owner's turn and only while the pool has mana left, activated by the
// same activate_mana_ability {player_ability} verb and asking the colour
// as an emblem's "any color" does (PendingChoiceMana). Each use takes one
// mana from the pool. It is no ability of a permanent, so nothing that
// stops abilities (Word of Command, "can't activate abilities") stops it,
// and the mana it adds comes from no permanent (no ManaSourceKinds).

// manaCounterKind is the player counter the upkeep trigger gives.
const manaCounterKind = "mana"

// manaCounterUpkeepBody is the rest-of-game upkeep trigger resolving: its
// controller gets a mana counter. An on-disk key.
var manaCounterUpkeepBody = SimpleDelayedBody("snapstone/mana-counter", func(g *Game, item *StackItem) error {
	return g.AddPlayerCounterByForEffect(item.Controller, item.Controller, manaCounterKind, 1)
})

// installManaCounterPoolLocked gives p the rest-of-game rule of `source`
// (The Snapstone Wielder): the upkeep trigger and the pool. Called once, as
// the opening hand is dealt. Caller must hold g.mu (write).
func (g *Game) installManaCounterPoolLocked(p *Player, source *Card) {
	if p == nil || source == nil {
		return
	}
	for _, s := range p.Statics {
		if s.ManaCounterPool && s.Source == source.InstanceID {
			return
		}
	}
	label := source.Name
	p.Statics = append(p.Statics, PlayerStatic{
		ManaCounterPool: true,
		Source:          source.InstanceID,
		Label:           label,
		Duration:        IndefiniteDuration(),
	})
	forever := IndefiniteDuration()
	g.ScheduleDelayedTriggerForEffect(DelayedTrigger{
		Controller:         p.ID,
		SourceCardID:       source.InstanceID,
		Label:              label + " — you get a mana counter",
		At:                 StepUpkeep,
		ControllerTurnOnly: true,
		Duration:           &forever,
		Body:               manaCounterUpkeepBody,
	})
}

// manaCounterPoolSourceLocked is the source of p's live mana counter pool,
// and whether p has one.
func (g *Game) manaCounterPoolSourceLocked(p *Player) (PlayerStatic, bool) {
	if p == nil {
		return PlayerStatic{}, false
	}
	for _, s := range p.Statics {
		if s.ManaCounterPool && !g.durationExpiredLocked(s.Duration, false) {
			return s, true
		}
	}
	return PlayerStatic{}, false
}

// manaCounterPoolLeftLocked is how much of p's pool is left this turn: the
// mana counters p has less what p has spent of it this turn. Zero when it
// is not p's turn ("during each of your turns") or p has no pool.
//
// Caller must hold g.mu.
func (g *Game) manaCounterPoolLeftLocked(p *Player) int {
	if _, ok := g.manaCounterPoolSourceLocked(p); !ok || !g.IsActiveTeamPlayerLocked(p.ID) {
		return 0
	}
	spent := 0
	if p.ManaCounterPoolSpentSeq == g.Turn.Seq {
		spent = p.ManaCounterPoolSpent
	}
	return max(p.Counters[manaCounterKind]-spent, 0)
}

// ManaCounterPoolLeftForEffect is manaCounterPoolLeftLocked for the view
// and tests. Caller must hold g.mu.
func (g *Game) ManaCounterPoolLeftForEffect(playerID uuid.UUID) int {
	return g.manaCounterPoolLeftLocked(g.playerByIDLocked(playerID))
}

// manaCounterPoolOfferLocked is p's pool as a player mana ability offer,
// when p has one: its source is the commander that installed it.
func (g *Game) manaCounterPoolOfferLocked(p *Player) (PlayerManaAbilityOffer, bool) {
	s, ok := g.manaCounterPoolSourceLocked(p)
	if !ok {
		return PlayerManaAbilityOffer{}, false
	}
	left := g.manaCounterPoolLeftLocked(p)
	return PlayerManaAbilityOffer{
		Source:   s.Source,
		Label:    s.Label,
		Produced: manaCounterPoolProduced,
		Payable:  left > 0,
		Counted:  true,
		UsesLeft: left,
	}, true
}

// manaCounterPoolProduced is what one use of the pool adds: one mana of any
// color.
const manaCounterPoolProduced = "{W|U|B|R|G}"

// activateManaCounterPoolLocked spends one mana of p's pool: refused when
// none is left this turn, otherwise the use is counted and the colour asked.
//
// Caller must hold g.mu (write).
func (g *Game) activateManaCounterPoolLocked(p *Player, s PlayerStatic) error {
	if g.manaCounterPoolLeftLocked(p) <= 0 {
		return ErrCantActivate
	}
	if p.ManaCounterPoolSpentSeq != g.Turn.Seq {
		p.ManaCounterPoolSpent, p.ManaCounterPoolSpentSeq = 0, g.Turn.Seq
	}
	p.ManaCounterPoolSpent++
	slots, err := ParseProducedMana(manaCounterPoolProduced)
	if err != nil || len(slots) != 1 {
		return ErrInvalidParam
	}
	g.QueueChoiceForEffect(PendingChoice{
		Kind:         PendingChoiceMana,
		Chooser:      p.ID,
		FromPlayer:   p.ID,
		Count:        1,
		Source:       s.Source,
		Reason:       s.Label,
		ManaLabel:    s.Label,
		ColorOptions: append([]string(nil), slots[0].Options...),
		ManaAmounts:  copyManaAmounts(slots[0].Amounts),
	})
	return nil
}
