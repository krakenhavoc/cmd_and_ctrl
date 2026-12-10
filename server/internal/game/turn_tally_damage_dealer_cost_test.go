package game

import "testing"

// S9-15 (#6479): a damage record keeps the dealer's controller and mana cost
// as it dealt the damage, and the reader lists each creature once that dealt
// combat damage to a player while you controlled it, not damage to a
// permanent, noncombat damage, or another player's creature.
func TestDamageDealersKeepControllerAndManaCost(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, opp, third := g.Seats[0].ID, g.Seats[1].ID, g.Seats[2].ID
	ogre := pushPermanent(g, Card{Name: "Ogre", TypeLine: "Creature — Ogre", ManaCost: "{2}{R}", Power: 2, Toughness: 2, Owner: me, Controller: me})
	elf := pushPermanent(g, Card{Name: "Elf", TypeLine: "Creature — Elf", ManaCost: "{G}", Power: 1, Toughness: 1, Owner: me, Controller: me})
	theirs := pushPermanent(g, Card{Name: "Theirs", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: opp, Controller: opp})
	wall := pushPermanent(g, Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4, Owner: third, Controller: third})
	emit(g, Event{Kind: EventDealDamage, Actor: me, Source: ogre, Target: opp, Amount: 2, Combat: true})
	emit(g, Event{Kind: EventDealDamage, Actor: me, Source: ogre, Target: third, Amount: 2, Combat: true})
	emit(g, Event{Kind: EventDealDamage, Actor: me, Source: elf, Target: opp, Amount: 1})
	emit(g, Event{Kind: EventDealDamage, Actor: me, Source: elf, Target: wall, Amount: 1, Combat: true})
	emit(g, Event{Kind: EventDealDamage, Actor: opp, Source: theirs, Target: me, Amount: 2, Combat: true})

	g.WithWriteLock(func() {
		got := g.CombatDamageToPlayersByCreaturesYouControlledForEffect(me)
		if len(got) != 1 || got[0].Source != ogre || got[0].ManaCost != "{2}{R}" || got[0].Controller != me {
			t.Fatalf("records %+v, want the Ogre once with {2}{R}", got)
		}
		if got := g.CombatDamageToPlayersByCreaturesYouControlledForEffect(opp); len(got) != 1 || got[0].Source != theirs || got[0].ManaCost != "{1}{G}" {
			t.Fatalf("their records %+v", got)
		}
	})
	_, restored := roundTrip(t, g)
	restored.WithWriteLock(func() {
		if got := restored.CombatDamageToPlayersByCreaturesYouControlledForEffect(me); len(got) != 1 || got[0].ManaCost != "{2}{R}" {
			t.Fatalf("after a round trip: %+v", got)
		}
	})
}
