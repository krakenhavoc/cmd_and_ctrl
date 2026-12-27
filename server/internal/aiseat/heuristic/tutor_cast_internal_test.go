package heuristic

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_cast_internal_test.go is Config.PriceTutorCasts (#8457): a hand
// tutor's cast is priced by the best nonland card the own-library model
// still expects that the bot could cast next turn.

// tutorCastState is libState (30 Forests, 40 Bears at 2, 29 Dragons at 6)
// with `lands` Forests of the bot's on the battlefield and a Demonic
// Tutor of `owner`'s in the bot's hand.
func tutorCastState(t *testing.T, lands int, owner string) (*Policy, *state, *protocol.CardView) {
	t.Helper()
	p, st := libState(89)
	st.bf = map[string]*protocol.CardView{}
	for i := 0; i < lands; i++ {
		c := libCard("Forest", libMe, "Basic Land — Forest")
		c.InstanceID, c.Controller = fmt.Sprintf("forest-%d", i), libMe
		st.bf[c.InstanceID] = &c
	}
	st.w = DefaultWeights()
	st.ownLib = p.ownLibraryFor(st)
	if st.ownLib == nil {
		t.Fatal("no own-library model")
	}
	tutor := libCard("Demonic Tutor", owner, "Sorcery")
	tutor.InstanceID = "tutor"
	tutor.ManaCost = "{1}{B}"
	tutor.Purpose = &protocol.PurposeView{SearchesLibrary: true, Tutors: 1}
	return p, st, &tutor
}

func TestATutorCastIsPricedByTheBestCardItCouldFindAndCast(t *testing.T) {
	ps := purposeSet{tutors: 1}
	cases := []struct {
		lands int
		want  float64
	}{
		// 4 sources and a land drop reach 5: the best find is a Bear,
		// 1.20 + 2 × 0.50 = 2.20, 0.40 over the flat 1.80.
		{4, 0.40},
		// 6 sources reach 7: a Dragon, 1.20 + 6 × 0.50 = 4.20.
		{6, 2.40},
		// 1 source reaches 2: still a Bear.
		{1, 0.40},
		// No source reaches 1: nothing nonland, the flat price.
		{0, 0},
	}
	for _, c := range cases {
		p, st, tutor := tutorCastState(t, c.lands, libMe)
		if got := p.tutorFindPremium(st, ps, tutor); !near(got, c.want) {
			t.Errorf("%d lands: premium = %.2f, want %.2f", c.lands, got, c.want)
		}
	}
}

func TestATutorCastPremiumNeedsTheSwitchTheModelAndTheBotsOwnTutor(t *testing.T) {
	ps := purposeSet{tutors: 1}
	p, st, tutor := tutorCastState(t, 6, libMe)
	on := p.purposeValue(st, ps, 0, tutor, false)
	p.cfg.PriceTutorCasts = false
	off := p.purposeValue(st, ps, 0, tutor, false)
	if !near(on-off, 2.40) {
		t.Errorf("purposeValue on − off = %.2f, want 2.40", on-off)
	}
	if !near(off, st.w.Hand*p.cfg.TutorWeight) {
		t.Errorf("off = %.2f, want the flat Hand × TutorWeight %.2f", off, st.w.Hand*p.cfg.TutorWeight)
	}

	p, st, _ = tutorCastState(t, 6, libMe)
	_, _, theirs := tutorCastState(t, 6, libOpp)
	if got := p.tutorFindPremium(st, ps, theirs); got != 0 {
		t.Errorf("an opponent's tutor read the bot's library: %.2f", got)
	}
	st.ownLib = nil
	_, _, mine := tutorCastState(t, 6, libMe)
	if got := p.tutorFindPremium(st, ps, mine); got != 0 {
		t.Errorf("no model, premium = %.2f, want 0", got)
	}

	p, st, land := tutorCastState(t, 6, libMe)
	land.Purpose.TutorsLandToHand = 1
	if got := p.tutorFindPremium(st, purposeSet{tutors: 1, tutorsLandToHand: 1}, land); got != 0 {
		t.Errorf("a land-only search priced a spell find: %.2f", got)
	}
	creature := *tutor
	creature.TypeLine = "Creature — Human"
	if got := p.tutorFindPremium(st, ps, &creature); got != 0 {
		t.Errorf("a creature tutor priced as a hand tutor: %.2f", got)
	}
}
