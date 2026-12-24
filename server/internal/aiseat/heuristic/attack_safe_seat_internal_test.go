package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// choseWith is the label the bot plays with one Config change.
func choseWith(t *testing.T, in aiseat.Input, change func(*Config)) string {
	t.Helper()
	cfg := DefaultConfig()
	if change != nil {
		change(&cfg)
	}
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

// editCards applies edit to every permanent with this name.
func editCards(t *testing.T, in aiseat.Input, name string, edit func(*protocol.CardView)) {
	t.Helper()
	n := 0
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == name {
			edit(c)
			n++
		}
	}
	if n == 0 {
		t.Fatalf("no %s on the battlefield", name)
	}
}

// TestASureWalkerKillGoesBeforeAttrition pins #7611's
// judged-90083d92-1256-s3: Beast Whisperer's 2 power kills Garruk on 2
// loyalty past a tapped board, and the attrition plan sent it at Garruk's
// controller on 37. The guards change one fact each and the plan is back.
func TestASureWalkerKillGoesBeforeAttrition(t *testing.T) {
	const position = "judged-90083d92-1256-s3"
	const kill = "Attack Garruk, Cursed Huntsman with Beast Whisperer"
	const face = "Attack heuristic2 with Beast Whisperer"
	in := loadStrengthPosition(t, position)
	if got := choseWith(t, in, nil); got != kill {
		t.Errorf("chose %q, want %q", got, kill)
	}
	if got := choseWith(t, in, func(c *Config) { c.WalkerKillBeforeAttrition = false }); got != face {
		t.Errorf("switch off: chose %q, want the plan's %q", got, face)
	}

	in = loadStrengthPosition(t, position)
	editCards(t, in, "Garruk, Cursed Huntsman", func(c *protocol.CardView) { c.Counters["loyalty"] = 3 })
	if got := choseWith(t, in, nil); got != face {
		t.Errorf("Garruk survives on 3 loyalty: chose %q, want the plan's %q", got, face)
	}

	in = loadStrengthPosition(t, position)
	editCards(t, in, "Hazel of the Rootbloom", func(c *protocol.CardView) { c.Tapped = false })
	st := NewWithConfig(DefaultConfig()).newState(in)
	if d, ok := NewWithConfig(DefaultConfig()).sureWalkerKill(st, in.Moves, homeBlockers(st), 0, 0); ok {
		t.Errorf("Hazel untapped can block, but the kill still counts as certain: %s", d.Reason)
	}
}

// TestAWideSwingGoesAtTheOpenSeat pins #7611's judged-fdc5e0dd-917-s2:
// heuristic0 has no creatures, so a swing of Firebrand Archer and Veyran
// connects in full there, and Wingmantle Chaplain stops one of them at
// heuristic3. The guard gives heuristic0 a blocker: no seat is open then,
// and the swing's own price decides, as it did.
func TestAWideSwingGoesAtTheOpenSeat(t *testing.T) {
	const position = "judged-fdc5e0dd-917-s2"
	const open, blocked = "Attack heuristic0 with Firebrand Archer", "Attack heuristic3 with Firebrand Archer"
	off := func(c *Config) { c.WideKeepsOpenSeats = false }
	in := loadStrengthPosition(t, position)
	if got := choseWith(t, in, nil); got != open {
		t.Errorf("chose %q, want %q", got, open)
	}
	if got := choseWith(t, in, off); got != blocked {
		t.Errorf("switch off: chose %q, want the old %q", got, blocked)
	}

	in = loadStrengthPosition(t, position)
	var seat0 string
	for _, s := range in.View.Seats {
		if s.Name == "heuristic0" {
			seat0 = s.ID
		}
	}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, protocol.CardView{
		InstanceID: "00000000-0000-0000-0000-0000000007611", Name: "Wall", TypeLine: "Creature — Wall",
		Toughness: 3, Owner: seat0, Controller: seat0,
	})
	if on, was := choseWith(t, in, nil), choseWith(t, in, off); on != was || on != blocked {
		t.Errorf("no open seat: chose %q with the switch and %q without, want %q both times", on, was, blocked)
	}
}

// TestAGangBlockWeighsTheWholeAttacker pins #7611's
// judged-598499cf-848-s3: a 3/3 and a 2/2 at heuristic1 together kill the
// 5/5 commander Gonti, and both die to it. Their bodies are worth Gonti's
// body and no more, but not Gonti's body, engine and commander tax. The
// guard taps the 2/2: nothing at heuristic1 kills Gonti then, and it is
// still the better seat.
func TestAGangBlockWeighsTheWholeAttacker(t *testing.T) {
	const position = "judged-598499cf-848-s3"
	const safe, ganged = "Attack heuristic0 with Gonti, Canny Acquisitor", "Attack heuristic1 with Gonti, Canny Acquisitor"
	in := loadStrengthPosition(t, position)
	if got := choseWith(t, in, nil); got != safe {
		t.Errorf("chose %q, want %q", got, safe)
	}
	if got := choseWith(t, in, func(c *Config) { c.AttackGangFullWorth = false }); got != ganged {
		t.Errorf("switch off: chose %q, want the old %q", got, ganged)
	}

	in = loadStrengthPosition(t, position)
	editCards(t, in, "Archivist of Oghma", func(c *protocol.CardView) { c.Tapped = true })
	if got := choseWith(t, in, nil); got != ganged {
		t.Errorf("the 2/2 tapped: chose %q, want %q", got, ganged)
	}
}
