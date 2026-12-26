package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8385: Champion of Dusk's draw counts the bot's Vampires.

// championInput is counted-sweep-44bffead-1752-s3 with Champion of Dusk
// in hand carrying its declaration (the frozen view predates it), and
// with keep the only Vampires left on the bot's battlefield (all of them
// when keep is negative).
func championInput(t *testing.T, keep int) aiseat.Input {
	t.Helper()
	in := loadStrengthInput(t, "counted-sweep-44bffead-1752-s3")
	me := in.Seat.String()
	for i := range in.View.Seats {
		s := &in.View.Seats[i]
		if s.ID != me {
			continue
		}
		for j := range s.Hand.Cards {
			if c := &s.Hand.Cards[j]; c.Name == "Champion of Dusk" {
				c.Purpose = &protocol.PurposeView{DrawsCounted: drawsSubtypeYouControl, DrawCountSubtype: "Vampire"}
			}
		}
	}
	if keep >= 0 {
		var cards []protocol.CardView
		for _, c := range in.View.Battlefield.Cards {
			if c.Controller == me && hasSubtypeWord(&c, "vampire") {
				if keep == 0 {
					continue
				}
				keep--
			}
			cards = append(cards, c)
		}
		in.View.Battlefield.Cards = cards
	}
	return in
}

func championValue(t *testing.T, cfg Config, in aiseat.Input) (float64, purposeSet, *state, *Policy) {
	t.Helper()
	p := NewWithConfig(cfg)
	st := p.newState(in)
	for _, c := range st.mine {
		if c.Name == "Champion of Dusk" {
			return p.resolvedValue(st, c), castPurpose(c, castParams{}), st, p
		}
	}
	t.Fatal("no Champion of Dusk in hand")
	return 0, purposeSet{}, nil, nil
}

func TestChampionOfDuskCountsTheVampires(t *testing.T) {
	_, ps, st, p := championValue(t, DefaultConfig(), championInput(t, -1))
	if ps.drawsCounted != drawsSubtypeYouControl || ps.drawCountSubtype != "Vampire" {
		t.Fatalf("Champion declares %q %q", ps.drawsCounted, ps.drawCountSubtype)
	}
	if n := st.permanentsOfSubtype("Vampire"); n != 16 {
		t.Errorf("the bot's Vampires: %d, want 16", n)
	}
	if n := st.drawnCards(ps, 0, false); n != 16 {
		t.Errorf("drawn on the board: %v, want 16", n)
	}
	var champ, clav, ayara *protocol.CardView
	for _, c := range st.mine {
		switch c.Name {
		case "Champion of Dusk":
			champ = c
		case "Ayara, First of Locthwain":
			ayara = c
		}
	}
	for i := range st.seat.Command.Cards {
		if c := &st.seat.Command.Cards[i]; c.Name == "Clavileño, First of the Blessed" {
			clav = c
		}
	}
	for _, c := range st.mine {
		if c.Name == "Clavileño, First of the Blessed" {
			clav = c
		}
	}
	if n := p.countedDrawSelf(st, ps, champ); n != 1 {
		t.Errorf("the Champion itself: %v, want 1", n)
	}
	if clav == nil || !st.addsToCountedDraw(ps, clav) {
		t.Error("Clavileño, a Vampire, should add to the count")
	}
	if ayara == nil || st.addsToCountedDraw(ps, ayara) {
		t.Error("Ayara, an Elf, should not add to the count")
	}
}

func TestChampionOfDuskIsWorthMoreBesideVampires(t *testing.T) {
	alone, _, _, _ := championValue(t, DefaultConfig(), championInput(t, 0))
	three, _, _, _ := championValue(t, DefaultConfig(), championInput(t, 3))
	if three <= alone {
		t.Errorf("beside three Vampires the Champion is worth %.2f, want more than %.2f alone", three, alone)
	}
	off := DefaultConfig()
	off.PriceSubtypeCountedDraws = false
	if _, ps, _, p := championValue(t, off, championInput(t, 0)); p.purposePriced(ps) {
		t.Error("switch off: the declared draw is priced")
	}
	offAlone, _, _, _ := championValue(t, off, championInput(t, 0))
	offThree, _, _, _ := championValue(t, off, championInput(t, 3))
	if offAlone != offThree {
		t.Errorf("switch off: %.2f alone and %.2f beside three, want the same flat price", offAlone, offThree)
	}
	if !DefaultConfig().PriceSubtypeCountedDraws || BaselineConfig().PriceSubtypeCountedDraws {
		t.Error("want PriceSubtypeCountedDraws on in DefaultConfig, off in BaselineConfig")
	}
}
