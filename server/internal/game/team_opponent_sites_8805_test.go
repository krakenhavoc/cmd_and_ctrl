package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_opponent_sites_8805_test.go — #8805: the engine's own "opponent"
// checks at a table with teams (CR 102.3). A teammate can target your
// hexproof permanents and you (CR 702.11b-c say "your opponents control").

// opponentTables8805 runs `check` for every ordered pair of different seats
// at a free-for-all, a Two-Headed Giant and an Emperor table.
func opponentTables8805(t *testing.T, check func(t *testing.T, g *Game, me, them *Player, opponent bool)) {
	for _, c := range []struct {
		name  string
		table func(*testing.T) *Game
		mates int
	}{
		{"free-for-all", newFourPlayerActiveGame, 0},
		{"Two-Headed Giant", newTwoHeadedGiantGame, 1},
		{"Emperor", newEmperorGame, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := c.table(t)
			me, mates := g.Seats[0], 0
			for _, them := range g.Seats[1:] {
				if g.AreTeammates(me.ID, them.ID) {
					mates++
				}
				check(t, g, me, them, g.IsOpponent(me.ID, them.ID))
			}
			if mates != c.mates {
				t.Fatalf("%d teammates, want %d", mates, c.mates)
			}
		})
	}
}

func TestHexproofStopsOpponentsAndNotATeammate(t *testing.T) {
	opponentTables8805(t, func(t *testing.T, g *Game, me, them *Player, opponent bool) {
		if !g.WithinInfluenceLocked(them.ID, me.ID) {
			return // CR 801.5a: out of range, targetable or not
		}
		blue := &Characteristic{Colors: []string{"U"}, Types: []string{"Instant"}, Controller: them.ID}
		src := TargetSource{Controller: them.ID, Snapshot: blue}
		targetable := func(tokens ...string) bool {
			return g.canBeTargetedByLocked(hexproofFromCreature(me, tokens...), ZoneBattlefield, src)
		}
		g.WithWriteLock(func() {
			for _, c := range []struct {
				name string
				got  bool
				want bool
			}{
				{"a plain creature", targetable(), true},
				{"hexproof", targetable("hexproof"), !opponent},
				{"hexproof from blue", targetable(HexproofFromColor("U")), !opponent},
				{"hexproof from red", targetable(HexproofFromColor("R")), true},
				{"shroud", targetable("shroud"), false},
				{"protection from each of your opponents", targetable(ProtectionFromEachOfYourOpponents), !opponent},
			} {
				if c.got != c.want {
					t.Errorf("%s: seat %s (opponent: %v) can target it: %v, want %v", c.name, them.Name, opponent, c.got, c.want)
				}
			}
			// CR 702.11c-d, 702.16i: the player's own.
			for _, tok := range []string{"hexproof", HexproofFromColor("U"), ProtectionFromEachOfYourOpponents} {
				me.Statics = nil
				if !g.canPlayerBeTargetedByLocked(me, src) {
					t.Fatalf("%s can't target %s to begin with", them.Name, me.Name)
				}
				g.GrantPlayerStaticForEffect(me.ID, tok, "test", uuid.New(), g.UntilEndOfTurnDuration())
				if got := g.canPlayerBeTargetedByLocked(me, src); got == opponent {
					t.Errorf("you have %s: seat %s (opponent: %v) can target you: %v", tok, them.Name, opponent, got)
				}
			}
			me.Statics = nil
		})
	})
}

// CanBeTargetedBy holds no game, so it can't know the teams: every other
// player is refused, as before.
func TestHexproofWithoutAGameRefusesEveryoneElse(t *testing.T) {
	me := &Player{ID: uuid.New()}
	c := hexproofFromCreature(me, "hexproof")
	if CanBeTargetedBy(c, ZoneBattlefield, TargetSource{Controller: uuid.New()}) {
		t.Error("another player can target it")
	}
	if !CanBeTargetedBy(c, ZoneBattlefield, TargetSource{Controller: me.ID}) {
		t.Error("its controller can't target it")
	}
}

func TestEngineOpponentReadersSkipATeammate(t *testing.T) {
	stubLookCatalog(t)
	opponentTables8805(t, func(t *testing.T, g *Game, me, them *Player, opponent bool) {
		source := pushLookTestPermanent(g, me.ID, "Found Footage", "Artifact — Clue", lookStaticOracle)
		hidden := pushLookTestFaceDown(t, g, them.ID, "Griselbrand")
		g.WithWriteLock(func() {
			mine := hexproofFromCreature(me)
			g.Battlefield.PushTop(*mine)
			check := func(name string, got, want bool) {
				t.Helper()
				if got != want {
					t.Errorf("%s: seat %s (opponent: %v) = %v, want %v", name, them.Name, opponent, got, want)
				}
			}
			check("look at face-down creatures your opponents control",
				g.MayLookAtFaceDownCreatureLocked(me.ID, hidden), opponent)
			if !g.LookAtFaceDownCreaturesThisTurnForEffect(source, me.ID, "test") {
				t.Fatal("no look record")
			}
			check("look at face-down creatures you don't control",
				g.MayLookAtFaceDownCreatureLocked(me.ID, hidden), true)

			check("your opponents and creatures they control", scopeCoversPlayer(g, ScopeOpponentsAndTheirCreatures, me.ID, them.ID), opponent)
			check("each opponent can't draw more than", drawLimitCovers(g, DrawLimitOpponents, mine, them.ID), opponent)

			rec := ScopedEffect{Controller: me.ID}
			view := damageSourceView{ch: &Characteristic{Types: []string{"Creature"}}, controller: them.ID}
			check("sources your opponents control", sourceFilterMatches(g, rec, DamageSourceFilter{Controller: SourceControllerOpponents}, view), opponent)
			check("sources you don't control", sourceFilterMatches(g, rec, DamageSourceFilter{Controller: SourceControllerNotYou}, view), true)
			check("damage to your opponents", g.damageRecipientsMatchLocked(rec, Mod{Recipients: DamageRecipientsOpponents}, them.ID), opponent)

			row := ActivatedAbilityShape{OpponentsOnly: true}
			check("only your opponents may activate", g.MayActivateForEffect(them.ID, *mine, ZoneBattlefield, row, AbilityOrigin{}),
				opponent && g.WithinInfluenceLocked(them.ID, me.ID))

			check("a discard an opponent caused", DiscardCausedByOpponentOf(g, Event{Kind: EventDiscardCard, Actor: me.ID,
				Cause: MoveCauseEffect, CauseController: them.ID}, me.ID), opponent)
			check("an opponent of your choice may take control", slices.Contains(g.entryControllerCandidatesLocked(me.ID), them.ID), opponent)

			check("each opponent's maximum hand size", HandSizeStatic{Players: HandSizeEachOpponent}.Reaches(g, me.ID, uuid.Nil, them.ID), opponent)
			check("each opponent casts only as a sorcery", g.castTimingAffects(TimingAffectsEachOpponent, me.ID, them.ID), opponent)
			check("an opponent gains life", slices.Contains(g.payActionOptionsLocked(me.ID, &PayAction{Kind: PayActionOpponentGainsLife}), them.ID), opponent)
			check("a creature that player's opponents control", g.TargetRelationMatchesForEffect(
				&TargetClause{Relation: &TargetRelation{Kind: TargetControlledByOpponentOfPlayer}},
				TargetRef{Kind: TargetCard, ID: hidden, Slot: 1}, []TargetRef{{Kind: TargetPlayer, ID: me.ID}}), opponent)

			// CR 800.4g: an opponent's choice passes to another opponent,
			// and a teammate's passes to anyone.
			if to := g.choiceInheritorLocked(&PendingChoice{Chooser: them.ID}, me.ID); to == uuid.Nil || opponent && !g.IsOpponent(me.ID, to) {
				t.Errorf("seat %s leaves (opponent: %v): their choice passes to a teammate of the controller", them.Name, opponent)
			}

			opponents := 0
			for _, p := range g.Seats {
				if g.IsOpponent(me.ID, p.ID) {
					opponents++
				}
			}
			if got, want := g.undauntedCountLocked(me.ID), opponents; got != want {
				t.Errorf("undaunted counts %d opponents, want %d", got, want)
			}
			for _, dir := range []AttackDirection{AttackDirectionLeft, AttackDirectionRight} {
				if near := g.NearestOpponentForEffect(me.ID, dir); !g.IsOpponent(me.ID, near) {
					t.Errorf("the nearest opponent to the %v is on your team", dir)
				}
			}
			g.ScopedEffects = nil
		})
	})
}
