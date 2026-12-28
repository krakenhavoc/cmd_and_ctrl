package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_granted_lost_abilities_test.go — #9402. "Equipped creature has ward
// {1}" is a layer 6 grant (CR 613.1f), so it is ordered against "loses all
// abilities" by timestamp (CR 613.7): a grant earlier than the loss is gone,
// a later one is there. The engine keeps ward as a trigger of the granting
// object, so these pin the order on the trigger itself.

// wardLossTable is one game, my creature Bear in my main phase, and an
// opponent.
type wardLossTable struct {
	t       *testing.T
	g       *game.Game
	me, opp *game.Player
	bear    uuid.UUID
}

func newWardLossTable(t *testing.T) *wardLossTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	n := g.Turn.ActiveSeat
	me, opp := g.Seats[n], g.Seats[(n+1)%len(g.Seats)]
	return &wardLossTable{t: t, g: g, me: me, opp: opp,
		bear: effectstest.B12Creature(g, me.ID, "Bear", "Creature — Human Knight", 2, 2)}
}

// resolve casts a catalog card from my hand and lets the stack empty.
func (w *wardLossTable) resolve(name, typeLine, oracle string, target ...uuid.UUID) uuid.UUID {
	w.t.Helper()
	id := effectstest.CastCatalogSpell(w.t, w.g, name, typeLine, oracle, effectstest.CardTargets(target...))
	effectstest.PassPriorityAroundTable(w.t, w.g)
	return id
}

func (w *wardLossTable) turnToFrog() {
	w.resolve("Turn to Frog", "Instant", "74c4c1e2-c50d-4c8f-889a-0d5674dc6d67", w.bear)
}

// ovinize takes the abilities and leaves the types.
func (w *wardLossTable) ovinize(id uuid.UUID) {
	w.resolve("Ovinize", "Instant", "98799336-a61e-4e35-ac30-51edb81301f6", id)
}

func (w *wardLossTable) crucible() uuid.UUID {
	return w.resolve("Wondrous Crucible", "Artifact", "d0e80414-abde-4f5e-9539-3efc83aa507f")
}

func (w *wardLossTable) starWhale() uuid.UUID {
	return w.resolve("Star Whale", "Creature — Alien Whale", "3e84d719-bb76-43a4-b61a-fee30c3aac68")
}

// card is the permanent with the layers applied.
func (w *wardLossTable) card(id uuid.UUID) game.Card {
	w.t.Helper()
	var c game.Card
	var ok bool
	w.g.WithWriteLock(func() {
		w.g.RecomputeLayersIfStaleLocked()
		c, ok = w.g.LookupCardForEffect(id)
	})
	if !ok {
		w.t.Fatalf("no card %v", id)
	}
	return c
}

// wards reports whether an opponent's Beast Within at `target` triggers a
// ward of `source`.
func (w *wardLossTable) wards(target, source uuid.UUID) bool {
	w.t.Helper()
	if err := w.g.PassPriority(); err != nil {
		w.t.Fatal(err)
	}
	c := game.Card{InstanceID: uuid.New(), Name: "Beast Within", TypeLine: "Instant",
		OracleID: "7735eeba-693b-47e2-bd51-414379cf1016", Owner: w.opp.ID, Controller: w.opp.ID}
	w.opp.Hand.PushTop(c)
	if err := w.g.CastSpell(w.opp.ID, c.InstanceID, game.CastSpellParams{Targets: effectstest.CardTarget(target)}); err != nil {
		w.t.Fatalf("cast Beast Within: %v", err)
	}
	w.g.RunStateChecksForTest()
	return effectstest.TriggerOnStack(w.g, source) != nil
}

func (w *wardLossTable) want(target, source uuid.UUID, want bool) {
	w.t.Helper()
	if got := w.wards(target, source); got != want {
		w.t.Errorf("ward triggered = %v, want %v", got, want)
	}
}

// Lavaspur Boots: haste and ward come and go together.
func TestAnEquippedCreatureThatLostItsAbilitiesHasNoWard(t *testing.T) {
	for name, reattach := range map[string]bool{"equipped before the loss": false, "equipped again after it": true} {
		t.Run(name, func(t *testing.T) {
			w := newWardLossTable(t)
			ox := effectstest.B12Creature(w.g, w.me.ID, "Ox", "Creature — Ox", 3, 3)
			boots := effectstest.SeedEquipment(w.g, w.me.ID, "Lavaspur Boots", "63bfb9ca-d9d5-4c17-be39-82eb115bc20c")
			effectstest.EquipTo(t, w.g, w.me.ID, boots, w.bear)
			w.turnToFrog()
			if reattach {
				effectstest.EquipTo(t, w.g, w.me.ID, boots, ox)
				effectstest.EquipTo(t, w.g, w.me.ID, boots, w.bear)
			}
			if c := w.card(w.bear); game.HasKeyword(&c, "haste") != reattach {
				t.Fatalf("control: haste %v, want %v", !reattach, reattach)
			}
			w.want(w.bear, boots, reattach)
		})
	}
}

// The view says the same of the Boots, for a seat that can't see timestamps
// (#9608).
func TestTheViewMarksAnAttachmentWhoseHostLostItsGrants(t *testing.T) {
	w := newWardLossTable(t)
	ox := effectstest.B12Creature(w.g, w.me.ID, "Ox", "Creature — Ox", 3, 3)
	boots := effectstest.SeedEquipment(w.g, w.me.ID, "Lavaspur Boots", "63bfb9ca-d9d5-4c17-be39-82eb115bc20c")
	check := func(when string, want bool) {
		t.Helper()
		for _, c := range protocol.ViewOfGame(w.g).Battlefield.Cards {
			if w := want && c.InstanceID == boots.String(); c.HostLostGrants != w {
				t.Errorf("%s: %s has host_lost_grants %v, want %v", when, c.Name, c.HostLostGrants, w)
			}
		}
	}
	effectstest.EquipTo(t, w.g, w.me.ID, boots, w.bear)
	check("equipped", false)
	w.turnToFrog()
	check("equipped, then Turn to Frog", true)
	effectstest.EquipTo(t, w.g, w.me.ID, boots, ox)
	check("moved to the Ox", false)
	effectstest.EquipTo(t, w.g, w.me.ID, boots, w.bear)
	check("Turn to Frog, then equipped", false)
}

// Star Whale, "Other creatures you control have ward {2}": the source is on
// nothing, so its time is when it entered (CR 613.7a, 613.7d).
func TestACreatureThatLostItsAbilitiesBeforeAWardAnthemHasWard(t *testing.T) {
	for name, whaleFirst := range map[string]bool{"anthem before the loss": true, "anthem after it": false} {
		t.Run(name, func(t *testing.T) {
			w := newWardLossTable(t)
			var whale uuid.UUID
			if whaleFirst {
				whale = w.starWhale()
				w.ovinize(w.bear)
			} else {
				w.ovinize(w.bear)
				whale = w.starWhale()
			}
			w.want(w.bear, whale, !whaleFirst)
		})
	}
}

// A creature the loss did not reach keeps the ward.
func TestALossOfAbilitiesTakesWardFromThatCreatureOnly(t *testing.T) {
	w := newWardLossTable(t)
	ox := effectstest.B12Creature(w.g, w.me.ID, "Ox", "Creature — Ox", 3, 3)
	whale := w.starWhale()
	w.ovinize(w.bear)
	w.want(ox, whale, true)
}

// An anthem that has itself lost its abilities gives no ward, however late it
// entered.
func TestAWardAnthemThatLostItsAbilitiesGivesNoWard(t *testing.T) {
	w := newWardLossTable(t)
	whale := w.starWhale()
	w.ovinize(whale)
	w.want(w.bear, whale, false)
}

// Teferi Akosa's emblem received its timestamp as it entered the command zone
// (CR 613.7d).
func TestAWardEmblemIsOrderedByWhenItWasMade(t *testing.T) {
	for name, emblemFirst := range map[string]bool{"emblem before the loss": true, "emblem after it": false} {
		t.Run(name, func(t *testing.T) {
			w := newWardLossTable(t)
			teferi := effectstest.PushTeferiAkosa(w.g, w.me.ID, 4)
			emblem := func() {
				t.Helper()
				if err := w.g.ActivateCatalogAbility(w.me.ID, teferi, 1, game.ActivateAbilityParams{}); err != nil {
					t.Fatalf("-2: %v", err)
				}
				effectstest.PassPriorityAroundTable(t, w.g)
			}
			if emblemFirst {
				emblem()
				w.ovinize(w.bear)
			} else {
				w.ovinize(w.bear)
				emblem()
			}
			ids := effectstest.EmblemsOf(w.g, w.me.ID)
			if len(ids) != 1 {
				t.Fatalf("%d emblems, want 1", len(ids))
			}
			if c := w.card(w.bear); c.Effective().Power != 1 || !c.HasLostAllAbilities() {
				t.Fatalf("control: power %d, lost %v; want a 1/1 Knight without abilities", c.Effective().Power, c.HasLostAllAbilities())
			}
			w.want(w.bear, ids[0].InstanceID, !emblemFirst)
		})
	}
}

// Blood Sun's "except mana abilities" does not spare ward, a triggered ability
// that makes no mana (CR 605.1b).
func TestBloodSunTakesAnEarlierWardFromALand(t *testing.T) {
	for name, crucibleFirst := range map[string]bool{"ward before Blood Sun": true, "ward after it": false} {
		t.Run(name, func(t *testing.T) {
			w := newWardLossTable(t)
			land := effectstest.B12Permanent(w.g, w.me.ID, "Plain Land", "Land")
			sun := func() {
				w.resolve("Blood Sun", "Enchantment", "1534d90f-fc88-42dc-bf01-8b0986485e78")
			}
			var crucible uuid.UUID
			if crucibleFirst {
				crucible = w.crucible()
				sun()
			} else {
				sun()
				crucible = w.crucible()
			}
			w.want(land, crucible, !crucibleFirst)
		})
	}
}

// Song of the Dryads takes abilities in layer 4 (CR 305.7), before any grant
// applies, so the ward stays though the Song came later.
func TestALandTypeChangeLeavesAnEarlierGrantedWard(t *testing.T) {
	w := newWardLossTable(t)
	crucible := w.crucible()
	w.resolve("Song of the Dryads", "Enchantment — Aura", "7c3944fa-7c86-4979-85a9-86196aa94594", w.bear)
	if c := w.card(w.bear); !c.HasLostAllAbilities() || c.IsCreature() {
		t.Fatalf("control: lost %v, creature %v; want a Forest", c.HasLostAllAbilities(), c.IsCreature())
	}
	w.want(w.bear, crucible, true)
}

// A perpetual loss has the time it was made at.
func TestAPerpetualLossTakesAnEarlierWard(t *testing.T) {
	for name, crucibleFirst := range map[string]bool{"ward before the loss": true, "ward after it": false} {
		t.Run(name, func(t *testing.T) {
			w := newWardLossTable(t)
			big := effectstest.B12Creature(w.g, w.me.ID, "Ox", "Creature — Ox", 3, 6)
			lose := func() {
				w.resolve("Patriar's Humiliation", "Instant", "4246dd1b-3d02-4142-8496-61ae3da9ce68", big)
			}
			var crucible uuid.UUID
			if crucibleFirst {
				crucible = w.crucible()
				lose()
			} else {
				lose()
				crucible = w.crucible()
			}
			if c := w.card(big); !c.HasLostAllAbilities() {
				t.Fatal("control: the Ox kept its abilities")
			}
			w.want(big, crucible, !crucibleFirst)
		})
	}
}

// A creature with a primeval counter can't gain abilities, so a later grant
// gives it no ward either.
func TestAPrimevalCounterStopsALaterWard(t *testing.T) {
	w := newWardLossTable(t)
	var err error
	w.g.WithWriteLock(func() { err = w.g.AddCounterForEffect(w.bear, game.CounterPrimeval, 1) })
	if err != nil {
		t.Fatal(err)
	}
	w.want(w.bear, w.crucible(), false)
}

// Turning face down gives new copiable values (CR 708.2a) and removes nothing
// in layer 6, so a ward granted before it stays.
func TestAFaceDownCreatureKeepsAGrantedWard(t *testing.T) {
	w := newWardLossTable(t)
	crucible := w.crucible()
	w.resolve("Ixidron", "Creature — Illusion", "a86587ea-14ec-45db-8bac-10b6b9eaeb25")
	if c := w.card(w.bear); !c.FaceDownIsPermanent() {
		t.Fatal("control: Ixidron did not turn the Bear face down")
	}
	w.want(w.bear, crucible, true)
}

// "Gains ward {2}" after the loss is the creature's own ability from then on.
// The creature entered long before the loss, and that must not count.
func TestACreatureThatGainsWardAfterTheLossHasIt(t *testing.T) {
	for name, gainFirst := range map[string]bool{"gained before the loss": true, "gained after it": false} {
		t.Run(name, func(t *testing.T) {
			w := newWardLossTable(t)
			gain := func() {
				w.g.WithWriteLock(func() {
					w.g.RegisterScopedEffectForEffect(w.bear, w.g.PinnedObjectsLocked(w.bear),
						[]game.Mod{game.GrantAbilitiesMod("tasha-unholy-archmage/ward")},
						w.g.PinnedTo(game.IndefiniteDuration(), w.bear), "gains ward {2}")
				})
			}
			if gainFirst {
				gain()
				w.ovinize(w.bear)
			} else {
				w.ovinize(w.bear)
				gain()
			}
			w.want(w.bear, w.bear, !gainFirst)
		})
	}
}

// Nowhere to Run stops a ward the timestamps would allow.
func TestNowhereToRunStopsAWardGrantedAfterTheLoss(t *testing.T) {
	w := newWardLossTable(t)
	effectstest.PushBattlefieldCardWithTimestamp(w.g, game.Card{InstanceID: uuid.New(), Name: "Nowhere to Run",
		TypeLine: "Enchantment", OracleID: "da82ca96-a613-4d00-9e6b-1fece4fc23d0", Owner: w.opp.ID, Controller: w.opp.ID})
	w.ovinize(w.bear)
	w.want(w.bear, w.starWhale(), false)
}

// The time of the loss is not saved: a restored game works it out again from
// the effects, and answers as the live one does.
func TestAGrantedWardIsTheSameAfterARestore(t *testing.T) {
	for name, whaleFirst := range map[string]bool{"anthem before the loss": true, "anthem after it": false} {
		t.Run(name, func(t *testing.T) {
			w := newWardLossTable(t)
			var whale uuid.UUID
			if whaleFirst {
				whale = w.starWhale()
				w.ovinize(w.bear)
			} else {
				w.ovinize(w.bear)
				whale = w.starWhale()
			}
			before := w.card(w.bear).Effective().AbilitiesRemovedAt
			w.g = effectstest.RestoreThroughJSON(t, w.g)
			for _, p := range w.g.Seats {
				if p.ID == w.opp.ID {
					w.opp = p
				}
			}
			// Nothing reads the layers before the targeting spell does.
			w.want(w.bear, whale, !whaleFirst)
			if after := w.card(w.bear).Effective().AbilitiesRemovedAt; after == 0 || after != before {
				t.Errorf("the loss was at %d, after the restore %d", before, after)
			}
		})
	}
}
