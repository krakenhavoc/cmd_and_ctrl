package deck

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// oracle_facts_test.go — S82 seam S8-12: the collection's oracle-text facts,
// its list of printed counter kinds and its nonland card-name check.

func TestCollectionOracleFacts(t *testing.T) {
	idx := cards.NewIndex()
	fan := collectionIndexCard("Charge Rock", "Artifact", "normal", true)
	fan.OracleText = "{T}: Put a charge counter on Charge Rock. Roll a d6."
	idx.Put(fan)
	forest := collectionIndexCard("Forest", "Basic Land — Forest", "normal", true)
	idx.Put(forest)
	dfc := collectionIndexCard("Front // Back", "Creature — Human // Creature — Wolf", "transform", true)
	dfc.Keywords = []string{"Flying", "Trample"}
	dfc.CardFaces = []cards.CardFace{
		{Name: "Front", TypeLine: "Creature — Human", OracleText: "Flying\nPut a time counter on it."},
		{Name: "Back", TypeLine: "Creature — Wolf", OracleText: "Trample\nCreate a 1/1 Wolf token."},
	}
	idx.Put(dfc)
	col := NewCollection(idx)

	f, ok := col.OracleFacts(fan.OracleID.String(), -1)
	if !ok || !slices.Equal(f.CounterKinds, []string{"charge"}) || !f.RollsDie || f.MakesToken {
		t.Errorf("Charge Rock facts = %+v %v", f, ok)
	}
	front, _ := col.OracleFacts(dfc.OracleID.String(), 0)
	back, _ := col.OracleFacts(dfc.OracleID.String(), 1)
	both, _ := col.OracleFacts(dfc.OracleID.String(), -1)
	if !slices.Equal(front.Keywords, []string{"flying"}) || !slices.Equal(front.CounterKinds, []string{"time"}) || front.MakesToken {
		t.Errorf("front = %+v", front)
	}
	if !slices.Equal(back.Keywords, []string{"trample"}) || !back.MakesToken {
		t.Errorf("back = %+v", back)
	}
	if !slices.Equal(both.Keywords, []string{"flying", "trample"}) {
		t.Errorf("both = %+v", both)
	}
	if _, ok := col.OracleFacts("not-a-uuid", -1); ok {
		t.Error("an unknown oracle ID has no facts")
	}
	if got := col.PrintedCounterKinds(); !slices.Equal(got, []string{"charge", "time"}) {
		t.Errorf("PrintedCounterKinds = %v", got)
	}
	if n, ok := col.NonlandCardName("charge rock"); !ok || n != "Charge Rock" {
		t.Errorf("NonlandCardName(charge rock) = %q %v", n, ok)
	}
	for _, bad := range []string{"Forest", "Nothing At All"} {
		if _, ok := col.NonlandCardName(bad); ok {
			t.Errorf("%q is no nonland card name", bad)
		}
	}
}
