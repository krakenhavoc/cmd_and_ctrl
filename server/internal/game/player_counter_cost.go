package game

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// player_counter_cost.go — S7-12 (#6479): an activated ability's cost paid
// with counters on the ACTIVATING PLAYER, both ways. Spark (Blood Poet,
// Mystery Booster 2 playtest):
//
//	"Spark (Activate spark abilities by spending or giving yourself spark
//	 counters. Activate only one spark ability per turn, and only as a
//	 sorcery.)
//	 +1: Blood Poet gains lifelink until end of turn.
//	 −3: Target opponent discards a card. …"
//
// "+N" gives the activator N counters of the kind and "−N" spends N of
// them: a loyalty cost (CR 606.4) whose counters are on the player rather
// than on the permanent. The timing and the once-a-turn limit are the card's
// own words (SorcerySpeed and an activation condition); this file is only
// the cost.
//
// Three readers ask the same question, as for energy (energy_cost.go): the
// engine validates and pays (ActivateCatalogAbility), internal/legal offers
// only what the seat can pay, and the view greys a row the seat is short for
// with the refusal's own text (PlayerCounterShortfall).
//
// The spending half is a removal, which no printed card replaces, and pays
// as energy does (no replacement window, an EventPlayerCounterPlaced with
// the negative delta). The giving half is a placement on a player, so it
// goes through the CR 614 window every player counter goes through
// (AddPlayerCounterByForEffect), with the activator as the placer.

// PlayerCounterCost is the player-counter part of an ability's cost: N > 0
// gives the activator N counters of Counter, N < 0 spends −N of them. Plain
// data on AbilityCost.PlayerCounter.
type PlayerCounterCost struct {
	// Counter is the kind ("spark"). Required.
	Counter string `json:",omitempty"`
	// N is the signed amount; never zero unless X is set.
	N int `json:",omitempty"`
	// X is "Pay X <counter>" (S9-06, Acornelia, Fashionable Filcher's
	// "{2}{B}, Pay X {A}"): the activation also spends the announced X
	// (CR 107.3a) counters of the kind, on top of a spending N. EnergyX's
	// sibling: AbilityCost.DemandsX counts it, and X may not exceed what
	// the activator has (CR 118.3).
	X bool `json:",omitempty"`
}

// PlayerCounterCostAtX is c with an announced X folded into N: "Pay X
// {A}" at X=3 spends three acorn counters. A cost with no X, or a nil
// one, is returned as it is.
func PlayerCounterCostAtX(c *PlayerCounterCost, x int) *PlayerCounterCost {
	if c == nil || !c.X {
		return c
	}
	out := *c
	out.X = false
	if x > 0 {
		out.N -= x
	}
	return &out
}

// PlayerCounterXCeiling is the largest X a "Pay X <counter>" cost lets p
// announce: the counters p has less the printed part. -1 when c has no X
// or p cannot pay even the printed part.
func PlayerCounterXCeiling(p *Player, c *PlayerCounterCost) int {
	if c == nil || !c.X {
		return -1
	}
	have := 0
	if p != nil {
		have = p.Counters[c.Counter]
	}
	if c.N < 0 {
		have += c.N
	}
	if have < 0 {
		return -1
	}
	return have
}

// ErrInsufficientPlayerCounters is the sentinel for a spending cost the
// activator has too few counters for (CR 118.3).
var ErrInsufficientPlayerCounters = errors.New("game: not enough counters on you to pay that cost")

type insufficientPlayerCountersError struct {
	kind       string
	have, need int
}

func (e insufficientPlayerCountersError) Error() string {
	return PlayerCounterShortReason(e.kind, e.have, e.need)
}

func (e insufficientPlayerCountersError) Is(target error) bool {
	return target == ErrInsufficientPlayerCounters
}

// PlayerCounterShortReason is the sentence for a player with `have`
// counters of `kind` facing a cost that spends `need`.
func PlayerCounterShortReason(kind string, have, need int) string {
	return fmt.Sprintf("Not enough %s counters (have %d, need %d)", kind, have, need)
}

// PlayerCounterShortfall is the refusal for player p paying cost c, or nil
// when it can be paid. Only a spending cost can be short (CR 118.3); no
// printed card stops a player getting spark counters.
func PlayerCounterShortfall(p *Player, c *PlayerCounterCost) error {
	if c == nil || c.N >= 0 {
		return nil
	}
	have := 0
	if p != nil {
		have = p.Counters[c.Counter]
	}
	if need := -c.N; have < need {
		return insufficientPlayerCountersError{kind: c.Counter, have: have, need: need}
	}
	return nil
}

// payPlayerCounterCostLocked pays the component: spends or gives the
// counters. The one path that pays it.
//
// Caller must hold g.mu (write).
func (g *Game) payPlayerCounterCostLocked(payer uuid.UUID, c *PlayerCounterCost, source uuid.UUID) error {
	if c == nil || c.N == 0 || c.Counter == "" {
		return nil
	}
	p := g.playerByIDLocked(payer)
	if p == nil {
		return ErrPlayerNotFound
	}
	if c.N > 0 {
		return g.AddPlayerCounterByForEffect(payer, payer, c.Counter, c.N)
	}
	if err := PlayerCounterShortfall(p, c); err != nil {
		return err
	}
	before := p.Counters[c.Counter]
	after := before + c.N
	setPlayerCounterLocked(p, c.Counter, after)
	mirrorLegacyPlayerCounterLocked(p, c.Counter, after)
	g.emitPlayerCounterDeltaLocked(payer, c.Counter, before, after, payer, source)
	return nil
}
