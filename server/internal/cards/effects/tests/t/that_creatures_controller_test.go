package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// that_creatures_controller_test.go: "whenever a creature blocks, <something
// happens to> that creature's controller". The player is read as the ability
// resolves: the creature's controller then, or its last one once it has left
// the battlefield (CR 608.2h).

var blockersControllerPays = []struct {
	name, typeLine, oracle string
	loses                  int  // -1 is "draws a card"
	attacks                bool // the card is the blocked creature
	enchants               bool // the card is an Aura on the blocker
	spell                  bool // the card is cast first, at a bystander
}{
	{name: "Battle Strain", typeLine: "Enchantment", oracle: "c4d49ecc-8650-4e91-9a39-a4a25213a5f7", loses: 1},
	{name: "Heat of Battle", typeLine: "Enchantment", oracle: "400285bb-ded9-4018-a7ea-3e6f4d24b900", loses: 1},
	{name: "Carnage Gladiator", typeLine: "Creature — Skeleton Warrior", oracle: "7d8e20e5-6456-43f5-9188-263b54c0a923", loses: 1},
	{name: "Tetsuko Umezawa, Pursuer", typeLine: "Creature — Human Ninja", oracle: "708d4567-a5a3-437f-bae4-ae10f1537aa9", loses: 1},
	{name: "Mage Hunters' Onslaught", typeLine: "Sorcery", oracle: "22195e0e-a426-48d6-b100-480c7e2bd5cc", loses: 1, spell: true},
	{name: "Nessian Boar", typeLine: "Creature — Boar", oracle: "139a5f0b-6f76-4918-96e6-cdcf27253230", loses: -1, attacks: true},
	{name: "Assembled Alphas", typeLine: "Creature — Wolf", oracle: "151a681d-a350-4d1d-86cd-b80d58602810", loses: 3, attacks: true},
	{name: "Vicious Battlerager", typeLine: "Creature — Dwarf Barbarian", oracle: "b8942c72-16ce-4f2f-875f-97a56e85a03e", loses: 5, attacks: true},
	{name: "Gloom Sower", typeLine: "Creature — Horror", oracle: "e5cc1492-c9cc-48f0-8c11-02ead883675c", loses: 2, attacks: true},
	{name: "Contaminated Bond", typeLine: "Enchantment — Aura", oracle: "56aeaee8-e014-485e-b7ad-e26ade663bcf", loses: 3, enchants: true},
	{name: "Nettling Curse", typeLine: "Enchantment — Aura", oracle: "93d575b3-0fff-4fc6-85c6-3a8a9d672d6f", loses: 3, enchants: true},
	{name: "Sinister Possession", typeLine: "Enchantment — Aura", oracle: "6ee431f3-64ec-4015-8f5a-9c2ac6004ebd", loses: 2, enchants: true},
}

func TestABlockersControllerIsReadAsTheTriggerResolves(t *testing.T) {
	const blocker, owner, thief = "the player it blocked for", "its owner", "the player who took it"
	kill := func(t *testing.T, g *game.Game, id uuid.UUID) {
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(id); err != nil {
				t.Fatalf("destroy: %v", err)
			}
		})
		effectstest.SettleStateBasedActions(t, g)
	}
	for _, r := range []struct {
		name, pays string
		token      bool
		respond    func(t *testing.T, g *game.Game, id, owner, thief uuid.UUID)
	}{
		{"nothing happens", blocker, false, func(*testing.T, *game.Game, uuid.UUID, uuid.UUID, uuid.UUID) {}},
		{"it changes hands", thief, false, func(t *testing.T, g *game.Game, id, _, thief uuid.UUID) {
			effectstest.StealForTest(t, g, id, thief)
		}},
		{"it dies", blocker, false, func(t *testing.T, g *game.Game, id, _, _ uuid.UUID) { kill(t, g, id) }},
		{"a token dies", blocker, true, func(t *testing.T, g *game.Game, id, _, _ uuid.UUID) { kill(t, g, id) }},
		{"it dies and comes back to its owner", blocker, false, func(t *testing.T, g *game.Game, id, owner, _ uuid.UUID) {
			diesAndIsReanimated(t, g, owner, id)
		}},
		{"it is taken and then dies", thief, false, func(t *testing.T, g *game.Game, id, _, thief uuid.UUID) {
			effectstest.StealForTest(t, g, id, thief)
			kill(t, g, id)
		}},
	} {
		for _, c := range blockersControllerPays {
			t.Run(r.name+"/"+c.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me, opp := effectstest.SeatsForCombat(g)
				var rest []*game.Player
				for _, p := range g.Seats {
					if p.ID != me.ID && p.ID != opp.ID {
						rest = append(rest, p)
					}
				}
				seats := map[string]*game.Player{blocker: opp, owner: rest[0], thief: rest[1]}
				// The blocker belongs to a third player: it is only under the
				// defending player's control.
				typeLine := "Creature — Bear"
				if r.token {
					typeLine = "Token " + typeLine
				}
				foe := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Blocker", TypeLine: typeLine, Power: 1, Toughness: 9})
				g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, foe).Owner = rest[0].ID })
				var attacker uuid.UUID
				if !c.attacks {
					attacker = effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Attacker", TypeLine: "Creature — Bear", Toughness: 9})
				}
				if c.spell {
					effectstest.AdvanceToMain(t, g)
					victim := effectstest.B12Creature(g, rest[0].ID, "Victim", "Creature — Bear", 2, 2)
					effectstest.CastCatalogSpell(t, g, c.name, c.typeLine, c.oracle, effectstest.CardTargets(victim))
					effectstest.PassPriorityAroundTable(t, g)
				} else {
					source := effectstest.B12Push(g, me.ID, c.name, c.typeLine, c.oracle, 0, 9)
					if c.attacks {
						attacker = source
					}
					if c.enchants {
						g.WithWriteLock(func() {
							if err := g.AttachForEffect(source, game.TargetRef{Kind: game.TargetCard, ID: foe}); err != nil {
								t.Fatalf("attach: %v", err)
							}
						})
					}
				}
				effectstest.DeclareAttack(t, g, opp.ID, attacker)
				effectstest.PassPriorityAroundTable(t, g)
				effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
				if err := g.DeclareBlocker(foe, attacker); err != nil {
					t.Fatalf("block: %v", err)
				}
				effectstest.LockInBlocks(t, g)
				if effectstest.StackFullyEmpty(g) {
					t.Fatal("setup: the block triggered nothing")
				}
				score := func(p *game.Player) int {
					if c.loses < 0 {
						return p.Hand.Size()
					}
					return -effectstest.LifeOf(g, p.ID)
				}
				want := max(c.loses, 1)
				was := map[string]int{}
				for who, p := range seats {
					was[who] = score(p)
				}
				r.respond(t, g, foe, rest[0].ID, rest[1].ID)
				effectstest.PassPriorityAroundTable(t, g)
				for who, p := range seats {
					expect := 0
					if who == r.pays {
						expect = want
					}
					if got := score(p) - was[who]; got != expect {
						t.Errorf("%s: %d, want %d", who, got, expect)
					}
				}
			})
		}
	}
}
