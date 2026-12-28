package testsms

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A permanent that leaves the battlefield and comes back while an ability
// about it waits on the stack is a new object (CR 400.7). Each case below
// plays a card, puts its ability on the stack, and resolves it: once with the
// permanent left alone, when the ability must act, and once with the
// permanent bounced and returned in response, when it must not act on the new
// object. The second is also played through a save and a restore, made before
// the ability resolves and again at each question it asks.

// newObjectTable is one game of a case.
type newObjectTable struct {
	t       *testing.T
	g       *game.Game
	me, opp *game.Player
	// pick answers a prompt the generic settler would get wrong. It reports
	// whether it answered.
	pick func(c *game.PendingChoice) bool
	// restoring saves and restores the game at every question too.
	restoring bool
}

// restore replaces the game with one read back from a save of it.
func (n *newObjectTable) restore() {
	n.t.Helper()
	n.g = effectstest.RestoreRoundTrip(n.t, n.g, false)
	n.me, n.opp = n.g.Seats[0], n.g.Seats[1]
}

type newObjectCase struct {
	name string
	// newGame deals the table; nil is the ordinary four seats.
	newGame func(t *testing.T) *game.Game
	// play puts the ability on the stack and returns the permanent it is
	// about.
	play func(n *newObjectTable) uuid.UUID
	// back changes the new object once it has returned, when the ability
	// would do nothing visible to it as it came.
	back func(n *newObjectTable, id uuid.UUID)
	// acted reports whether the ability did its thing to the permanent.
	acted func(n *newObjectTable, id uuid.UUID) bool
}

func (n *newObjectTable) put(p *game.Player, name, typeLine, oracle string, power, toughness int, keywords ...string) uuid.UUID {
	n.t.Helper()
	return effectstest.PushBattlefieldCardWithTimestamp(n.g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, Keywords: keywords,
		Power: power, Toughness: toughness, Owner: p.ID, Controller: p.ID,
	})
}

// enter moves a new card from its owner's hand to the battlefield, so its
// own and everyone else's "enters" abilities trigger.
func (n *newObjectTable) enter(p *game.Player, name, typeLine, oracle string, power, toughness int) uuid.UUID {
	n.t.Helper()
	id := uuid.New()
	p.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: power, Toughness: toughness, Owner: p.ID, Controller: p.ID, ManaCost: "{4}",
	})
	if err := n.g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		n.t.Fatalf("enter %s: %v", name, err)
	}
	return id
}

func (n *newObjectTable) card(id uuid.UUID) game.Card {
	c, _ := effectstest.BattlefieldCard(n.g, id)
	return c
}

// answer answers one open prompt: yes to an offer, the first legal cards
// for a pick, and so on.
func (n *newObjectTable) answer(c *game.PendingChoice) {
	n.t.Helper()
	if n.pick != nil && n.pick(c) {
		return
	}
	var err error
	switch c.Kind {
	case game.PendingChoiceTriggerPrompt:
		err = n.g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
	case game.PendingChoiceConfirm:
		err = n.g.ResolveConfirm(c.ID, c.Chooser, true)
	case game.PendingChoiceOptionPick:
		err = n.g.ResolveOptionPick(c.ID, c.Chooser, 0)
	case game.PendingChoiceModePick:
		err = n.g.ResolveModePick(c.ID, c.Chooser, []int{c.ModeOptionIndex[0]})
	case game.PendingChoicePickTarget:
		switch {
		case len(c.PickTargetCards) > 0:
			err = n.g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: c.PickTargetCards[0]})
		default:
			err = n.g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: c.PickTargetPlayers[0]})
		}
	case game.PendingChoiceChooseCards:
		k := max(c.ChooseMin, 1)
		if len(c.ChooseCards) < k {
			k = len(c.ChooseCards)
		}
		err = n.g.ResolveChooseCards(c.ID, c.Chooser, c.ChooseCards[:k])
	case game.PendingChoiceOwnPermanents:
		err = n.g.ResolveOwnPermanents(c.ID, c.Chooser, c.ChooseCards[:1])
	case game.PendingChoiceDiscardFromHand:
		hand := n.g.PlayerByIDForEffect(c.Chooser).Hand.Cards
		err = n.g.ResolvePendingChoice(c.ID, c.Chooser, []uuid.UUID{hand[len(hand)-1].InstanceID})
	case game.PendingChoicePutInLibrary:
		err = n.g.ResolvePutInLibrary(c.ID, c.Chooser, c.ScryCards, nil)
	case game.PendingChoiceTriggerOrder:
		err = n.g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
	default:
		n.t.Fatalf("no answer for a %s prompt (%s)", c.Kind, c.Reason)
	}
	if err != nil {
		n.t.Fatalf("answer %s (%s): %v", c.Kind, c.Reason, err)
	}
}

// answerAll answers every open prompt.
func (n *newObjectTable) answerAll() {
	n.t.Helper()
	for i := 0; i < 40; i++ {
		if n.restoring && len(n.g.PendingChoices) > 0 {
			n.restore()
		}
		var open *game.PendingChoice
		for _, c := range n.g.PendingChoices {
			if c != nil {
				open = c
				break
			}
		}
		if open == nil {
			return
		}
		n.answer(open)
	}
	n.t.Fatal("the prompts never ended")
}

// settle resolves the stack, answering what comes up.
func (n *newObjectTable) settle() {
	n.t.Helper()
	for i := 0; i < 40; i++ {
		n.answerAll()
		if effectstest.StackFullyEmpty(n.g) {
			return
		}
		effectstest.PassPriorityAroundTable(n.t, n.g)
	}
	n.t.Fatal("the stack never emptied")
}

// untilTrigger walks the turn until a triggered ability is waiting.
func (n *newObjectTable) untilTrigger() {
	n.t.Helper()
	for i := 0; i < 60; i++ {
		if effectstest.TriggerOnStackAny(n.g) || len(n.g.PendingTriggers) > 0 {
			return
		}
		effectstest.FinishBlockDeclarations(n.t, n.g)
		if _, err := n.g.AdvanceStep(); err != nil {
			n.t.Fatalf("AdvanceStep: %v", err)
		}
	}
	n.t.Fatal("nothing triggered")
}

// equip attaches an Equipment or Aura without paying for it.
func (n *newObjectTable) equip(attachment, host uuid.UUID) {
	effectstest.AttachForTest(n.t, n.g, attachment, host)
}

func (n *newObjectTable) attackMe(attackers ...uuid.UUID) {
	n.t.Helper()
	effectstest.AdvanceToDeclareAttackersOf(n.t, n.g, 1)
	for _, id := range attackers {
		if err := n.g.DeclareAttacker(id, n.me.ID); err != nil {
			n.t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(n.t, n.g)
}

func hasPlusOne(n *newObjectTable, id uuid.UUID) bool {
	return effectstest.CounterCount(n.g, id, game.CounterPlusOne) > 0
}

func leftTheBattlefield(n *newObjectTable, id uuid.UUID) bool { return !n.g.Battlefield.Contains(id) }

func isTapped(n *newObjectTable, id uuid.UUID) bool { return n.card(id).Tapped }

const bear = "Creature — Bear"

// batchCases are abilities that say "those creatures" about everything in one
// event, read back as they resolve. Each is played about the first of the two
// creatures and about the second: the trigger itself records only one.
func batchCases() []newObjectCase {
	attack := func(first bool, creatureType string, setUp func(n *newObjectTable)) func(n *newObjectTable) uuid.UUID {
		return func(n *newObjectTable) uuid.UUID {
			setUp(n)
			a := n.put(n.me, "First", creatureType, "", 2, 2, "flying")
			b := n.put(n.me, "Second", creatureType, "", 2, 2, "flying")
			effectstest.DeclareAttack(n.t, n.g, n.opp.ID, a, b)
			n.untilTrigger()
			if first {
				b = a
			}
			n.pick = pickFrom(n, b)
			return b
		}
	}
	has := func(keyword string) func(n *newObjectTable, id uuid.UUID) bool {
		return func(n *newObjectTable, id uuid.UUID) bool {
			return slices.Contains(effectstest.EffectiveAbilities(n.t, n.g, id), keyword)
		}
	}
	plane := func(p effectstest.PlaneFixture) func(t *testing.T) *game.Game {
		return func(t *testing.T) *game.Game {
			g, _ := effectstest.NewPlaneGame(t, p)
			return g
		}
	}
	nothing := func(*newObjectTable) {}
	var out []newObjectCase
	for _, first := range []bool{true, false} {
		which := ", second creature"
		if first {
			which = ", first creature"
		}
		out = append(out,
			newObjectCase{name: "Sabotage Strategist" + which, play: func(n *newObjectTable) uuid.UUID {
				n.put(n.me, "Sabotage Strategist", "Creature — Vedalken Wizard", "1b788680-28e3-4378-9607-bd42acb4fbad", 2, 4)
				a := n.put(n.opp, "Ox", "Creature — Ox", "", 2, 5)
				b := n.put(n.opp, "Second Ox", "Creature — Ox", "", 2, 5)
				n.attackMe(a, b)
				if first {
					return a
				}
				return b
			}, acted: func(n *newObjectTable, id uuid.UUID) bool { return effectstest.EffectivePower(n.t, n.g, id) == 1 }},
			newObjectCase{name: "Tyvar the Bellicose" + which, play: attack(first, "Creature — Elf", func(n *newObjectTable) {
				n.put(n.me, "Tyvar the Bellicose", "Legendary Creature — Elf Warrior", "a21d321b-2172-4577-a05b-399a019e3448", 5, 4)
			}), acted: has("deathtouch")},
			newObjectCase{name: "Frenzied Gorespawn" + which, play: attack(first, bear, func(n *newObjectTable) {
				n.put(n.me, "Frenzied Gorespawn", "Creature — Eldrazi", "197809b7-1ddb-4329-8d82-7651696538a8", 4, 4)
			}), acted: has("menace")},
			newObjectCase{name: "Descendants' Fury" + which, play: attack(first, bear, func(n *newObjectTable) {
				n.put(n.me, "Descendants' Fury", "Enchantment", "97079964-7a2e-42c5-ad4a-9015c18a1e97", 0, 0)
			}), acted: leftTheBattlefield},
			newObjectCase{name: "Zurgo and Ojutai" + which, play: attack(first, "Creature — Dragon", func(n *newObjectTable) {
				n.put(n.me, "Zurgo and Ojutai", "Legendary Creature — Orc Dragon", "941c9acd-2773-456a-88d5-0537735f93c6", 4, 4)
			}), acted: leftTheBattlefield},
			newObjectCase{name: "Circus of the Sun" + which,
				newGame: plane(effectstest.PlaneFixture{Oracle: "fb061505-a3d6-45a4-a9ba-2adb1883c77d", Name: "Circus of the Sun", TypeLine: "Plane — Las Vegas"}),
				play:    attack(first, "Creature — Bird", nothing), acted: leftTheBattlefield},
			newObjectCase{name: "Ureni's Lair" + which,
				newGame: plane(effectstest.PlaneFixture{Oracle: "48123bd2-3007-4c94-b43c-a0c3abcccffa", Name: "Ureni's Lair", TypeLine: "Plane — Tarkir"}),
				play: func(n *newObjectTable) uuid.UUID {
					effectstest.AdvanceToMain(n.t, n.g)
					a := effectstest.HandCardForTest(n.me, "Ox", "Creature — Ox", "")
					b := effectstest.HandCardForTest(n.me, "Second Ox", "Creature — Ox", "")
					n.g.WithWriteLock(func() {
						for i := range n.me.Hand.Cards {
							if id := n.me.Hand.Cards[i].InstanceID; id == a || id == b {
								n.me.Hand.Cards[i].Power, n.me.Hand.Cards[i].Toughness = 2, 5
							}
						}
						if err := n.g.PutCardsFromHandOntoBattlefieldKeyedForEffect([]uuid.UUID{a, b},
							game.HandEntryOptions{Controller: n.me.ID}, game.KeyedTail{}); err != nil {
							n.t.Fatalf("enter together: %v", err)
						}
					})
					if first {
						b = a
					}
					n.pick = pickFrom(n, b)
					return b
				}, acted: func(n *newObjectTable, id uuid.UUID) bool {
					return effectstest.CounterCount(n.g, id, game.CounterFlying) > 0
				}},
		)
	}
	return out
}

// pickFrom answers a pick among cards with id wherever it is offered.
func pickFrom(n *newObjectTable, id uuid.UUID) func(c *game.PendingChoice) bool {
	return func(c *game.PendingChoice) bool {
		return c.Kind == game.PendingChoiceChooseCards && slices.Contains(c.ChooseCards, id) &&
			n.g.ResolveChooseCards(c.ID, c.Chooser, []uuid.UUID{id}) == nil
	}
}

func isPaired(n *newObjectTable, id uuid.UUID) bool { return n.card(id).PairedWith != uuid.Nil }

func (n *newObjectTable) tap(id uuid.UUID) {
	n.t.Helper()
	if err := n.g.TapCard(id, true); err != nil {
		n.t.Fatalf("TapCard: %v", err)
	}
}

// tapBack taps the new object.
func (n *newObjectTable) tapBack(id uuid.UUID) { n.tap(id) }

func (n *newObjectTable) plusOne(id uuid.UUID) {
	n.t.Helper()
	if err := n.g.AddCounter(id, game.CounterPlusOne, 1); err != nil {
		n.t.Fatalf("AddCounter: %v", err)
	}
}

func (n *newObjectTable) enterBattle() {
	n.t.Helper()
	id := uuid.New()
	n.me.Hand.PushTop(game.Card{InstanceID: id, Name: "Point", TypeLine: "Battle — Control Point", StartingDefense: 5, Owner: n.me.ID, Controller: n.me.ID})
	if err := n.g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: n.me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		n.t.Fatalf("enter the battle: %v", err)
	}
}

// sentryTurnsUp turns a creature face up beside a Sumala Sentry, whose
// trigger names both of them.
func (n *newObjectTable) sentryTurnsUp() (sentry, up uuid.UUID) {
	n.t.Helper()
	sentry = n.put(n.me, "Sumala Sentry", "Creature — Elf Archer", "6b869c33-a77c-4eb7-9df9-9815d70f7444", 3, 3)
	up = effectstest.MkmMPCastFaceDown(n.t, n.g, "Pyrotechnic Performer", effectstest.MkmMPPerformerTypeLine, effectstest.MkmMPPerformerOracle, 3, 2)
	effectstest.MkmMPTurnFaceUp(n.t, n.g, n.me, up, "R")
	return sentry, up
}

// discardANonland gives the player a nonland card and discards it when asked.
func (n *newObjectTable) discardANonland() {
	n.pick = pickFrom(n, effectstest.HandCardFull(n.me, "Relic", "Artifact", "{4}", "", nil))
}

// sourceCases are abilities whose text says "this permanent".
func sourceCases() []newObjectCase {
	upkeep := func(name, typeLine, oracle string) func(n *newObjectTable) uuid.UUID {
		return func(n *newObjectTable) uuid.UUID {
			id := n.put(n.me, name, typeLine, oracle, 6, 6)
			effectstest.AdvanceToNextSeatsTurn(n.t, n.g)
			effectstest.AdvanceToUpkeepOf(n.t, n.g, 0)
			return id
		}
	}
	enters := func(name, typeLine, oracle string) func(n *newObjectTable) uuid.UUID {
		return func(n *newObjectTable) uuid.UUID {
			n.discardANonland()
			return n.enter(n.me, name, typeLine, oracle, 2, 5)
		}
	}
	return []newObjectCase{
		{name: "Eldrazi Monument", play: upkeep("Eldrazi Monument", "Artifact", "c7ee1b21-d02e-49ef-95d6-d6dbf2f886ae"), acted: leftTheBattlefield},
		// The opponent has no permanent to sacrifice.
		{name: "Doom Foretold", play: func(n *newObjectTable) uuid.UUID {
			id := n.put(n.me, "Doom Foretold", "Enchantment", "e2baf24c-7055-431d-8e96-ba5ff2ef91e1", 0, 0)
			effectstest.AdvanceToUpkeepOf(n.t, n.g, 1)
			return id
		}, acted: leftTheBattlefield},
		{name: "Xathrid Demon", play: upkeep("Xathrid Demon", "Creature — Demon", "dd2bbc90-0474-42b7-afe4-3655a120ab02"), acted: isTapped},
		{name: "Scarlet Spider, Kaine", play: enters("Scarlet Spider, Kaine", "Legendary Creature — Spider Hero", "4ec8a5ea-b750-4711-8843-2bc98f4ce060"), acted: hasPlusOne},
		{name: "Rosecot Knight", play: enters("Rosecot Knight", "Creature — Human Knight", "b81a9cf5-4059-45fb-a4e1-f2fe6aa3c841"), acted: hasPlusOne},
		{name: "Pulsar Squadron Ace", play: enters("Pulsar Squadron Ace", "Creature — Human Pilot", "8019e879-cfea-40a2-ac0d-86b47ec02b48"), acted: hasPlusOne},
		// It still connives, but the counter has no creature to go on.
		{name: "A.I.M. Scientists", play: enters("A.I.M. Scientists", "Creature — Human Scientist", "fa732888-5b7d-4087-a6e5-1db1c98fbd4c"), acted: hasPlusOne},
		{name: "Silverblade Paladin", play: func(n *newObjectTable) uuid.UUID {
			n.put(n.me, "Bear", bear, "", 2, 2)
			return n.enter(n.me, "Silverblade Paladin", "Creature — Human Knight", "ded0316f-5eed-4a80-91ad-ca236fd16f01", 2, 2)
		}, acted: isPaired},
		{name: "Archdemon of Greed", play: func(n *newObjectTable) uuid.UUID {
			row := effectstest.TransformRow("18932bb9-e054-4ad6-80c8-d2f177312da0",
				"Ravenous Demon", "Creature — Demon", "{3}{B}{B}",
				"Archdemon of Greed", "Creature — Demon", "", "", []string{"B"})
			row.CardFaces[0].Power, row.CardFaces[0].Toughness = "4", "4"
			row.CardFaces[1].Power, row.CardFaces[1].Toughness = "9", "9"
			effectstest.AdvanceToMain(n.t, n.g)
			id := effectstest.ImportToBattlefield(n.t, n.g, row, n.me)
			human := n.put(n.me, "Human", "Creature — Human", "", 1, 1)
			if err := n.g.ActivateCatalogAbility(n.me.ID, id, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{human}}); err != nil {
				n.t.Fatalf("transform: %v", err)
			}
			effectstest.PassPriorityAroundTable(n.t, n.g)
			effectstest.AdvanceToNextSeatsTurn(n.t, n.g)
			effectstest.AdvanceToUpkeepOf(n.t, n.g, 0)
			return id
		}, acted: isTapped},
		{name: "Silverblade Paladin, another entered", play: func(n *newObjectTable) uuid.UUID {
			id := n.put(n.me, "Silverblade Paladin", "Creature — Human Knight", "ded0316f-5eed-4a80-91ad-ca236fd16f01", 2, 2, game.KeywordSoulbond)
			n.enter(n.me, "Bear", bear, "", 2, 2)
			return id
		}, acted: isPaired},
		{name: "Azra Matchthrower", play: func(n *newObjectTable) uuid.UUID {
			n.enterBattle()
			return n.enter(n.me, "Azra Matchthrower", "Creature — Azra Warrior", "ccdbb801-adbd-4248-8b1f-d509fdf52404", 4, 4)
		}, acted: isPaired},
		{name: "Azra Matchthrower, a battle entered", play: func(n *newObjectTable) uuid.UUID {
			id := n.put(n.me, "Azra Matchthrower", "Creature — Azra Warrior", "ccdbb801-adbd-4248-8b1f-d509fdf52404", 4, 4)
			n.enterBattle()
			return id
		}, acted: isPaired},
		{name: "Psychic Pickpocket", play: func(n *newObjectTable) uuid.UUID {
			theirs := n.put(n.opp, "Bear", bear, "", 2, 2)
			id := enters("Psychic Pickpocket", "Creature — Octopus Rogue", "60ead8a5-11fb-4eeb-99bf-0caaf1de1731")(n)
			discard := n.pick
			n.pick = func(c *game.PendingChoice) bool {
				if c.Kind == game.PendingChoicePickTarget {
					return n.g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetCard, ID: theirs}) == nil
				}
				return discard(c)
			}
			return id
		}, acted: hasPlusOne},
		{name: "Cyclonus, the Saboteur", play: func(n *newObjectTable) uuid.UUID {
			id := n.put(n.me, "Cyclonus, the Saboteur", "Legendary Artifact Creature — Robot", "7ead01b9-def3-4f9d-a860-af64e94cb45e", 2, 5)
			n.discardANonland()
			effectstest.DeclareAttack(n.t, n.g, n.opp.ID, id)
			n.untilTrigger()
			return id
		}, acted: hasPlusOne},
		{name: "Sumala Sentry, this creature", play: func(n *newObjectTable) uuid.UUID {
			sentry, _ := n.sentryTurnsUp()
			return sentry
		}, acted: hasPlusOne},
		{name: "Sumala Sentry, the creature turned up", play: func(n *newObjectTable) uuid.UUID {
			_, up := n.sentryTurnsUp()
			return up
		}, acted: hasPlusOne},
		{name: "Elaborate Firecannon", play: func(n *newObjectTable) uuid.UUID {
			id := n.put(n.me, "Elaborate Firecannon", "Artifact", "6e61ae7b-f2e8-421c-870b-a48c08d07503", 0, 0)
			n.tap(id)
			effectstest.AdvanceToNextSeatsTurn(n.t, n.g)
			effectstest.AdvanceToUpkeepOf(n.t, n.g, 0)
			return id
		}, back: (*newObjectTable).tapBack, acted: func(n *newObjectTable, id uuid.UUID) bool { return !isTapped(n, id) }},
		{name: "Level Up", play: func(n *newObjectTable) uuid.UUID {
			c := n.put(n.me, "Ogre", "Creature — Ogre", "", 2, 2)
			n.equip(n.put(n.me, "Level Up", "Enchantment — Aura", "88cd43ce-b168-45a4-8d29-6cac5ab42857", 0, 0), c)
			n.plusOne(c)
			effectstest.DeclareAttack(n.t, n.g, n.opp.ID, c)
			return c
		}, back: (*newObjectTable).plusOne, acted: func(n *newObjectTable, id uuid.UUID) bool {
			return effectstest.CounterCount(n.g, id, game.CounterPlusOne) > 1
		}},
		{name: "Rust Elemental", play: upkeep("Rust Elemental", "Artifact Creature — Elemental", "21af6b08-1dd1-4e7f-be7b-cc8e70c578c7"), acted: isTapped},
		{name: "Spellbound Dragon", play: func(n *newObjectTable) uuid.UUID {
			id := n.put(n.me, "Spellbound Dragon", "Creature — Dragon", "86b8a9ef-7cdf-47e9-accb-16fe1eab718f", 3, 5)
			n.discardANonland()
			effectstest.DeclareAttack(n.t, n.g, n.opp.ID, id)
			return id
		}, acted: func(n *newObjectTable, id uuid.UUID) bool { return effectstest.EffectivePower(n.t, n.g, id) > 3 }},
		{name: "Malcolm, Alluring Scoundrel", play: func(n *newObjectTable) uuid.UUID {
			c := n.put(n.me, "Malcolm, Alluring Scoundrel", "Legendary Creature — Siren Pirate", "3bba3b36-f8d7-4fd6-892a-797226210b6e", 2, 1)
			effectstest.DeclareAttack(n.t, n.g, n.opp.ID, c)
			n.untilTrigger()
			return c
		}, acted: func(n *newObjectTable, id uuid.UUID) bool { return effectstest.CounterCount(n.g, id, "chorus") > 0 }},
		{name: "Liliana, Heretical Healer", play: func(n *newObjectTable) uuid.UUID {
			l := effectstest.ImportToBattlefield(n.t, n.g, effectstest.TransformRow("b96a8ad2-3d86-459b-a34f-19c9dc07c3c4",
				"Liliana, Heretical Healer", "Legendary Creature — Human Cleric", "{1}{B}{B}",
				"Liliana, Defiant Necromancer", "Legendary Planeswalker — Liliana", "", "", []string{"B"}), n.me)
			f := n.put(n.me, "Fodder", "Creature — Goblin", "", 1, 1)
			n.g.WithWriteLock(func() { _ = n.g.SacrificePermanentForEffect(f) })
			return l
		}, acted: func(n *newObjectTable, _ uuid.UUID) bool {
			for _, c := range n.g.Battlefield.Cards {
				if c.HasSubtype("Zombie") {
					return true
				}
			}
			return false
		}},
	}
}

func runNewObjectCases(t *testing.T, cases []newObjectCase) {
	t.Helper()
	for _, tc := range cases {
		for _, how := range []string{"left alone", "bounced and returned", "bounced, returned and restored"} {
			flicker, restore := how != "left alone", how == "bounced, returned and restored"
			t.Run(tc.name+"/"+how, func(t *testing.T) {
				newGame := tc.newGame
				if newGame == nil {
					newGame = effectstest.NewCatalogGame
				}
				g := newGame(t)
				n := &newObjectTable{t: t, g: g, me: g.Seats[0], opp: g.Seats[1]}
				id := tc.play(n)
				if !effectstest.TriggerOnStackAny(g) && len(g.PendingTriggers) == 0 && len(g.PendingChoices) == 0 {
					t.Fatal("setup: the ability did not trigger")
				}
				if flicker {
					effectstest.FlickerInResponse(t, g, id)
					if tc.back != nil {
						tc.back(n, id)
					}
				}
				n.restoring = restore
				if restore {
					// A restart in the middle of it all still knows which
					// object the ability was about.
					n.restore()
				}
				n.settle()
				if got := tc.acted(n, id); got == flicker {
					if flicker {
						t.Error("it acted on the new object the permanent became (CR 400.7)")
					} else {
						t.Error("it did nothing to the permanent it was about")
					}
				}
			})
		}
	}
}

func TestThoseCreaturesAreNotTheNewObjectsTheyBecame(t *testing.T) {
	runNewObjectCases(t, batchCases())
}

func TestThisPermanentIsNotTheNewObjectItBecame(t *testing.T) {
	runNewObjectCases(t, sourceCases())
}

// "Return a land you control" is the player's choice, not a word about the
// source, so an Arid Archway that came back in response may be returned.
func TestAChoiceMayFindTheNewObjectTheSourceBecame(t *testing.T) {
	for _, how := range []string{"left alone", "bounced and returned", "bounced, returned and restored"} {
		t.Run(how, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			n := &newObjectTable{t: t, g: g, me: g.Seats[0], opp: g.Seats[1]}
			id := n.enter(n.me, "Arid Archway", "Land — Desert", "3be3d7e6-7860-438a-b8c8-ef154c18c163", 0, 0)
			if how != "left alone" {
				effectstest.FlickerInResponse(t, g, id)
			}
			if how == "bounced, returned and restored" {
				n.restoring = true
				n.restore()
			}
			n.settle()
			if !n.me.Hand.Contains(id) {
				t.Error("the only land its controller has was not returned to hand")
			}
		})
	}
}

// Linessa's grandeur has a player return a creature they control: any one of
// them, so a Linessa that came back in response may be the one.
func TestAPlayerMayPickTheNewObjectTheSourceBecame(t *testing.T) {
	const oracle = "64337db7-a66b-42c5-89fd-c9dfc203c0dd"
	for _, how := range []string{"left alone", "bounced and returned", "bounced, returned and restored"} {
		t.Run(how, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			n := &newObjectTable{t: t, g: g, me: g.Seats[0], opp: g.Seats[1]}
			effectstest.AdvanceToMain(t, g)
			id := n.put(n.me, "Linessa, Zephyr Mage", "Legendary Creature — Human Wizard", oracle, 3, 3)
			land := n.put(n.me, "Island", "Basic Land — Island", "", 0, 0)
			other := effectstest.HandCardFull(n.me, "Linessa, Zephyr Mage", "Legendary Creature — Human Wizard", "{3}{U}", oracle, nil)
			if err := g.ActivateCatalogAbility(n.me.ID, id, 1, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{other},
				Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: n.me.ID}}}); err != nil {
				t.Fatalf("grandeur: %v", err)
			}
			if how != "left alone" {
				effectstest.FlickerInResponse(t, g, id)
			}
			if how == "bounced, returned and restored" {
				n.restoring = true
				n.restore()
			}
			n.settle()
			if !n.me.Hand.Contains(id) || !n.me.Hand.Contains(land) {
				t.Errorf("Linessa returned %v, the land after her %v; want both", n.me.Hand.Contains(id), n.me.Hand.Contains(land))
			}
		})
	}
}

// Etrata's granted ability turns "this creature" face up or, when it can't,
// exiles it. A creature that came back is neither.
func TestEtratasAbilityLeavesTheNewObjectAlone(t *testing.T) {
	for _, how := range []string{"left alone", "bounced and returned", "bounced, returned and restored"} {
		t.Run(how, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			n := &newObjectTable{t: t, g: g, me: g.Seats[0], opp: g.Seats[1]}
			effectstest.AdvanceToMain(t, g)
			n.put(n.me, "Etrata, Deadly Fugitive", "Legendary Creature — Vampire Assassin", "87957d09-7e22-40fe-8770-ff66d1934a38", 1, 4)
			id := effectstest.MkmMPCastFaceDown(t, g, "Pyrotechnic Performer", effectstest.MkmMPPerformerTypeLine, effectstest.MkmMPPerformerOracle, 3, 2)
			effectstest.FloatForTest(g, n.me, "CCUB")
			if err := g.ActivateCatalogAbility(n.me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
				t.Fatalf("activate the granted ability: %v", err)
			}
			if how != "left alone" {
				effectstest.FlickerInResponse(t, g, id)
			}
			if how == "bounced, returned and restored" {
				n.restoring = true
				n.restore()
			}
			effectstest.PassPriorityAroundTable(t, n.g)
			if c, ok := effectstest.BattlefieldCard(n.g, id); !ok || c.FaceDown {
				t.Errorf("on the battlefield %v, face down %v; want it there and face up", ok, c.FaceDown)
			}
		})
	}
}

// "If it has power 10 or greater" asks about the creature that attacked, as it
// last was once it has left (CR 608.2h), not about what its card came back as.
func TestLevelUpReadsThePowerOfTheCreatureThatAttacked(t *testing.T) {
	for _, tc := range []struct {
		name             string
		counters         int
		bounce, restored bool
		draws            int
	}{
		{name: "left alone", counters: 1, draws: 1},
		{name: "power 10 as it left", counters: 2, bounce: true, draws: 1},
		{name: "power 10 as it left, restored", counters: 2, bounce: true, restored: true, draws: 1},
		{name: "power 9 as it left", counters: 1, bounce: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			n := &newObjectTable{t: t, g: g, me: g.Seats[0], opp: g.Seats[1]}
			c := n.put(n.me, "Giant", "Creature — Giant", "", 8, 8)
			n.equip(n.put(n.me, "Level Up", "Enchantment — Aura", "88cd43ce-b168-45a4-8d29-6cac5ab42857", 0, 0), c)
			for range tc.counters {
				n.plusOne(c)
			}
			effectstest.DeclareAttack(t, g, n.opp.ID, c)
			if tc.bounce {
				effectstest.FlickerInResponse(t, g, c)
			}
			if tc.restored {
				n.restoring = true
				n.restore()
			}
			before := n.me.Hand.Size()
			n.settle()
			if got := n.me.Hand.Size() - before; got != tc.draws {
				t.Errorf("drew %d cards, want %d", got, tc.draws)
			}
		})
	}
}

// "Their total power" counts a Wraith that has left as it last was, not the
// smaller creature its card came back as (CR 608.2h).
func TestWitchKingCountsAWraithAsItLeft(t *testing.T) {
	for _, how := range []string{"left alone", "bounced and returned", "bounced, returned and restored"} {
		t.Run(how, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			n := &newObjectTable{t: t, g: g, me: g.Seats[0], opp: g.Seats[1]}
			n.put(n.me, "Witch-king, Sky Scourge", "Legendary Creature — Wraith Noble", "84137013-7a23-4bc8-b855-04889373fdae", 3, 3)
			c := n.put(n.me, "Wraith", "Creature — Wraith", "", 1, 1)
			n.plusOne(c)
			n.plusOne(c)
			effectstest.DeclareAttack(t, g, n.opp.ID, c)
			if how != "left alone" {
				effectstest.FlickerInResponse(t, g, c)
			}
			if how == "bounced, returned and restored" {
				n.restoring = true
				n.restore()
			}
			before := n.g.Exile.Size()
			n.settle()
			if got := n.g.Exile.Size() - before; got != 3 {
				t.Errorf("exiled %d cards, want 3", got)
			}
		})
	}
}
