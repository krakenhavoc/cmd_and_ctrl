package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// costly_yes_test.go covers #7617: a yes, a tap or a shared draw priced by
// what it costs the bot. Each switch has its judged window, on and off, and
// boards where the old answer must stand.

// The frozen windows below were recorded before the cards declared these
// facts (as with #7420's Suffer the Past), so each test adds the one its
// card declares today; the suite keeps the views as they are.

func declareTapOffer(t *testing.T, in *aiseat.Input) {
	t.Helper()
	ch := &in.View.PendingChoices[0]
	ch.DeclineTokens = 1
	for _, c := range in.View.Battlefield.Cards {
		if c.Controller == in.Seat.String() && strings.Contains(ch.Reason, "tap "+c.Name+"?") {
			ch.AcceptTaps = c.InstanceID
		}
	}
	if ch.AcceptTaps == "" {
		t.Fatal("the offer's permanent is not on the battlefield")
	}
}

func declareUpkeepDraw(_ *testing.T, in *aiseat.Input) { in.View.PendingChoices[0].AcceptDraws = 1 }

func declareSharedDraw(t *testing.T, in *aiseat.Input) {
	t.Helper()
	editCards(t, in, func(c *protocol.CardView) bool {
		if c.Name != "Temple Bell" {
			return false
		}
		c.ActivatedAbilities[0].Purpose.EachPlayerDraws = 1
		return true
	})
}

func loadDeclared(t *testing.T, id string, declare func(*testing.T, *aiseat.Input)) aiseat.Input {
	t.Helper()
	in := loadStrengthPosition(t, id)
	if declare != nil {
		declare(t, &in)
	}
	return in
}

// costlyYesCase is one judged window: the switch that fixes it, a part of
// the answer it wants and a part of the answer the switch off gives.
var costlyYesCases = []struct {
	name, id  string
	declare   func(*testing.T, *aiseat.Input)
	set       func(*Config, bool)
	get       func(Config) bool
	want, was string
}{
	{"own loss", "judged-50d1e18c-2332-s0", nil, func(c *Config, v bool) { c.DeclineOwnLoss = v }, func(c Config) bool { return c.DeclineOwnLoss }, ": no", ": yes"},
	{"tap offer, Kodama", "judged-ce8cc171-1023-s1", declareTapOffer, func(c *Config, v bool) { c.PriceTapOffers = v }, func(c Config) bool { return c.PriceTapOffers }, "They get a Vampire", "Tap it"},
	{"tap offer, Winter", "judged-3d2d1a20-1544-s1", declareTapOffer, func(c *Config, v bool) { c.PriceTapOffers = v }, func(c Config) bool { return c.PriceTapOffers }, "They get a Vampire", "Tap it"},
	{"upkeep draw", "judged-1863c718-730-s0", declareUpkeepDraw, func(c *Config, v bool) { c.PriceUpkeepDraws = v }, func(c Config) bool { return c.PriceUpkeepDraws }, ": decline", ": pay {2}"},
	{"tax", "judged-85176141-1155-s1", nil, func(c *Config, v bool) { c.TaxKeepsRemoval = v }, func(c Config) bool { return c.TaxKeepsRemoval }, ": decline", ": pay {1}"},
	{"shared draw", "judged-eb525546-2089-s0", declareSharedDraw, func(c *Config, v bool) { c.LeaderSkipsSharedDraws = v }, func(c Config) bool { return c.LeaderSkipsSharedDraws }, "Pass priority", "Temple Bell"},
}

func TestACostlyYesIsPriced(t *testing.T) {
	for _, c := range costlyYesCases {
		t.Run(c.name, func(t *testing.T) {
			in := loadDeclared(t, c.id, c.declare)
			if got := topLabel(t, DefaultConfig(), in); !strings.Contains(got, c.want) {
				t.Errorf("on: chose %q, want %q", got, c.want)
			}
			off := DefaultConfig()
			c.set(&off, false)
			if got := topLabel(t, off, in); !strings.Contains(got, c.was) {
				t.Errorf("off: chose %q, want the old %q", got, c.was)
			}
			if !c.get(DefaultConfig()) || c.get(BaselineConfig()) {
				t.Error("the switch is on in DefaultConfig and off in BaselineConfig")
			}
		})
	}
}

// editCards applies f to every battlefield card and fails when it changed
// none.
func editCards(t *testing.T, in *aiseat.Input, f func(*protocol.CardView) bool) {
	t.Helper()
	n := 0
	for i := range in.View.Battlefield.Cards {
		if f(&in.View.Battlefield.Cards[i]) {
			n++
		}
	}
	if n == 0 {
		t.Fatal("the edit matched no card")
	}
}

func wantLabel(t *testing.T, in aiseat.Input, want string) {
	t.Helper()
	if got := topLabel(t, DefaultConfig(), in); !strings.Contains(got, want) {
		t.Errorf("chose %q, want %q", got, want)
	}
}

func opponentOf(t *testing.T, in aiseat.Input) string {
	t.Helper()
	for i := range in.View.Seats {
		if s := &in.View.Seats[i]; s.ID != in.Seat.String() && !s.Eliminated {
			return s.ID
		}
	}
	t.Fatal("no live opponent")
	return ""
}

func TestOwnLossPromptGuards(t *testing.T) {
	const id = "judged-50d1e18c-2332-s0"
	t.Run("an opponent's creature is destroyed", func(t *testing.T) {
		in := loadStrengthPosition(t, id)
		opp := opponentOf(t, in)
		editCards(t, &in, func(c *protocol.CardView) bool {
			if c.Name != "Ghalta, Stampede Tyrant" {
				return false
			}
			c.Controller, c.Owner = opp, opp
			return true
		})
		wantLabel(t, in, ": yes")
	})
	t.Run("a flicker of our own is taken", func(t *testing.T) {
		in := loadStrengthPosition(t, id)
		in.View.StackItems[0].Label = "Felidar Guardian — exile another target permanent you control, then return it to the battlefield"
		wantLabel(t, in, ": yes")
	})
}

func TestTapOfferGuards(t *testing.T) {
	t.Run("nothing to block", func(t *testing.T) {
		in := loadDeclared(t, "judged-ce8cc171-1023-s1", declareTapOffer)
		me := in.Seat.String()
		editCards(t, &in, func(c *protocol.CardView) bool {
			if c.Controller == me || !isCreature(c) {
				return false
			}
			c.Power = 0
			return true
		})
		wantLabel(t, in, "Tap it")
	})
	t.Run("a chump that kills nothing", func(t *testing.T) {
		in := loadDeclared(t, "judged-ce8cc171-1023-s1", declareTapOffer)
		me := in.Seat.String()
		editCards(t, &in, func(c *protocol.CardView) bool {
			if c.Name == "Kodama of the East Tree" {
				c.Power, c.Toughness = 0, 1
				return true
			}
			// Every attacker beats a 0/1.
			if c.Controller != me && isCreature(c) {
				c.Power = max(c.Power, 1)
			}
			return false
		})
		wantLabel(t, in, "Tap it")
	})
}

func TestUpkeepDrawPaidWhenItCostsNoCast(t *testing.T) {
	in := loadDeclared(t, "judged-1863c718-730-s0", declareUpkeepDraw)
	for i := range in.View.Seats {
		if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
			// Without Gonti the four mana left still cast the best of the
			// hand's casts the six would.
			s.Command.Cards, s.Command.Count = nil, 0
		}
	}
	wantLabel(t, in, ": pay {2}")
}

func TestTaxPaidWhenRemovalStaysCastable(t *testing.T) {
	const id = "judged-85176141-1155-s1"
	t.Run("a third land open", func(t *testing.T) {
		in := loadStrengthPosition(t, id)
		me, done := in.Seat.String(), false
		editCards(t, &in, func(c *protocol.CardView) bool {
			if done || c.Controller != me || c.Name != "Swamp" || !c.Tapped {
				return false
			}
			c.Tapped, done = false, true
			return true
		})
		wantLabel(t, in, ": pay {1}")
	})
	t.Run("no removal in hand", func(t *testing.T) {
		in := loadStrengthPosition(t, id)
		for i := range in.View.Seats {
			if s := &in.View.Seats[i]; s.ID == in.Seat.String() {
				var hand []protocol.CardView
				for _, c := range s.Hand.Cards {
					if c.Name != "Terminate" {
						hand = append(hand, c)
					}
				}
				s.Hand.Cards, s.Hand.Count = hand, len(hand)
			}
		}
		wantLabel(t, in, ": pay {1}")
	})
}

func TestSharedDrawTakenWhenItPays(t *testing.T) {
	t.Run("not far ahead", func(t *testing.T) {
		wantLabel(t, loadDeclared(t, "judged-02f803a7-1909-s1", declareSharedDraw), "Temple Bell")
	})
	t.Run("the bot's own draw punisher", func(t *testing.T) {
		in := loadDeclared(t, "judged-eb525546-2089-s0", declareSharedDraw)
		opp := opponentOf(t, in)
		for i := range in.View.Seats {
			if in.View.Seats[i].ID == opp {
				in.View.Seats[i].Life = 1
			}
		}
		editCards(t, &in, func(c *protocol.CardView) bool {
			if c.Name != "Mavren Fein, Dusk Apostle" {
				return false
			}
			c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{
				Kind: "triggered", Label: "They lose 1 life",
				Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1},
			})
			return true
		})
		wantLabel(t, in, "Temple Bell")
	})
}
