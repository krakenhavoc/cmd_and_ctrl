package ws

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/coverage"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_presort_cards_test.go plays trigger batches raised by the
// real cards, with their printed text, in the order the pre-sort suggests
// (protocol/trigger_order_suggest.go), from both harvest orders, and
// checks what the player ends up with. The S83 re-run of the
// trigger-order audit found each of them.

// usePrintedText serves the catalog's oracle fixtures as the printed text
// a live table reads from Scryfall.
func usePrintedText(t *testing.T) {
	t.Helper()
	fixture, err := coverage.LoadOracleFixture("../cards/coverage/testdata/oracle")
	if err != nil {
		t.Fatal(err)
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := fixture[id.String()]
		if !ok {
			return oracletext.Card{}, false
		}
		out := oracletext.Card{Name: c.Name}
		for _, f := range c.AllFaces() {
			out.Faces = append(out.Faces, oracletext.Face{Name: f.Name, Text: f.Text})
		}
		return out, true
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })
}

// presortPermanent puts a permanent onto me's battlefield.
func presortPermanent(t *testing.T, g *game.Game, me *game.Player, name, typeLine, oracleID string, power, toughness int) {
	t.Helper()
	if _, err := g.SpawnCards(me.ID, me.ID, game.ZoneBattlefield, game.Card{
		Name: name, TypeLine: typeLine, OracleID: oracleID, Power: power, Toughness: toughness,
	}, 1); err != nil {
		t.Fatalf("spawn %s: %v", name, err)
	}
}

// controlsNamed counts the permanents with name that me controls.
func controlsNamed(g *game.Game, me *game.Player, name string) int {
	n := 0
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == me.ID && strings.EqualFold(c.Name, name) {
			n++
		}
	}
	return n
}

// presortCase is one batch: setup raises it and returns its controller,
// first is the source whose trigger the pre-sort puts first, and check
// reads the table once the batch has resolved.
type presortCase struct {
	name  string
	setup func(t *testing.T, g *game.Game) *game.Player
	first string
	check func(t *testing.T, g *game.Game, me *game.Player)
}

func playPresortCases(t *testing.T, cases []presortCase) {
	usePrintedText(t)
	for _, c := range cases {
		for _, harvest := range []string{"as harvested", "harvested the other way"} {
			t.Run(c.name+"/"+harvest, func(t *testing.T) {
				_, g := newAutoAnswerRoom(t)
				for _, p := range g.Seats {
					if err := g.SetTriggerOrderPreference(p.ID, game.TriggerOrderAlways); err != nil {
						t.Fatal(err)
					}
				}
				me := c.setup(t, g)
				prompt := triggerOrderPromptOf(g, me.ID)
				if prompt == nil || len(prompt.TriggerOrderIDs) != 2 {
					t.Fatalf("trigger-order prompt = %+v, want one for two triggers", prompt)
				}
				if harvest != "as harvested" {
					g.WithWriteLock(func() { slices.Reverse(prompt.TriggerOrderIDs) })
				}
				order := protocol.SuggestedTriggerOrder(g, prompt.ID)
				if len(order) != 2 {
					t.Fatalf("suggested order %v, want two triggers", order)
				}
				for _, it := range g.PendingTriggers {
					if it.ID == order[0] && !strings.HasPrefix(it.Label, c.first) {
						t.Errorf("suggested %q first, want %s", it.Label, c.first)
					}
				}
				if err := g.ResolveTriggerOrder(prompt.ID, me.ID, order); err != nil {
					t.Fatal(err)
				}
				for i := 0; i < 6 && len(g.StackMeta) > 0 && len(g.PendingChoices) == 0; i++ {
					effectstest.PassPriorityAroundTable(t, g)
				}
				c.check(t, g, me)
			})
		}
	}
}

func TestPresortPlaysALowLifeCheckBeforeALifeGain(t *testing.T) {
	const (
		secondChanceOracle     = "aa19bbf0-7de3-4ec3-a98b-2ac7533c6b0b"
		convalescentCareOracle = "162407d9-3e3c-440f-a7a9-22936d99fc8a"
		formOfTheDragonOracle  = "7b389f2b-fddc-46fb-85d5-4470565323f3"
		fountainOracle         = "df024c55-c008-48ec-a1a5-02ce336e3de6"
		doggedPursuitOracle    = "987f8c13-0164-4536-b505-d9fa799222fb"
	)
	upkeepAtFive := func(name, oracleID string) func(*testing.T, *game.Game) *game.Player {
		return func(t *testing.T, g *game.Game) *game.Player {
			me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			presortPermanent(t, g, me, name, "Enchantment", oracleID, 0, 0)
			presortPermanent(t, g, me, "Fountain of Renewal", "Artifact", fountainOracle, 0, 0)
			g.WithWriteLock(func() { me.Life = 5 })
			effectstest.ToNextUpkeep(t, g)
			return me
		}
	}
	playPresortCases(t, []presortCase{
		{"Second Chance with Fountain of Renewal at 5 life", upkeepAtFive("Second Chance", secondChanceOracle), "Second Chance",
			func(t *testing.T, g *game.Game, me *game.Player) {
				if len(g.ExtraTurns) != 1 || me.Life != 6 {
					t.Errorf("extra turns %d, life %d; want 1 and 6", len(g.ExtraTurns), me.Life)
				}
			}},
		{"Convalescent Care with Fountain of Renewal at 5 life", upkeepAtFive("Convalescent Care", convalescentCareOracle), "Convalescent Care",
			func(t *testing.T, g *game.Game, me *game.Player) {
				if me.Life != 9 {
					t.Errorf("life %d, want 5 + 3 + 1", me.Life)
				}
			}},
		{"Form of the Dragon with Dogged Pursuit", func(t *testing.T, g *game.Game) *game.Player {
			me := g.Seats[g.Turn.ActiveSeat]
			presortPermanent(t, g, me, "Form of the Dragon", "Enchantment", formOfTheDragonOracle, 0, 0)
			presortPermanent(t, g, me, "Dogged Pursuit", "Enchantment", doggedPursuitOracle, 0, 0)
			effectstest.AdvanceTo(t, g, game.StepEnd)
			return me
		}, "Form of the Dragon", func(t *testing.T, g *game.Game, me *game.Player) {
			if me.Life != 6 {
				t.Errorf("life %d, want 5 + 1", me.Life)
			}
		}},
	})
}

func TestPresortPlaysFlubsByTheHand(t *testing.T) {
	const (
		flubsOracle   = "29356966-652d-4456-84c8-7aeab5fc8d05"
		tatyovaOracle = "0715e860-3b3b-4331-9718-207973e94fee"
	)
	// playALand leaves me with held cards in hand once the land is played.
	playALand := func(held int) func(*testing.T, *game.Game) *game.Player {
		return func(t *testing.T, g *game.Game) *game.Player {
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
			presortPermanent(t, g, me, "Flubs, the Fool", "Legendary Creature — Frog Scout", flubsOracle, 0, 5)
			presortPermanent(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid", tatyovaOracle, 3, 3)
			g.WithWriteLock(func() { me.Hand.Cards = me.Hand.Cards[:held] })
			effectstest.PlayLandFromHand(t, g, "Forest", "")
			return me
		}
	}
	playPresortCases(t, []presortCase{
		{"the last card in hand", playALand(0), "Flubs", func(t *testing.T, _ *game.Game, me *game.Player) {
			if n := me.Hand.Size(); n != 2 {
				t.Errorf("%d cards in hand, want both draws", n)
			}
		}},
		{"a card still in hand", playALand(1), "Tatyova", func(t *testing.T, g *game.Game, me *game.Player) {
			// Tatyova's card is one of the two Flubs's discard chooses from.
			if n := me.Hand.Size(); n != 2 || len(g.PendingChoices) == 0 {
				t.Errorf("%d cards in hand with %d prompts, want 2 and Flubs's discard", n, len(g.PendingChoices))
			}
		}},
	})
}

func TestPresortPlaysWolfcallersHowlBeforeASacrifice(t *testing.T) {
	const (
		howlOracle       = "e4383685-04e2-4516-b089-863c8d309250"
		taskmasterOracle = "162e45f5-edb8-4a13-acdc-8980ce5ba8ac"
	)
	playPresortCases(t, []presortCase{
		{"Wolfcaller's Howl with Demonic Taskmaster", func(t *testing.T, g *game.Game) *game.Player {
			me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			presortPermanent(t, g, me, "Wolfcaller's Howl", "Enchantment", howlOracle, 0, 0)
			presortPermanent(t, g, me, "Demonic Taskmaster", "Creature — Demon", taskmasterOracle, 4, 3)
			presortPermanent(t, g, me, "Hill Giant", "Creature — Giant", "", 3, 3)
			effectstest.ToNextUpkeep(t, g)
			return me
		}, "Wolfcaller's Howl", func(t *testing.T, g *game.Game, me *game.Player) {
			wolves := controlsNamed(g, me, "Wolf")
			if wolves == 0 || len(g.PendingChoices) != 1 || g.PendingChoices[0].Kind != game.PendingChoiceSacrifice {
				t.Fatalf("%d Wolves, prompts %+v; want Wolves and one sacrifice prompt", wolves, g.PendingChoices)
			}
			if n := len(g.PendingChoices[0].SacrificeOptions); n != wolves+1 {
				t.Errorf("%d creatures offered to the sacrifice, want the Giant and %d Wolves", n, wolves)
			}
		}},
	})
}

// #7674, owner decision (2026-12-23): your own destroy-all goes first.
func TestPresortPlaysYourDestroyAllBeforeYourNewCreature(t *testing.T) {
	const (
		rakdosOracle      = "03a4b997-4738-41a9-933f-e1f765e3a75a"
		sanctuaryOracle   = "1b70d7fa-ba2c-4945-b8fd-23623b88c036"
		novablastOracle   = "c3aa2554-1cea-45e7-8fc7-1c09bd82fadb"
		hordecallerOracle = "3fc4bdf1-7da3-4f9f-806f-f82cd18ea65f"
	)
	playPresortCases(t, []presortCase{
		{"Rakdos, the Showstopper with Blessed Sanctuary", func(t *testing.T, g *game.Game) *game.Player {
			me := g.Seats[g.Turn.ActiveSeat]
			presortPermanent(t, g, me, "Blessed Sanctuary", "Enchantment", sanctuaryOracle, 0, 0)
			effectstest.CastCatalogSpell(t, g, "Rakdos, the Showstopper", "Legendary Creature — Demon", rakdosOracle, nil)
			effectstest.PassPriorityAroundTable(t, g)
			return me
		}, "Rakdos", func(t *testing.T, g *game.Game, me *game.Player) {
			if controlsNamed(g, me, "Unicorn") != 1 {
				t.Error("the Unicorn faced Rakdos's coin flip")
			}
		}},
		{"Novablast Wurm with Razorkin Hordecaller", func(t *testing.T, g *game.Game) *game.Player {
			me := g.Seats[g.Turn.ActiveSeat]
			wurm := effectstest.PushDiesCreatureForTest(g, me.ID, "Novablast Wurm", novablastOracle, "Creature — Wurm", 7, 7)
			effectstest.PushDiesCreatureForTest(g, me.ID, "Razorkin Hordecaller", hordecallerOracle, "Creature — Human", 4, 4)
			effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
			if err := g.DeclareAttacker(wurm, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 8 && triggerOrderPromptOf(g, me.ID) == nil; i++ {
				if err := g.PassPriority(); err != nil {
					break
				}
			}
			return me
		}, "Novablast Wurm", func(t *testing.T, g *game.Game, me *game.Player) {
			if controlsNamed(g, me, "Gremlin") != 1 || controlsNamed(g, me, "Razorkin Hordecaller") != 0 {
				t.Errorf("want the Gremlin alive and the Hordecaller destroyed; Gremlins %d, Hordecallers %d",
					controlsNamed(g, me, "Gremlin"), controlsNamed(g, me, "Razorkin Hordecaller"))
			}
		}},
	})
}

// #7674, #7876: Impending Disaster takes the six lands Dragonmaster
// Outcast checks again as it resolves (CR 603.4), and not its Dragon, so
// the pre-sort puts the Outcast first from either harvest order.
func TestPresortKeepsADestroyOfLandsBehindWhatNeedsThem(t *testing.T) {
	const (
		disasterOracle = "cf0799f3-ef64-4fcc-924a-5265e52c9727"
		outcastOracle  = "b6fb79c3-cd32-4045-8177-e52841eea65b"
	)
	usePrintedText(t)
	for _, tc := range []struct {
		first   string
		dragons int
	}{{"Dragonmaster Outcast", 1}, {"Impending Disaster", 1}} {
		t.Run(tc.first+" first as harvested", func(t *testing.T) {
			_, g := newAutoAnswerRoom(t)
			for _, p := range g.Seats {
				if err := g.SetTriggerOrderPreference(p.ID, game.TriggerOrderAlways); err != nil {
					t.Fatal(err)
				}
			}
			me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			presortPermanent(t, g, me, "Impending Disaster", "Enchantment", disasterOracle, 0, 0)
			presortPermanent(t, g, me, "Dragonmaster Outcast", "Creature — Human Shaman", outcastOracle, 1, 1)
			for range 7 {
				presortPermanent(t, g, me, "Mountain", "Basic Land — Mountain", "", 0, 0)
			}
			effectstest.ToNextUpkeep(t, g)
			prompt := triggerOrderPromptOf(g, me.ID)
			if prompt == nil || len(prompt.TriggerOrderIDs) != 2 {
				t.Fatalf("trigger-order prompt = %+v, want one for two triggers", prompt)
			}
			label := func(id uuid.UUID) string {
				for _, it := range g.PendingTriggers {
					if it.ID == id {
						return it.Label
					}
				}
				return ""
			}
			// The last trigger harvested resolves first.
			if !strings.HasPrefix(label(prompt.TriggerOrderIDs[1]), tc.first) {
				g.WithWriteLock(func() { slices.Reverse(prompt.TriggerOrderIDs) })
			}
			order := protocol.SuggestedTriggerOrder(g, prompt.ID)
			if len(order) != 2 || !strings.HasPrefix(label(order[0]), "Dragonmaster Outcast") {
				t.Fatalf("suggested %v from %s first, want Dragonmaster Outcast first", order, tc.first)
			}
			if err := g.ResolveTriggerOrder(prompt.ID, me.ID, order); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 6 && len(g.StackMeta) > 0 && len(g.PendingChoices) == 0; i++ {
				effectstest.PassPriorityAroundTable(t, g)
			}
			if d, m := controlsNamed(g, me, "Dragon"), controlsNamed(g, me, "Mountain"); d != tc.dragons || m != 0 {
				t.Errorf("Dragons %d, Mountains %d; want %d and 0", d, m, tc.dragons)
			}
		})
	}
}
