package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// token_readback_steps_test.go — the cards whose text after "create a token"
// counts or changes the board the token is on. The creation is a step of its
// own, so the rest waits for the order of Chatterfang and Parallel Lives.
// Every row makes the printed tokens twice over and as many Squirrels.

// tokens counts my tokens of that name.
func (b *trbTable) tokens(name string) int {
	return len(b.named(name))
}

func (b *trbTable) named(name string) []uuid.UUID {
	var out []uuid.UUID
	b.g.ReadSnapshot(func() {
		for _, c := range b.g.Battlefield.Cards {
			if c.IsToken() && c.Name == name && c.Controller == b.me.ID {
				out = append(out, c.InstanceID)
			}
		}
	})
	return out
}

// creatures counts p's creatures.
func (b *trbTable) creatures(p *game.Player) int {
	n := 0
	b.g.ReadSnapshot(func() {
		for _, c := range b.g.Battlefield.Cards {
			if c.Controller == p.ID && c.IsCreature() {
				n++
			}
		}
	})
	return n
}

func (b *trbTable) want(what string, got, want int) {
	b.t.Helper()
	if got != want {
		b.t.Errorf("%s: %d, want %d", what, got, want)
	}
}

func (b *trbTable) bears(p *game.Player, n int) []uuid.UUID {
	var out []uuid.UUID
	for i := 0; i < n; i++ {
		out = append(out, effectstest.B12Creature(b.g, p.ID, "Bear", "Creature — Bear", 2, 2))
	}
	return out
}

// castAt opens the door, casts at targets and answers.
func (b *trbTable) castAt(name, typeLine, oracle string, targets []game.TargetRef) uuid.UUID {
	b.t.Helper()
	b.open()
	id := effectstest.CastCatalogSpell(b.t, b.g, name, typeLine, oracle, targets)
	b.answer()
	b.settle()
	return id
}

// upkeepOfMine opens the door and answers it in my next upkeep.
func (b *trbTable) upkeepOfMine() {
	b.t.Helper()
	effectstest.MonCrown(b.t, b.g, b.me.ID)
	b.open()
	effectstest.AdvanceToUpkeepOf(b.t, b.g, 0)
	b.answer()
}

// allCountered wants a +1/+1 counter on every token of that name.
func (b *trbTable) allCountered(name string, n int) {
	b.t.Helper()
	b.want(name+" tokens", b.tokens(name), n)
	for _, id := range b.named(name) {
		b.want("+1/+1 counters on a "+name, effectstest.PlusOnes(b.g, id), 1)
	}
}

// allBoosted wants every token of that name hasty and at power p.
func (b *trbTable) allBoosted(name string, n, p int) {
	b.t.Helper()
	ids := b.named(name)
	b.want(name+" tokens", len(ids), n)
	for _, id := range ids {
		if got, _ := effectstest.EffectivePTOf(b.t, b.g, id); got != p {
			b.t.Errorf("a %s has power %d, want %d", name, got, p)
		}
		if !effectstest.HasEffectiveKeyword(b.t, b.g, id, "haste") {
			b.t.Errorf("a %s has no haste", name)
		}
	}
}

var trbStepRows = []struct {
	name string
	run  func(b *trbTable)
}{
	{"Bumi's Feast Lecture", func(b *trbTable) {
		forest := effectstest.SeedLandOnBattlefield(b.g, b.me.ID, "Forest", "Basic Land — Forest")
		b.castAt("Bumi's Feast Lecture", "Sorcery — Lesson", "41f53bb5-8a62-4e6b-b9c3-5aa530a036bc", effectstest.B16TargetCard(forest))
		b.want("counters on the land (twice two Foods)", effectstest.PlusOnes(b.g, forest), 4)
	}},
	{"Chandra, Pride of Avishkar", func(b *trbTable) {
		walker := effectstest.PushCatalogWalkerWithLine(b.g, b.me.ID, "Chandra, Pride of Avishkar", "Legendary Planeswalker — Chandra", "729728c8-24d4-4995-b0d5-abcd49601f4c", 4)
		b.open()
		effectstest.B16Activate(b.t, b.g, b.me.ID, walker, 0, game.ActivateAbilityParams{})
		b.answer()
		b.settle()
		b.allBoosted("Elemental", 2, 3)
	}},
	{"Chief Magistrate of Mercadia", func(b *trbTable) {
		effectstest.B12Push(b.g, b.me.ID, "Chief Magistrate of Mercadia", "Legendary Creature — Human Noble", "6b4544d8-0579-4621-8660-4adb3b2a90be", 3, 3)
		b.upkeepOfMine()
		b.answer() // the copies ask again
		b.settle()
		b.want("Goblins (two, and two copies of each)", b.tokens("Goblin"), 6)
	}},
	{"Court of Embereth", func(b *trbTable) {
		effectstest.PushPermanentForTest(b.g, b.me.ID, "Court of Embereth", "87a82441-9dfb-49bd-8b9e-eaab2c552843", "Enchantment")
		life := b.opp.Life
		b.upkeepOfMine()
		b.settle()
		b.want("Knights", b.tokens("Knight"), 2)
		b.want("damage to an opponent", life-b.opp.Life, b.creatures(b.me))
	}},
	{"Dark Leo & Shredder", func(b *trbTable) {
		leo := effectstest.B12Push(b.g, b.me.ID, "Dark Leo & Shredder", "Legendary Creature — Mutant Ninja Turtle", "c3ea6af5-48b9-45d2-9576-46cacb2db5b0", 3, 3)
		for i := 0; i < 2; i++ {
			effectstest.B12Creature(b.g, b.me.ID, "Old Ninja", "Creature — Ninja", 1, 1)
		}
		b.open()
		b.g.WithWriteLock(func() { b.opp.Life = 20 })
		effectstest.DealCombatDamageToPlayer(b.g, leo, b.opp.ID, 3)
		b.g.RunStateChecksForTest()
		b.answer()
		b.settle()
		b.want("the player's life, halved with five Ninjas", b.opp.Life, 10)
	}},
	{"Dark Salvation", func(b *trbTable) {
		ogre := effectstest.B12Creature(b.g, b.opp.ID, "Ogre", "Creature — Ogre", 9, 9)
		b.open()
		effectstest.PaCast(b.t, b.g, "Dark Salvation", "Sorcery", "{X}{X}{B}", "f5c2b700-da52-4436-b234-e32ba7759e17", game.CastSpellParams{
			XValue: 2, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: b.me.ID}, {Kind: game.TargetCard, ID: ogre}}})
		b.answer()
		b.settle()
		p, _ := effectstest.EffectivePTOf(b.t, b.g, ogre)
		b.want("the Ogre's power, less four Zombies", p, 5)
	}},
	{"Deploy", func(b *trbTable) {
		life := b.me.Life
		b.castAt("Deploy", "Instant", "c547c9ab-a303-48fb-9579-37f9de9a558b#1", nil)
		b.want("Thopters", b.tokens("Thopter"), 4)
		b.want("life gained", b.me.Life-life, b.creatures(b.me))
	}},
	{"Din of the Fireherd", func(b *trbTable) {
		b.bears(b.opp, 2)
		for i := 0; i < 2; i++ {
			effectstest.SeedLandOnBattlefield(b.g, b.opp.ID, "Forest", "Basic Land — Forest")
		}
		b.open()
		effectstest.CastCatalogSpell(b.t, b.g, "Din of the Fireherd", "Sorcery", "6480ab32-3a29-4449-8ff7-c8e43c320ed3", effectstest.B16TargetPlayer(b.opp.ID))
		b.answer()
		for i := 0; i < 8; i++ {
			c := effectstest.SacrificeChoiceFor(b.g, b.opp.ID)
			if c == nil {
				break
			}
			effectstest.AnswerSacrifice(b.t, b.g, b.opp.ID, c.SacrificeOptions[0])
		}
		b.settle()
		left := 0
		for _, c := range b.g.Battlefield.Cards {
			if c.Controller == b.opp.ID {
				left++
			}
		}
		b.want("the opponent's permanents left after two creatures and two lands", left, 0)
	}},
	{"Éowyn, Shieldmaiden", func(b *trbTable) {
		effectstest.B43Catalog(b.g, b.me.ID, "Éowyn, Shieldmaiden", "Legendary Creature — Human Knight", effectstest.B43EowynOracle, 5, 4)
		effectstest.CastCatalogSpell(b.t, b.g, "Human Soldier", "Creature — Human Soldier", "", nil)
		b.settle()
		b.open()
		hand := b.me.Hand.Size()
		effectstest.AdvanceToStepOf(b.t, b.g, 0, game.StepBeginCombat)
		b.answer()
		b.settle()
		b.want("Knights", b.tokens("Human Knight"), 4)
		b.want("cards drawn with six Humans", b.me.Hand.Size()-hand, 1)
	}},
	{"Grenzo's Rebuttal", func(b *trbTable) {
		b.open()
		effectstest.CastCatalogSpell(b.t, b.g, "Grenzo's Rebuttal", "Sorcery", "afcfcb74-ee64-4528-8498-2e8109ad5142", nil)
		b.answer()
		pick := effectstest.LatestChooseCards(b.g, b.g.Seats[3].ID)
		if pick == nil {
			b.t.Fatal("the player to my right was not asked")
		}
		offered := map[uuid.UUID]bool{}
		for _, id := range pick.ChooseCards {
			offered[id] = true
		}
		b.want("Ogres", b.tokens("Ogre"), 2)
		for _, id := range b.named("Ogre") {
			if !offered[id] {
				b.t.Error("a new Ogre can't be chosen")
			}
		}
	}},
	{"Kyren Flamewright (Invasion of Mercadia)", func(b *trbTable) {
		k := effectstest.PushCatalogPermanent(b.g, b.me.ID, "Kyren Flamewright", "Creature — Goblin Spellshaper", "dd5a9ea5-0f27-4492-97d1-1a9970094c19#1", false)
		pitch := effectstest.HandCardFull(b.me, "Pitch", "Instant", "{1}", "", nil)
		b.open()
		effectstest.B06AddMana(b.me, "R", "R", "R")
		effectstest.B16Activate(b.t, b.g, b.me.ID, k, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{pitch}})
		b.answer()
		b.settle()
		b.allBoosted("Elemental", 4, 2)
	}},
	{"Iron Man, Titan of Innovation", func(b *trbTable) {
		iron := effectstest.B12Push(b.g, b.me.ID, "Iron Man, Titan of Innovation", "Legendary Artifact Creature — Human Hero", "67ab82de-1167-42f5-90bd-21c63edcc712", 4, 4)
		b.open()
		effectstest.DeclareAttack(b.t, b.g, b.opp.ID, iron)
		b.answer()
		pick := effectstest.LatestChooseCards(b.g, b.me.ID)
		if pick == nil {
			b.t.Fatal("no sacrifice was offered")
		}
		b.want("Treasures offered", len(pick.ChooseCards), 2)
	}},
	{"Karlach, Tiefling Zealot", func(b *trbTable) {
		id := effectstest.B12Push(b.g, b.me.ID, "Karlach, Tiefling Zealot", "Legendary Creature — Tiefling Barbarian", "bffd6043-6bc6-4125-8df0-1c49e1a189cd", 4, 4)
		b.open()
		b.g.WithWriteLock(func() {
			b.g.EmitEvent(game.Event{Kind: game.EventSpecialize, Actor: b.me.ID, CardID: id, Label: "Specialize card",
				Colors: []string{"W"}, OldZone: game.ZoneBattlefield, PublicNames: map[uuid.UUID]string{id: "Karlach, Tiefling Zealot"}})
		})
		b.g.RunStateChecksForTest()
		b.answer()
		b.settle()
		b.allBoosted("Knight", 2, 3)
	}},
	{"Kuja, Genome Sorcerer", func(b *trbTable) {
		row := effectstest.TransformRow("3998a60d-9521-4100-8d41-3e612972a3de", "Kuja, Genome Sorcerer", "Legendary Creature — Human Mutant Wizard", "{2}{B}{R}",
			"Trance Kuja, Fate Defied", "Legendary Creature — Avatar Wizard", "4", "6", []string{"B", "R"})
		kuja := effectstest.ImportToBattlefield(b.t, b.g, row, b.me)
		effectstest.B12Creature(b.g, b.me.ID, "Old Wizard", "Creature — Wizard", 1, 1)
		b.open()
		effectstest.AdvanceToEndStepOf(b.t, b.g, 0)
		b.answer()
		b.settle()
		c, _ := effectstest.BattlefieldCard(b.g, kuja)
		b.want("Kuja's face with four Wizards", c.ActiveFace, 1)
		for _, id := range b.named("Wizard") {
			if !effectstest.IsTapped(b.g, id) {
				b.t.Error("a Wizard entered untapped")
			}
		}
	}},
	{"Ocelot Pride", func(b *trbTable) {
		effectstest.PushPermanentForTest(b.g, b.me.ID, "Ocelot Pride", "b4ce2c8f-a19c-461e-8a2e-0ec2bd3ebca3", "Creature — Cat")
		effectstest.GrantBlessing(b.g, b.me)
		b.open()
		b.g.WithWriteLock(func() {
			if err := b.g.ChangePlayerLifeForEffect(uuid.Nil, b.me.ID, 1); err != nil {
				b.t.Fatal(err)
			}
		})
		effectstest.AdvanceToEndStepOf(b.t, b.g, 0)
		b.answer()
		b.answer() // the copies ask again
		b.settle()
		b.want("Cats (two, and two copies of each)", b.tokens("Cat"), 6)
	}},
	{"Orochi Eggwatcher", func(b *trbTable) {
		row := effectstest.FlipRow("e448e27c-f66d-4369-8215-7f7275e456e1", "{2}{G}", []string{"G"}, nil,
			cards.CardFace{Name: "Orochi Eggwatcher", TypeLine: "Creature — Snake Shaman", Power: "1", Toughness: "1"},
			cards.CardFace{Name: "Shidako, Broodmistress", TypeLine: "Legendary Creature — Snake Shaman", Power: "3", Toughness: "3"})
		id := effectstest.FlipEntered(b.t, b.g, row, b.me)
		b.bears(b.me, 3) // ten with the Eggwatcher, the Golem, Chatterfang and four tokens
		b.open()
		effectstest.B06AddMana(b.me, "G", "G", "G")
		if err := b.g.ActivateCatalogAbility(b.me.ID, id, 0, game.ActivateAbilityParams{}); err != nil {
			b.t.Fatal(err)
		}
		b.answer()
		b.settle()
		effectstest.WantFlipped(b.t, b.g, id, "Shidako, Broodmistress", []string{"G"}, 3)
	}},
	{"Perch Protection", func(b *trbTable) {
		b.open()
		effectstest.MustCastWithGift(b.t, b.g, "Perch Protection", "Instant", "295fe873-ecb5-4d5e-a73c-3af6c478afc5", nil, b.opp.ID)
		b.answer()
		b.settle()
		b.want("Birds that did not phase out", b.tokens("Bird"), 0)
	}},
	{"Pulse of the Tangle", func(b *trbTable) {
		b.bears(b.opp, 4)
		id := b.castAt("Pulse of the Tangle", "Sorcery", "26f034b1-9a96-4371-a28e-be00b02d9d60", nil)
		if b.me.Hand.Contains(id) {
			b.t.Error("returned to hand, though the opponent's four creatures aren't more than mine")
		}
	}},
	{"Rolling Hamsphere", func(b *trbTable) {
		ship := effectstest.B12Push(b.g, b.me.ID, "Rolling Hamsphere", "Artifact Creature — Vehicle", "a6c3aa17-8338-4daa-889e-d36dc715e546", 4, 4)
		b.open()
		effectstest.DeclareAttack(b.t, b.g, b.opp.ID, ship)
		effectstest.AnswerTriggerTargets2(b.t, b.g, b.me.ID, b.opp.ID)
		life := b.opp.Life
		b.answer()
		b.settle()
		b.want("damage for six Hamsters", life-b.opp.Life, 6)
	}},
	{"Rotwidow Pack", func(b *trbTable) {
		pack := effectstest.B12Push(b.g, b.me.ID, "Rotwidow Pack", "Creature — Spider", "27b5d9d8-cc19-46be-9862-405cf7ef5408", 2, 4)
		dead := effectstest.PushGraveyardCardTyped(b.me, "Dead Bear", "Creature — Bear")
		b.open()
		effectstest.FloatMana(b.t, b.g, b.me, "{C}{C}{C}{B}{G}")
		if err := b.g.ActivateCatalogAbility(b.me.ID, pack, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{dead}}); err != nil {
			b.t.Fatal(err)
		}
		life := b.opp.Life
		b.answer()
		b.settle()
		b.want("life lost to three Spiders", life-b.opp.Life, 3)
	}},
	{"Song of Totentanz", func(b *trbTable) {
		b.open()
		effectstest.CastXSpell(b.t, b.g, "Song of Totentanz", "Sorcery", "5f4d0c87-7d59-41d5-9910-86765a0c144b", "{X}{R}", 2, nil)
		b.answer()
		b.settle()
		b.allBoosted("Rat", 4, 1)
	}},
	{"The Crystal's Chosen", func(b *trbTable) {
		b.castAt("The Crystal's Chosen", "Sorcery", "df4ef2f8-2591-4be3-b905-4f9ff9c538ea", nil)
		b.allCountered("Hero", 8)
	}},
	{"The Ice Dancer", func(b *trbTable) {
		dancer := effectstest.B12Push(b.g, b.me.ID, "The Ice Dancer", "Legendary Creature — Human Athlete", "f713356f-2b5e-47e7-8488-a79cd7c9e505", 1, 1)
		effectstest.SeedCheapLibrary(b.g, b.me, 6)
		b.open()
		hand, life, theirs := b.me.Hand.Size(), b.me.Life, b.opp.Life
		effectstest.DealCombatDamageToPlayer(b.g, dancer, b.opp.ID, 1)
		b.g.RunStateChecksForTest()
		b.answer()
		b.settle()
		b.want("cards drawn for two Golds", b.me.Hand.Size()-hand, 2)
		b.want("life gained", b.me.Life-life, 2)
		b.want("damage to the opponent", theirs-b.opp.Life, 2)
	}},
	{"The Misty Mountains Cold", func(b *trbTable) {
		effectstest.HobB10Treasures(b.g, b.me.ID, 2)
		b.open()
		saga := effectstest.CastCatalogSpell(b.t, b.g, "The Misty Mountains Cold", "Enchantment — Saga", "c50282bd-4b57-4c7b-9598-ea67ba49248b", nil)
		b.answer()
		if b.g.Battlefield.Contains(saga) {
			b.t.Fatal("the Saga was not sacrificed with four Treasures")
		}
		b.answer() // the Dragon asks again
		b.settle()
		b.want("Dragons", b.tokens("Dragon"), 2)
	}},
	{"United Front", func(b *trbTable) {
		b.open()
		effectstest.CastXSpell(b.t, b.g, "United Front", "Sorcery", "c23f260b-b7d3-4c25-a08a-dabdb99e1791", "{X}{W}{W}", 2, nil)
		b.answer()
		b.settle()
		b.allCountered("Ally", 4)
	}},
	{"Will of the Mardu", func(b *trbTable) {
		effectstest.B21Commander(b.g, b.me.ID, "My Commander", "Legendary Creature — Human", 2, 2)
		wall := effectstest.B12Creature(b.g, b.opp.ID, "Wall", "Creature — Wall", 0, 30)
		b.open()
		effectstest.CastModal(b.t, b.g, "Will of the Mardu", "Instant", effectstest.B21WillOfTheMarduOracle, []int{0, 1},
			[]game.TargetRef{{Kind: game.TargetPlayer, ID: b.opp.ID, Mode: 0}, {Kind: game.TargetCard, ID: wall, Mode: 1}})
		b.answer()
		b.settle()
		b.want("Warriors", b.tokens("Warrior"), 2)
		b.want("damage for my creatures", effectstest.DamageMarkedOn(b.g, wall), b.creatures(b.me))
	}},
	{"Borg Incursion", func(b *trbTable) {
		b.open()
		effectstest.CastCatalogSpell(b.t, b.g, "Borg Incursion", "Sorcery", "f00dfc16-c253-4483-94fb-3c2beabd5820", nil)
		effectstest.PassPriorityUntilChoice(b.t, b.g)
		if effectstest.PendingOfKind(b.g, game.PendingChoiceColor) != nil {
			b.t.Error("the color was asked before the Borg were made")
		}
		b.answerOpen()
		effectstest.AnswerColor(b.t, b.g, b.me.ID, "R")
		b.settle()
		b.want("Borg", b.tokens("Borg"), 4)
		for _, id := range b.named("Borg") {
			if !effectstest.EffectiveAbilitiesContain(b.t, b.g, id, game.ProtectionFromColor("R")) {
				b.t.Error("a Borg has no protection from red")
			}
		}
	}},
	{"No Witnesses", func(b *trbTable) {
		b.bears(b.me, 2)
		b.open()
		alive := b.creatures(b.me)
		effectstest.CastCatalogSpell(b.t, b.g, "No Witnesses", "Sorcery", effectstest.MkmMP2NoWitnessesOracle, nil)
		effectstest.PassPriorityUntilChoice(b.t, b.g)
		b.want("creatures alive while the Clues are asked about", b.creatures(b.me), alive)
		b.answerOpen()
		b.settle()
		b.want("Clues", b.tokens("Clue"), 2)
		b.want("creatures left, the Squirrels included", b.creatures(b.me)+b.creatures(b.opp), 0)
	}},
	{"Beza, the Bounding Spring", func(b *trbTable) {
		// Four creatures against the Golem, Chatterfang and Beza: the Fish
		// clause no longer holds once the Treasure brought its Squirrels.
		b.bears(b.opp, 4)
		effectstest.SeedLandOnBattlefield(b.g, b.opp.ID, "Forest", "Basic Land — Forest")
		b.castAt("Beza, the Bounding Spring", "Legendary Creature — Elemental Elk", effectstest.B39BezaOracle, nil)
		b.want("Treasures", b.tokens("Treasure"), 2)
		b.want("Fish", b.tokens("Fish"), 0)
	}},
}

func TestReadbackStepsWaitForTheOrder(t *testing.T) {
	parallelUnlessRace(t)
	for _, row := range trbStepRows {
		for _, saved := range []bool{false, true} {
			name := row.name
			if saved {
				name += ", saved"
			}
			t.Run(name, func(t *testing.T) {
				b := &trbTable{t: t, door: "order", saved: saved}
				b.use(effectstest.NewCatalogGame(t))
				effectstest.AdvanceToMain(t, b.g)
				b.golem = effectstest.PlainGolem(b.g, b.me.ID)
				row.run(b)
			})
		}
	}
}

// Kharis's check is made with the new Humans counted: a 7 and six creatures is
// 13, where the four that were there before give 9.
func TestReadbackKharisCountsTheNewHumans(t *testing.T) {
	id := uuid.New()
	b := &trbTable{t: t, door: "order"}
	b.use(effectstest.D5681Table(t, id, 7))
	b.open()
	effectstest.D5681Spell(b.g, b.me, id, "Kharis & the Beholder", "Legendary Creature — Dragon Eye Wizard", "", "329f84dd-889c-4d03-a0bb-d96712ebcad8")
	if err := b.g.CastSpell(b.me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	b.answer()
	b.settle()
	b.want("Humans", b.tokens("Human"), 2)
	for _, human := range b.named("Human") {
		b.want("counters", effectstest.PlusOnes(b.g, human), 1)
	}
}

// The Golden City of Orazca: the draw waits for the Treasure. (What the draw
// asks, the city's blessing, is settled between resolutions, so the Treasure
// itself can't bring it in time.)
func TestReadbackGoldenCityDrawsAfterItsTreasure(t *testing.T) {
	for _, saved := range []bool{false, true} {
		b := &trbTable{t: t, door: "order", saved: saved}
		g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{Oracle: "3c200cc0-02b1-4a32-a910-5cd3c4d716b7", Name: "The Golden City of Orazca", TypeLine: "Plane — Ixalan"})
		b.use(g)
		effectstest.AdvanceToMain(t, b.g)
		bear := b.bears(b.me, 1)[0]
		effectstest.GrantBlessing(b.g, b.me)
		b.open()
		hand := b.me.Hand.Size()
		effectstest.DealCombatDamageToPlayer(b.g, bear, b.opp.ID, 2)
		b.g.RunStateChecksForTest()
		effectstest.PassPriorityUntilChoice(t, b.g)
		b.want("cards drawn before the Treasure is made", b.me.Hand.Size()-hand, 0)
		b.answerOpen()
		b.settle()
		b.want("Treasures", b.tokens("Treasure"), 2)
		b.want("cards drawn", b.me.Hand.Size()-hand, 1)
	}
}

// In the order's way in nothing changes for Grizzlegom, whose clauses count
// lands. Esix can make the Soldiers copies of a land creature.
func TestReadbackGrizzlegomCountsASoldierThatIsAForest(t *testing.T) {
	b := &trbTable{t: t, door: "esix"}
	b.use(effectstest.NewCatalogGame(t))
	effectstest.AdvanceToMain(t, b.g)
	griz := effectstest.B12Push(b.g, b.me.ID, "Grizzlegom, Hurloon Hero", "Legendary Creature — Minotaur Warrior", "3f5db55a-8bae-4e97-86bd-f2a2dacf07a4", 4, 4)
	effectstest.SeedLandOnBattlefield(b.g, b.me.ID, "Plains", "Basic Land — Plains")
	b.golem = effectstest.B12Creature(b.g, b.me.ID, "Arbor", "Land Creature — Forest Dryad", 1, 1)
	b.open()
	life := b.me.Life
	effectstest.DeclareAttack(t, b.g, b.opp.ID, griz)
	b.answer()
	b.settle()
	b.want("life for the Arbor and its copy", b.me.Life-life, 2)
}

// Éowyn's draw with nothing to ask: the two Knights make six Humans.
func TestEowynShieldmaidenDrawsWhenHerKnightsMakeSixHumans(t *testing.T) {
	for _, others := range []int{3, 2} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[0]
		effectstest.B43Catalog(g, me.ID, "Éowyn, Shieldmaiden", "Legendary Creature — Human Knight", effectstest.B43EowynOracle, 5, 4)
		for i := 1; i < others; i++ {
			effectstest.B12Creature(g, me.ID, "Old Human", "Creature — Human", 1, 1)
		}
		effectstest.CastCatalogSpell(t, g, "Human Soldier", "Creature — Human Soldier", "", nil)
		effectstest.PassPriorityAroundTable(t, g)
		hand := me.Hand.Size()
		effectstest.AdvanceToStepOf(t, g, 0, game.StepBeginCombat)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.B43TokensNamed(g, me.ID, "Human Knight"); n != 2 {
			t.Fatalf("%d Knights, want 2", n)
		}
		if got, want := me.Hand.Size()-hand, others-2; got != want {
			t.Errorf("%d Humans: drew %d, want %d", others+3, got, want)
		}
	}
}

// The cards that say something about the token they made, through the shared
// tails: gone at the next end step, hasty, or bigger.
func TestReadbackSharedTailsReachEveryToken(t *testing.T) {
	gone := func(printed int) func(b *trbTable) {
		return func(b *trbTable) { b.goneAfterEndStep(b.made(printed)) }
	}
	hasty := func(b *trbTable) {
		for _, id := range b.made(1) {
			if !effectstest.HasEffectiveKeyword(b.t, b.g, id, "haste") {
				b.t.Error("a token has no haste")
			}
		}
	}
	activate := func(name, typeLine, oracle, mana string, index int, counters map[string]int) func(b *trbTable) {
		return func(b *trbTable) {
			id := effectstest.B12Push(b.g, b.me.ID, name, typeLine, oracle, 1, 1)
			b.g.WithWriteLock(func() {
				for kind, n := range counters {
					if err := b.g.AddCounterForEffect(id, kind, n); err != nil {
						b.t.Fatal(err)
					}
				}
			})
			b.open()
			effectstest.FloatMana(b.t, b.g, b.me, mana)
			if err := b.g.ActivateCatalogAbility(b.me.ID, id, index, game.ActivateAbilityParams{}); err != nil {
				b.t.Fatal(err)
			}
			b.answer()
			b.settle()
		}
	}
	spell := func(name, typeLine, oracle string) func(b *trbTable) {
		return func(b *trbTable) {
			b.open()
			b.cast(name, typeLine, oracle)
		}
	}
	for _, row := range []struct {
		name  string
		do    func(b *trbTable)
		check func(b *trbTable)
	}{
		{"Thatcher Revolt", spell("Thatcher Revolt", "Sorcery", "83cdff93-531d-4148-bff7-5312b3b53bf0"), gone(3)},
		{"Thunderheads", spell("Thunderheads", "Instant", "9c5bc3a7-42fe-4f8f-b799-ece7dd98ea4d"), gone(1)},
		{"Rakdos Guildmage", activate("Rakdos Guildmage", "Creature — Zombie Shaman", "650949ca-609b-46c5-bc6b-6f782cdcb6d2", "{C}{C}{C}{R}", 1, nil), gone(1)},
		{"Zektar Shrine Expedition", activate("Zektar Shrine Expedition", "Enchantment", "45bd5e97-f34e-47bc-ad21-da42d3444431", "", 0, map[string]int{"quest": 3}), gone(1)},
		{"Purphoros's Intervention", func(b *trbTable) {
			b.open()
			id := uuid.New()
			b.me.Hand.PushTop(game.Card{InstanceID: id, Name: "Purphoros's Intervention", TypeLine: "Sorcery", ManaCost: "{X}{R}",
				OracleID: "e190f086-ebee-447f-907f-7b37ec8824ac", Owner: b.me.ID, Controller: b.me.ID})
			if err := b.g.CastSpell(b.me.ID, id, game.CastSpellParams{XValue: 3, Modes: []int{0}}); err != nil {
				b.t.Fatal(err)
			}
			b.answer()
			b.settle()
		}, gone(1)},
		{"Urabrask's Forge", func(b *trbTable) {
			effectstest.PushPermanentForTest(b.g, b.me.ID, "Urabrask's Forge", "7c4b2203-a937-4d91-8e39-2283fe686b45", "Artifact")
			b.open()
			effectstest.AdvanceToStepOf(b.t, b.g, 0, game.StepBeginCombat)
			b.answer()
			b.settle()
		}, gone(1)},
		{"Rootwire Amalgam", activate("Rootwire Amalgam", "Artifact Creature — Golem", "7644148f-3b26-447d-9f52-28c94c111b69", "{C}{C}{C}{G}{G}", 0, nil), hasty},
		{"Stingerquill Charm", func(b *trbTable) {
			b.open()
			effectstest.CastModal(b.t, b.g, "Stingerquill Charm", "Instant", "987aadac-d6a6-4e50-9468-9e8e53cc5529", []int{2}, nil)
			b.answer()
			b.settle()
		}, hasty},
		{"Recon Craft Theta", spell("Recon Craft Theta", "Artifact — Vehicle", "8fba247e-9849-4a06-84ff-242894b0503a"), func(b *trbTable) {
			for _, id := range b.made(1) {
				b.want("+1/+1 counters", effectstest.PlusOnes(b.g, id), 1)
			}
		}},
	} {
		t.Run(row.name, func(t *testing.T) {
			trbDoors(t, func(b *trbTable) {
				b.t.Helper()
				row.do(b)
				row.check(b)
			})
		})
	}
}
