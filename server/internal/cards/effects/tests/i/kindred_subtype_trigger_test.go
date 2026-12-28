package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "A Dragon you control" is a permanent of that subtype, creature or not
// (CR 109.2). A noncreature Kindred permanent has creature types, so it
// counts; a permanent of another type does not.
func TestASubtypeAloneIncludesANoncreatureKindredPermanent(t *testing.T) {
	cases := []struct{ name, typeLine, oracle, subtype string }{
		{"Dragon Tempest", "Enchantment", "b9bacb46-fd1d-459b-81c2-d7d08fe73848", "Dragon"},
		{"Aether Charge", "Enchantment", "15e83068-6253-4c65-8679-7295f3dc2075", "Beast"},
		{"Ayula, Queen Among Bears", "Legendary Creature — Bear", "a79d2fc8-467f-464d-9e73-2dae4b059628", "Bear"},
		{"Be'lakor, the Dark Master", "Legendary Creature — Demon Noble", "3690ca72-c925-42ab-acc2-7cc1fda05789", "Demon"},
		{"Black Panther, Vanguard", "Legendary Creature — Human Hero", "b0bf1964-c543-4c53-9f09-0dd7c608d5c5", "Hero"},
		{"Captain America, Team Leader", "Legendary Creature — Human Hero", "916cf34a-fd2c-47fe-bebb-f7b52b3dabed", "Hero"},
		{"Cleric of Life's Bond", "Creature — Vampire Cleric", "d7721c5e-b3c5-45c8-b757-935603dfe44b", "Cleric"},
		{"Doom Reigns Supreme", "Enchantment", "f398a742-22c1-4da9-9d49-fdce2eb93d01", "Villain"},
		{"Elvish Vanguard", "Creature — Elf Warrior", "4163aa30-7e3d-424f-b003-f4a300f0071e", "Elf"},
		{"Inventor's Goggles", "Artifact — Equipment", "ee32ab1a-1120-4c34-a538-7bde9eff5a6e", "Artificer"},
		{"Kavu Monarch", "Creature — Kavu", "98cc734d-16d5-4c3c-98ca-a45efad27127", "Kavu"},
		{"Sarkhan, Soul Aflame", "Legendary Creature — Human Shaman", "bbcae463-ba05-4cfe-9c25-13f2e64698c7", "Dragon"},
		{"Scourge of Valkas", "Creature — Dragon", "0a147009-a57c-4ac1-ab81-d8bd8b737631", "Dragon"},
		{"Merchant Raiders", "Creature — Human Pirate", "8b388331-eaa7-41aa-99de-4451e51cb221", "Pirate"},
		{"Gemcutter Buccaneer", "Creature — Goblin Pirate", "68e45c07-96c5-4f87-a816-d9fa4f119740", "Pirate"},
		{"Coercive Recruiter", "Creature — Human Pirate", "ad33530c-a8df-4c1c-a863-501e583290b6", "Pirate"},
		{"Miirym, Sentinel Wyrm", "Legendary Creature — Dragon Spirit", "880fcf86-e6a9-482c-b91d-750f293127b2", "Dragon"},
		{"Lathliss, Dragon Queen", "Legendary Creature — Dragon", "15fef45d-f1a9-49b2-abaa-fe77bb9d1afd", "Dragon"},
		{"Knightfisher", "Creature — Bird", "cb2d222c-df42-41a7-a517-0a41e47a4280", "Bird"},
		{"Inalla, Archmage Ritualist", "Legendary Creature — Human Wizard", "21bdba6e-3f9d-4ead-8212-0cbb0ce7f8cc", "Wizard"},
		{"Arahbo, the First Fang", "Legendary Creature — Cat Avatar", "dfec65a0-6fb6-463d-aa62-e84a427db217", "Cat"},
		{"Wolverine Riders", "Creature — Elf Warrior", "09070db6-01f6-4a8a-b167-a7825e6959f4", "Elf"},
		{"Bishop of Wings", "Creature — Human Cleric", "af4684cf-f109-44be-adfb-7c551a36635e", "Angel"},
		{"Seraph Sanctuary", "Land", "0b504dc6-61cc-4a72-907c-145fa4c72466", "Angel"},
		{"Totem Speaker", "Creature — Elf Druid", "61aa0e56-e8d9-4223-895f-e54cdc5a3f0f", "Beast"},
		{"Wirewood Hivemaster", "Creature — Elf", "20339b68-b617-45a6-b569-cc6231641e88", "Elf"},
		{"Efteekay, Flame of the Kav", "Legendary Creature — Kavu", "04e26fd7-e236-40c3-af05-7749c664ab56", "Kavu"},
		{"Elvish Warmaster", "Creature — Elf Warrior", "bda83ef4-e345-495d-878c-4da171f997ba", "Elf"},
		{"General Kudro of Drannith", "Legendary Creature — Human Soldier", "a5a024a5-16a8-4083-9157-5905c5e96d76", "Human"},
		{"Goblin Assassin", "Creature — Goblin Assassin", "faf9bb36-e537-42a8-b9ee-bf2c50b0e5bd", "Goblin"},
		{"Sethron, Hurloon General", "Legendary Creature — Minotaur Warrior", "561c1ce9-41e7-474a-9476-bb9a7d24f0d5", "Minotaur"},
		{"Thoughtweft Lieutenant", "Creature — Kithkin Soldier", "50dd9e17-6dae-4ff6-8a38-50088c71283f", "Kithkin"},
	}
	for _, tc := range cases {
		for _, typeLine := range []string{"Creature — " + tc.subtype, "Kindred Enchantment — " + tc.subtype, "Kindred Enchantment — Lammasu"} {
			t.Run(tc.name+"/"+typeLine, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me, opp := g.Seats[0], g.Seats[1]
				effectstest.PushCatalogPermanent(g, opp.ID, "Target", "Creature — Ox", "", false)
				opp.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Target card", TypeLine: "Creature — Ox", Owner: opp.ID, Controller: opp.ID})
				src := effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, tc.oracle, false)
				before := triggersSeenFrom(g, src)
				enterKindred(t, g, me, "Entrant", typeLine)
				got := triggersSeenFrom(g, src) > before
				if want := typeLine != "Kindred Enchantment — Lammasu"; got != want {
					t.Errorf("triggered = %v, want %v", got, want)
				}
			})
		}
	}
}

// Dragon Tempest's X counts every Dragon its controller has.
func TestDragonTempestCountsANoncreatureDragon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Hoard", "Kindred Artifact — Dragon", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Dragon Tempest", "Enchantment", "b9bacb46-fd1d-459b-81c2-d7d08fe73848", false)
	life := opp.Life
	enterKindred(t, g, me, "Egg", "Kindred Enchantment — Dragon")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("life %d → %d, want -2: two Dragons, neither a creature", life, opp.Life)
	}
}

// A count of a subtype counts a noncreature permanent of it too.
func TestACountOfASubtypeIncludesANoncreaturePermanent(t *testing.T) {
	statics := []struct {
		name, typeLine, oracle, subtype string
		alone, beside                   int
	}{
		{"Squirrel Mob", "Creature — Squirrel", "451486df-6160-4ff7-b47c-dd3760417a31", "Squirrel", 1, 2},
		{"Boggart Sprite-Chaser", "Creature — Goblin Warrior", "e52d8e5c-59cf-48bb-80f7-f7996c8a81bc", "Faerie", 1, 2},
		{"Boneclub Berserker", "Creature — Goblin Berserker", "a08f69f9-de48-46d6-8b75-31886159cf45", "Goblin", 1, 3},
		{"Desmond Miles", "Legendary Creature — Human Assassin", "654d84bb-f801-4d03-898c-78952f1c5a73", "Assassin", 1, 2},
		{"Living Lies of Loki", "Creature — Illusion", "cbbf61b0-5dd2-4643-8857-b7a10ec76ec8", "Illusion", 1, 2},
		{"Pride Sovereign", "Creature — Cat", "a131c32d-2b4f-4ee4-aab2-ab05ab010978", "Cat", 1, 2},
		{"Swarm of Rats", "Creature — Rat", effectstest.OracleByName("Swarm of Rats"), "Rat", 1, 2},
	}
	for _, tc := range statics {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		id := effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, tc.oracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Other", "Kindred Enchantment — Lammasu", "", false)
		if got := effectstest.EffectivePower(t, g, id); got != tc.alone {
			t.Errorf("%s has power %d with nothing to count, want %d", tc.name, got, tc.alone)
		}
		effectstest.PushCatalogPermanent(g, me.ID, "Counted", "Kindred Enchantment — "+tc.subtype, "", false)
		if got := effectstest.EffectivePower(t, g, id); got != tc.beside {
			t.Errorf("%s has power %d beside a noncreature %s, want %d", tc.name, got, tc.subtype, tc.beside)
		}
	}

	losses := []struct {
		name, typeLine, oracle, subtype string
		alone, beside                   int
	}{
		{"Kessig Malcontents", "Creature — Human Warrior", "eedaf405-4aa2-426a-af82-b0f92de7b6c3", "Human", 1, 2},
		{"Shaman of the Pack", "Creature — Elf Shaman", "39c7d2cc-4fd1-4f1a-be1a-a6ae56d2356d", "Elf", 1, 2},
		{"Ghitu Journeymage", "Creature — Human Wizard", "5202c00a-5e47-43fe-9ed7-52c276120df3", "Wizard", 0, 2},
	}
	for _, tc := range losses {
		for _, beside := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			want, other := tc.alone, "Kindred Enchantment — Lammasu"
			if beside {
				want, other = tc.beside, "Kindred Enchantment — "+tc.subtype
			}
			effectstest.PushCatalogPermanent(g, me.ID, "Counted", other, "", false)
			life := opp.Life
			id := uuid.New()
			me.Hand.PushTop(game.Card{InstanceID: id, Name: tc.name, TypeLine: tc.typeLine, OracleID: tc.oracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
			if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
				t.Fatalf("enter %s: %v", tc.name, err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
			effectstest.PassPriorityAroundTable(t, g)
			if got := life - opp.Life; got != want {
				t.Errorf("%s beside %q cost the opponent %d life, want %d", tc.name, other, got, want)
			}
		}
	}
}

// A card that prints "creature" beside the subtype means it: a noncreature
// Kindred permanent does nothing for these.
func TestASubtypeCreatureLeavesOutANoncreatureKindredPermanent(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle, subtype string }{
		{"Thornbite Staff", "Kindred Artifact — Shaman Equipment", "dae4815e-9025-4993-ab46-52a3f1a7219e", "Shaman"},
		{"Obsidian Battle-Axe", "Kindred Artifact — Warrior Equipment", "e015ea73-8260-4dd7-9531-7d5cbff9a1e7", "Warrior"},
		{"Veteran's Armaments", "Kindred Artifact — Soldier Equipment", "a671f8ca-1177-4511-9d51-ca4ff12a5104", "Soldier"},
		{"Diviner's Wand", "Kindred Artifact — Wizard Equipment", "c08ce0ec-e3fc-4fc3-a7b0-ce8e8fd079c0", "Wizard"},
		{"Orchard Warden", "Creature — Treefolk Shaman", "8afc6147-80b4-4296-a5aa-ce892cefb1a7", "Treefolk"},
	} {
		for _, typeLine := range []string{"Creature — " + tc.subtype, "Kindred Enchantment — " + tc.subtype} {
			t.Run(tc.name+"/"+typeLine, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				src := effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, tc.oracle, false)
				before := triggersSeenFrom(g, src)
				enterKindred(t, g, me, "Entrant", typeLine)
				got := triggersSeenFrom(g, src) > before
				if want := typeLine == "Creature — "+tc.subtype; got != want {
					t.Errorf("triggered = %v, want %v", got, want)
				}
			})
		}
	}

	// Glimmer Seeker: "if you control a Glimmer creature", draw a card, and
	// otherwise create a Glimmer.
	for _, typeLine := range []string{"Enchantment Creature — Glimmer", "Kindred Enchantment — Glimmer"} {
		t.Run("Glimmer Seeker/"+typeLine, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.PushCatalogPermanent(g, me.ID, "Lamp", typeLine, "", false)
			id := effectstest.PushCatalogPermanent(g, me.ID, "Glimmer Seeker", "Creature — Human Survivor", "cbb5526b-3aa1-43d9-acdb-bd230ce3fe63", false)
			effectstest.DskB1Tap(g, id)
			effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
			effectstest.PassPriorityAroundTable(t, g)
			want := 1
			if typeLine == "Enchantment Creature — Glimmer" {
				want = 0
			}
			if got := effectstest.TokensNamedControlledBy(g, "Glimmer", me.ID); got != want {
				t.Errorf("%d Glimmer tokens, want %d", got, want)
			}
		})
	}
}

func enterKindred(t *testing.T, g *game.Game, p *game.Player, name, typeLine string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("enter %s: %v", name, err)
	}
	return id
}

// triggersSeenFrom counts the source's abilities that are waiting: on the
// stack, about to go there, or asking for a target or a mode first.
func triggersSeenFrom(g *game.Game, src uuid.UUID) int {
	n := 0
	for _, it := range g.StackMeta {
		if it != nil && it.SourceCardID == src {
			n++
		}
	}
	for _, it := range g.PendingTriggers {
		if it != nil && it.SourceCardID == src {
			n++
		}
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Source == src {
			n++
		}
	}
	return n
}
