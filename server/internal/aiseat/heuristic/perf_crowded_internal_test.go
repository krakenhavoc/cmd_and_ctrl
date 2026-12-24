package heuristic

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// perf_crowded_internal_test.go pins #7962's cuts. The keyword reads under
// couldBlock answer exactly as the lowered-copy reads did, and allocate
// nothing, so the crack-back's matchings on a crowded board stop paying
// for a lowered copy of every ability string. answeredCrackKills'
// memory answers as a fresh ask does, and belongs to one state.

func TestKeywordPrefixMatchesLoweredTrimmedPrefix(t *testing.T) {
	abilities := []string{
		"", " ", "Flying", "flying", "FLYING", "  Flying  ", "\tReach\n", "Ward {2}", "ward—Pay 3 life",
		"Islandwalk", "Snow Swampwalk", "nonbasic landwalk", "Legendary landwalk", "Fly", "fl",
		"First strike", "Double Strike", "Protection from red", "Menace\v", "\fTrample\r",
		"\u212Aicker", "\u0130slandwalk", "\u00A0flying", "flying\u0085", "Fl\u00FFing", "\xffflying",
		"Haste \uFFFD", "Ελληνικά", "Σwalk", "deathtouch", "Deathtouch, lifelink",
		"Reach\u00FF", "Xflying\u00FF", "\u212Aflying", "f\xff", "S\u017Fkulk", " \u00A0Shadow",
	}
	kws := []string{
		"", "flying", "reach", "ward", "ward ", "islandwalk", "snow swampwalk", "nonbasic landwalk",
		"legendary landwalk", "fly", "flyingx", "first strike", "double strike", "protection",
		"menace", "trample", "kicker", "k", "i", "\u0069\u0307slandwalk", "haste", "Flying", "σ",
		"deathtouch", "\u00A0flying", "flying\u0085",
	}
	for _, a := range abilities {
		for _, kw := range kws {
			want := strings.HasPrefix(strings.ToLower(strings.TrimSpace(a)), kw)
			if got := keywordPrefix(a, kw); got != want {
				t.Errorf("keywordPrefix(%q, %q) = %v, want %v", a, kw, got, want)
			}
		}
	}
}

func TestMayLandwalkNeverHidesALandwalk(t *testing.T) {
	abilities := []string{
		"Islandwalk", "ISLANDWALK", " forestwalk", "Snow Swampwalk", "nonbasic landwalk",
		"Legendary landwalk", "Desertwalk", "\u0130slandwalk", "Fl\u00FFing", "Flying", "Reach",
	}
	for _, a := range abilities {
		c := &protocol.CardView{Abilities: []string{"Vigilance", a}}
		some := false
		for _, lw := range landwalkLand {
			some = some || hasKeyword(c, lw.keyword)
		}
		if some && !mayLandwalk(c) {
			t.Errorf("mayLandwalk(%q) = false, but it has a landwalk keyword", a)
		}
	}
	if mayLandwalk(&protocol.CardView{Abilities: []string{"Flying", "Trample", "Ward {2}"}}) {
		t.Errorf("mayLandwalk(flying, trample, ward) = true, want false")
	}
}

// TestCrowdedCrackBackReadsDoNotAllocate is the frozen crowded board of
// #7962's repro, 22 attackers against 14 home creatures: every couldBlock
// pair the crack-back's matching asks must allocate nothing. The lowered
// copies came back as allocations here before they came back as seconds.
func TestCrowdedCrackBackReadsDoNotAllocate(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	var bf []protocol.CardView
	for i := range 14 {
		bf = append(bf, protocol.CardView{
			Name: fmt.Sprintf("Home %d", i), TypeLine: "Creature — Soldier", Power: 2, Toughness: 2,
			Abilities: []string{"Vigilance", "Reach", "Ward {1}"},
		})
	}
	v := planSeatView(me, bf)
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp.String(), Life: 40})
	for i := range 22 {
		v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
			InstanceID: uuid.NewString(), Controller: opp.String(), Owner: opp.String(),
			Name: fmt.Sprintf("Swinger %d", i), TypeLine: "Artifact Creature — Thopter", Power: 1 + i%4, Toughness: 1,
			Abilities: []string{"Flying", "Trample", "Haste"},
		})
	}
	v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
		InstanceID: uuid.NewString(), Controller: opp.String(), Owner: opp.String(),
		Name: "Island", TypeLine: "Basic Land — Island",
	})
	st := New().newState(aiseat.Input{Seat: me, View: v})
	var home, theirs []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case !isCreature(c):
		case c.Controller == st.me:
			home = append(home, c)
		default:
			theirs = append(theirs, c)
		}
	}
	if len(home) != 14 || len(theirs) != 22 {
		t.Fatalf("board is %d home against %d attackers, want 14 against 22", len(home), len(theirs))
	}
	if n := testing.AllocsPerRun(20, func() {
		for _, a := range theirs {
			for _, b := range home {
				_ = couldBlock(st, st.me, a, b)
				_ = hasKeyword(a, "menace") || hasKeyword(a, "deathtouch")
			}
		}
	}); n != 0 {
		t.Errorf("one crack-back's couldBlock pairs allocate %v times, want 0", n)
	}
}

// answerBoard is the bot (seat 0, 6 life) with four ground blockers home,
// against an opponent with four 2/2 attackers and a pinger that can deal
// 2 damage to any of the bot's creatures for {1}.
func answerBoard(t *testing.T) (*state, []*protocol.CardView, []*protocol.CardView) {
	t.Helper()
	me, opp := uuid.New(), uuid.New()
	var bf []protocol.CardView
	for i := range 4 {
		bf = append(bf, protocol.CardView{Name: fmt.Sprintf("Wall %d", i), TypeLine: "Creature — Wall", Power: 0, Toughness: 1 + i%2})
	}
	v := planSeatView(me, bf)
	v.Seats[0].Life = 6
	v.Seats = append(v.Seats, protocol.PlayerView{ID: opp.String(), Life: 40})
	var targets []string
	for _, c := range v.Battlefield.Cards {
		targets = append(targets, c.InstanceID)
	}
	add := func(c protocol.CardView) {
		c.InstanceID, c.Controller, c.Owner = uuid.NewString(), opp.String(), opp.String()
		v.Battlefield.Cards = append(v.Battlefield.Cards, c)
	}
	for i := range 4 {
		add(protocol.CardView{Name: fmt.Sprintf("Bear %d", i), TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	}
	add(protocol.CardView{Name: "Pinger", TypeLine: "Creature — Wizard", Power: 0, Toughness: 1,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			ManaCost:     "{1}",
			LegalTargets: &protocol.LegalTargetsView{Cards: targets, Min: 1, Max: 1},
			Purpose:      &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Damage: 2}}},
		}}})
	add(protocol.CardView{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	st := New().newState(aiseat.Input{Seat: me, View: v})
	var home, theirs []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case !isCreature(c):
		case c.Controller == st.me:
			home = append(home, c)
		case combatPower(c) > 0:
			theirs = append(theirs, c)
		}
	}
	return st, theirs, home
}

func TestCrackMemoAnswersAsAFreshAsk(t *testing.T) {
	st, theirs, home := answerBoard(t)
	opp := theirs[0].Controller
	kills := 0
	for round := range 2 { // the second round is answered from memory
		for mask := 1; mask < 1<<len(home); mask++ {
			var h []*protocol.CardView
			for i, c := range home {
				if mask&(1<<i) != 0 {
					h = append(h, c)
				}
			}
			for n := 1; n <= len(theirs); n++ {
				want := st.answeredCrackKillsNow(opp, theirs[:n], h)
				if got := st.answeredCrackKills(opp, theirs[:n], h); got != want {
					t.Fatalf("round %d, home %b, %d attackers: memory says %v, a fresh ask %v", round, mask, n, got, want)
				}
				if want && round == 0 {
					kills++
				}
			}
		}
	}
	if kills == 0 {
		t.Fatalf("no ask on the board is lethal: the test proves nothing")
	}
	if st.crackMemory == nil || len(st.crackMemory.seen) == 0 {
		t.Fatalf("nothing was remembered")
	}
}

func TestCrackMemoBelongsToOneState(t *testing.T) {
	st, theirs, home := answerBoard(t)
	opp := theirs[0].Controller
	m := st.crackMemo()
	if m == nil || st.crackMemo() != m {
		t.Fatalf("one state's memory is not kept")
	}
	_ = st.answeredCrackKills(opp, theirs, home)
	cp := *st
	if cp.crackMemo() == m {
		t.Errorf("a struct copy answers from the original's memory")
	}
	if st.crackMemo() != m {
		t.Errorf("the copy took the original's memory away")
	}
	st.noBlock = map[string]bool{home[0].InstanceID: true}
	if st.crackMemo() != nil {
		t.Errorf("a state with noBlock set remembers")
	}
	if got, want := st.answeredCrackKills(opp, theirs, home), st.answeredCrackKillsNow(opp, theirs, home); got != want {
		t.Errorf("with noBlock set: %v, fresh %v", got, want)
	}
	st.noBlock = nil
	ev := *st.myEval
	ev.Life += 30
	st.myEval = &ev
	if st.crackMemo() == m {
		t.Errorf("a state whose life moved answers from the old memory")
	}
	if st.answeredCrackKills(opp, theirs, home) {
		t.Errorf("at 36 life four Bears are lethal")
	}
}
