package game

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// trigger_tap_ask.go — S11-05 (#6479, ADR 0239): a CR 603.2d count
// modifier that asks a question before it adds its instances.
//
//	The Fish Brewer  "If another permanent entering the battlefield causes
//	                  a triggered ability of a permanent you control to
//	                  trigger, tap any number of Fish you control. That
//	                  ability triggers an additional time for each Fish
//	                  tapped this way."
//
//	CR 603.2d  "An ability may state that a triggered ability triggers
//	            additional times. In this case, rather than simply
//	            determining that such an ability has triggered, determine
//	            how many times it should trigger, then that ability
//	            triggers that many times."
//
// A TriggerDoubler declaring PerTappedSubtype is not counted by
// triggerDoublersLocked, which fixes every other doubler's count as the
// ability triggers. The harvest dispatches the ability's own instance (and
// any fixed doubler's) as usual, then asks the doubler's controller which
// of their untapped permanents of that subtype to tap: a choose_cards pick
// (engine/trigger-tap-extra) that carries the trigger as the same five
// things a trigger's "you may" frame holds (triggerResumeFrame, written by
// its catalog row, trigger_frame_keyed.go). While it is open the trigger
// queue is held (triggerAnnouncementOpenLocked), so the extra instances
// join the same CR 603.3b batch and are ordered with it. The answer taps
// the named permanents that are still untapped and still theirs, and
// dispatches one more instance per permanent tapped.
//
// Nothing is a func on the Game: the frame is data, and a table waiting on
// the question is a restore point when the ability has a catalog row
// (pendingChoiceSnapshot.TriggerExtra). With no permanent of that subtype
// to tap nothing is asked: tapping none adds no instance.

// triggerTapExtraThen is the pick's continuation. An on-disk identity:
// never renamed, never reused.
var triggerTapExtraThen ChooseCardsThen

func init() {
	triggerTapExtraThen = RegisterChooseCardsThen("engine/trigger-tap-extra", triggerTapExtraChosen)
}

// tapAsk is one asking doubler that applies to a match.
type tapAsk struct {
	doubler    Card
	controller uuid.UUID
	name       string
	subtype    string
}

// triggerTapAsksLocked is triggerDoublersLocked's twin for the doublers
// that ask (TriggerDoubler.PerTappedSubtype).
//
// Caller must hold g.mu (write).
func (g *Game) triggerTapAsksLocked(p *harvestPass, source Card, lki Characteristic, ability TriggeredAbility, origin triggerOrigin) []tapAsk {
	if CatalogTriggerDoublers == nil {
		return nil
	}
	if !p.scanned {
		g.scanTriggerModifiersLocked(p)
	}
	var out []tapAsk
	decl := ability
	for _, candidate := range p.modifiers {
		if candidate.lki.AbilitiesRemoved || !candidate.live {
			continue
		}
		for _, doubler := range candidate.doublers {
			if doubler.PerTappedSubtype == "" || doubler.Applies == nil {
				continue
			}
			if doubler.ActiveWhen.IsGate() && !doubler.ActiveWhen.Active(candidate.card) {
				continue
			}
			q := TriggerDoublingQuery{Event: p.ev, Doubler: candidate.card, DoublerLKI: candidate.lki, Source: source, SourceLKI: lki, FromSpell: origin == triggerOfSpell, SourceIsPermanent: origin == triggerOfPermanent, Ability: &decl, Subject: p.subject, SubjectLKI: p.subjectLKI, HasSubject: p.hasSubject}
			if !doubler.Applies(g, q) {
				continue
			}
			name := doubler.Label
			if name == "" {
				name = candidate.card.Name
			}
			out = append(out, tapAsk{doubler: candidate.card, controller: candidate.lki.Controller, name: name, subtype: doubler.PerTappedSubtype})
		}
	}
	return out
}

// tapAskCandidatesLocked lists the untapped permanents of the subtype the
// player controls.
//
// Caller must hold g.mu.
func (g *Game) tapAskCandidatesLocked(player uuid.UUID, subtype string) []uuid.UUID {
	var out []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Tapped || c.Controller != player {
			continue
		}
		if slices.Contains(c.Effective().Subtypes, subtype) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// askTriggerTapLocked queues the question for one instance of the
// ability. Nothing is asked when there is nothing to tap.
//
// Caller must hold g.mu (write).
func (g *Game) askTriggerTapLocked(tc TriggerContext, source Card, lki Characteristic, ability TriggeredAbility, a tapAsk) {
	cands := g.tapAskCandidatesLocked(a.controller, a.subtype)
	if len(cands) == 0 || g.chooserGoneLocked(a.controller) {
		return
	}
	g.QueueChooseCardsForEffect(ChooseCardsPrompt{
		Chooser: a.controller,
		Source:  a.doubler.InstanceID,
		Question: fmt.Sprintf("%s — tap any number of %s you control. %s's ability triggers an additional time for each one tapped.",
			a.name, a.subtype, source.Name),
		Cards:     cands,
		Min:       0,
		Max:       len(cands),
		ThenKey:   triggerTapExtraThen,
		LiveZone:  ZoneBattlefield,
		CarryWord: a.subtype,
		triggerExtra: &triggerResumeFrame{
			tc: tc, source: source, lki: lki, ability: ability,
			doubledBy: doublerRef{id: a.doubler.InstanceID, name: a.name},
		},
	})
}

// triggerTapExtraChosen taps what was named and dispatches one instance
// per permanent tapped. A permanent no longer untapped, no longer the
// chooser's or no longer of the subtype is not tapped and adds nothing.
func triggerTapExtraChosen(g *Game, r CardsChosen) error {
	f := r.extra
	if f == nil || !r.Answered || len(r.Picked) == 0 {
		g.runStateChecksLocked()
		return nil
	}
	n := 0
	for _, id := range r.Picked {
		c := findBattlefieldCard(g, id)
		if c == nil || c.Tapped || c.Controller != r.Chooser || !slices.Contains(c.Effective().Subtypes, r.Word) {
			continue
		}
		if err := g.setTapStateByLocked(id, true, r.Chooser); err != nil {
			continue
		}
		if c = findBattlefieldCard(g, id); c != nil && c.Tapped {
			n++
		}
	}
	for range n {
		g.dispatchTriggerFromContextLocked(f.tc, f.source, f.lki, f.ability, f.doubledBy)
	}
	// As a "you may" answered outside a priority wrap (answerTriggerPromptLocked):
	// put the batch on the stack now.
	g.runStateChecksLocked()
	return nil
}
