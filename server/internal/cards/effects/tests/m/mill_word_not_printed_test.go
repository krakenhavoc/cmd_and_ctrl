package testsm

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A card that reveals cards and puts them into a graveyard, without the word
// "mill", isn't a mill (CR 701.17a, Bruvac's ruling): Bruvac doesn't double it
// and "whenever a player mills" doesn't see it.

func rvSpell(name string) game.Card { return game.Card{Name: name, TypeLine: "Sorcery"} }
func rvLand(name string) game.Card  { return game.Card{Name: name, TypeLine: "Basic Land — Forest"} }

// rvTable is doubledMill with the victim's library cut to exactly `top`, short
// libraries of lands for everyone else, and a Glowing One ("whenever a player mills a nonland card, you gain 1 life") under
// the seat across the table.
func rvTable(t *testing.T, card, typeLine string, theirs bool, top ...game.Card) (g *game.Game, me, victim, watcher *game.Player, src uuid.UUID) {
	t.Helper()
	g, me, victim, src = doubledMill(t, card, typeLine, theirs, top...)
	victim.Library.Cards = victim.Library.Cards[len(victim.Library.Cards)-len(top):]
	for _, p := range g.Seats {
		if p != victim {
			effectstest.SeedSearchLibrary(p, rvLand("Other 1"), rvLand("Other 2"), rvLand("Other 3"), rvLand("Other 4"), rvSpell("Other 5"), rvSpell("Other 6"))
		}
	}
	watcher = g.Seats[(me.Seat+2)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, watcher.ID, "Glowing One", "Creature — Zombie Mutant", effectstest.OracleNamed(t, "Glowing One"), false)
	return g, me, victim, watcher, src
}

func rvNames(z *game.Zone) []string {
	var out []string
	for i := len(z.Cards) - 1; i >= 0; i-- {
		out = append(out, z.Cards[i].Name)
	}
	return out
}

// rvCast casts the named card from the active player's hand at `target`.
func rvCast(t *testing.T, g *game.Game, name, typeLine string, targets ...game.TargetRef) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, name, typeLine, effectstest.OracleNamed(t, name), targets)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestPuttingRevealedCardsIntoAGraveyardIsNotAMill(t *testing.T) {
	oneLand := []game.Card{rvSpell("Spell 1"), rvSpell("Spell 2"), rvLand("Land 1"), rvSpell("Keep 1"), rvSpell("Keep 2"), rvLand("Keep 3"), rvSpell("Keep 4")}
	fourLands := []game.Card{rvLand("Land 1"), rvSpell("Spell 1"), rvLand("Land 2"), rvLand("Land 3"), rvLand("Land 4"), rvSpell("Keep 1"), rvSpell("Keep 2"), rvLand("Keep 3")}
	keepOne, keepFour := []string{"Keep 1", "Keep 2", "Keep 3", "Keep 4"}, []string{"Keep 1", "Keep 2", "Keep 3"}

	for _, tc := range []struct {
		card, typeLine string
		// permanent puts the card on the battlefield before play runs.
		permanent bool
		// mine: the card's own controller is the one whose library moves.
		mine bool
		top  []game.Card
		play func(t *testing.T, g *game.Game, me, victim *game.Player, src uuid.UUID)
		keep []string
	}{
		{
			card: "Consuming Aberration", typeLine: "Creature — Horror", permanent: true, top: oneLand, keep: keepOne,
			play: func(t *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
				effectstest.CastVanillaSorceryForRevealTest(t, g, me)
				effectstest.PassPriorityAroundTable(t, g)
			},
		},
		{
			card: "Mind Funeral", top: fourLands, keep: keepFour,
			play: func(t *testing.T, g *game.Game, _, victim *game.Player, _ uuid.UUID) {
				rvCast(t, g, "Mind Funeral", "Sorcery", effectstest.PlayerTarget(victim.ID))
			},
		},
		{
			card: "Mirko Vosk, Mind Drinker", typeLine: "Legendary Creature — Vampire", permanent: true, top: fourLands, keep: keepFour,
			play: func(t *testing.T, g *game.Game, me, victim *game.Player, src uuid.UUID) {
				effectstest.DealCombatDamage(g, me.ID, src, victim.ID)
				effectstest.PassPriorityAroundTable(t, g)
			},
		},
		{
			card: "Mind Grind", top: fourLands, keep: keepFour,
			play: func(t *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
				effectstest.B06AddMana(me, "U", "B", "C", "C", "C", "C")
				effectstest.CastFromHandForTest(t, g, me, "Mind Grind", "Sorcery", "{X}{U}{B}", effectstest.OracleNamed(t, "Mind Grind"),
					game.CastSpellParams{Strict: true, XValue: 4})
				effectstest.PassPriorityAroundTable(t, g)
			},
		},
		{
			card: "Undercity Informer", typeLine: "Creature — Human Rogue", permanent: true, top: oneLand, keep: keepOne,
			play: func(t *testing.T, g *game.Game, me, victim *game.Player, src uuid.UUID) {
				effectstest.B06AddMana(me, "C")
				if err := g.ActivateCatalogAbility(me.ID, src, 0, game.ActivateAbilityParams{
					SacrificeIDs: []uuid.UUID{src}, Targets: []game.TargetRef{effectstest.PlayerTarget(victim.ID)},
				}); err != nil {
					t.Fatalf("activate: %v", err)
				}
				effectstest.PassPriorityAroundTable(t, g)
			},
		},
		{
			card: "Balustrade Spy", top: oneLand, keep: keepOne,
			play: func(t *testing.T, g *game.Game, _, victim *game.Player, _ uuid.UUID) {
				rvCast(t, g, "Balustrade Spy", "Creature — Vampire Rogue")
				effectstest.AnswerPickTargetPlayer(t, g, victim.ID)
				effectstest.PassPriorityAroundTable(t, g)
			},
		},
		{
			card: "Destroy the Evidence", top: oneLand, keep: keepOne,
			play: func(t *testing.T, g *game.Game, _, victim *game.Player, _ uuid.UUID) {
				land := effectstest.SeedLandOnBattlefield(g, victim.ID, "Swamp", "Basic Land — Swamp")
				rvCast(t, g, "Destroy the Evidence", "Sorcery", effectstest.CardTarget(land)...)
				// The destroyed land is in the graveyard too; it isn't part of the run.
				victim.Graveyard.Cards = slices.DeleteFunc(victim.Graveyard.Cards, func(c game.Card) bool { return c.InstanceID == land })
			},
		},
		{
			card: "Tunnel Vision", top: oneLand, keep: append([]string{"Land 1"}, keepOne...),
			play: func(t *testing.T, g *game.Game, me, victim *game.Player, _ uuid.UUID) {
				rvCast(t, g, "Tunnel Vision", "Sorcery", effectstest.PlayerTarget(victim.ID))
				effectstest.ActNameFor(t, g, me.ID, "Land 1")
				effectstest.PassPriorityAroundTable(t, g)
			},
		},
		{
			card: "Hermit Druid", typeLine: "Creature — Human Druid", permanent: true, mine: true, top: oneLand, keep: keepOne,
			play: func(t *testing.T, g *game.Game, me, _ *game.Player, src uuid.UUID) {
				effectstest.B06AddMana(me, "G")
				if err := g.ActivateCatalogAbility(me.ID, src, 0, game.ActivateAbilityParams{}); err != nil {
					t.Fatalf("activate: %v", err)
				}
				effectstest.PassPriorityAroundTable(t, g)
				if !slices.Contains(rvNames(me.Hand), "Land 1") {
					t.Error("the land isn't in hand")
				}
			},
		},
		{
			card: "Neurok Familiar", mine: true, top: oneLand, keep: append([]string{"Spell 2", "Land 1"}, keepOne...),
			play: func(t *testing.T, g *game.Game, _, _ *game.Player, _ uuid.UUID) {
				rvCast(t, g, "Neurok Familiar", "Creature — Bird")
				effectstest.PassPriorityAroundTable(t, g)
			},
		},
		{
			card: "Shapeshifter's Marrow", typeLine: "Enchantment", permanent: true,
			top:  []game.Card{{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, rvSpell("Keep 1"), rvSpell("Keep 2")},
			keep: []string{"Keep 1", "Keep 2"},
			play: func(t *testing.T, g *game.Game, _, victim *game.Player, src uuid.UUID) {
				effectstest.BeginUpkeep(t, g, victim.ID)
				effectstest.PassPriorityAroundTable(t, g)
				if got := effectstest.LayeredCard(t, g, src).Name; got != "Bear" {
					t.Errorf("the Marrow is %q, want a copy of Bear", got)
				}
			},
		},
	} {
		t.Run(tc.card, func(t *testing.T) {
			name := tc.card
			if !tc.permanent {
				name = ""
			}
			g, me, victim, watcher, src := rvTable(t, name, tc.typeLine, !tc.mine, tc.top...)
			life, from := watcher.Life, len(g.Events)
			tc.play(t, g, me, victim, src)
			if got := rvNames(victim.Library); !slices.Equal(got, tc.keep) {
				t.Errorf("the library holds %v, want %v (Bruvac doubles only a mill)", got, tc.keep)
			}
			if watcher.Life != life {
				t.Errorf("Glowing One gained %d life for cards nobody milled", watcher.Life-life)
			}
			// Everyone saw the run, and it left as ordinary zone moves.
			revealed, moved := false, 0
			for _, ev := range g.Events[from:] {
				switch {
				case ev.Kind == game.EventRevealCards:
					revealed = true
				case ev.Kind == game.EventMill:
					t.Errorf("%v was logged as a mill", ev.CardID)
				case ev.Kind == game.EventZoneMove && ev.OldZone == game.ZoneLibrary && ev.NewZone == game.ZoneGraveyard:
					moved++
				}
			}
			if !revealed {
				t.Error("nothing was revealed")
			}
			if moved == 0 {
				t.Error("no card was put into the graveyard from the library")
			}
		})
	}
}

// Largepox's "puts the top card of their library into their graveyard" is the
// same, one card for each player.
func TestLargepoxPutsOneCardFromEachLibraryIntoTheGraveyardUnderBruvac(t *testing.T) {
	g, me, _, watcher, _ := rvTable(t, "", "", true, rvSpell("Top"), rvSpell("Second"), rvSpell("Third"))
	libs := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		libs[p.ID] = p.Library.Size()
		p.Hand.Cards = nil
	}
	// Bruvac and Glowing One must outlast the creature sacrifice.
	fodder := []uuid.UUID{effectstest.PushVanillaCreature(g, me.ID, "Fodder", 1, 1), effectstest.PushVanillaCreature(g, watcher.ID, "Fodder", 1, 1)}
	life := watcher.Life
	rvCast(t, g, "Largepox", "Sorcery")
	for i := 0; i < 60 && len(g.PendingChoices) > 0; i++ {
		c := g.PendingChoices[0]
		if effectstest.IsSacrificePrompt(c) {
			pick := c.ChooseCards[0]
			for _, id := range fodder {
				if slices.Contains(c.ChooseCards, id) {
					pick = id
				}
			}
			effectstest.AnswerSacrifice(t, g, c.Chooser, pick)
		} else if err := g.ResolveChooseCards(c.ID, c.Chooser, c.ChooseCards[:max(c.ChooseMin, 1)]); err != nil {
			t.Fatalf("answer %q: %v", c.Reason, err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if got := libs[p.ID] - p.Library.Size(); got != 1 {
			t.Errorf("seat %d put %d cards into the graveyard, want 1", p.Seat, got)
		}
		if p.Counters[game.CounterPoison] != 1 {
			t.Errorf("seat %d: Largepox didn't finish", p.Seat)
		}
	}
	if watcher.Life != life-1 {
		t.Errorf("the Glowing One player is at %d life, want %d", watcher.Life, life-1)
	}
}

// Helm of Obedience does say "mills", so Bruvac still doubles it
// (tests/g/helm_x_bound_test.go).

// Rest in Peace exiles the revealed cards and no more: the fourth land that
// was revealed ends the run, though no land reaches the graveyard.
func TestMindFuneralsCardsAreExiledUnderRestInPeace(t *testing.T) {
	g, _, opp, _, _ := rvTable(t, "", "", true, rvLand("L1"), rvLand("L2"), rvSpell("S"), rvLand("L3"), rvLand("L4"), rvSpell("Keep"))
	g.Battlefield.Cards = slices.DeleteFunc(g.Battlefield.Cards, func(c game.Card) bool { return c.OracleID == effectstest.BruvacOracle })
	effectstest.PushCatalogPermanent(g, opp.ID, "Rest in Peace", "Enchantment", effectstest.OracleNamed(t, "Rest in Peace"), false)
	rvCast(t, g, "Mind Funeral", "Sorcery", effectstest.PlayerTarget(opp.ID))
	if opp.Graveyard.Size() != 0 || opp.Library.Size() != 1 {
		t.Errorf("graveyard %v, library %v, want an empty graveyard and only Keep left", rvNames(opp.Graveyard), rvNames(opp.Library))
	}
	exiled := 0
	for _, c := range g.Exile.Cards {
		if c.Owner == opp.ID {
			exiled++
		}
	}
	if exiled != 5 {
		t.Errorf("%d cards exiled, want the 5 revealed", exiled)
	}
}

// "One or more creature cards are put into your graveyard from your library"
// still sees the run, once.
func TestBalustradeSpysRunTriggersSidisiOnce(t *testing.T) {
	creature := func(n string) game.Card { return game.Card{Name: n, TypeLine: "Creature — Bear"} }
	g, me, _, _, _ := rvTable(t, "", "", false, creature("A"), creature("B"), rvLand("L"), rvSpell("Keep"))
	effectstest.PushCatalogPermanent(g, me.ID, "Sidisi, Brood Tyrant", "Legendary Creature — Snake Shaman", effectstest.OracleNamed(t, "Sidisi, Brood Tyrant"), false)
	rvCast(t, g, "Balustrade Spy", "Creature — Vampire Rogue")
	effectstest.AnswerPickTargetPlayer(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Zombie"); n != 1 {
		t.Errorf("%d Zombies, want 1: two creature cards went to the graveyard together", n)
	}
}

func TestACommanderInMindFuneralsRunIsOfferedTheCommandZone(t *testing.T) {
	for _, take := range []bool{true, false} {
		g, _, opp, _, _ := rvTable(t, "", "", true, rvLand("L1"), game.Card{Name: "Boss", TypeLine: "Legendary Creature — Human"},
			rvLand("L2"), rvLand("L3"), rvLand("L4"), rvSpell("Keep"))
		boss := opp.Library.Cards[len(opp.Library.Cards)-2].InstanceID
		effectstest.MarkCommanderCard(t, g, opp, boss)
		rvCast(t, g, "Mind Funeral", "Sorcery", effectstest.PlayerTarget(opp.ID))
		effectstest.AnswerCommanderReturn(t, g, opp.ID, take)
		if in := opp.Command.Contains(boss); in != take {
			t.Errorf("answer %v: the commander is in the command zone: %v", take, in)
		}
		if got := opp.Library.Size(); got != 1 {
			t.Errorf("answer %v: %d cards left in the library, want 1", take, got)
		}
	}
}

// A card in the run that two replacements both want waits for its owner, and
// the cards below it wait with it.
func TestTheRestOfMindFuneralsRunWaitsForAReplacementPrompt(t *testing.T) {
	g, _, opp, _, _ := rvTable(t, "", "", true, rvLand("L1"), game.Card{Name: "Needle", TypeLine: "Sorcery"},
		rvLand("L2"), rvLand("L3"), rvLand("L4"), rvSpell("Keep"))
	effectstest.SeedOrderProbes(g, opp.ID, effectstest.GraveyardOrderProbeOracles, "Graveyard Order Probe")
	rvCast(t, g, "Mind Funeral", "Sorcery", effectstest.PlayerTarget(opp.ID))
	if got := rvNames(opp.Library); !slices.Equal(got, []string{"Needle", "L2", "L3", "L4", "Keep"}) {
		t.Fatalf("with the prompt open the library holds %v", got)
	}
	g = effectstest.RestoreRoundTrip(t, g, true)
	opp = effectstest.SeatByID(g, opp.ID)
	effectstest.AnswerExileOrder(t, g)
	if got := rvNames(opp.Library); !slices.Equal(got, []string{"Keep"}) {
		t.Errorf("after the answer the library holds %v, want only Keep", got)
	}
}
