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
// was before #9310: every trigger read afresh (with #9309's grouping).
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
		keys := make([]triggerCopyKey, n)
		for i := range keys {
			o := &c.TriggerOptions[n-1-i]
			keys[i] = triggerCopyKey{o.Row, o.SourceCardID, o.Label}
		}
		order = withCopiesTogether(order, keys, traits, life)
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

// #9309: a token flood's suggestion keeps each kind's copies together,
// in the order the kinds first appear, so the grouped list shows one row
// per kind. The price is the suggestion's.
func TestSuggestionKeepsATokenFloodsCopiesTogether(t *testing.T) {
	v := &GameView{Seats: []PlayerView{{ID: "me", Life: 40}}}
	c := PendingChoiceView{ID: "prompt", Kind: "trigger_order", Chooser: "me"}
	for tok := range 40 {
		for _, tr := range trig119Pool[:4] {
			id := fmt.Sprintf("%s-%d", tr[2], tok)
			v.PendingTriggers = append(v.PendingTriggers, StackItemView{ID: id, Label: tr[0], AbilityText: tr[1], SourceCardID: tr[2]})
			c.TriggerOptions = append(c.TriggerOptions, ReplacementOptionView{ID: id, Label: tr[0], SourceCardID: tr[2]})
		}
	}
	v.PendingChoices = []PendingChoiceView{c}
	stampTriggerOrderSuggestions(v)
	got := v.PendingChoices[0].TriggerOrderSuggested
	if len(got) != 160 {
		t.Fatalf("%d places, want 160", len(got))
	}
	src := map[string]string{}
	for _, it := range v.PendingTriggers {
		src[it.ID] = it.SourceCardID
	}
	runs, seen := 0, map[string]bool{}
	for i, id := range got {
		if seen[id] {
			t.Fatalf("%s placed twice", id)
		}
		seen[id] = true
		if i == 0 || src[got[i-1]] != src[id] {
			runs++
		}
	}
	if runs != 4 {
		t.Fatalf("the suggestion is %d runs of one kind, want 4: %v", runs, got[:12])
	}
}

// Grouping that would change the price keeps the suggestion: a draw, a
// discard and a second copy of the draw.
func TestCopiesTogetherKeepsAPricedOrder(t *testing.T) {
	draw := TriggerTraits{Draws: true}
	discard := TriggerTraits{Discards: true}
	traits := []TriggerTraits{draw, discard, draw}
	keys := []triggerCopyKey{{0, "a", "draw"}, {0, "b", "discard"}, {0, "a", "draw"}}
	order := []int{0, 1, 2}
	if TriggerOrderScore([]TriggerTraits{draw, draw, discard}, 40) == TriggerOrderScore(traits, 40) {
		t.Skip("no rule prices a draw before a discard; pick another pair")
	}
	if got := withCopiesTogether(order, keys, traits, 40); !reflect.DeepEqual(got, order) {
		t.Fatalf("regrouped a priced order: %v", got)
	}
	// A batch of distinct triggers is left alone.
	if got := withCopiesTogether([]int{2, 0, 1}, []triggerCopyKey{{0, "a", "x"}, {0, "b", "y"}, {0, "c", "z"}}, traits, 40); !reflect.DeepEqual(got, []int{2, 0, 1}) {
		t.Fatalf("moved a batch with no copies: %v", got)
	}
}
