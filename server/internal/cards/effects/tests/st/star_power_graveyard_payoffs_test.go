package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// More cards that use the power or toughness of a creature card they exile,
// return or reveal (CR 208.2a): with Serra Avatar at 40 life each reads 40.

// starTable is my turn's main phase at 40 life with Serra Avatar, a 40/40, in
// my graveyard.
func starTable(t *testing.T) (g *game.Game, me, opp *game.Player, avatar uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.E7Main(t, g)
	me.Life, opp.Life = 40, 100
	c := serraAvatarCard(me.ID)
	me.Graveyard.PushTop(c)
	return g, me, opp, c.InstanceID
}

func starSlots(ids ...uuid.UUID) []game.TargetRef {
	out := make([]game.TargetRef, len(ids))
	for i, id := range ids {
		out[i] = game.TargetRef{Kind: game.TargetCard, ID: id, Slot: i}
	}
	return out
}

func starNamed(g *game.Game, name string) (ids []uuid.UUID) {
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			ids = append(ids, c.InstanceID)
		}
	}
	return ids
}

// starFill puts n cards that aren't creatures on top of a library.
func starFill(p *game.Player, n int) {
	for range n {
		p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
	}
}

func wantStar(t *testing.T, what string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %d, want %d", what, got, want)
	}
}

func TestSpellsThatExileACardReadAStarSize(t *testing.T) {
	t.Run("Ritual of the Returned", func(t *testing.T) {
		g, _, _, avatar := starTable(t)
		effectstest.CastCatalogSpell(t, g, "Ritual of the Returned", "Instant", "c74e7441-7563-4954-a1d3-3c0463294455", effectstest.CardTarget(avatar))
		effectstest.PassPriorityAroundTable(t, g)
		z := starNamed(g, "Zombie")
		if len(z) != 1 {
			t.Fatalf("%d Zombies, want 1", len(z))
		}
		starPT(t, g, z[0], "the Zombie", 40, 40)
	})
	t.Run("Morbid Bloom", func(t *testing.T) {
		g, _, _, avatar := starTable(t)
		effectstest.CastCatalogSpell(t, g, "Morbid Bloom", "Sorcery", "aacec73f-9c60-4c3f-b323-6261eab342af", effectstest.CardTarget(avatar))
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "Saprolings", len(starNamed(g, "Saproling")), 40)
	})
	t.Run("Corpse Lunge", func(t *testing.T) {
		g, _, opp, avatar := starTable(t)
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 1, 50)
		effectstest.PaCast(t, g, "Corpse Lunge", "Instant", "{2}{B}", "1392cfbc-ea8a-4eb3-8680-ddd12a3bbb6d",
			game.CastSpellParams{Targets: effectstest.CardTarget(victim), ExileIDs: []uuid.UUID{avatar}})
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "damage", effectstest.DamageOn(t, g, victim), 40)
	})
	t.Run("Corpse Explosion", func(t *testing.T) {
		g, _, opp, avatar := starTable(t)
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 1, 50)
		effectstest.PaCast(t, g, "Corpse Explosion", "Sorcery", "{1}{B}{R}", "ab715312-0103-4681-b559-520026abd350",
			game.CastSpellParams{ExileIDs: []uuid.UUID{avatar}})
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "damage", effectstest.DamageOn(t, g, victim), 40)
	})
	t.Run("Flesh", func(t *testing.T) {
		g, me, _, avatar := starTable(t)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		card := game.Card{
			InstanceID: uuid.New(), OracleID: "0741151a-fec0-4ed3-9295-0d0f56d24165", Layout: game.LayoutSplit, Owner: me.ID, Controller: me.ID,
			Faces: []game.Face{
				{Name: "Flesh", TypeLine: "Sorcery", ManaCost: "{3}{B}{G}"},
				{Name: "Blood", TypeLine: "Sorcery", ManaCost: "{R}{G}"},
			},
		}
		card.SettleImported()
		me.Hand.PushTop(card)
		if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Targets: starSlots(avatar, bear)}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "+1/+1 counters", effectstest.CounterCount(g, bear, game.CounterPlusOne), 40)
	})
	t.Run("Szat's Will", func(t *testing.T) {
		g, _, opp, _ := starTable(t)
		opp.Life = 40
		opp.Graveyard.PushTop(serraAvatarCard(opp.ID))
		effectstest.PaCast(t, g, "Szat's Will", "Instant", "{4}{B}", "f0d8bde1-76db-4bd2-ae90-3e3a3418de0b", game.CastSpellParams{Modes: []int{1}})
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "Thrulls", len(starNamed(g, "Thrull")), 40)
	})
}

func TestSpellsThatReturnOrRevealACardReadAStarSize(t *testing.T) {
	t.Run("Lie in Wait", func(t *testing.T) {
		g, _, opp, avatar := starTable(t)
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 1, 50)
		effectstest.CastCatalogSpell(t, g, "Lie in Wait", "Sorcery", "4dc0831a-0eb1-4f7d-9591-6e670e180116", starSlots(avatar, victim))
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "damage", effectstest.DamageOn(t, g, victim), 40)
	})
	t.Run("Desperate Plea", func(t *testing.T) {
		g, me, _, avatar := starTable(t)
		effectstest.PaCast(t, g, "Desperate Plea", "Sorcery", "{1}{B}", effectstest.DesperatePleaOracle, game.CastSpellParams{
			Modes: []int{0}, Targets: effectstest.CardTarget(avatar),
			SacrificeIDs: []uuid.UUID{effectstest.SoCreature(g, me.ID, "Beast", 3, 3)},
		})
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(avatar) {
			t.Error("a 3-power sacrifice returned Serra Avatar, a 40/40")
		}
	})
	t.Run("Nissa's Revelation", func(t *testing.T) {
		g, me, _, _ := starTable(t)
		starFill(me, 10)
		me.Life = 7
		me.Library.PushTop(serraAvatarCard(me.ID))
		hand := me.Hand.Size()
		effectstest.CastCatalogSpell(t, g, "Nissa's Revelation", "Sorcery", "ba9cd7bc-846f-4b5c-a1dc-9763a60dafc9", nil)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerScryKeepAll(t, g, me.ID)
		wantStar(t, "cards drawn", me.Hand.Size()-hand, 7)
		wantStar(t, "life", me.Life, 14)
	})
}

func TestPermanentsReadAStarSizeInAGraveyard(t *testing.T) {
	activate := func(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, p game.ActivateAbilityParams) {
		t.Helper()
		if err := g.ActivateCatalogAbility(me.ID, id, 0, p); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Run("Soul Separator", func(t *testing.T) {
		g, me, _, avatar := starTable(t)
		it := effectstest.PushCatalogPermanent(g, me.ID, "Soul Separator", "Artifact", "f1da52a4-08a0-4427-a461-a1dc6627b98e", false)
		activate(t, g, me, it, game.ActivateAbilityParams{Targets: effectstest.CardTarget(avatar)})
		z := starNamed(g, "Zombie")
		if len(z) != 1 {
			t.Fatalf("%d Zombies, want 1", len(z))
		}
		starPT(t, g, z[0], "the Zombie", 40, 40)
	})
	t.Run("Dread Defiler", func(t *testing.T) {
		g, me, opp, avatar := starTable(t)
		it := effectstest.B12Push(g, me.ID, "Dread Defiler", "Creature — Eldrazi", "ebdd0027-3340-459e-a598-dd416e76744f", 6, 8)
		activate(t, g, me, it, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID), ExileIDs: []uuid.UUID{avatar}})
		wantStar(t, "the opponent's life", opp.Life, 60)
	})
	t.Run("Selfless Exorcist", func(t *testing.T) {
		g, me, _, avatar := starTable(t)
		it := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Selfless Exorcist", TypeLine: "Creature — Human Cleric",
			OracleID: "78e875b1-e621-4bf0-ad81-24ed9e2b43f8", Power: 3, Toughness: 50, Owner: me.ID, Controller: me.ID})
		activate(t, g, me, it, game.ActivateAbilityParams{Targets: effectstest.CardTarget(avatar)})
		wantStar(t, "damage on the Exorcist", effectstest.DamageOn(t, g, it), 40)
	})
	t.Run("Venom, Deadly Devourer", func(t *testing.T) {
		g, me, _, avatar := starTable(t)
		it := effectstest.B12Push(g, me.ID, "Venom, Deadly Devourer", "Legendary Creature — Symbiote Villain", "f064fc04-28fb-423f-a4f3-bb567c71168f", 4, 4)
		activate(t, g, me, it, game.ActivateAbilityParams{Targets: effectstest.CardTarget(avatar)})
		effectstest.AnswerPickTargetIfOpen(t, g, it)
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "+1/+1 counters", effectstest.CounterCount(g, it, game.CounterPlusOne), 40)
	})
	t.Run("Stitcher Geralf", func(t *testing.T) {
		g, me, _, _ := starTable(t)
		it := effectstest.B12Push(g, me.ID, "Stitcher Geralf", "Legendary Creature — Human Wizard", "da394a25-79c9-4b75-9ce6-741f64ae6913", 3, 4)
		for _, p := range g.Seats {
			starFill(p, 3)
		}
		milled := serraAvatarCard(me.ID)
		me.Library.PushTop(milled)
		activate(t, g, me, it, game.ActivateAbilityParams{})
		effectstest.AnswerChooseCards(t, g, me.ID, milled.InstanceID)
		effectstest.PassPriorityAroundTable(t, g)
		z := starNamed(g, "Zombie")
		if len(z) != 1 {
			t.Fatalf("%d Zombies, want 1", len(z))
		}
		starPT(t, g, z[0], "the Zombie", 40, 40)
	})
}

func TestTriggersReadAStarSizeInAGraveyardOrLibrary(t *testing.T) {
	t.Run("Rotfeaster Maggot", func(t *testing.T) {
		g, me, _, avatar := starTable(t)
		effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Rotfeaster Maggot", TypeLine: "Creature — Insect", OracleID: "67d0df0f-37d1-46da-b1c3-4fc9d1e3cc05", Power: 3, Toughness: 5})
		effectstest.AnswerPickTargetIfOpen(t, g, avatar)
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "life", me.Life, 80)
	})
	t.Run("Lobelia Sackville-Baggins", func(t *testing.T) {
		g, me, opp, _ := starTable(t)
		opp.Life = 40
		victim := effectstest.PushBattlefieldCardWithTimestamp(g, serraAvatarCard(opp.ID))
		// Serra Avatar's own trigger would shuffle it away; keep it there.
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(victim); err != nil {
				t.Fatal(err)
			}
			g.PendingTriggers = nil
		})
		effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Lobelia Sackville-Baggins", TypeLine: "Legendary Creature — Halfling Citizen", OracleID: "19f5a25a-97fc-41e6-bb26-7c35f4b4e37c", Power: 2, Toughness: 3})
		effectstest.AnswerPickTargetIfOpen(t, g, victim)
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "Treasures", len(starNamed(g, "Treasure")), 40)
	})
	t.Run("Moorland Rescuer", func(t *testing.T) {
		g, me, _, avatar := starTable(t)
		small := effectstest.PushCatalogGraveyardCard(me, "Small", "Creature — Bear", "", 2, 2)
		it := effectstest.B12Push(g, me.ID, "Moorland Rescuer", "Creature — Human Knight", "f687a746-4807-41d5-848d-4053ddef6a76", 4, 4)
		effectstest.DestroyNow(t, g, it)
		effectstest.PassPriorityAroundTable(t, g)
		pick := effectstest.PendingChooseCards(t, g, me.ID)
		if effectstest.HasID(pick.ChooseCards, avatar) || !effectstest.HasID(pick.ChooseCards, small) {
			t.Errorf("offered %v, want the 2-power card and not the 40/40 Avatar", pick.ChooseCards)
		}
	})
	t.Run("Kraven's Last Hunt", func(t *testing.T) {
		g, me, opp, _ := starTable(t)
		starFill(me, 5)
		victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 1, 50)
		effectstest.CastCatalogSpell(t, g, "Kraven's Last Hunt", "Enchantment — Saga", "e74efcf2-d77f-4fb5-9027-77e462ec829e", nil)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPickTargetIfOpen(t, g, victim)
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "damage", effectstest.DamageOn(t, g, victim), 40)
	})
	t.Run("Golbez, Crystal Collector", func(t *testing.T) {
		g, me, opp, avatar := starTable(t)
		effectstest.B12Push(g, me.ID, "Golbez, Crystal Collector", "Legendary Creature — Human Wizard", "533d5bf9-0912-451f-a3f4-3842b0a75b1d", 1, 4)
		for range 8 {
			effectstest.B12Push(g, me.ID, "Relic", "Artifact", "", 0, 0)
		}
		effectstest.AdvanceToEndStepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPickTargetIfOpen(t, g, avatar)
		effectstest.PassPriorityAroundTable(t, g)
		wantStar(t, "the opponent's life", opp.Life, 60)
	})
	t.Run("Mayael the Anima Avatar", func(t *testing.T) {
		g, me, _, _ := starTable(t)
		effectstest.GiveVanguard(t, g, me, "9d16007e-c119-43f9-bdb8-4ea3adf7b135", 1, 5)
		me.Life = 40
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		top := serraAvatarCard(me.ID)
		me.Library.PushTop(top)
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if !me.Hand.Contains(top.InstanceID) {
			t.Error("Serra Avatar, a 40/40, was not put into the hand")
		}
	})
}
