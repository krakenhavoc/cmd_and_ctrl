package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stampIncarnation gives judged-eba0d739-1995-s3's frozen view the two
// declarations #8057 added: Brawn's keyword and Wonderscape Sage's
// discard. It reports whether it found both.
func stampIncarnation(p *Position) bool {
	brawn, sage := false, false
	for si := range p.Input.View.Seats {
		cards := append([]protocol.CardView(nil), p.Input.View.Seats[si].Hand.Cards...)
		for i := range cards {
			if cards[i].Name != "Brawn" || cards[i].Purpose == nil {
				continue
			}
			pv := *cards[i].Purpose
			pv.GraveyardTeamKeyword = "trample"
			cards[i].Purpose = &pv
			brawn = true
		}
		p.Input.View.Seats[si].Hand.Cards = cards
	}
	bf := append([]protocol.CardView(nil), p.Input.View.Battlefield.Cards...)
	for i := range bf {
		if bf[i].Name != "Wonderscape Sage" {
			continue
		}
		rows := append([]protocol.ActivatedAbilityView(nil), bf[i].ActivatedAbilities...)
		for j := range rows {
			if rows[j].Purpose == nil {
				continue
			}
			pv := *rows[j].Purpose
			pv.DiscardsUnlessNonbasic = 1
			rows[j].Purpose = &pv
			sage = true
		}
		bf[i].ActivatedAbilities = rows
	}
	p.Input.View.Battlefield.Cards = bf
	return brawn && sage
}

// TestBrawnIsDiscardedForTheLethalTrample: judged-eba0d739-1995-s3 stays
// a known miss because its frozen view predates Brawn's keyword and the
// Sage's discard. With both declared, the bot activates Wonderscape Sage
// returning a basic land, and with Config.IncarnationDiscardKill off it
// casts Brawn.
func TestBrawnIsDiscardedForTheLethalTrample(t *testing.T) {
	p, err := LoadFile(strengthDir + "/judged-eba0d739-1995-s3.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	if !stampIncarnation(&p) {
		t.Fatal("no Brawn in hand or no Wonderscape Sage row on the frozen view")
	}
	one := []Position{p}
	if r := Run(context.Background(), one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s with the live fields: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.IncarnationDiscardKill = false
	if r := Run(context.Background(), one, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("%s agrees with IncarnationDiscardKill off too; the switch is not what fixes it", r.ID)
	}
}
