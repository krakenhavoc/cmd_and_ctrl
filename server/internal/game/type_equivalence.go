package game

import (
	"math"
	"slices"

	"github.com/google/uuid"
)

// type_equivalence.go — S82 GAP10 seam S10-02 (#6479): two creature types a
// player treats as the same (The Convincing General, Unknown Event playtest):
//
//	"As the game begins, if this creature is your commander, choose two
//	 creature types. For the rest of the game, treat those two types like
//	 they're the same among your creatures and creature cards everywhere."
//
// The choice is a commander's start-of-game rule, made before the opening
// hands are drawn as a vanguard's creature-type choice is
// (vanguard_pregame.go): the deal waits for it, and the two answers are a
// plain record on the player (Player.TypeEquivalences), which the snapshot
// carries. The record is the player's for the rest of the game, wherever the
// commander goes: the sentence is a one-shot "for the rest of the game"
// effect (CR 611.2a), not a static of the card.
//
// What the record does is read in every zone, by every creature-type check,
// through the one place each reads: the object's characteristic. A creature
// of one of the two types is also of the other, so "Elves you control get
// +1/+1", "choose a creature type: ... each creature of that type", a
// Cavern of Souls named for one type and a tutor for "a Goblin card" all see
// it with no reader changed.
//
//   - On the battlefield, the layer pass adds the other type to each creature
//     the player controls right after layer 4 (applyTypeEquivalencesLocked),
//     so the type-changing effects have all applied (CR 613.1d) and layers 5
//     to 7 (a lord's +1/+1, an ability granted to a type) read the result.
//   - Off the battlefield, the zone layer step (zone_layers.go) does the same
//     for each creature card the player owns: in a hand, a library, a
//     graveyard, exile, the command zone and on the stack as a spell. It is
//     the last layer-4 source there (typeEquivalenceSourcesLocked), for the
//     same reason.
//
// A changeling is every creature type already (CR 702.73a), so it gains
// nothing. A record with either type empty (the owner left before answering)
// does nothing. Two records chain: each pass repeats until nothing is added,
// so A~B and B~C make an A also a C.

// TypeEquivalence is one "treat those two types like they're the same" record
// on a player: the two creature types, in canonical spelling, and the card
// whose start-of-game rule made it. B is empty while the second type is still
// being chosen.
type TypeEquivalence struct {
	A      string    `json:"a,omitempty"`
	B      string    `json:"b,omitempty"`
	Source uuid.UUID `json:"source,omitempty"`
}

func (e TypeEquivalence) complete() bool { return e.A != "" && e.B != "" && e.A != e.B }

// TypeEquivalencesOf is a copy of p's complete type-equivalence records.
func TypeEquivalencesOf(p *Player) []TypeEquivalence {
	if p == nil {
		return nil
	}
	var out []TypeEquivalence
	for _, e := range p.TypeEquivalences {
		if e.complete() {
			out = append(out, e)
		}
	}
	return out
}

// addEquivalentSubtypes adds to ch the types each record makes equivalent to
// one it already has, repeating until nothing changes. Reports whether it
// added any. The slice is copied before it is written, so a shared baseline
// is never touched.
func addEquivalentSubtypes(ch *Characteristic, eqs []TypeEquivalence) bool {
	if ch == nil || ch.AllCreatureTypes {
		return false
	}
	added := false
	for changed := true; changed; {
		changed = false
		for _, e := range eqs {
			if !e.complete() {
				continue
			}
			hasA, hasB := typeListHas(ch.Subtypes, e.A), typeListHas(ch.Subtypes, e.B)
			switch {
			case hasA && !hasB:
				ch.Subtypes = append(slices.Clip(ch.Subtypes), e.B)
			case hasB && !hasA:
				ch.Subtypes = append(slices.Clip(ch.Subtypes), e.A)
			default:
				continue
			}
			changed, added = true, true
		}
	}
	return added
}

// typeEquivalencesLive reports whether any seated player has a complete
// record: the gate the layer pass and the zone layer step read.
func (g *Game) typeEquivalencesLive() bool {
	for _, p := range g.Seats {
		if p != nil && len(TypeEquivalencesOf(p)) > 0 {
			return true
		}
	}
	return false
}

// applyTypeEquivalencesLocked is the battlefield half: after layer 4, each
// creature a player with a record controls gets the types the record makes
// equivalent to its own ("among your creatures").
//
// Caller must hold g.mu (write), inside the layer pass.
func (g *Game) applyTypeEquivalencesLocked() {
	if g.Battlefield == nil || !g.typeEquivalencesLive() {
		return
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.effective == nil || !typeListHas(c.effective.Types, "creature") {
			continue
		}
		p := g.playerByIDLocked(c.effective.Controller)
		if p == nil {
			p = g.playerByIDLocked(c.Controller)
		}
		if eqs := TypeEquivalencesOf(p); len(eqs) > 0 {
			addEquivalentSubtypes(c.effective, eqs)
		}
	}
}

// typeEquivalenceSourcesLocked is the off-battlefield half, as zone layer
// sources: for each player with a record, one layer-4 source over every
// creature card that player owns in each zone the step walks. Its timestamp
// is the largest there is, so it is applied after every other layer-4 effect
// the step applies to the card.
//
// Caller must hold g.mu.
func (g *Game) typeEquivalenceSourcesLocked() []zoneLayerSource {
	var out []zoneLayerSource
	for _, p := range g.Seats {
		eqs := TypeEquivalencesOf(p)
		if len(eqs) == 0 {
			continue
		}
		owner := p.ID
		out = append(out, zoneLayerSource{
			eff: staticContinuousEffect{ability: StaticAbility{
				Layer:        Layer4Type,
				AffectsZones: zoneLayerZones,
				AppliesTo: func(target *Card, _ *Game, _ *Card) bool {
					return target.Owner == owner && target.IsCreature()
				},
				Apply: func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
					addEquivalentSubtypes(ch, eqs)
				},
			}, timestamp: math.MaxInt64, live: true},
			layer: Layer4Type,
			ts:    math.MaxInt64,
		})
	}
	return out
}

// typeEquivalenceFirst and typeEquivalenceSecond are the two answers of the
// start-of-game choice. On-disk keys.
var typeEquivalenceFirst, typeEquivalenceSecond TailRef

func init() {
	typeEquivalenceFirst = RegisterTail("commander/pre-deal-type-equivalence-first", typeEquivalenceFirstAnswered)
	typeEquivalenceSecond = RegisterTail("commander/pre-deal-type-equivalence-second", typeEquivalenceSecondAnswered)
}

// typeEquivalenceFirstAnswered records the first type and asks for the second,
// which may not be the first. A prompt dropped unanswered (its owner left)
// records an empty record, so it is not asked again, and lets the deal go on.
func typeEquivalenceFirstAnswered(g *Game, o TailOutcome) error {
	p := g.playerByIDLocked(o.Tail.Player)
	if p == nil {
		g.dealIfAgendasChosenLocked()
		return nil
	}
	p.TypeEquivalences = append(p.TypeEquivalences, TypeEquivalence{A: o.Tail.Word, Source: o.Tail.Source})
	if o.Tail.Word == "" {
		g.dealIfAgendasChosenLocked()
		return nil
	}
	g.QueueCreatureTypeChoiceThenForEffect(CreatureTypePrompt{
		Chooser:  p.ID,
		Source:   o.Tail.Source,
		Question: typeEquivalenceQuestion(g, o.Tail.Source, "choose a second creature type"),
		ThenTail: KeyedTail{Ref: typeEquivalenceSecond, Player: p.ID, Source: o.Tail.Source},
		Except:   []string{o.Tail.Word},
	})
	g.dealIfAgendasChosenLocked()
	return nil
}

// typeEquivalenceSecondAnswered completes the record and lets the deal go on.
func typeEquivalenceSecondAnswered(g *Game, o TailOutcome) error {
	if p := g.playerByIDLocked(o.Tail.Player); p != nil {
		for i := range p.TypeEquivalences {
			e := &p.TypeEquivalences[i]
			if e.Source == o.Tail.Source && e.B == "" {
				e.B = o.Tail.Word
				g.layerVersion.Add(1)
				break
			}
		}
	}
	g.dealIfAgendasChosenLocked()
	return nil
}

func typeEquivalenceQuestion(g *Game, source uuid.UUID, ask string) string {
	name := "Your commander"
	if c := g.findCardByIDLocked(source); c != nil {
		name = c.Name
	}
	return name + ": as the game begins, " + ask + " to treat as the same as the other"
}

// askCommanderTypeEquivalencesLocked asks the owner of each commander whose
// catalog entry declares ConspiracyPregame.CommanderTypeEquivalence, and that
// is in its owner's command zone as the game begins, for the first of the two
// types, unless the record is already made or being made. Reports whether a
// prompt is open.
//
// Caller must hold g.mu (write).
func (g *Game) askCommanderTypeEquivalencesLocked() bool {
	asked := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || p.Command == nil {
			continue
		}
		for i := range p.Command.Cards {
			c := &p.Command.Cards[i]
			if !c.IsCommander || c.Owner != p.ID {
				continue
			}
			d := catalogDef(CatalogKey(*c))
			if d == nil || d.Pregame == nil || !d.Pregame.CommanderTypeEquivalence {
				continue
			}
			if g.typeEquivalencePromptOpenLocked(c.InstanceID) {
				asked = true
				continue
			}
			if slices.ContainsFunc(p.TypeEquivalences, func(e TypeEquivalence) bool { return e.Source == c.InstanceID }) {
				continue
			}
			g.QueueCreatureTypeChoiceThenForEffect(CreatureTypePrompt{
				Chooser:  p.ID,
				Source:   c.InstanceID,
				Question: typeEquivalenceQuestion(g, c.InstanceID, "choose a creature type"),
				ThenTail: KeyedTail{Ref: typeEquivalenceFirst, Player: p.ID, Source: c.InstanceID},
			})
			asked = true
		}
	}
	return asked
}

// typeEquivalencePromptOpenLocked reports whether a prompt of the choice is
// waiting for the commander `id` (uuid.Nil: for any commander). The keyed
// tail is read, which a restore keeps.
func (g *Game) typeEquivalencePromptOpenLocked(id uuid.UUID) bool {
	for _, c := range g.PendingChoices {
		if c == nil || c.Kind != PendingChoiceCreatureType {
			continue
		}
		if k := c.nameThen.Ref.key; k != typeEquivalenceFirst.key && k != typeEquivalenceSecond.key {
			continue
		}
		if id == uuid.Nil || c.Source == id {
			return true
		}
	}
	return false
}
