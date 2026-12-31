package teststo

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_entry_artifact_trig154_test.go — trig154's audit:
// Tezzeret, Cruel Captain's "whenever an artifact you control enters"
// declared no entry filter, so two Mist-Syndicate Naga copies asked
// "Tezzeret watches permanents entering the battlefield" (seed 154402,
// turn 9). A creature token that isn't an artifact can't trigger it.

// Every catalog row that watches only permanents entering, declares no
// entry filter, and matches an artifact entering but no nonartifact
// permanent declares EntryWatch.Artifact (effects.WithEntryArtifact).
func TestArtifactOnlyEntryRowsDeclareTheirFilterTrig154(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var artifacts, others []uuid.UUID
	for _, p := range []uuid.UUID{me.ID, opp.ID} {
		artifacts = append(artifacts,
			effectstest.PushCatalogPermanent(g, p, "Treasure", "Token Artifact — Treasure", "", false),
			effectstest.B21Push(g, p, "Thopter", "Token Artifact Creature — Thopter", "", 1, 1),
			effectstest.PushCatalogPermanent(g, p, "Sol Ring", "Artifact", "", false),
			effectstest.PushCatalogPermanent(g, p, "Bonesplitter", "Artifact — Equipment", "", false),
			effectstest.B21Push(g, p, "Golem", "Artifact Creature — Golem Human Elf Goblin", "", 3, 3))
		others = append(others,
			effectstest.B21Push(g, p, "Bear", "Creature — Bear Human Elf Goblin Vampire Artificer Dwarf Villain", "", 2, 2),
			effectstest.B21Push(g, p, "Naga", "Token Creature — Naga Ninja", "", 3, 1),
			effectstest.PushCatalogPermanent(g, p, "Forest", "Basic Land — Forest", "", false),
			effectstest.PushCatalogPermanent(g, p, "Oath", "Enchantment", "", false),
			effectstest.PushCatalogPermanent(g, p, "Walker", "Legendary Planeswalker — Jace", "", false),
			// A 1/1 of each kind, a token and not (Sword of the Meek's and
			// Bess's "1/1 creature"), and an Aura (Chishiro's "Aura or
			// Equipment").
			effectstest.B21Push(g, p, "Soldier", "Token Creature — Soldier", "", 1, 1),
			effectstest.B21Push(g, p, "Squire", "Creature — Human Soldier", "", 1, 1),
			effectstest.B21Push(g, p, "Nymph", "Enchantment Creature — Nymph", "", 1, 1),
			effectstest.PushCatalogPermanent(g, p, "Rancor", "Enchantment — Aura", "", false),
			effectstest.PushCatalogPermanent(g, p, "Battle", "Battle — Siege", "", false))
	}
	var missing []string
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.AppliesTo == nil || r.EntryWatch.Declared() || r.Enters || r.OwnEntry ||
				len(r.Watches) != 1 || r.Watches[0] != game.EventETB {
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, OracleID: key, Owner: me.ID, Controller: me.ID}
			applies := func(id uuid.UUID) (out bool) {
				defer func() {
					if recover() != nil {
						out = false
					}
				}()
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventETB, CardID: id, Actor: me.ID}, src, game.Characteristic{}, g)
				})
				return out
			}
			art, other := false, false
			for _, id := range artifacts {
				art = art || applies(id)
			}
			for _, id := range others {
				other = other || applies(id)
			}
			if art && !other {
				missing = append(missing, fmt.Sprintf("%s row %d %q", key, i, r.Key))
			}
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d rows see only artifacts entering but declare no entry filter (effects.WithEntryArtifact):\n  %s",
			len(missing), strings.Join(missing, "\n  "))
	}
}

const tezzeretCruelCaptainOracleTrig154 = "0eb11b2d-a397-48da-a0f3-9f0f83f42282"

// pushTezzeretTrig154 puts Tezzeret, Cruel Captain onto the battlefield
// with its printed 4 loyalty, so state-based actions keep it there.
func pushTezzeretTrig154(g *game.Game, owner uuid.UUID) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, owner, "Tezzeret, Cruel Captain", "Legendary Planeswalker — Tezzeret", tezzeretCruelCaptainOracleTrig154, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
				if c.Counters == nil {
					c.Counters = map[string]int{}
				}
				c.Counters[game.CounterLoyalty] = 4
			}
		}
	})
	return id
}

// An instant under Young Pyromancer and Guttersnipe makes an Elemental
// and deals 2 to each opponent: beside Tezzeret, Cruel Captain, which
// sees only artifacts entering, no prompt. On the base it asked
// "Tezzeret watches permanents entering the battlefield."
func TestTezzeretBesideANonartifactTokenBatchDoesNotAskTrig154(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	tez := pushTezzeretTrig154(g, me.ID)
	effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Guttersnipe", "Creature — Goblin Shaman", effectstest.B03GuttersnipeOracle, false)
	before, _ := g.LookupCardForEffect(tez)
	oppLife := opp.Life
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Young Pyromancer and Guttersnipe beside Tezzeret asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := len(effectstest.BattlefieldIDsNamed(g, "Elemental")); n != 1 {
		t.Errorf("%d Elementals, want 1", n)
	}
	if opp.Life != oppLife-2 {
		t.Errorf("opponent's life %d → %d, want -2", oppLife, opp.Life)
	}
	after, _ := g.LookupCardForEffect(tez)
	if !effects.OnBattlefield(g, tez) {
		t.Fatal("Tezzeret left the battlefield: the probe proves nothing")
	}
	if after.Counters[game.CounterLoyalty] != before.Counters[game.CounterLoyalty] {
		t.Errorf("Tezzeret's loyalty %d → %d: an Elemental isn't an artifact", before.Counters[game.CounterLoyalty], after.Counters[game.CounterLoyalty])
	}
}

// A creature dies under Zulaport Cutthroat and Pitiless Plunderer: the
// Treasure is an artifact Tezzeret sees, so its trigger joins the batch.
// Until trig201 the row was a closure and the batch asked for it; it is
// now a declared counter on Tezzeret, read as an item of the batch (ADR
// 0018's hundred and seventieth amendment), and a loyalty counter beside
// a drain and a Treasure commutes. The probe is now the counter.
func TestTezzeretBesideATreasureBatchSeesTheTreasureTrig154(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tez := pushTezzeretTrig154(g, me.ID)
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	c, _ := g.LookupCardForEffect(tez)
	before := c.Counters[game.CounterLoyalty]
	wipe(g, bear)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if !effects.OnBattlefield(g, tez) {
		t.Fatal("Tezzeret left the battlefield: the probe proves nothing")
	}
	if n := len(effectstest.BattlefieldIDsNamed(g, "Treasure")); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
	after, _ := g.LookupCardForEffect(tez)
	if got := after.Counters[game.CounterLoyalty]; got != before+1 {
		t.Errorf("Tezzeret's loyalty %d → %d, want +1 for the Treasure", before, got)
	}
}
