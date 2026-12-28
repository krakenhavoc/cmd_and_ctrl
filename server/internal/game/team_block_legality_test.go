package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// team_block_legality_test.go: the defending team's one combined block is
// legal, or not, as a whole (CR 805.10d, 509.1b, ADR 0248 §7, #9159).
// Seats 0 and 1 attack, 2 and 3 defend.

// teamCompanyTable is teamBlockTable where the first wall is a creature
// with `rule`, controlled by `seat`, and the second its teammate's.
func teamCompanyTable(t *testing.T, seat int, rule BlockRule, mod func(g *Game, attackers, walls []uuid.UUID)) (g *Game, attackers []uuid.UUID, own, mates uuid.UUID) {
	t.Helper()
	stubCombatLimits(t, nil, []BlockRule{rule})
	g, attackers, walls := teamBlockTableWith(t, func(g *Game, attackers, walls []uuid.UUID) {
		findBattlefieldCard(g, walls[seat-2]).OracleID = combatLimitOracle
		if mod != nil {
			mod(g, attackers, walls)
		}
	}, 2, 3)
	return g, attackers, walls[seat-2], walls[5-seat-2]
}

func isBlocking(g *Game, id uuid.UUID) (yes bool) {
	g.WithWriteLock(func() {
		c := findBattlefieldCard(g, id)
		yes = c != nil && c.BlockingTarget != uuid.Nil
	})
	return
}

func wantBlockReason(t *testing.T, err error, want BlockReason) *BlockRefusedError {
	t.Helper()
	var br *BlockRefusedError
	if !errors.As(err, &br) || br.Reason != want {
		t.Fatalf("block = %v, want a %s refusal", err, want)
	}
	return br
}

func blockOptionsOf(g *Game, seat int) (n int) {
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		n = len(g.BlockOptionsLocked(g.Seats[seat].ID, 5))
	})
	return
}

// The two players may stage and finish in any order; the block stands.
func TestATeammatesBlockerIsCompany(t *testing.T) {
	for _, seat := range []int{2, 3} {
		for _, ownFirst := range []bool{true, false} {
			for _, finishOwnFirst := range []bool{true, false} {
				g, attackers, own, mates := teamCompanyTable(t, seat, BlockRule{NotAlone: true}, nil)
				stage := []uuid.UUID{own, mates}
				if !ownFirst {
					stage = []uuid.UUID{mates, own}
				}
				for i, b := range stage {
					if err := g.DeclareBlocker(b, attackers[i]); err != nil {
						t.Fatalf("seat %d, own first %v: block %d: %v", seat, ownFirst, i, err)
					}
				}
				order := []int{seat, 5 - seat}
				if !finishOwnFirst {
					order = []int{5 - seat, seat}
				}
				finishTeamBlocks(t, g, order[0])
				finishTeamBlocks(t, g, order[1])
				if !isBlocking(g, own) || !isBlocking(g, mates) {
					t.Errorf("seat %d, own first %v, finish own first %v: a blocker was taken out", seat, ownFirst, finishOwnFirst)
				}
			}
		}
	}
}

// Its controller may be done before the teammate has declared anything.
func TestALoneBlockerWaitsForItsTeammate(t *testing.T) {
	g, attackers, own, mates := teamCompanyTable(t, 2, BlockRule{NotAlone: true}, nil)
	if err := g.DeclareBlocker(own, attackers[0]); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 2)
	if !isBlocking(g, own) {
		t.Fatal("taken out while the teammate may still block")
	}
	if err := g.DeclareBlocker(mates, attackers[1]); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 3)
	for _, a := range attackers {
		if _, blocked := unblockedNow(g, a); !blocked {
			t.Error("an attacker reads unblocked")
		}
	}
}

// With no other blocker on the team it leaves the block, unannounced, as
// soon as no company can come.
func TestALoneBlockerWithNoCompanyLeavesTheTeamsBlock(t *testing.T) {
	t.Run("its controller finishes first", func(t *testing.T) {
		g, attackers, own, _ := teamCompanyTable(t, 2, BlockRule{NotAlone: true}, nil)
		if err := g.DeclareBlocker(own, attackers[0]); err != nil {
			t.Fatal(err)
		}
		finishTeamBlocks(t, g, 2)
		finishTeamBlocks(t, g, 3)
		if isBlocking(g, own) {
			t.Error("it blocks alone")
		}
		a, b := g.Seats[2].Name, g.Seats[3].Name
		wantTeamBlockLog(t, g, a+" blockers_declared", b+" blockers_declared")
		if g.Turn.PriorityHolder != g.Turn.ActiveSeat {
			t.Error("the active player should have priority")
		}
	})
	t.Run("the teammate finishes first", func(t *testing.T) {
		g, attackers, own, _ := teamCompanyTable(t, 2, BlockRule{NotAlone: true}, nil)
		if err := g.DeclareBlocker(own, attackers[0]); err != nil {
			t.Fatal(err)
		}
		finishTeamBlocks(t, g, 3)
		if isBlocking(g, own) {
			t.Error("still blocking with nobody left to join it")
		}
		br := wantBlockReason(t, g.DeclareBlocker(own, attackers[0]), BlockReasonCantBlockAlone)
		if got := br.Sentence(g.Seats[2].ID); got != "Wall can't block unless another creature on your team also blocks." {
			t.Errorf("sentence %q", got)
		}
		if n := blockOptionsOf(g, 2); n != 0 {
			t.Errorf("%d blocks offered, want none", n)
		}
		finishTeamBlocks(t, g, 2)
		if g.Turn.PriorityHolder != g.Turn.ActiveSeat {
			t.Error("the active player should have priority")
		}
	})
	t.Run("the step ends", func(t *testing.T) {
		g, attackers, own, _ := teamCompanyTable(t, 2, BlockRule{NotAlone: true}, nil)
		if err := g.DeclareBlocker(own, attackers[0]); err != nil {
			t.Fatal(err)
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
		if isBlocking(g, own) {
			t.Error("it blocks alone")
		}
	})
}

// A teammate with nothing that could block is no reason to wait, for the
// verb, the offer or the step's start, whichever seat is asked first.
func TestATeammateWhoCantBlockIsNoCompany(t *testing.T) {
	for _, seat := range []int{2, 3} {
		for name, mod := range map[string]func(g *Game, attackers, walls []uuid.UUID){
			"tapped": func(g *Game, _, walls []uuid.UUID) {
				findBattlefieldCard(g, walls[5-seat-2]).Tapped = true
			},
			"can't block either attacker": func(g *Game, attackers, walls []uuid.UUID) {
				for _, id := range attackers {
					c := findBattlefieldCard(g, id)
					c.Keywords = append(c.Keywords, "flying")
				}
				c := findBattlefieldCard(g, walls[seat-2])
				c.Keywords = append(c.Keywords, "reach")
			},
		} {
			g, _, own, _ := teamCompanyTable(t, seat, BlockRule{NotAlone: true}, mod)
			if g.Turn.PriorityHolder != g.Turn.ActiveSeat {
				t.Errorf("seat %d, %s: the step waits for a team with no legal block", seat, name)
			}
			if isBlocking(g, own) {
				t.Errorf("seat %d, %s: blocking", seat, name)
			}
		}
	}
}

// Neither player's creature can go first alone, but the two may block
// together (CR 805.10d).
func TestTwoTeammatesLoneBlockersKeepEachOtherCompany(t *testing.T) {
	g, attackers, own, mates := teamCompanyTable(t, 2, BlockRule{NotAlone: true}, func(g *Game, _, walls []uuid.UUID) {
		findBattlefieldCard(g, walls[1]).OracleID = combatLimitOracle
	})
	if err := g.DeclareBlocker(own, attackers[0]); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 2)
	if err := g.DeclareBlocker(mates, attackers[0]); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 3)
	if !isBlocking(g, own) || !isBlocking(g, mates) {
		t.Error("a blocker was taken out")
	}
}

// Okk: only a teammate's stronger creature is company.
func TestOkksCompanyMayBeATeammates(t *testing.T) {
	okk := BlockRule{NotAlone: true, NotAloneOthersPowerGreater: true}
	g, attackers, own, mates := teamCompanyTable(t, 2, okk, func(g *Game, _, walls []uuid.UUID) {
		findBattlefieldCard(g, walls[1]).Power = 3
	})
	for i, b := range []uuid.UUID{mates, own} {
		if err := g.DeclareBlocker(b, attackers[i]); err != nil {
			t.Fatal(err)
		}
	}
	g, attackers, own, mates = teamCompanyTable(t, 2, okk, nil)
	if err := g.DeclareBlocker(mates, attackers[0]); err != nil {
		t.Fatal(err)
	}
	wantBlockReason(t, g.DeclareBlocker(own, attackers[1]), BlockReasonCantBlockAlone)
}

// Orcish Conscripts: one company from each player of the team makes two.
func TestConscriptsCountBothPlayersBlockers(t *testing.T) {
	var second uuid.UUID
	g, attackers, own, mates := teamCompanyTable(t, 2, BlockRule{NotAlone: true, NotAloneMinOthers: 2}, func(g *Game, _, _ []uuid.UUID) {
		second = pushReadyAttackerForTest(g, g.Seats[2].ID, "Second", 2)
	})
	// Alone it would still need two, and the teammate has one creature.
	wantBlockReason(t, g.DeclareBlocker(own, attackers[0]), BlockReasonCantBlockAlone)
	for i, b := range []uuid.UUID{second, own} {
		if err := g.DeclareBlocker(b, attackers[i]); err != nil {
			t.Fatal(err)
		}
	}
	finishTeamBlocks(t, g, 2)
	if err := g.DeclareBlocker(mates, attackers[0]); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 3)
	if !isBlocking(g, own) {
		t.Error("the Conscripts were taken out with two other blockers")
	}
}

// Taking the Conscripts out never leaves one creature on a menace attacker.
func TestALoneBlockerTakenOutLeavesNoShortMenaceBlock(t *testing.T) {
	var second uuid.UUID
	g, attackers, own, _ := teamCompanyTable(t, 2, BlockRule{NotAlone: true, NotAloneMinOthers: 2}, func(g *Game, attackers, _ []uuid.UUID) {
		c := findBattlefieldCard(g, attackers[0])
		c.Keywords = append(c.Keywords, "menace")
		second = pushReadyAttackerForTest(g, g.Seats[2].ID, "Second", 2)
	})
	if err := g.DeclareBlockers([]BlockDeclaration{{own, attackers[0]}, {second, attackers[0]}}); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 2)
	finishTeamBlocks(t, g, 3)
	if isBlocking(g, own) || isBlocking(g, second) {
		t.Error("an illegal block stands")
	}
	if u, _ := unblockedNow(g, attackers[0]); !u {
		t.Error("the attacker should read unblocked")
	}
}

// Under "no more than one creature can block each combat" no company can
// come, so the lone block never uses the limit up.
func TestALoneBlockerNeverUsesUpACombatLimit(t *testing.T) {
	g, attackers, own, mates := teamCompanyTable(t, 2, BlockRule{NotAlone: true}, func(g *Game, _, _ []uuid.UUID) {
		prev := CatalogBlockRules
		CatalogBlockRules = func(key string) []BlockRule {
			if key == "test-arbiter" {
				return []BlockRule{{Limit: func(*Game, *Card, *Card) int { return 1 }}}
			}
			return prev(key)
		}
		c := NewCard("Arbiter", g.Seats[0].ID)
		c.TypeLine, c.OracleID = "Artifact", "test-arbiter"
		g.Battlefield.PushTop(c)
	})
	wantBlockReason(t, g.DeclareBlocker(own, attackers[1]), BlockReasonCantBlockAlone)
	if err := g.DeclareBlocker(mates, attackers[0]); err != nil {
		t.Fatal(err)
	}
	wantBlockReason(t, g.DeclareBlocker(own, attackers[1]), BlockReasonDeclarationLimit)
}

// The client's refusals and the engine agree while the team declares.
func TestLoneBlockRefusalsFollowTheTeam(t *testing.T) {
	g, attackers, own, _ := teamCompanyTable(t, 2, BlockRule{NotAlone: true}, nil)
	refused := func() (n int) {
		g.WithWriteLock(func() { n = len(g.LoneBlockRefusalsForEffect()[own]) })
		return
	}
	if n := refused(); n != 0 {
		t.Errorf("%d attackers refused with a teammate still to declare, want 0", n)
	}
	finishTeamBlocks(t, g, 3)
	if n := refused(); n != len(attackers) {
		t.Errorf("%d attackers refused with the teammate done, want %d", n, len(attackers))
	}
}

// An Emperor's teammates share no turn: only the attacked player blocks,
// and only their creatures are company (CR 802.4a, 802.4b).
func TestEmperorTeammatesAreNoCompany(t *testing.T) {
	stubCombatLimits(t, nil, []BlockRule{{NotAlone: true}})
	g := newEmperorGame(t)
	var p, mate, foe *Player
	for _, s := range g.Seats {
		switch {
		case s.Team == g.Seats[0].Team:
			foe = g.Seats[0]
		case p == nil:
			p = s
		case mate == nil:
			mate = s
		}
	}
	g.WithWriteLock(func() {
		atk := findBattlefieldCard(g, pushReadyAttackerForTest(g, foe.ID, "Attacker", 2))
		atk.AttackingTarget = p.ID
		id := pushReadyAttackerForTest(g, p.ID, "Beast", 4)
		other := pushReadyAttackerForTest(g, mate.ID, "Bear", 2)
		b := findBattlefieldCard(g, id)
		b.OracleID = combatLimitOracle
		assign := blockAssignment{id: {uuid.New()}, other: {uuid.New()}}
		if n := g.blockCompanionsOfLocked(b, companionRule{need: 1}, assign); n != 0 {
			t.Errorf("%d companions, want 0", n)
		}
	})
}

// Menace: the count is the team's. A teammate joins a pair already there,
// done or not (CR 805.10d, 702.111b).
func TestATeammateJoinsAMenaceBlock(t *testing.T) {
	var second uuid.UUID
	g, attackers, walls := teamBlockTableWith(t, func(g *Game, attackers, _ []uuid.UUID) {
		c := findBattlefieldCard(g, attackers[0])
		c.Keywords = append(c.Keywords, "menace")
		second = pushReadyAttackerForTest(g, g.Seats[2].ID, "Second", 2)
	}, 2, 3)
	wantBlockReason(t, g.DeclareBlocker(walls[1], attackers[0]), BlockReasonTooFewBlockers)
	if err := g.DeclareBlockers([]BlockDeclaration{{walls[0], attackers[0]}, {second, attackers[0]}}); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 2)
	if err := g.DeclareBlocker(walls[1], attackers[0]); err != nil {
		t.Errorf("the third blocker: %v", err)
	}
}

const teamRequirementOracle = "test-team-block-requirement"

// withTestBlockRequirement makes creatures with teamRequirementOracle
// carry one requirement of `kind`.
func withTestBlockRequirement(t *testing.T, kind BlockRequirementKind) {
	t.Helper()
	withStaticAbilities(t, func(oracleID string) []StaticAbility {
		if oracleID != teamRequirementOracle {
			return nil
		}
		return []StaticAbility{{
			Layer: Layer6Ability,
			AppliesTo: func(target *Card, _ *Game, source *Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *Characteristic, _ *Card, _ *Game, source *Card) {
				c.BlockRequirements = append(c.BlockRequirements, BlockRequirement{
					Kind: kind, Source: source.InstanceID, SourceName: source.Name,
				})
			},
		}}
	})
}

// "Must be blocked if able" is not obeyed by a lone blocker about to be
// taken out: the last player to finish owes a block if they can make one.
func TestALoneBlockerDoesNotObeyATeamsRequirement(t *testing.T) {
	withTestBlockRequirement(t, BlockRequirementMustBeBlocked)
	g, attackers, own, mates := teamCompanyTable(t, 2, BlockRule{NotAlone: true}, func(g *Game, attackers, _ []uuid.UUID) {
		findBattlefieldCard(g, attackers[0]).OracleID = teamRequirementOracle
	})
	if err := g.DeclareBlocker(own, attackers[0]); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 2)
	wantBlockReason(t, g.FinishBlocks(g.Seats[3].ID), BlockReasonRequirement)
	var owed []BlockDeclaration
	g.WithWriteLock(func() { owed = g.blockRequirementWitnessLocked(g.Seats[3].ID) })
	if len(owed) != 1 || owed[0].Blocker != mates {
		t.Fatalf("owed %+v, want the teammate's creature", owed)
	}
	if err := g.DeclareBlockers(owed); err != nil {
		t.Fatal(err)
	}
	finishTeamBlocks(t, g, 3)
	if !isBlocking(g, own) {
		t.Error("the lone blocker was taken out with company")
	}
}

// Where the block owed would be refused, the player may still finish.
func TestATeamsRequirementNeverHoldsAPlayer(t *testing.T) {
	for _, kind := range []BlockRequirementKind{BlockRequirementMustBeBlocked, BlockRequirementExactlyOne,
		BlockRequirementTwoOrMore, BlockRequirementLure} {
		for _, bounds := range []int{0, 1} {
			withTestBlockRequirement(t, kind)
			g, attackers, own, _ := teamCompanyTable(t, 2, BlockRule{NotAlone: true}, func(g *Game, attackers, _ []uuid.UUID) {
				findBattlefieldCard(g, attackers[0]).OracleID = teamRequirementOracle
				prev := CatalogBlockRules
				CatalogBlockRules = func(key string) []BlockRule {
					if key == teamRequirementOracle && bounds > 0 {
						return []BlockRule{{Count: func(_ *Game, atk, src *Card) (int, int) {
							if src != nil && src.InstanceID == atk.InstanceID {
								return 0, bounds
							}
							return 0, 0
						}}}
					}
					return prev(key)
				}
			})
			if err := g.DeclareBlocker(own, attackers[0]); err != nil {
				t.Fatalf("%s, max %d: %v", kind, bounds, err)
			}
			for _, seat := range []int{2, 3} {
				if g.FinishBlocks(g.Seats[seat].ID) == nil {
					continue
				}
				var owed []BlockDeclaration
				g.WithWriteLock(func() { owed = g.blockRequirementWitnessLocked(g.Seats[seat].ID) })
				if err := g.DeclareBlockers(owed); err != nil {
					t.Fatalf("%s, max %d: seat %d is held, and its owed block is refused: %v", kind, bounds, seat, err)
				}
				finishTeamBlocks(t, g, seat)
			}
			if g.Turn.PriorityHolder != g.Turn.ActiveSeat {
				t.Errorf("%s, max %d: the block never ended", kind, bounds)
			}
		}
	}
}

// A creature that must block and can't block alone: it is owed while a
// teammate could join it, and not once they are done.
func TestALoneBlockerThatMustBlockIsNeverStuck(t *testing.T) {
	withTestBlockRequirement(t, BlockRequirementBlocks)
	stubCombatLimits(t, nil, nil)
	CatalogBlockRules = func(key string) []BlockRule {
		if key == teamRequirementOracle {
			return []BlockRule{{NotAlone: true}}
		}
		return nil
	}
	table := func() *Game {
		g, _, _ := teamBlockTableWith(t, func(g *Game, _, walls []uuid.UUID) {
			findBattlefieldCard(g, walls[0]).OracleID = teamRequirementOracle
		}, 2)
		return g
	}
	g := table()
	wantBlockReason(t, g.FinishBlocks(g.Seats[2].ID), BlockReasonRequirement)
	finishTeamBlocks(t, g, 3)
	finishTeamBlocks(t, g, 2)
	if g.Turn.PriorityHolder != g.Turn.ActiveSeat {
		t.Error("the block never ended")
	}
}

// A maximum counts both players' blockers, whoever has finished (CR
// 805.10d, 509.1b); so does "must be blocked if able" (CR 509.1c).
func TestATeamsBlockersAreCountedTogether(t *testing.T) {
	stubCombatLimits(t, nil, []BlockRule{{Count: func(_ *Game, atk, src *Card) (int, int) {
		if src != nil && src.InstanceID == atk.InstanceID {
			return 0, 1
		}
		return 0, 0
	}}})
	withTestBlockRequirement(t, BlockRequirementMustBeBlocked)
	for _, finishFirst := range []bool{false, true} {
		g, attackers, walls := teamBlockTableWith(t, func(g *Game, attackers, _ []uuid.UUID) {
			findBattlefieldCard(g, attackers[0]).OracleID = combatLimitOracle
			findBattlefieldCard(g, attackers[1]).OracleID = teamRequirementOracle
		}, 2, 2)
		if err := g.DeclareBlocker(walls[0], attackers[1]); err != nil {
			t.Fatal(err)
		}
		if finishFirst {
			finishTeamBlocks(t, g, 2)
		}
		finishTeamBlocks(t, g, 3)
	}
	for _, finishFirst := range []bool{false, true} {
		g, attackers, walls := teamBlockTableWith(t, func(g *Game, attackers, _ []uuid.UUID) {
			findBattlefieldCard(g, attackers[0]).OracleID = combatLimitOracle
		}, 2)
		if err := g.DeclareBlocker(walls[0], attackers[0]); err != nil {
			t.Fatal(err)
		}
		if finishFirst {
			finishTeamBlocks(t, g, 2)
		}
		wantBlockReason(t, g.DeclareBlocker(walls[1], attackers[0]), BlockReasonTooManyBlockers)
	}
}
