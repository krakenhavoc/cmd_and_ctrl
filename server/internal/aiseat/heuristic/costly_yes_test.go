package heuristic

import (
	"slices"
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
	editCostlyCards(t, in, func(c *protocol.CardView) bool {
		if c.Name != "Temple Bell" {
			return false
		}
		c.ActivatedAbilities[0].Purpose.EachPlayerDraws = 1
		return true
	})
}

// declareRow stamps pv on the one triggered row labelled label of every
// card named name the bot's view shows.
func declareRow(t *testing.T, in *aiseat.Input, name, label string, pv protocol.PurposeView) {
	t.Helper()
	n := 0
	stamp := func(cs []protocol.CardView) {
		for i := range cs {
			if cs[i].Name != name {
				continue
			}
			rows := slices.Clone(cs[i].AbilityRows)
			for j := range rows {
				if rows[j].Kind == "triggered" && rows[j].Label == label {
					rows[j].Purpose = &pv
					n++
				}
			}
			cs[i].AbilityRows = rows
		}
	}
	stamp(in.View.Battlefield.Cards)
	for i := range in.View.Seats {
		stamp(in.View.Seats[i].Hand.Cards)
	}
	if n == 0 {
		t.Fatalf("%s has no triggered row %q in the view", name, label)
	}
}

// declareCrawler is Psychosis Crawler as today's catalog declares it.
func declareCrawler(t *testing.T, in *aiseat.Input) {
	t.Helper()
	declareRow(t, in, "Psychosis Crawler", "Each opponent loses 1 life", protocol.PurposeView{Fires: "you_draw", LoseLifeEachOpponent: 1})
	editCostlyCards(t, in, func(c *protocol.CardView) bool {
		if c.Name != "Psychosis Crawler" {
			return false
		}
		c.Purpose = &protocol.PurposeView{SizeCounts: "hand"}
		return true
	})
}

func declareCovetous(t *testing.T, in *aiseat.Input) {
	t.Helper()
	declareRow(t, in, "Covetous Dragon", "Sacrifice it", protocol.PurposeView{SacrificedWithout: "artifact"})
}

func declareSheoldred(t *testing.T, in *aiseat.Input) {
	t.Helper()
	declareRow(t, in, "Sheoldred, Whispering One", "That player sacrifices a creature",
		protocol.PurposeView{Answers: &[]string{"remove"}, Fires: "opponent_upkeep", PlayerSacrifices: "creature"})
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
	{"shared draw", "judged-eb525546-2089-s0", declareSharedDraw, func(c *Config, v bool) { c.PriceFixedSymmetricDraws = v }, func(c Config) bool { return c.PriceFixedSymmetricDraws }, "Pass priority", "Temple Bell"},
	{"gift to a draw payoff", "judged-5f1c08d8-1349-s3", declareCrawler, func(c *Config, v bool) { c.GiftDrawPayoffs = v }, func(c Config) bool { return c.GiftDrawPayoffs }, "targeting heuristic2", "targeting heuristic1"},
	{"sacrificed as it lands", "judged-2c89f2a3-927-s3", declareCovetous, func(c *Config, v bool) { c.UnsupportedCasts = v }, func(c Config) bool { return c.UnsupportedCasts }, "Cast Jegantha", "Cast Covetous Dragon"},
	{"a lone creature under an upkeep edict", "judged-4b9dcb16-1764-s2", declareSheoldred, func(c *Config, v bool) { c.PriceUpkeepEdicts = v }, func(c Config) bool { return c.PriceUpkeepEdicts }, "March of the Canonized for X=5", "Cast Scion of Calamity"},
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

// editCostlyCards applies f to every battlefield card and fails when it changed
// none.
func editCostlyCards(t *testing.T, in *aiseat.Input, f func(*protocol.CardView) bool) {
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
		editCostlyCards(t, &in, func(c *protocol.CardView) bool {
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
		editCostlyCards(t, &in, func(c *protocol.CardView) bool {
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
		editCostlyCards(t, &in, func(c *protocol.CardView) bool {
			if c.Name == "Kodama of the East Tree" {
				c.Power, c.Toughness = 0, 1
				return true
			}
			// Armed with Proof's Clues are +2/+0 Equipment their seat
			// equips next turn (CrackBackEquips, crack_back_equips.go),
			// which makes the crack-back need even a 0/1. Taken off, so
			// this case still asks only about a chump that kills nothing.
			if c.Name == "Clue" && isEquipment(c) {
				c.AbilityRows = nil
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
		editCostlyCards(t, &in, func(c *protocol.CardView) bool {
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

// addPermanent puts c on the battlefield in the copy of the view in holds.
func addPermanent(in *aiseat.Input, c protocol.CardView, controller string) {
	c.InstanceID = "77777777-7777-4777-8777-777777777777"
	c.KnownByYou = true
	c.Controller, c.Owner = controller, controller
	in.View.Battlefield.Cards = append(slices.Clone(in.View.Battlefield.Cards), c)
}

func TestGiftDrawPayoffGuards(t *testing.T) {
	const id = "judged-5f1c08d8-1349-s3"
	seatNamed := func(in aiseat.Input, name string) string {
		for i := range in.View.Seats {
			if in.View.Seats[i].Name == name {
				return in.View.Seats[i].ID
			}
		}
		t.Fatalf("no seat %s", name)
		return ""
	}
	t.Run("the payoff is the bot's own", func(t *testing.T) {
		in := loadDeclared(t, id, declareCrawler)
		editCostlyCards(t, &in, func(c *protocol.CardView) bool {
			if c.Name != "Psychosis Crawler" {
				return false
			}
			c.Controller, c.Owner = in.Seat.String(), in.Seat.String()
			return true
		})
		wantLabel(t, in, "targeting heuristic1")
	})
	t.Run("both opponents have one", func(t *testing.T) {
		in := loadDeclared(t, id, declareCrawler)
		for _, c := range in.View.Battlefield.Cards {
			if c.Name == "Psychosis Crawler" {
				addPermanent(&in, c, seatNamed(in, "heuristic2"))
				break
			}
		}
		wantLabel(t, in, "targeting heuristic1")
	})
	for name, pv := range map[string]protocol.PurposeView{
		"The Locust God": {Fires: "you_draw", Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying,haste"},
		"Niv-Mizzet":     {Fires: "you_draw", Targets: &[]protocol.TargetPurposeView{{Damage: 1}}},
	} {
		t.Run(name, func(t *testing.T) {
			in := loadStrengthPosition(t, id)
			mine := in.Seat.String()
			price := func(pv *protocol.PurposeView, controller string) float64 {
				in := in
				c := protocol.CardView{Name: name, TypeLine: "Legendary Creature", Power: 4, Toughness: 4,
					AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: pv}}}
				addPermanent(&in, c, controller)
				p := NewWithConfig(DefaultConfig())
				st := p.newState(in)
				return p.giftsValue(st, map[string]*giftAmounts{seatNamed(in, "heuristic1"): {draws: 1}}, nil)
			}
			h1 := seatNamed(in, "heuristic1")
			if with, without := price(&pv, h1), price(nil, h1); !(with < without) {
				t.Errorf("a card for its controller is worth %.3f, %.3f without the row: want less", with, without)
			}
			if with, without := price(&pv, mine), price(nil, mine); with != without {
				t.Errorf("the bot's own row moved an opponent's gift: %.3f, want %.3f", with, without)
			}
		})
	}
}

func TestUnsupportedCastGuards(t *testing.T) {
	const id = "judged-2c89f2a3-927-s3"
	signet := protocol.CardView{Name: "Boros Signet", TypeLine: "Artifact", Tapped: true}
	t.Run("an artifact of its own", func(t *testing.T) {
		in := loadDeclared(t, id, declareCovetous)
		addPermanent(&in, signet, in.Seat.String())
		wantLabel(t, in, "Cast Covetous Dragon")
	})
	t.Run("an opponent's artifact", func(t *testing.T) {
		in := loadDeclared(t, id, declareCovetous)
		addPermanent(&in, signet, opponentOf(t, in))
		wantLabel(t, in, "Cast Jegantha")
	})
	t.Run("a two-word need", func(t *testing.T) {
		in := loadStrengthPosition(t, id)
		declareRow(t, &in, "Covetous Dragon", "Sacrifice it", protocol.PurposeView{SacrificedWithout: "snow land"})
		wantLabel(t, in, "Cast Jegantha") // lands, none of them snow
		addPermanent(&in, protocol.CardView{Name: "Snow-Covered Swamp", TypeLine: "Basic Snow Land — Swamp", Tapped: true}, in.Seat.String())
		wantLabel(t, in, "Cast Covetous Dragon")
	})
}

func TestUpkeepEdictGuards(t *testing.T) {
	const id = "judged-4b9dcb16-1764-s2"
	fodder := protocol.CardView{Name: "Squirrel", TypeLine: "Token Creature — Squirrel", Power: 1, Toughness: 1, IsToken: true, Tapped: true}
	t.Run("a token to feed it", func(t *testing.T) {
		in := loadDeclared(t, id, declareSheoldred)
		addPermanent(&in, fodder, in.Seat.String())
		wantLabel(t, in, "Cast Scion of Calamity")
	})
	t.Run("two edicts and one token", func(t *testing.T) {
		in := loadDeclared(t, id, declareSheoldred)
		addPermanent(&in, fodder, in.Seat.String())
		for _, c := range in.View.Battlefield.Cards {
			if c.Name == "Sheoldred, Whispering One" {
				c.InstanceID = "88888888-8888-4888-8888-888888888888"
				in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, c)
				break
			}
		}
		wantLabel(t, in, "March of the Canonized for X=5")
	})
	own := func(fires string) func(t *testing.T, in *aiseat.Input) {
		return func(t *testing.T, in *aiseat.Input) {
			declareRow(t, in, "Sheoldred, Whispering One", "That player sacrifices a creature",
				protocol.PurposeView{Fires: fires, PlayerSacrifices: "creature"})
			n := 0
			for i := range in.View.Battlefield.Cards {
				if c := &in.View.Battlefield.Cards[i]; c.Name == "Sheoldred, Whispering One" {
					// Not a creature, so it can't feed its own edict.
					c.Controller, c.Owner, c.TypeLine, n = in.Seat.String(), in.Seat.String(), "Enchantment", n+1
				}
			}
			if n != 1 {
				t.Fatalf("moved %d Sheoldreds", n)
			}
		}
	}
	t.Run("the bot's own, on opponents' upkeeps", func(t *testing.T) {
		wantLabel(t, loadDeclared(t, id, own("opponent_upkeep")), "Cast Scion of Calamity")
	})
	t.Run("the bot's own, on each upkeep", func(t *testing.T) {
		wantLabel(t, loadDeclared(t, id, own("each_upkeep")), "March of the Canonized for X=5")
	})
}
