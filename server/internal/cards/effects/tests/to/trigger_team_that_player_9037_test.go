package teststo

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_team_that_player_9037_test.go: #9037. More "that player" cards
// under shared team turns: each player of the active team is asked, hit or
// tapped once (CR 805.4d).

const (
	tp9037Guard     = "3e638aa1-31ff-4e57-9e4e-444211031eb5"
	tp9037Antag     = "68f81fcf-2dcf-41b9-ad7c-588149feb12a"
	tp9037Kratos    = "42e55b84-8250-441d-a09e-7c61bf7661cc"
	tp9037Archivist = "a086f7a5-1319-4c5d-b23f-41bec2f81027"
	tp9037Sentinel  = "572b1aeb-d2a0-433d-b167-86e683c2127d"
	tp9037Siege     = "40f66e21-5b60-4e42-927d-65397e7ad544"
	tp9037Peace     = "b19ce6f2-7778-4779-8173-973eb7ee0b02"
	tp9037Champions = "464a930a-79d5-4436-864d-3ce9f29475ae"
	tp9037Fight     = "2fc42640-983a-49ca-9020-7756135077b4"
	tp9037Bandit    = "770894c0-01e7-4c1e-bcfb-989eee221dd2"
	tp9037Zinnia    = "12466124-4d3c-4aad-bb28-a14ad2474195"
	tp9037Kitt      = "b6e3af71-0d68-4bf0-b886-c29dae15e9ae"

	tp9037GuardText     = "Trample\nAt the beginning of each player's end step, this creature deals 4 damage to that player unless they control a commander."
	tp9037AntagText     = "At the beginning of each player's end step, this enchantment deals 2 damage to that player unless one of their opponents was dealt damage this turn."
	tp9037KratosText    = "Double strike\nAll creatures have haste.\nAt the beginning of each player's end step, Kratos deals damage to that player equal to the number of creatures that player controls that didn't attack this turn."
	tp9037ArchivistText = "When your commander deals combat damage to a player, if there is no monarch, you become the monarch.\nAt the beginning of the monarch's end step, that player draws a card."
	tp9037SentinelText  = "Vigilance\nAt the beginning of combat on each opponent's turn, tap target creature that player controls."
	tp9037SiegeText     = "As this enchantment enters, choose Khans or Dragons.\n" +
		"• Khans — At the beginning of combat on your turn, put two +1/+1 counters on target creature you control.\n" +
		"• Dragons — At the beginning of combat on each opponent's turn, tap target creature that player controls."
	tp9037PeaceText = "At the beginning of combat on each player's turn, that player may draw a card. If they do, they can't attack this turn and you put a peace counter on this enchantment.\n" +
		"At the beginning of your upkeep, if this enchantment has twelve or more peace counters on it, you win the game."
	tp9037WebText = "At the beginning of combat on each opponent's turn, that player may exile a card from their graveyard. " +
		"If the player doesn't, creatures they control can't attack you this turn."
	tp9037ChampionsText = "When this creature enters, you become the monarch.\n" +
		"At the beginning of combat on each opponent's turn, if you're the monarch, that opponent may pay {X}, where X is the number of cards in their hand. If they don't, they can't attack you this combat."
	tp9037FightText = "At the beginning of combat on each opponent's turn, separate all creatures that player controls into two piles. Only creatures in the pile of their choice can attack this turn."
)

// tp9037DamageDealt is the damage dealt to a player this turn: a team shares
// its life total, so the life lost does not say who was hit.
func tp9037DamageDealt(g *game.Game, p *game.Player) int {
	n := 0
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventDealDamage && ev.Target == p.ID {
			n += ev.Amount
		}
	}
	return n
}

func tp9037WantDamage(t *testing.T, g *game.Game, team []*game.Player, want ...int) {
	t.Helper()
	for i, p := range team {
		if got := tp9037DamageDealt(g, p); got != want[i] {
			t.Errorf("player %d of the active team was dealt %d damage, want %d", i, got, want[i])
		}
	}
}

// tp9037AttackErr tries the attack on a copy of the game.
func tp9037AttackErr(g *game.Game, attacker, defender uuid.UUID) error {
	return g.Clone().DeclareAttacker(attacker, defender)
}

func TestCrimsonHonorGuardDamagesEachPlayerWithoutACommander(t *testing.T) {
	for _, tc := range []struct {
		name      string
		commander int
		want      []int
	}{{"neither has one", -1, []int{4, 4}}, {"the primary player has one", 0, []int{0, 4}}, {"the teammate has one", 1, []int{4, 0}}} {
		t.Run(tc.name, func(t *testing.T) {
			g, ours, theirs, seat := tp8955Table(t, tp9037Guard, tp9037GuardText)
			if tc.commander >= 0 {
				p := theirs[tc.commander]
				effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
					InstanceID: uuid.New(), Name: "Boss", TypeLine: "Legendary Creature — Avatar",
					Power: 2, Toughness: 2, IsCommander: true, Owner: p.ID, Controller: p.ID,
				})
			}
			effectstest.AdvanceToStepOf(t, g, seat, game.StepPostcombatMain)
			effectstest.PushCatalogPermanent(g, ours[0].ID, "Crimson Honor Guard", "Creature — Vampire Knight", tp9037Guard, false)
			effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
			tp8955Settle(t, g)
			tp9037WantDamage(t, g, theirs, tc.want...)
		})
	}
}

func TestAntagonismDamagesEachPlayerOfTheTeam(t *testing.T) {
	for _, damaged := range []bool{false, true} {
		g, ours, theirs, seat := tp8955Table(t, tp9037Antag, tp9037AntagText)
		effectstest.AdvanceToStepOf(t, g, seat, game.StepPostcombatMain)
		src := effectstest.PushCatalogPermanent(g, ours[0].ID, "Antagonism", "Enchantment", tp9037Antag, false)
		want := 2
		if damaged {
			want = 0
			g.WithWriteLock(func() {
				if err := g.DealDamageToPlayerForEffect(src, ours[1].ID, 1); err != nil {
					t.Fatal(err)
				}
			})
		}
		effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
		tp8955Settle(t, g)
		tp9037WantDamage(t, g, theirs, want, want)
	}
}

func TestKratosCountsEachPlayersOwnIdleCreatures(t *testing.T) {
	g, ours, theirs, seat := tp8955Table(t, tp9037Kratos, tp9037KratosText)
	tp8955Bear(g, theirs[0], "Primary's Bear")
	tp8955Bear(g, theirs[1], "Teammate's Bear")
	tp8955Bear(g, theirs[1], "Teammate's Other Bear")
	effectstest.AdvanceToStepOf(t, g, seat, game.StepPostcombatMain)
	effectstest.PushCatalogPermanent(g, ours[0].ID, "Kratos, God of War", "Legendary Creature — God Warrior", tp9037Kratos, false)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
	tp8955Settle(t, g)
	tp9037WantDamage(t, g, theirs, 1, 2)
}

// The monarch draws for the rule (CR 725.2) and for the Archivist, once each,
// whichever teammate they are.
func TestArchivistOfGondorDrawsForEitherTeammateMonarch(t *testing.T) {
	for i, who := range []string{"the primary player", "the teammate"} {
		g, ours, theirs, seat := tp8955Table(t, tp9037Archivist, tp9037ArchivistText)
		effectstest.AdvanceToStepOf(t, g, seat, game.StepPostcombatMain)
		effectstest.PushCatalogPermanent(g, ours[0].ID, "Archivist of Gondor", "Creature — Human Advisor", tp9037Archivist, false)
		g.WithWriteLock(func() { g.Monarch = theirs[i].ID })
		monarch, other := theirs[i].Hand.Size(), theirs[1-i].Hand.Size()
		effectstest.AdvanceToStepOf(t, g, seat, game.StepEnd)
		tp8955Settle(t, g)
		if a, b := theirs[i].Hand.Size()-monarch, theirs[1-i].Hand.Size()-other; a != 2 || b != 0 {
			t.Errorf("%s is the monarch: they drew %d and the other player %d, want 2 and 0", who, a, b)
		}
	}
}

func TestSentinelOfTheEternalWatchTapsACreatureOfEachPlayer(t *testing.T) {
	g, ours, theirs, seat := tp8955Table(t, tp9037Sentinel, tp9037SentinelText)
	bears := []uuid.UUID{tp8955Bear(g, theirs[0], "Primary's Bear"), tp8955Bear(g, theirs[1], "Teammate's Bear")}
	effectstest.PushCatalogPermanent(g, ours[0].ID, "Sentinel of the Eternal Watch", "Creature — Giant Soldier", tp9037Sentinel, false)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepBeginCombat)
	tp8955Settle(t, g)
	for i, id := range bears {
		if !effectstest.TappedOnBattlefield(t, g, id) {
			t.Errorf("the creature of player %d of the active team is not tapped", i)
		}
	}
}

func TestCitadelSiegeDragonsTapsACreatureOfEachPlayer(t *testing.T) {
	g, _, theirs, seat := tp8955Table(t, tp9037Siege, tp9037SiegeText)
	bears := []uuid.UUID{tp8955Bear(g, theirs[0], "Primary's Bear"), tp8955Bear(g, theirs[1], "Teammate's Bear")}
	effectstest.CastSiege(t, g, "Citadel Siege", tp9037Siege, "Dragons")
	effectstest.AdvanceToStepOf(t, g, seat, game.StepBeginCombat)
	tp8955Settle(t, g)
	for i, id := range bears {
		if !effectstest.TappedOnBattlefield(t, g, id) {
			t.Errorf("the creature of player %d of the active team is not tapped", i)
		}
	}
}

// Each player of the team is asked; only the one who draws can't attack.
func TestPeaceInOurTimeAsksEachPlayerOfTheTeam(t *testing.T) {
	g, ours, theirs, seat := tp8955Table(t, tp9037Peace, tp9037PeaceText)
	bears := []uuid.UUID{tp8955Bear(g, theirs[0], "Primary's Bear"), tp8955Bear(g, theirs[1], "Teammate's Bear")}
	effectstest.AdvanceToStepOf(t, g, seat, game.StepPrecombatMain)
	peace := effectstest.PushCatalogPermanent(g, ours[0].ID, "Peace in Our Time", "Enchantment", tp9037Peace, false)
	hands := []int{theirs[0].Hand.Size(), theirs[1].Hand.Size()}
	effectstest.AdvanceToStepOf(t, g, seat, game.StepBeginCombat)
	asked := []int{0, 0}
	for range 4 {
		tp8955Settle(t, g)
		for i, p := range theirs {
			if effectstest.ConfirmChoiceFor(g, p.ID) != nil {
				asked[i]++
				effectstest.AnswerMayChoice(t, g, p.ID, i == 1)
			}
		}
	}
	if asked[0] != 1 || asked[1] != 1 {
		t.Fatalf("the players were asked %v times, want once each", asked)
	}
	if a, b := theirs[0].Hand.Size()-hands[0], theirs[1].Hand.Size()-hands[1]; a != 0 || b != 1 {
		t.Errorf("the players drew %d and %d, want 0 and 1", a, b)
	}
	if n := effectstest.CounterOn(g, peace, "peace"); n != 1 {
		t.Errorf("%d peace counters, want 1", n)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := tp9037AttackErr(g, bears[0], ours[0].ID); err != nil {
		t.Errorf("the player who declined can't attack: %v", err)
	}
	if err := tp9037AttackErr(g, bears[1], ours[0].ID); !errors.Is(err, game.ErrCantAttack) {
		t.Errorf("the player who drew: err = %v, want ErrCantAttack", err)
	}
}

// One teammate exiles a card and may attack; the other has an empty graveyard
// and can't attack the Web's controller.
func TestWebOfInertiaAsksEachPlayerOfTheTeam(t *testing.T) {
	var refused *game.PlayerCantAttackError
	for payer := range 2 {
		g, ours, theirs, seat := tp8955Table(t, effectstest.WebOfInertiaOracle, tp9037WebText)
		bears := []uuid.UUID{tp8955Bear(g, theirs[0], "Primary's Bear"), tp8955Bear(g, theirs[1], "Teammate's Bear")}
		card := game.NewCard("Graveyard Card", theirs[payer].ID)
		theirs[payer].Graveyard.PushTop(card)
		effectstest.PushCatalogPermanent(g, ours[0].ID, "Web of Inertia", "Enchantment", effectstest.WebOfInertiaOracle, false)
		effectstest.AdvanceToStepOf(t, g, seat, game.StepBeginCombat)
		for range 3 {
			tp8955Settle(t, g)
			if effectstest.ChooseCardsChoiceFor(g, theirs[payer].ID) != nil {
				effectstest.AnswerChooseCards(t, g, theirs[payer].ID, card.InstanceID)
			}
		}
		if !g.Exile.Contains(card.InstanceID) {
			t.Errorf("player %d of the active team was not offered their graveyard", payer)
		}
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := tp9037AttackErr(g, bears[payer], ours[0].ID); err != nil {
			t.Errorf("player %d exiled a card and can't attack: %v", payer, err)
		}
		if err := tp9037AttackErr(g, bears[1-payer], ours[0].ID); !errors.As(err, &refused) {
			t.Errorf("player %d exiled nothing: err = %v, want a PlayerCantAttackError", 1-payer, err)
		}
	}
}

func TestChampionsOfMinasTirithTaxesEachPlayerOfTheTeam(t *testing.T) {
	var refused *game.PlayerCantAttackError
	g, ours, theirs, seat := tp8955Table(t, tp9037Champions, tp9037ChampionsText)
	bears := []uuid.UUID{tp8955Bear(g, theirs[0], "Primary's Bear"), tp8955Bear(g, theirs[1], "Teammate's Bear")}
	effectstest.PushCatalogPermanent(g, ours[0].ID, "Champions of Minas Tirith", "Creature — Human Soldier", tp9037Champions, false)
	g.WithWriteLock(func() { g.Monarch = ours[0].ID })
	effectstest.AdvanceToStepOf(t, g, seat, game.StepBeginCombat)
	colors := make([]string, theirs[0].Hand.Size())
	for i := range colors {
		colors[i] = "G"
	}
	if len(colors) == 0 || theirs[1].Hand.Size() == 0 {
		t.Fatal("setup: a player has no cards in hand")
	}
	asked := []int{0, 0}
	for range 4 {
		tp8955Settle(t, g)
		for i, p := range theirs {
			if effectstest.HasPayUnlessFor(g, p.ID) {
				asked[i]++
				if i == 0 {
					effectstest.B06AddMana(p, colors...)
				}
				effectstest.AnswerPayUnless(t, g, p.ID, i == 0)
			}
		}
	}
	if asked[0] != 1 || asked[1] != 1 {
		t.Errorf("the players were asked to pay %v times, want once each", asked)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := tp9037AttackErr(g, bears[0], ours[0].ID); err != nil {
		t.Errorf("the player who paid can't attack: %v", err)
	}
	if err := tp9037AttackErr(g, bears[1], ours[0].ID); !errors.As(err, &refused) {
		t.Errorf("the player who didn't pay: err = %v, want a PlayerCantAttackError", err)
	}
}

// Each player's creatures are separated on their own, and each player chooses
// their own pile.
func TestFightOrFlightSeparatesEachPlayersCreatures(t *testing.T) {
	g, ours, theirs, seat := tp8955Table(t, tp9037Fight, tp9037FightText)
	kept, held := make([]uuid.UUID, 2), make([]uuid.UUID, 2)
	for i, p := range theirs {
		kept[i], held[i] = tp8955Bear(g, p, "Kept"), tp8955Bear(g, p, "Held")
	}
	effectstest.PushCatalogPermanent(g, ours[0].ID, "Fight or Flight", "Enchantment", tp9037Fight, false)
	effectstest.AdvanceToStepOf(t, g, seat, game.StepBeginCombat)
	splits := 0
	for range 6 {
		tp8955Settle(t, g)
		if c := effectstest.LatestRevealPickFor(g, ours[0].ID); c != nil {
			splits++
			if len(c.ChooseCards) != 2 {
				t.Fatalf("%d creatures to separate, want one player's two", len(c.ChooseCards))
			}
			pile := kept[0]
			if c.ChooseCards[0] == kept[1] || c.ChooseCards[1] == kept[1] {
				pile = kept[1]
			}
			if err := g.ResolveRevealPick(c.ID, ours[0].ID, []uuid.UUID{pile}); err != nil {
				t.Fatal(err)
			}
		}
		for _, p := range theirs {
			if effectstest.LatestOptionPickFor(g, p.ID) != nil {
				effectstest.AnswerOptionPick(t, g, p.ID, 0)
			}
		}
	}
	if splits != 2 {
		t.Errorf("Fight or Flight separated creatures %d times, want once for each player", splits)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for i := range theirs {
		if err := tp9037AttackErr(g, held[i], ours[0].ID); !errors.Is(err, game.ErrCantAttack) {
			t.Errorf("player %d's creature outside the chosen pile: err = %v, want ErrCantAttack", i, err)
		}
	}
}

// Blightwing Bandit triggers once, on the first spell of the team's turn, and
// its controller chooses which opponent's library it reads.
func TestBlightwingBanditChoosesWhichOpponentsLibrary(t *testing.T) {
	for pick := range 2 {
		g, ours, theirs, seat := tp8955Table(t, "", "")
		effectstest.B12Push(g, ours[0].ID, "Blightwing Bandit", "Creature — Faerie Rogue", tp9037Bandit, 2, 2)
		effectstest.AdvanceToStepOf(t, g, seat, game.StepPrecombatMain)
		tops := []uuid.UUID{theirs[0].Library.Cards[theirs[0].Library.Size()-1].InstanceID, theirs[1].Library.Cards[theirs[1].Library.Size()-1].InstanceID}
		effectstest.B22CastInstantAs(t, g, ours[0], "Opt")
		tp8955Settle(t, g)
		g = effectstest.RestoreRoundTrip(t, g, true)
		tp8955PickPlayer(t, g, ours[0].ID, theirs[pick].ID)
		tp8955Settle(t, g)
		if a, b := g.Exile.Contains(tops[pick]), g.Exile.Contains(tops[1-pick]); !a || b {
			t.Errorf("player %d chosen: their top card exiled %v, the other player's %v; want only the chosen one's", pick, a, b)
		}
		if perm := effectstest.E2Permission(g, tops[pick]); perm == nil || perm.Player != ours[0].ID {
			t.Errorf("player %d chosen: permission %+v, want the Bandit's controller to play the card", pick, perm)
		}
		n := g.Exile.Size()
		effectstest.B22CastInstantAs(t, g, g.Seats[ours[0].Seat], "Brainstorm")
		tp8955Settle(t, g)
		if effectstest.PendingOfKind(g, game.PendingChoiceOptionPick) != nil || g.Exile.Size() != n {
			t.Error("the second spell of the turn triggered the Bandit again")
		}
	}
}

// One teammate pays {2} and may attack Jace; the other doesn't and can't.
func TestJaceMultiverseArchitectTaxesEachPlayerOfTheTeam(t *testing.T) {
	var refused *game.PlayerCantAttackError
	for payer := range 2 {
		g, ours, theirs, seat := tp8955Table(t, "", "")
		jace := effectstest.RfpbWalker(g, ours[0].ID, "Jace, Multiverse Architect", "Legendary Planeswalker — Jace", effectstest.JaceMultiverseOracle, 4)
		bears := []uuid.UUID{tp8955Bear(g, theirs[0], "Primary's Bear"), tp8955Bear(g, theirs[1], "Teammate's Bear")}
		effectstest.AdvanceToStepOf(t, g, seat, game.StepBeginCombat)
		asked := []int{0, 0}
		for range 4 {
			tp8955Settle(t, g)
			for i, p := range theirs {
				if effectstest.HasPayUnlessFor(g, p.ID) {
					asked[i]++
					if i == payer {
						effectstest.B06AddMana(p, "G", "G")
					}
					effectstest.AnswerPayUnless(t, g, p.ID, i == payer)
				}
			}
		}
		if asked[0] != 1 || asked[1] != 1 {
			t.Errorf("the players were asked to pay %v times, want once each", asked)
		}
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := tp9037AttackErr(g, bears[payer], jace); err != nil {
			t.Errorf("player %d paid and can't attack Jace: %v", payer, err)
		}
		if err := tp9037AttackErr(g, bears[1-payer], jace); !errors.As(err, &refused) {
			t.Errorf("player %d didn't pay: err = %v, want a PlayerCantAttackError", 1-payer, err)
		}
	}
}

// Zinnia's controller is asked once for each opponent, and may give her to
// either one.
func TestZinniaCanBeGivenToEitherPlayerOfTheTeam(t *testing.T) {
	got := map[uuid.UUID]bool{}
	for yes := range 2 {
		g, ours, theirs, seat := tp8955Table(t, "", "")
		zinnia := effectstest.B12Push(g, ours[0].ID, "Zinnia, Born for the Stage", "Legendary Creature — Bird Bard", tp9037Zinnia, 2, 4)
		effectstest.AdvanceToStepOf(t, g, seat, game.StepBeginCombat)
		asked := 0
		for range 4 {
			tp8955Settle(t, g)
			if effectstest.ConfirmChoiceFor(g, ours[0].ID) != nil {
				effectstest.AnswerMayChoice(t, g, ours[0].ID, asked == yes)
				asked++
			}
		}
		if asked != 2 {
			t.Fatalf("Zinnia's controller was asked %d times, want once for each opponent", asked)
		}
		to := tp8955Controller(g, zinnia)
		if to != theirs[0].ID && to != theirs[1].ID {
			t.Errorf("answer %d was yes and no opponent controls Zinnia", yes)
		}
		got[to] = true
	}
	if len(got) != 2 {
		t.Error("both questions gave Zinnia to the same opponent")
	}
}

// Kitt Kanto's controller may tap two creatures for each player of the team,
// and each time the target is one of that player's creatures.
func TestKittKantoBoostsACreatureOfEachPlayerOfTheTeam(t *testing.T) {
	g, ours, theirs, seat := tp8955Table(t, "", "")
	effectstest.AdvanceToStepOf(t, g, seat, game.StepPrecombatMain)
	effectstest.B12Push(g, ours[0].ID, "Kitt Kanto, Mayhem Diva", "Legendary Creature — Cat Bard Druid", tp9037Kitt, 3, 3)
	pairs := [2][]uuid.UUID{}
	for i := range pairs {
		pairs[i] = []uuid.UUID{tp8955Bear(g, ours[0], "Dancer"), tp8955Bear(g, ours[0], "Singer")}
	}
	bears := []uuid.UUID{tp8955Bear(g, theirs[0], "Primary's Bear"), tp8955Bear(g, theirs[1], "Teammate's Bear")}
	effectstest.AdvanceToStepOf(t, g, seat, game.StepBeginCombat)
	asked := 0
	for range 4 {
		tp8955Settle(t, g)
		if asked < 2 && effectstest.ChooseCardsChoiceFor(g, ours[0].ID) != nil {
			effectstest.AnswerChooseCards(t, g, ours[0].ID, pairs[asked]...)
			asked++
		}
	}
	if asked != 2 {
		t.Errorf("Kitt Kanto's controller was asked %d times, want once for each player", asked)
	}
	for i, id := range bears {
		c := effectstest.LayeredCard(t, g, id)
		if c.CurrentPower() != 4 || c.CurrentToughness() != 4 || !c.IsGoadedBy(ours[0].ID) {
			t.Errorf("the creature of player %d is %d/%d, goaded %v; want 4/4 and goaded", i, c.CurrentPower(), c.CurrentToughness(), c.IsGoadedBy(ours[0].ID))
		}
	}
}
