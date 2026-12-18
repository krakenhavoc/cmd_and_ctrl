package heuristic

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lookahead_internal_test.go is #6642: the one-turn lookahead
// (Config.Lookahead, off by default) whose forecast reads the mana,
// cards and drain channels as well as board combat
// (Config.LookaheadChannels). Round 11's like-for-like version re-ranked
// only casts board combat can see, and only when today's best cast was
// one of them; with the channels on, a draw, ramp or drain cast is read
// too, so it is compared instead of switching the lookahead off.

var laSeats = []uuid.UUID{uuid.New(), uuid.New(), uuid.New(), uuid.New()}

func laCard(id string, seat int, name, typ, cost string, power, tough int) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: name, TypeLine: typ, ManaCost: cost, Power: power, Toughness: tough,
		Owner: laSeats[seat].String(), Controller: laSeats[seat].String(), KnownByYou: true}
}

func laLand(id string) protocol.CardView {
	c := laCard(id, 0, "Forest", "Basic Land — Forest", "", 0, 0)
	c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}"}}
	return c
}

func laCast(t *testing.T, c protocol.CardView, x int) legal.Move {
	t.Helper()
	b, err := json.Marshal(map[string]any{"instance_id": c.InstanceID, "from_zone": "hand", "x_value": x})
	if err != nil {
		t.Fatal(err)
	}
	return legal.Move{Type: legal.TypeCastSpell, Player: laSeats[0], Kind: legal.KindCast,
		Label: "Cast " + c.Name, Source: uuid.MustParse(c.InstanceID), Params: b}
}

// laInput is seat 0's own precombat main phase with six untapped
// Forests, a 3/3 across the table, and `hand` on offer to cast.
func laInput(t *testing.T, oppLife int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	var v protocol.GameView
	v.State = "active"
	for i, id := range laSeats {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id.String(), Seat: i, Life: 40, MaxHandSize: 7,
			Library: protocol.ZoneView{Kind: "library", Count: 60}})
	}
	for i := 1; i < 4; i++ {
		v.Seats[i].Life = oppLife
	}
	v.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Count: len(hand), Cards: hand}
	v.Turn = protocol.TurnView{Seq: 1, Number: 5, Step: "precombat_main", ActiveSeat: 0}
	bf := []protocol.CardView{laCard(uuid.NewString(), 1, "Bear", "Creature — Bear", "{1}{G}", 3, 3)}
	for range 6 {
		bf = append(bf, laLand(uuid.NewString()))
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: bf, Count: len(bf)}
	moves := []legal.Move{{Type: legal.TypePassPriority, Player: laSeats[0], Kind: legal.KindPass, Label: "Pass priority"}}
	for _, c := range hand {
		moves = append(moves, laCast(t, c, 0))
	}
	return aiseat.Input{View: v, Seat: laSeats[0], Moves: moves}
}

func laPolicy(on, channels bool) *Policy {
	cfg := DefaultConfig()
	cfg.Lookahead = on
	cfg.LookaheadChannels = channels
	return NewWithConfig(cfg)
}

func laPrices(p *Policy, in aiseat.Input) map[int]float64 {
	st := p.newState(in)
	return p.lookaheadPrices(context.Background(), st, in.Moves, -1000, nil)
}

func laBody() protocol.CardView {
	return laCard(uuid.NewString(), 0, "Ogre", "Creature — Ogre", "{1}{G}", 2, 2)
}

// The shipped config never looks ahead.
func TestLookaheadIsOffByDefault(t *testing.T) {
	if DefaultConfig().Lookahead || DefaultConfig().LookaheadChannels {
		t.Fatal("the lookahead ships on")
	}
	in := laInput(t, 40, laBody(), laCard(uuid.NewString(), 0, "Hill Giant", "Creature — Giant", "{3}{G}", 3, 3))
	if got := laPrices(NewWithConfig(DefaultConfig()), in); len(got) != 0 {
		t.Fatalf("adjusted with the switch off: %v", got)
	}
}

// Each channel reads its cast: a draw, a rock, a ramp spell and a drain
// each have an outlook the forecast prices, and a sorcery that declares
// nothing has none.
func TestLookaheadChannelsReadEachKindOfCast(t *testing.T) {
	draw := laCard(uuid.NewString(), 0, "Deep Study", "Sorcery", "{3}{U}", 0, 0)
	draw.Purpose = &protocol.PurposeView{Draws: 3}
	rock := laCard(uuid.NewString(), 0, "Mind Stone", "Artifact", "{2}", 0, 0)
	rock.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}"}}
	ramp := laCard(uuid.NewString(), 0, "Cultivate", "Sorcery", "{2}{G}", 0, 0)
	ramp.Purpose = &protocol.PurposeView{Lands: 2}
	drain := laCard(uuid.NewString(), 0, "Exsanguinate", "Sorcery", "{X}{B}{B}", 0, 0)
	drain.Purpose = &protocol.PurposeView{LoseLifeEachOpponentX: true}
	blank := laCard(uuid.NewString(), 0, "Odd Ritual", "Sorcery", "{2}", 0, 0)
	in := laInput(t, 40, draw, rock, ramp, drain, blank)
	in.Moves[4] = laCast(t, drain, 4)
	for _, channels := range []bool{false, true} {
		p := laPolicy(true, channels)
		st := p.newState(in)
		for i, want := range []bool{true, true, true, true, false} {
			o, ok := p.afterCast(st, in.Moves[i+1])
			if ok != (want && channels) {
				t.Errorf("channels %v, %s: read %v, want %v (%+v)", channels, in.Moves[i+1].Label, ok, want && channels, o)
			}
		}
		if !channels {
			continue
		}
		o, _ := p.afterCast(st, in.Moves[4])
		if o.drain != 4 {
			t.Errorf("Exsanguinate for 4 drains %d", o.drain)
		}
		if o, _ := p.afterCast(st, in.Moves[1]); o.drawn != 3 {
			t.Errorf("Deep Study draws %v", o.drawn)
		}
		if o, _ := p.afterCast(st, in.Moves[3]); o.mana != 2 {
			t.Errorf("Cultivate adds %d mana", o.mana)
		}
	}
}

// A loot is not cards: Faithless Looting's two draws less its two
// discards leave the cards channel at nothing, so the cast is not read.
func TestLookaheadLootIsNotCards(t *testing.T) {
	loot := laCard(uuid.NewString(), 0, "Faithless Looting", "Sorcery", "{R}", 0, 0)
	loot.Purpose = &protocol.PurposeView{Draws: 2, Discards: 2}
	in := laInput(t, 40, loot)
	p := laPolicy(true, true)
	if o, ok := p.afterCast(p.newState(in), in.Moves[1]); ok || o.drawn != 0 {
		t.Fatalf("a loot read as %v cards", o.drawn)
	}
}

// A draw spell is today's best cast. Board combat alone cannot read it,
// so round 11's version leaves the decision alone; with the channels on
// the forecast reads the cards it draws, and the 2/2 is compared with
// it, while the best cast keeps today's price.
func TestLookaheadChannelsCompareABodyWithADraw(t *testing.T) {
	draw := laCard(uuid.NewString(), 0, "Deep Study", "Sorcery", "{3}{U}", 0, 0)
	draw.Purpose = &protocol.PurposeView{Draws: 4}
	in := laInput(t, 40, laBody(), draw)
	if got := laPrices(laPolicy(true, false), in); len(got) != 0 {
		t.Fatalf("combat only adjusted a decision whose best cast it cannot read: %v", got)
	}
	got := laPrices(laPolicy(true, true), in)
	if _, ok := got[2]; ok {
		t.Fatalf("today's best cast was adjusted: %v", got)
	}
	if d, ok := got[1]; !ok || d >= 0 {
		t.Fatalf("the 2/2 was not marked down against four cards: %v", got)
	}
}

// A drain that sets up the next swing's kill is read as one: against
// seats at 5, Exsanguinate for 4 leaves each at 1, in reach of the 2/2
// already on the battlefield.
func TestLookaheadDrainFeedsTheNextSwing(t *testing.T) {
	drain := laCard(uuid.NewString(), 0, "Exsanguinate", "Sorcery", "{X}{B}{B}", 0, 0)
	drain.Purpose = &protocol.PurposeView{LoseLifeEachOpponentX: true}
	in := laInput(t, 5, drain)
	in.Moves[1] = laCast(t, drain, 4)
	attacker := laCard(uuid.NewString(), 0, "Wolf", "Creature — Wolf", "{1}{G}", 2, 2)
	attacker.Abilities = []string{"flying"}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, attacker)
	in.View.Battlefield.Count++
	p := laPolicy(true, true)
	st := p.newState(in)
	o, _ := p.afterCast(st, in.Moves[1])
	withKill := p.outlookValue(st, o)
	o.drain = 0
	if none := p.outlookValue(st, o); withKill-none < p.cfg.LookaheadNextTurn*p.cfg.NextKillBonus {
		t.Fatalf("the drain's forecast %.2f over %.2f leaves out the kill it sets up", withKill, none)
	}
}

// Nothing is re-ranked while a land drop is on offer.
func TestLookaheadWaitsForTheLandDrop(t *testing.T) {
	draw := laCard(uuid.NewString(), 0, "Deep Study", "Sorcery", "{3}{U}", 0, 0)
	draw.Purpose = &protocol.PurposeView{Draws: 4}
	in := laInput(t, 40, laBody(), draw)
	forest := laLand(uuid.NewString())
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, forest)
	in.View.Seats[0].Hand.Count++
	in.Moves = append(in.Moves, legal.Move{Type: legal.TypeCastSpell, Player: laSeats[0], Kind: legal.KindLand,
		Label: "Play Forest", Source: uuid.MustParse(forest.InstanceID),
		Params: json.RawMessage(`{"instance_id":"` + forest.InstanceID + `","from_zone":"hand"}`)})
	if got := laPrices(laPolicy(true, true), in); len(got) != 0 {
		t.Fatalf("adjusted with a land drop on offer: %v", got)
	}
}
