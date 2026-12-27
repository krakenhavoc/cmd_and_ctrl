package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// "Create a token that's tapped and attacking" names no player, so the
// token's controller chooses what it attacks, not only what the creature
// whose trigger it is attacked (CR 508.4; Anim Pakal's and Satya's rulings
// say so). Each card attacks seat 1 here and sends its token at seat 2.
func TestTokensPutInAttackingAttackWhatTheirControllerChooses(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle, token string
		power                         int
		// helper: another creature makes the attack.
		helper bool
	}{
		{name: "Anim Pakal, Thousandth Moon", typeLine: "Legendary Creature — Human Soldier", oracle: "05551d91-50c6-46d1-86a4-cd3d177d0923", token: "Gnome", power: 1, helper: true},
		{name: "Skyknight Vanguard", typeLine: "Creature — Human Knight", oracle: "9180f77f-c288-4a24-a35d-a16270b3d737", token: "Soldier", power: 2},
		{name: "Pugnacious Pugilist", typeLine: "Creature — Ogre Warrior", oracle: "7c22e6ba-5570-460b-962e-b7c0fbb3f394", token: "Devil", power: 4},
		{name: "Hanweir Garrison", typeLine: "Creature — Human Soldier", oracle: hanweirGarrisonOracle, token: "Human", power: 2},
		{name: "Kessig Cagebreakers", typeLine: "Creature — Human Rogue", oracle: "d7407920-7596-497a-a135-b9343909a0cb", token: "Wolf", power: 3},
		{name: "Battle Cry Goblin", typeLine: "Creature — Goblin", oracle: battleCryGoblinOracle, token: "Goblin", power: 6},
		{name: "Mardu Ascendancy", typeLine: "Enchantment", oracle: marduAscendancyOracle, token: "Goblin", helper: true},
		{name: "Parhelion II", typeLine: "Legendary Artifact Creature — Vehicle", oracle: parhelionOracle, token: "Angel", power: 5},
		{name: "Nacatl War-Pride", typeLine: "Creature — Cat Warrior", oracle: "692fdca7-0eff-4d2d-b744-213b6f6e18fb", token: "Nacatl War-Pride", power: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, attacked, chosen := g.Seats[0], g.Seats[1], g.Seats[2]
			attacker := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, tc.power, tc.power)
			if tc.helper {
				attacker = effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			}
			effectstest.B12Creature(g, attacked.ID, "Their Bear", "Creature — Bear", 2, 2) // War-Pride's X
			effectstest.PushGraveyardCardForTest(me, "Dead Friend")                        // the Cagebreakers' count
			effectstest.AttackInDeclareAttackers(t, g, map[uuid.UUID]uuid.UUID{attacker: attacked.ID})
			effectstest.LockInAttacks(t, g)
			effectstest.PassPriorityAroundTable(t, g)

			ask := effectstest.PayAmountPrompt(g, me.ID)
			if ask == nil {
				t.Fatal("the controller was not asked what the token attacks")
			}
			// None at the player the creature attacked, all at the next one.
			if err := g.ResolvePayAmount(ask.ID, me.ID, 0); err != nil {
				t.Fatal(err)
			}
			ask = effectstest.PayAmountPrompt(g, me.ID)
			if ask == nil {
				t.Fatal("the controller was not asked about the next player")
			}
			if err := g.ResolvePayAmount(ask.ID, me.ID, ask.PayAmount.Max); err != nil {
				t.Fatal(err)
			}
			tokens := 0
			for _, c := range g.Battlefield.Cards {
				if !c.IsToken() || c.Name != tc.token {
					continue
				}
				tokens++
				if c.AttackingTarget != chosen.ID {
					t.Errorf("a %s attacks %s, want the chosen player %s", tc.token, c.AttackingTarget, chosen.ID)
				}
			}
			if tokens == 0 {
				t.Errorf("no %s token was made", tc.token)
			}
		})
	}
}

const (
	hanweirGarrisonOracle = "7cb29569-48e1-4782-9906-fad155ebfafe"
	battleCryGoblinOracle = "e74c4001-d958-4d2b-b57d-c3601f01580c"
	marduAscendancyOracle = "aa1de5ce-ddd4-4c1f-8c52-0311f4419e7b"
	parhelionOracle       = "24d22bcb-8a77-4c47-a508-6f4bc093c1d0"
)
