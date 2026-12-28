package protocol

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// trigger_order_view_fold_trig121_test.go — #9310 (trig121). A view of
// a token flood's trigger_order prompt built every offered order (about
// 642 at 320 triggers, each with a label naming all of them) and then
// kept one, and read the regex traits of every trigger although they are
// four kinds. These tests pin the two shortcuts to the work they skip.

// refStampTriggerOrderSuggestions is stampTriggerOrderSuggestions as it
// was before #9310: every trigger read afresh.
func refStampTriggerOrderSuggestions(v *GameView) {
	for ci := range v.PendingChoices {
		c := &v.PendingChoices[ci]
		if c.Kind != "trigger_order" || len(c.TriggerOptions) < 2 {
			continue
		}
		life, yard, handEmpty := 0, 0, false
		owner := c.Chooser
		if c.OnBehalfOf != "" {
			owner = c.OnBehalfOf
		}
		for i := range v.Seats {
			if v.Seats[i].ID == owner {
				life = v.Seats[i].Life
				yard = ZoneSize(&v.Seats[i].Graveyard)
				handEmpty = ZoneSize(&v.Seats[i].Hand) == 0
			}
		}
		n := len(c.TriggerOptions)
		base := make([]string, n)
		traits := make([]TriggerTraits, n)
		items := make([]*StackItemView, n)
		for i := range base {
			base[i] = c.TriggerOptions[n-1-i].ID
			item := pendingTriggerView(v, base[i])
			if item == nil {
				item = &StackItemView{ID: base[i], Label: c.TriggerOptions[n-1-i].Label}
			}
			traits[i] = TriggerTraitsOf(item, triggerRowPurpose(v, item))
			traits[i].Graveyard, traits[i].HandEmpty = yard, handEmpty
			if sourceLeftBattlefield(v, item) {
				withoutDepartedSourcePower(&traits[i])
			}
			items[i] = item
		}
		if ownEntererInBatch(v, owner, items) {
			for i := range traits {
				if traits[i].TokensForEnterer {
					traits[i].TokensForOthers, traits[i].TokensForEnterer = false, false
					traits[i].MakesOwnCreature = traits[i].MakesCreatures
				}
			}
		}
		order, sorted := SuggestTriggerOrder(traits, life)
		c.TriggerOrderSuggested = make([]string, n)
		ordered := make([]TriggerTraits, n)
		for i, x := range order {
			c.TriggerOrderSuggested[i] = base[x]
			ordered[i] = traits[x]
		}
		if sorted {
			c.TriggerOrderSuggestedWhy = TriggerOrderSuggestedWhy(ordered, life)
		}
	}
}

// trig121View is a trigger_order prompt of n triggers drawn from kinds
// of trig119Pool. Half the kinds' sources are on the battlefield with a
// triggered row whose label is the trigger's (so the row purpose is
// read), the rest are gone (a departed source). One kind has a copy
// whose source differs, which the memo must not merge.
func trig121View(r *rand.Rand, n, kinds int) *GameView {
	pick := r.Perm(len(trig119Pool))[:kinds]
	v := &GameView{Seats: []PlayerView{{ID: "me", Life: 1 + r.IntN(40)}}}
	for k, p := range pick {
		if k%2 == 0 {
			tr := trig119Pool[p]
			v.Battlefield.Cards = append(v.Battlefield.Cards, CardView{InstanceID: tr[2], AbilityRows: []AbilityRowView{
				{Kind: "triggered", Label: tr[0], Purpose: &PurposeView{LifeGain: k % 4, Draws: k % 3}},
			}})
		}
	}
	c := PendingChoiceView{ID: "prompt", Kind: "trigger_order", Chooser: "me"}
	for i := range n {
		tr := trig119Pool[pick[r.IntN(kinds)]]
		src := tr[2]
		if i%7 == 3 {
			src += "-copy"
		}
		id := fmt.Sprintf("t%d", i)
		v.PendingTriggers = append(v.PendingTriggers, StackItemView{ID: id, Label: tr[0], AbilityText: tr[1], SourceCardID: src})
		c.TriggerOptions = append(c.TriggerOptions, ReplacementOptionView{ID: id, Label: tr[0], SourceCardID: src})
	}
	v.PendingChoices = []PendingChoiceView{c}
	return v
}

func TestTriggerTraitsReadsMatchAFreshRead(t *testing.T) {
	r := rand.New(rand.NewPCG(9310, 121))
	for trial := range 200 {
		n := 2 + r.IntN(60)
		kinds := 1 + r.IntN(6)
		v := trig121View(r, n, kinds)
		var read triggerTraitsReads
		for i := range v.PendingTriggers {
			item := &v.PendingTriggers[i]
			if got, want := read.of(v, item), readTriggerTraits(v, item); got != want {
				t.Fatalf("trial %d, %s: memo %+v, fresh %+v", trial, item.ID, got, want)
			}
		}
		want := cloneView(t, v)
		refStampTriggerOrderSuggestions(want)
		stampTriggerOrderSuggestions(v)
		g, w := v.PendingChoices[0], want.PendingChoices[0]
		if !reflect.DeepEqual(g.TriggerOrderSuggested, w.TriggerOrderSuggested) || g.TriggerOrderSuggestedWhy != w.TriggerOrderSuggestedWhy {
			t.Fatalf("trial %d (n=%d, kinds=%d): got %v %q, want %v %q", trial, n, kinds,
				g.TriggerOrderSuggested, g.TriggerOrderSuggestedWhy, w.TriggerOrderSuggested, w.TriggerOrderSuggestedWhy)
		}
	}
}

func cloneView(t *testing.T, v *GameView) *GameView {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out GameView
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return &out
}

// trig121Orders is n trigger_order moves of one prompt for player: one
// key, so the cap keeps the first.
func trig121Orders(player uuid.UUID, n int) []LegalMoveView {
	out := make([]LegalMoveView, n)
	for i := range out {
		out[i] = LegalMoveView{Type: legal.TypeResolveChoice, Kind: legal.KindChoice, Player: player, Label: fmt.Sprintf("order %d", i)}
	}
	return out
}

// The view's fold (legal.EnumerateReportViewLocked) drops a folded
// prompt's orders after its first. capFoldedLegalMoves over what is left
// must be what capLegalMoves gave over the whole list.
func TestCapFoldedLegalMovesMatchesTheCapOverEveryOrder(t *testing.T) {
	me, them := uuid.New(), uuid.New()
	filler := func(player uuid.UUID, n int) []LegalMoveView {
		out := make([]LegalMoveView, n)
		for i := range out {
			out[i] = LegalMoveView{Type: legal.TypeCastSpell, Kind: legal.KindCast, Player: player, Source: uuid.New(), Label: fmt.Sprintf("filler %d", i)}
		}
		return out
	}
	cat := func(parts ...[]LegalMoveView) []LegalMoveView {
		var out []LegalMoveView
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	orders := trig121Orders(me, 2*legalMovesWireCap)
	// An earlier move with the prompt's key: the cap keeps it, not the
	// first order.
	earlier := LegalMoveView{Type: legal.TypeResolveChoice, Kind: legal.KindChoice, Player: me, Label: "another prompt"}
	themOrders := trig121Orders(them, legalMovesWireCap+5)
	cases := []struct {
		name         string
		full, folded []LegalMoveView
		foldedFor    []uuid.UUID
	}{
		{"orders alone", orders, orders[:1], []uuid.UUID{me}},
		{"orders after filler", cat(filler(me, 3), orders), cat(filler(me, 3), orders[:1]), []uuid.UUID{me}},
		{"an earlier move with the key", cat([]LegalMoveView{earlier}, orders), cat([]LegalMoveView{earlier}, orders[:1]), []uuid.UUID{me}},
		{"moves after the orders", cat(orders, filler(me, 4)), cat(orders[:1], filler(me, 4)), []uuid.UUID{me}},
		// ADR 0167 §7: a controlled seat's prompt is folded, the seat's
		// own short list is not capped.
		{"a controlled seat's prompt", cat(filler(me, 5), themOrders), cat(filler(me, 5), themOrders[:1]), []uuid.UUID{them}},
		{"both seats' prompts", cat(orders, themOrders), cat(orders[:1], themOrders[:1]), []uuid.UUID{me, them}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want, wantCut := capLegalMoves(tc.full)
			got, gotCut := capFoldedLegalMoves(tc.folded, tc.foldedFor)
			if !wantCut || !gotCut {
				t.Fatalf("cut: full %v, folded %v; both must say the list was cut", wantCut, gotCut)
			}
			if !reflect.DeepEqual(labelsOf(got), labelsOf(want)) {
				t.Fatalf("folded cap kept %v, the cap over every order kept %v", labelsOf(got), labelsOf(want))
			}
		})
	}
	// Nothing folded is capLegalMoves.
	full := cat(filler(me, 5), trig121Orders(me, 6))
	a, ac := capLegalMoves(full)
	b, bc := capFoldedLegalMoves(full, nil)
	if ac != bc || !reflect.DeepEqual(labelsOf(a), labelsOf(b)) {
		t.Fatalf("with nothing folded: %v %v, want %v %v", labelsOf(b), bc, labelsOf(a), ac)
	}
}
