package heuristic

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pending_answers_internal_test.go is what Config.ReadsPendingAnswers (#9690)
// reads off the stack; the issue's two boards are
// aiseat/pending_answers_bot_test.go.

const (
	answersSource = "11111111-1111-4111-8111-111111111111"
	answersPick   = "22222222-2222-4222-8222-222222222222"
	answersCard   = "33333333-3333-4333-8333-333333333333"
)

// answersBoard is a 5/8 of an opponent's that the one stack item targets,
// the item another seat's and its source on the battlefield.
type answersBoard struct {
	view   protocol.GameView
	source *protocol.CardView
	pick   *protocol.CardView
	item   *protocol.StackItemView
	foe    string
}

func newAnswersBoard(token bool) (*answersBoard, uuid.UUID) {
	me, mate, foe, foe2 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	b := &answersBoard{foe: foe.String()}
	for i, id := range []uuid.UUID{me, mate, foe, foe2} {
		b.view.Seats = append(b.view.Seats, protocol.PlayerView{ID: id.String(), Life: 30, Team: i/2 + 1})
	}
	b.view.Battlefield.Cards = []protocol.CardView{
		{InstanceID: answersSource, Name: "Source", TypeLine: "Creature — Horror", Power: 7, Toughness: 8, Owner: mate.String(), Controller: mate.String()},
		{InstanceID: answersPick, Name: "Pick", TypeLine: "Creature — Eldrazi", ManaCost: "{6}", Power: 5, Toughness: 8,
			Owner: foe.String(), Controller: foe.String(), IsToken: token},
	}
	b.source, b.pick = &b.view.Battlefield.Cards[0], &b.view.Battlefield.Cards[1]
	b.view.StackItems = []protocol.StackItemView{{ID: "item", Controller: mate.String(), SourceCardID: answersSource,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: answersPick}}}}
	b.item = &b.view.StackItems[0]
	return b, me
}

// onStack makes the item a spell of card's.
func (b *answersBoard) onStack(card protocol.CardView) {
	card.InstanceID, card.Owner, card.Controller = answersCard, b.item.Controller, b.item.Controller
	b.view.Stack.Cards = []protocol.CardView{card}
	b.item.Kind, b.item.SourceCardID = "spell", answersCard
}

func (b *answersBoard) state(me uuid.UUID, off bool) *state {
	cfg := DefaultConfig()
	cfg.ReadsPendingAnswers = !off
	return NewWithConfig(cfg).newState(aiseat.Input{View: b.view, Seat: me})
}

func TestAPendingBounceTakesAToken(t *testing.T) {
	bounce := &protocol.PurposeView{RemovesByBounce: true}
	modes := func(ps ...*protocol.PurposeView) *protocol.ModeSpecView {
		m := &protocol.ModeSpecView{}
		for _, p := range ps {
			m.Options = append(m.Options, protocol.ModeOptionView{Purpose: p})
		}
		return m
	}
	trigger := func(b *answersBoard, chosen []int, purposes ...*protocol.PurposeView) {
		b.item.Kind, b.item.Modes, b.item.ModePurposes = "triggered", chosen, purposes
	}
	for _, tc := range []struct {
		name string
		edit func(b *answersBoard)
		card bool // the pick is a card, not a token
		want bool
	}{
		{name: "a trigger's chosen mode", edit: func(b *answersBoard) { trigger(b, []int{1}, bounce) }, want: true},
		{name: "at a card, which comes back", card: true, edit: func(b *answersBoard) { trigger(b, []int{1}, bounce) }},
		{name: "a mode that declares nothing", edit: func(b *answersBoard) { trigger(b, []int{0}) }},
		{name: "the pick is the other chosen mode's", edit: func(b *answersBoard) { trigger(b, []int{0, 1}, nil, bounce) }},
		{name: "the pick is the second chosen mode's", edit: func(b *answersBoard) {
			trigger(b, []int{0, 1}, nil, bounce)
			b.item.Targets[0].Mode = 1
		}, want: true},
		{name: "an indestructible token", edit: func(b *answersBoard) {
			trigger(b, []int{1}, bounce)
			b.pick.Abilities = []string{"indestructible"}
		}, want: true},
		{name: "its controller's own trigger", edit: func(b *answersBoard) {
			trigger(b, []int{1}, bounce)
			b.item.Controller = b.foe
		}},
		{name: "a trigger with no modes", edit: func(b *answersBoard) {
			b.item.Kind, b.item.Label = "triggered", "Man-o'-War — return target creature to its owner's hand"
			b.source.AbilityRows = []protocol.AbilityRowView{
				{Kind: "triggered", Label: "Draw a card"},
				{Kind: "triggered", Label: "Return target creature to its owner's hand", Purpose: bounce}}
		}, want: true},
		{name: "a spell's chosen mode", edit: func(b *answersBoard) {
			b.onStack(protocol.CardView{TypeLine: "Instant", Modes: modes(nil, bounce)})
			b.item.Modes = []int{1}
		}, want: true},
		{name: "a spell's other mode", edit: func(b *answersBoard) {
			b.onStack(protocol.CardView{TypeLine: "Instant", Modes: modes(nil, bounce)})
			b.item.Modes = []int{0}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, me := newAnswersBoard(!tc.card)
			tc.edit(b)
			for _, off := range []bool{false, true} {
				st := b.state(me, off)
				if got, want := st.doomedOnStack(st.bf[answersPick], true, true), tc.want && !off; got != want {
					t.Errorf("switch off %v: doomed %v, want %v", off, got, want)
				}
			}
		})
	}
}

func TestABounceIsWorthLessUnderATeammatesAura(t *testing.T) {
	aura := func(purpose string) protocol.CardView {
		return protocol.CardView{Name: "Aura", TypeLine: "Enchantment — Aura", Purpose: &protocol.PurposeView{Aura: purpose}}
	}
	for _, tc := range []struct {
		name string
		edit func(b *answersBoard)
		want bool
	}{
		{"a harmful Aura", func(b *answersBoard) { b.onStack(aura(auraHarm)) }, true},
		{"one that declares nothing", func(b *answersBoard) { b.onStack(aura("")) }, true},
		{"one that helps its host", func(b *answersBoard) { b.onStack(aura(auraBenefit)) }, false},
		{"an opponent's", func(b *answersBoard) { b.onStack(aura(auraHarm)); b.item.Controller = b.foe }, false},
		{"at another permanent", func(b *answersBoard) { b.onStack(aura(auraHarm)); b.item.Targets[0].ID = answersSource }, false},
		{"a spell that is no Aura", func(b *answersBoard) { b.onStack(protocol.CardView{TypeLine: "Instant"}) }, false},
		{"the pick is in an attack that kills the team", func(b *answersBoard) {
			b.onStack(aura(auraHarm))
			b.view.Turn.ActiveSeat, b.view.Turn.Step = 2, "declare_blockers"
			b.pick.AttackingTarget = b.view.Seats[0].ID
			b.view.Seats[0].Life, b.view.Seats[1].Life = 3, 3
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, me := newAnswersBoard(false)
			tc.edit(b)
			price := func(off bool) (bounce, flicker, later, removal float64) {
				st := b.state(me, off)
				cfg := DefaultConfig()
				cfg.ReadsPendingAnswers = !off
				p := NewWithConfig(cfg)
				pick := targetRef{Kind: "card", ID: answersPick}
				removal = st.cardTargetValue(cfg, answersPick)
				flicker, _ = p.flickerValue(st, pick, &protocol.TargetPurposeView{Flickers: true})
				later, _ = p.delayedFlickerValue(st, pick, &protocol.TargetPurposeView{FlickersLater: true})
				st.bounced = map[string]bool{answersPick: true}
				return st.cardTargetValue(cfg, answersPick), flicker, later, removal
			}
			bounce, flicker, later, removal := price(false)
			wasBounce, wasFlicker, wasLater, wasRemoval := price(true)
			if removal <= 0 || removal != wasRemoval {
				t.Fatalf("removal %.2f with the switch on and %.2f off, want the same price", removal, wasRemoval)
			}
			less := 0.0
			if tc.want {
				less = removal
			}
			for name, v := range map[string][2]float64{"bounce": {bounce, wasBounce}, "flicker": {flicker, wasFlicker}, "delayed flicker": {later, wasLater}} {
				if math.Abs(v[1]-v[0]-less) > 1e-9 {
					t.Errorf("%s: %.2f with the switch on, %.2f off, want %.2f less", name, v[0], v[1], less)
				}
			}
			if tc.want && bounce > 0 {
				t.Errorf("a bounce is still worth %.2f", bounce)
			}
		})
	}
}
