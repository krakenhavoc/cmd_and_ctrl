package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// An ability on the stack still knows what its source knew when the source has
// left (CR 113.7a, 608.2h, #9113): the player it chose in secret, the type it
// named, whether it was tapped.

// lastKnownChoosesPlayer answers the card's secret choice with the first
// opponent.
func lastKnownChoosesPlayer(t *testing.T, g *game.Game, source uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.QueueSecretPlayerChoiceForEffect(me.ID, source, "choose", []uuid.UUID{g.Seats[1].ID, g.Seats[2].ID, g.Seats[3].ID}, game.ControlForDefense)
	})
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
}

func TestSecretlyChosenPlayerIsRevealedByACreatureThatDied(t *testing.T) {
	for _, killed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, chosen := g.Seats[0], g.Seats[1]
		leonin := effectstest.PushCatalogPermanent(g, me.ID, "Stalking Leonin", "Creature — Cat Archer", lastHostOracle(t, "Stalking Leonin"), false)
		lastKnownChoosesPlayer(t, g, leonin)
		raider := effectstest.B12Creature(g, chosen.ID, "Raider", "Creature — Bear", 2, 2)
		effectstest.FindBattlefieldCardForTest(g, raider).AttackingTarget = me.ID
		if err := g.ActivateCatalogAbility(me.ID, leonin, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(raider)}); err != nil {
			t.Fatal(err)
		}
		if killed {
			lastHostDestroy(t, g, leonin)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if lastHostOn(g, raider) {
			t.Errorf("Stalking Leonin, killed %v: the chosen player's attacker was not exiled", killed)
		}

		g = effectstest.NewCatalogGame(t)
		me, chosen = g.Seats[0], g.Seats[1]
		archon := effectstest.PushCatalogPermanent(g, me.ID, "Guardian Archon", "Creature — Archon", lastHostOracle(t, "Guardian Archon"), false)
		lastKnownChoosesPlayer(t, g, archon)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		if err := g.ActivateCatalogAbility(me.ID, archon, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}); err != nil {
			t.Fatal(err)
		}
		if killed {
			lastHostDestroy(t, g, archon)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.Gl6HasKeyword(t, g, bear, game.ProtectionFromPlayer(chosen.ID)) {
			t.Errorf("Guardian Archon, killed %v: no protection from the chosen player", killed)
		}

		g = effectstest.NewCatalogGame(t)
		me, chosen = g.Seats[0], g.Seats[1]
		emissary := effectstest.PushCatalogPermanent(g, me.ID, "Emissary of Grudges", "Creature — Efreet", lastHostOracle(t, "Emissary of Grudges"), false)
		lastKnownChoosesPlayer(t, g, emissary)
		bolt := effectstest.BoltFrom(t, g, chosen, me.ID)
		g.Turn.PriorityHolder = 0
		if err := g.ActivateCatalogAbility(me.ID, emissary, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bolt)}); err != nil {
			t.Fatal(err)
		}
		if killed {
			lastHostDestroy(t, g, emissary)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.LatestRetarget(g, me.ID) == nil {
			t.Errorf("Emissary of Grudges, killed %v: no new targets offered for the chosen player's spell", killed)
		}
	}
}

// "If this artifact is untapped", asked again as the ability resolves: of the
// artifact as it last existed once it is gone.
func TestUntappedArtifactDestroyedInResponse(t *testing.T) {
	for _, tc := range []struct {
		name string
		// run puts the trigger on the stack, calls respond, resolves it, and
		// returns how much it did.
		run  func(t *testing.T, g *game.Game, source uuid.UUID, respond func()) int
		full int
	}{
		{"Howling Mine", func(t *testing.T, g *game.Game, _ uuid.UUID, respond func()) int {
			effectstest.AdvanceToDrawStepOf(t, g, 1)
			n := g.Seats[1].Hand.Size()
			respond()
			effectstest.PassPriorityAroundTable(t, g)
			return g.Seats[1].Hand.Size() - n
		}, 1},
		{"Genesis Chamber", func(t *testing.T, g *game.Game, _ uuid.UUID, respond func()) int {
			bear := effectstest.CastCatalogSpell(t, g, "Bear", "Creature — Bear", "", nil)
			for i := 0; i < 16 && !lastHostOn(g, bear); i++ {
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
			}
			if effectstest.StackFullyEmpty(g) {
				t.Fatal("setup: no trigger")
			}
			respond()
			effectstest.PassPriorityAroundTable(t, g)
			return effectstest.CountBattlefieldNamed(g, g.Seats[0].ID, "Myr")
		}, 1},
		{"Blinkmoth Urn", func(t *testing.T, g *game.Game, _ uuid.UUID, respond func()) int {
			rock := effectstest.PushTestPermanent(g, g.Seats[1].ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
			effectstest.Batch01AdvanceToStepOf(t, g, 1, game.StepPrecombatMain)
			if effectstest.StackFullyEmpty(g) {
				t.Fatalf("setup: no trigger (%v)", rock)
			}
			respond()
			effectstest.PassPriorityAroundTable(t, g)
			return len(g.Seats[1].ManaPool.Units())
		}, 1},
	} {
		for _, r := range []struct {
			name                string
			token, tap, destroy bool
			want                int
		}{
			{"left alone", false, false, false, tc.full},
			{"destroyed", false, false, true, tc.full},
			{"a token, destroyed", true, false, true, tc.full},
			{"tapped", false, true, false, 0},
			{"tapped, then destroyed", false, true, true, 0},
		} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			typeLine := "Artifact"
			if r.token {
				typeLine = "Token Artifact"
			}
			for range 5 {
				effectstest.PushLibraryCardForTest(g.Seats[1], game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Creature — Bear", Owner: g.Seats[1].ID, Controller: g.Seats[1].ID})
			}
			source := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: tc.name, TypeLine: typeLine, OracleID: lastHostOracle(t, tc.name)})
			got := tc.run(t, g, source, func() {
				if r.tap {
					g.WithWriteLock(func() { _ = g.TapTargetForEffect(source) })
				}
				if r.destroy {
					lastHostDestroy(t, g, source)
				}
			})
			if got != r.want {
				t.Errorf("%s, %s in response: %d, want %d", tc.name, r.name, got, r.want)
			}
		}
	}
}

// The mirror: "if Kalamax is tapped", and it was.
func TestTappedKalamaxDestroyedInResponseStillCopies(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		kalamax := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Kalamax, the Stormsire", TypeLine: "Legendary Creature — Elemental Dinosaur",
			OracleID: lastHostOracle(t, "Kalamax, the Stormsire"), Power: 4, Toughness: 4, Tapped: true})
		life := opp.Life
		effectstest.BoltFrom(t, g, me, opp.ID)
		if destroyed {
			lastHostDestroy(t, g, kalamax)
		}
		for range 4 {
			effectstest.PassPriorityAroundTable(t, g)
			if effectstest.LatestPickTarget(g, me.ID) == nil {
				break
			}
			effectstest.PickPlayer(t, g, me.ID, opp.ID)
		}
		if d := life - opp.Life; d != 6 {
			t.Errorf("destroyed %v: the Bolt and its copy dealt %d, want 6", destroyed, d)
		}
	}
}

// "Of the chosen type" and "the chosen letter", named as the artifact entered.
func TestChosenTypeOutlivesItsArtifact(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		portal := effectstest.PushNamedTribePermanent(t, g, me.ID, "Belbe's Portal", "Artifact", lastHostOracle(t, "Belbe's Portal"), "Goblin")
		goblin := effectstest.PutInHand(me, game.Card{Name: "Goblin", TypeLine: "Creature — Goblin", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		effectstest.FloatForTest(g, me, "CCC")
		if err := g.ActivateCatalogAbility(me.ID, portal, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		if destroyed {
			lastHostDestroy(t, g, portal)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID) == nil {
			t.Errorf("Belbe's Portal, destroyed %v: no Goblin offered", destroyed)
		} else if effectstest.AnswerChooseCards(t, g, me.ID, goblin); !lastHostOn(g, goblin) {
			t.Errorf("Belbe's Portal, destroyed %v: the Goblin did not enter", destroyed)
		}

		g = effectstest.NewCatalogGame(t)
		me = g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		replicator := effectstest.PushNamedTribePermanent(t, g, me.ID, "Riptide Replicator", "Artifact", lastHostOracle(t, "Riptide Replicator"), "Beast")
		c := effectstest.FindBattlefieldCardForTest(g, replicator)
		c.ChosenColor, c.Counters = "R", map[string]int{game.CounterCharge: 3}
		effectstest.FloatForTest(g, me, "CCCC")
		if err := g.ActivateCatalogAbility(me.ID, replicator, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		if destroyed {
			lastHostDestroy(t, g, replicator)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n, _ := effectstest.CountTokensNamed(g, me.ID, "Beast"); n != 1 {
			t.Errorf("Riptide Replicator, destroyed %v: %d Beasts, want 1", destroyed, n)
		}

		g = effectstest.NewCatalogGame(t)
		me = g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		icon := effectstest.PushNamedTribePermanent(t, g, me.ID, "Icon of Ancestry", "Artifact", lastHostOracle(t, "Icon of Ancestry"), "Goblin")
		effectstest.SeedLibraryTop(me, "Goblin", "Creature — Goblin", "{R}")
		effectstest.FloatForTest(g, me, "CCC")
		if err := g.ActivateCatalogAbility(me.ID, icon, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		if destroyed {
			lastHostDestroy(t, g, icon)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID); p == nil || len(p.ChooseCards) != 1 {
			t.Errorf("Icon of Ancestry, destroyed %v: the Goblin was not offered", destroyed)
		}

		g = effectstest.NewCatalogGame(t)
		me = g.Seats[0]
		staff := effectstest.PushCatalogPermanent(g, me.ID, "Staff of the Letter Magus", "Artifact", lastHostOracle(t, "Staff of the Letter Magus"), false)
		effectstest.FindBattlefieldCardForTest(g, staff).ChosenOption = "B"
		life := me.Life
		effectstest.CastCatalogSpell(t, g, "Bob Bobb", "Instant", "", nil)
		if destroyed {
			lastHostDestroy(t, g, staff)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if d := me.Life - life; d != 5 {
			t.Errorf("Staff of the Letter Magus, destroyed %v: gained %d life, want 5", destroyed, d)
		}
	}
}
