package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_narrow_team_pump_8852_test.go — #8852 group 2: a
// team pump narrowed to a subtype ("Human creatures you control get
// +1/+0", Riot Ringleader) or to the attackers ("attacking creatures get
// +1/+1", Iroh, Firebending Instructor) was a Do(BoostUntilEOT{Match: …})
// with no footprint, so it asked "The game can't yet compare X's trigger
// with the others" beside every other trigger in its batch. Each now
// declares FootprintPumpEachCreature, with Subtype or Attacking. A token
// that could join the set still makes the batch ask.

const (
	n8852Ringleader = "420d09b5-aced-4f71-914c-90d19f7476dc"
	n8852Goblin     = "5fab0d9c-ccf7-4c6a-94b4-959be139dad8"
	n8852Iroh       = "8e03797d-dd61-439f-b4ce-996cd71bdcf5"
	n8852Pianna     = "9cd8f7f6-0b69-466a-8f4c-d864ff682457"
	n8852Flowerfoot = "523d075d-b577-4f24-8c14-9a76761a2eaf"
	n8852Ross       = "57ffb558-3a1c-43ea-a79c-bcfacad22ca4"
)

func TestNarrowTeamPumpRowsDeclareTheirSet(t *testing.T) {
	for _, c := range []struct {
		name, oracle, subtype string
		attacking             bool
	}{
		{"Riot Ringleader", n8852Ringleader, "Human", false},
		{"Goblin General", n8852Goblin, "Goblin", false},
		{"Flowerfoot Swordmaster", n8852Flowerfoot, "Mouse", false},
		{"Iroh, Firebending Instructor", n8852Iroh, "", true},
		{"Pianna, Nomad Captain", n8852Pianna, "", true},
		{"General Thunderbolt Ross", n8852Ross, "", true},
	} {
		found := false
		for _, r := range game.CatalogTriggers(c.oracle) {
			for _, s := range r.Footprint {
				if s.Kind == game.FootprintPumpEachCreature && s.Subtype == c.subtype && s.Attacking == c.attacking {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s: no row declares FootprintPumpEachCreature{Subtype: %q, Attacking: %v}", c.name, c.subtype, c.attacking)
		}
	}
}

func (b *e8489Board) ringleader() uuid.UUID {
	return b.push("Riot Ringleader", "Creature — Human Warrior", n8852Ringleader, 2, 2)
}

func (b *e8489Board) goblinGeneral() uuid.UUID {
	return b.push("Goblin General", "Creature — Goblin Warrior", n8852Goblin, 1, 1)
}

func (b *e8489Board) iroh() uuid.UUID {
	return b.push("Iroh, Firebending Instructor", "Legendary Creature — Human Noble Ally", n8852Iroh, 2, 2)
}

func (b *e8489Board) pianna() uuid.UUID {
	return b.push("Pianna, Nomad Captain", "Legendary Creature — Human Nomad", n8852Pianna, 2, 2)
}

func n8852Power(t *testing.T, b *e8489Board, id uuid.UUID) int {
	t.Helper()
	return effectstest.EffectivePowerWithCounters(t, b.g, id)
}

// Riot Ringleader's Humans and Goblin General's Goblins: two pumps that
// lower nothing add the same in either order.
func TestRiotRingleaderBesideGoblinGeneralDoesNotAsk(t *testing.T) {
	b := e8489New(t, 0)
	rl, gg := b.ringleader(), b.goblinGeneral()
	if c := b.attack(t, nil, rl, gg); c != nil {
		t.Fatalf("Riot Ringleader beside Goblin General asked: %q", c.TriggerOrderWhy)
	}
	b.settle(t)
	if p := n8852Power(t, b, rl); p != 3 {
		t.Errorf("Riot Ringleader's power is %d, want 3 (its own Human +1/+0)", p)
	}
	if p := n8852Power(t, b, gg); p != 2 {
		t.Errorf("Goblin General's power is %d, want 2 (its own Goblin +1/+1)", p)
	}
}

// Iroh and Pianna each pump every attacker, themselves included.
func TestIrohBesidePiannaDoesNotAsk(t *testing.T) {
	b := e8489New(t, 0)
	iroh, pianna := b.iroh(), b.pianna()
	if c := b.attack(t, nil, iroh, pianna); c != nil {
		t.Fatalf("Iroh beside Pianna asked: %q", c.TriggerOrderWhy)
	}
	b.settle(t)
	for _, id := range []uuid.UUID{iroh, pianna} {
		if p := n8852Power(t, b, id); p != 4 {
			t.Errorf("an attacker's power is %d, want 4 (2, +1 twice)", p)
		}
	}
	if p := n8852Power(t, b, b.bear); p != 2 {
		t.Errorf("the defending Bear's power is %d, want 2", p)
	}
}

// Satya's token copy of the Ringleader is a Human entering attacking: the
// Ringleader's set and Iroh's set both grow by it only if Satya resolves
// first, so the batch still asks, and not as an undescribed row.
func TestNarrowTeamPumpBesideSatyasCopyStillAsks(t *testing.T) {
	for name, pump := range map[string]func(*e8489Board) uuid.UUID{
		"Riot Ringleader": (*e8489Board).ringleader,
		"Iroh":            (*e8489Board).iroh,
	} {
		t.Run(name, func(t *testing.T) {
			b := e8489New(t, 0)
			p := pump(b)
			satya := b.satya()
			c := b.attack(t, []uuid.UUID{p}, p, satya)
			if c == nil {
				t.Fatalf("%s beside Satya's attacking token copy did not ask", name)
			}
			if strings.Contains(c.TriggerOrderWhy, "can't yet compare") && strings.Contains(c.TriggerOrderWhy, name) {
				t.Errorf("asked as undescribed: %q", c.TriggerOrderWhy)
			}
		})
	}
}

const n8852Lightbringer = "65ea7eb1-751b-4ecd-83cb-e9b6015ec194"

// Soaring Lightbringer's Glimmer enters tapped and attacking. It is no
// Human, so Riot Ringleader's set can't grow by it and the batch doesn't
// ask; it is an attacker, so Iroh's set does, and that batch still asks.
func TestNarrowTeamPumpBesideAnAttackingGlimmer(t *testing.T) {
	t.Run("Riot Ringleader doesn't ask", func(t *testing.T) {
		b := e8489New(t, 0)
		rl := b.ringleader()
		lb := b.push("Soaring Lightbringer", "Enchantment Creature — Bird Glimmer", n8852Lightbringer, 4, 5, "flying")
		if c := b.attack(t, nil, rl, lb); c != nil {
			t.Fatalf("Riot Ringleader beside Soaring Lightbringer's Glimmer asked: %q", c.TriggerOrderWhy)
		}
		b.settle(t)
		if p := n8852Power(t, b, rl); p != 3 {
			t.Errorf("Riot Ringleader's power is %d, want 3", p)
		}
		if n := len(effectstest.S46Tokens(b.g, b.me.ID, "Glimmer")); n != 1 {
			t.Errorf("%d Glimmers, want 1", n)
		}
	})
	t.Run("Iroh still asks", func(t *testing.T) {
		b := e8489New(t, 0)
		iroh := b.iroh()
		lb := b.push("Soaring Lightbringer", "Enchantment Creature — Bird Glimmer", n8852Lightbringer, 4, 5, "flying")
		c := b.attack(t, nil, iroh, lb)
		if c == nil {
			t.Fatal("Iroh beside Soaring Lightbringer's attacking Glimmer did not ask")
		}
		if strings.Contains(c.TriggerOrderWhy, "can't yet compare") {
			t.Errorf("asked as undescribed: %q", c.TriggerOrderWhy)
		}
	})
}

// #8852's third box: Hero of the Pride's heroic (a team pump, group 1)
// beside Monastery Swiftspear's prowess, both from one Giant Growth on the
// Hero. Two pumps that lower nothing: no prompt.
func TestHeroOfThePrideBesideProwessDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	hero := effectstest.B43Catalog(g, me.ID, "Hero of the Pride", "Creature — Human Warrior", effectstest.OracleByName("Hero of the Pride"), 2, 2)
	spear := effectstest.B43Catalog(g, me.ID, "Monastery Swiftspear", "Creature — Human Monk", effectstest.OracleByName("Monastery Swiftspear"), 1, 2)
	effectstest.CastCatalogSpell(t, g, "Giant Growth", "Instant", "5748ebf1-24e3-499d-ab7c-c2cebd462a24",
		[]game.TargetRef{{Kind: game.TargetCard, ID: hero}})
	if first := t8341Settle(t, g); first != nil {
		t.Fatalf("Hero of the Pride beside prowess asked: %q", first.TriggerOrderWhy)
	}
	if p := effectstest.EffectivePowerWithCounters(t, g, hero); p != 6 {
		t.Errorf("Hero of the Pride's power is %d, want 6 (2, +1 heroic, +3 Giant Growth)", p)
	}
	if p := effectstest.EffectivePowerWithCounters(t, g, spear); p != 3 {
		t.Errorf("Swiftspear's power is %d, want 3 (1, +1 heroic, +1 prowess)", p)
	}
}
