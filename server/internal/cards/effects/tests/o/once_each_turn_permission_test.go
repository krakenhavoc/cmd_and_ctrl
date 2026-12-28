package testso

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardse "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/e"
	cardsex "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/ex"
	cardslu "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/lu"
	cardsth "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/th"
	cardsv "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/v"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Once each turn, you may cast ..." and "Once during each of your turns, you
// may cast ...": the use is spent by the cast itself, belongs to the permanent
// as the object it is now (CR 400.7), and is back next turn. One row per card
// that prints one, whichever way it keeps the count, all of them run through
// the same turns.

// castUse is one such card. Every spell it is asked to allow has flash, so the
// only thing that can stop one while another is on the stack, or on another
// player's turn, is the card's own limit.
type castUse struct {
	name, typeLine, oracle string
	line, cost             string // the spell's type line and mana cost
	zone                   game.ZoneKind
	alt                    string // the claim the cast names
	free                   bool   // the claim replaces the mana cost
	anyTurn                bool   // "once each turn", not "during each of your turns"
	emblem, room           bool
	entered                func(b *castTable, p *game.Player, src uuid.UUID)
	seeded                 func(b *castTable, p *game.Player, src, card uuid.UUID)
	pay                    func(b *castTable, p *game.Player) []uuid.UUID
	seed                   func(b *castTable, p *game.Player, c game.Card) // when the zone alone does not say how
}

type castTable struct {
	t       *testing.T
	g       *game.Game
	c       castUse
	me, opp *game.Player
	src     uuid.UUID
	n       int
}

func (b *castTable) lock(f func()) { b.g.WithWriteLock(f) }

func (b *castTable) seats() { b.me, b.opp = b.g.Seats[0], b.g.Seats[1] }

func newCastTable(t *testing.T, c castUse) *castTable {
	t.Helper()
	b := &castTable{t: t, g: effectstest.NewCatalogGame(t), c: c}
	b.seats()
	effectstest.AdvanceToMain(t, b.g)
	b.src = b.push(b.me)
	return b
}

// push gives p the card.
func (b *castTable) push(p *game.Player) uuid.UUID {
	b.t.Helper()
	if b.c.emblem {
		walker := effectstest.B12Push(b.g, p.ID, b.c.name, b.c.typeLine, b.c.oracle, 0, 0)
		b.lock(func() {
			if err := b.g.CreateEmblemForEffect(p.ID, walker); err != nil {
				b.t.Fatalf("emblem: %v", err)
			}
		})
		return uuid.Nil
	}
	var id uuid.UUID
	if b.c.room {
		id = effectstest.PushBattlefieldCardWithTimestamp(b.g, effectstest.RoomsBCard(p.ID, b.c.oracle, "Left", "{1}", "Right", "{1}"))
	} else {
		id = effectstest.B12Push(b.g, p.ID, b.c.name, b.c.typeLine, b.c.oracle, 3, 9)
	}
	b.returned(p, id)
	return id
}

// returned takes the card off the battlefield and puts it back: a new object.
func (b *castTable) returned(p *game.Player, id uuid.UUID) {
	b.t.Helper()
	effectstest.BounceAndReturnForTest(b.t, b.g, id, p.ID)
	if b.c.entered != nil {
		b.c.entered(b, p, id)
	}
	b.resolve()
}

// spell puts a card where p may cast it through src.
func (b *castTable) spell(p *game.Player, src uuid.UUID) uuid.UUID {
	b.t.Helper()
	b.n++
	line, cost := b.c.line, b.c.cost
	if line == "" {
		line = "Artifact Creature — Human Zombie Dragon"
	}
	if cost == "" {
		cost = "{1}"
	}
	card := game.Card{
		InstanceID: uuid.New(), Name: fmt.Sprintf("Spell %d", b.n), TypeLine: line, ManaCost: cost,
		Keywords: []string{"flash"}, Owner: p.ID, Controller: p.ID, KnownBy: map[uuid.UUID]bool{p.ID: true},
	}
	if (game.Card{TypeLine: line}).IsCreature() {
		card.Power, card.Toughness = 1, 1
	}
	b.lock(func() {
		switch {
		case b.c.seed != nil:
			b.c.seed(b, p, card)
		case b.c.zone == game.ZoneGraveyard:
			p.Graveyard.PushTop(card)
		case b.c.zone == game.ZoneLibrary:
			p.Library.PushTop(card)
		case b.c.zone == game.ZoneHand:
			p.Hand.PushTop(card)
		default:
			b.g.Exile.PushTop(card)
		}
		if b.c.seeded != nil {
			b.c.seeded(b, p, src, card.InstanceID)
		}
	})
	return card.InstanceID
}

func (b *castTable) params(p *game.Player) game.CastSpellParams {
	out := game.CastSpellParams{Strict: true, FromZone: string(b.c.zone), AlternativeCost: b.c.alt}
	if b.c.pay != nil {
		out.AltCostIDs = b.c.pay(b, p)
	}
	return out
}

// cast tries to cast the spell through the card's permission.
func (b *castTable) cast(p *game.Player, id uuid.UUID) error {
	if !b.c.free {
		effectstest.FloatForTest(b.g, p, "C")
	}
	err := b.g.CastSpell(p.ID, id, b.params(p))
	b.lock(func() { p.ManaPool = game.ManaPool{} })
	return err
}

func (b *castTable) mustCast(p *game.Player, src uuid.UUID, why string) {
	b.t.Helper()
	if err := b.cast(p, b.spell(p, src)); err != nil {
		b.t.Fatalf("%s: %v", why, err)
	}
}

func (b *castTable) mustRefuse(p *game.Player, src uuid.UUID, why string) {
	b.t.Helper()
	if err := b.cast(p, b.spell(p, src)); err == nil {
		b.t.Fatalf("%s: the spell was cast", why)
	}
}

func (b *castTable) resolve() {
	b.t.Helper()
	for i := 0; i < 12; i++ {
		effectstest.PassPriorityAroundTable(b.t, b.g)
		if len(b.g.PendingChoices) == 0 {
			break
		}
		// Only the cards' own triggers ask anything here.
		switch q := b.g.PendingChoices[0]; q.Kind {
		case game.PendingChoiceTriggerOrder:
			effectstest.AnswerTriggerOrderInOfferedOrder(b.t, b.g)
		case game.PendingChoicePickTarget:
			effectstest.PickPlayer(b.t, b.g, q.Chooser, b.g.Seats[3].ID)
		case game.PendingChoiceChooseCards:
			effectstest.AnswerChooseCards(b.t, b.g, q.Chooser, q.ChooseCards[0])
		default:
			b.t.Fatalf("an unexpected question: %s", q.Kind)
		}
	}
	if !effectstest.StackFullyEmpty(b.g) || len(b.g.PendingChoices) > 0 {
		b.t.Fatal("the stack did not settle")
	}
}

// turnOf goes to the main phase of the seat's next turn.
func (b *castTable) turnOf(seat int) {
	b.t.Helper()
	for i := 0; i < 200; i++ {
		b.resolve()
		if b.g.Turn.Step == game.StepPrecombatMain && b.g.Turn.ActiveSeat == seat {
			return
		}
		if _, err := b.g.AdvanceStep(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			b.t.Fatalf("AdvanceStep: %v", err)
		}
	}
	b.t.Fatal("never reached the main phase")
}

func oneSacrifice(typeLine string) func(b *castTable, p *game.Player) []uuid.UUID {
	return func(b *castTable, p *game.Player) []uuid.UUID {
		return []uuid.UUID{effectstest.B12Push(b.g, p.ID, "Fodder", typeLine, "", 1, 1)}
	}
}

func counters(kind string, n int) func(b *castTable, p *game.Player, src uuid.UUID) {
	return func(b *castTable, _ *game.Player, src uuid.UUID) {
		b.lock(func() {
			if err := b.g.AddCounterForEffect(src, kind, n); err != nil {
				b.t.Fatalf("counters: %v", err)
			}
		})
	}
}

func unlocked(b *castTable, _ *game.Player, src uuid.UUID) {
	b.lock(func() {
		if err := b.g.UnlockDoorForEffect(src, game.DoorRight, b.me.ID); err != nil {
			b.t.Fatalf("unlock: %v", err)
		}
	})
}

// mayCast is an exiled card its player may cast for its mana cost, for the
// offers that change what a cast from exile costs.
func mayCast(b *castTable, p *game.Player, _, card uuid.UUID) {
	if err := b.g.ExileCardWithPermissionForEffect(card, game.CastPermission{
		Player: p.ID, Duration: game.IndefiniteDuration(), Label: "cast it",
	}); err != nil {
		b.t.Fatalf("permission: %v", err)
	}
}

func milled(b *castTable, p *game.Player, c game.Card) {
	p.Library.PushTop(c)
	if err := b.g.MillNForEffect(p.ID, 1); err != nil {
		b.t.Fatalf("mill: %v", err)
	}
}

func onCard(b *castTable, id uuid.UUID, f func(c *game.Card)) {
	for i := range b.g.Exile.Cards {
		if b.g.Exile.Cards[i].InstanceID == id {
			f(&b.g.Exile.Cards[i])
			return
		}
	}
	b.t.Fatal("not in exile")
}

func (b *castTable) ref(src uuid.UUID) game.ObjectRef {
	for _, c := range b.g.Battlefield.Cards {
		if c.InstanceID == src {
			return game.ObjectRef{ID: src, Epoch: c.ObjectEpoch}
		}
	}
	return game.ObjectRef{}
}

const illuminatorRow = "Cemetery Illuminator — exile a card from a graveyard"

// illuminatorExiled is a creature card in exile with the Illuminator.
func illuminatorExiled(b *castTable, p *game.Player, src uuid.UUID) {
	b.lock(func() {
		c := game.Card{InstanceID: uuid.New(), Name: "Exiled", TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID}
		ref := b.ref(src)
		c.ExiledWith = game.PermissionCardRef(ref)
		c.ExiledWithAbility = game.AbilityRef{Key: b.c.oracle, Slot: game.AbilitySlotTriggered, Ref: "own:0", Name: illuminatorRow}
		b.g.Exile.PushTop(c)
	})
}

func castUses() []castUse {
	const legend = "Legendary Creature — Human"
	return []castUse{
		{name: "Arcade Gannon", typeLine: legend, oracle: "e001d7e6-71c9-42fa-9d5c-9455da66e4ec", zone: game.ZoneGraveyard, entered: counters("quest", 1)},
		{name: "Assemble the Players", typeLine: "Enchantment", oracle: "180ba940-2b11-4953-b7ce-74847e1aebfd", zone: game.ZoneLibrary, anyTurn: true},
		{name: "Banon, the Returners' Leader", typeLine: legend, oracle: "1b62e88f-d544-4c01-a5a2-1c185a3c9c1e", zone: game.ZoneGraveyard, seed: milled},
		{name: "Danitha, New Benalia's Light", typeLine: legend, oracle: "971b30a8-4ab4-4e96-9d50-597da4d52994", line: "Artifact — Equipment", zone: game.ZoneGraveyard},
		{name: "Edgar, Master Machinist", typeLine: legend, oracle: "75348d55-99cd-4dab-97be-1f818c43a69d", zone: game.ZoneGraveyard},
		{name: "Evelyn, the Covetous", typeLine: "Legendary Creature — Elf Rogue", oracle: "4ab6f615-1f04-4ed2-88b2-49faa8356dd0", zone: game.ZoneExile, anyTurn: true,
			seeded: func(b *castTable, p *game.Player, _, card uuid.UUID) {
				onCard(b, card, func(c *game.Card) {
					c.Counters = map[string]int{cardse.EvelynCollectionCounter: 1}
					c.ExiledByAbilityOf = p.ID
				})
			}},
		{name: "Exploration Broodship", typeLine: "Artifact — Spacecraft", oracle: "8a83ecee-092b-456c-803f-a9aaa17c4da9", zone: game.ZoneGraveyard,
			alt: cardsex.ExplorationBroodshipAltCost, entered: counters("charge", 8), pay: oneSacrifice("Basic Land — Forest")},
		{name: "Gisa and Geralf", typeLine: legend, oracle: "20e94d0f-6887-45f8-a137-877011d786c6", zone: game.ZoneGraveyard},
		{name: "Johann, Apprentice Sorcerer", typeLine: legend, oracle: "8068f80f-88ee-4c0b-a0fb-3a6337f83f22", line: "Instant", zone: game.ZoneLibrary, anyTurn: true},
		{name: "Kagha, Shadow Archdruid", typeLine: legend, oracle: "f78db9ad-d4a3-4e49-a76e-bd31124b7837", zone: game.ZoneGraveyard, seed: milled},
		{name: "Karador, Ghost Chieftain", typeLine: legend, oracle: "304c194f-fa0b-42e5-93ca-8c587181d33c", zone: game.ZoneGraveyard},
		{name: "Kess, Dissident Mage", typeLine: legend, oracle: "f5092c14-eec4-472c-999c-ba96c36b2fbb", line: "Instant", zone: game.ZoneGraveyard, alt: "kess_dissident_mage"},
		{name: "Kotis, Sibsig Champion", typeLine: legend, oracle: "0177b410-b559-491f-b393-ac3ed774653c", zone: game.ZoneGraveyard, alt: game.AltCostKeyGraveyardExile,
			pay: func(b *castTable, p *game.Player) (ids []uuid.UUID) {
				b.lock(func() {
					for i := 0; i < 3; i++ {
						id := uuid.New()
						p.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Bones", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
						ids = append(ids, id)
					}
				})
				return ids
			}},
		{name: "Lurrus of the Dream-Den", typeLine: legend, oracle: "3bc757c1-3adb-4321-8832-8e1cc9e687f7", zone: game.ZoneGraveyard},
		{name: "Maestros Ascendancy", typeLine: "Enchantment", oracle: "d1438681-241b-4d53-9470-4d04a7797ea8", line: "Instant", zone: game.ZoneGraveyard,
			alt: cardslu.MaestrosAscendancyAltCost, pay: oneSacrifice("Creature — Bear")},
		{name: "Mischievous Lookout", typeLine: "Creature — Human", oracle: "e53dfa22-2afb-4cd7-a604-553c4e257c54", line: "Artifact", zone: game.ZoneGraveyard},
		{name: "Overflow Submatrix", typeLine: "Artifact", oracle: "523c244b-7292-40c7-8b12-27106fffe63f", zone: game.ZoneGraveyard},
		{name: "Raul, Trouble Shooter", typeLine: legend, oracle: "d247a86d-917d-4833-82c4-876943d54e2c", zone: game.ZoneGraveyard, seed: milled},
		{name: "Rivaz of the Claw", typeLine: legend, oracle: "ecff46b9-fcc9-4895-8b6f-c697fd15d01a", zone: game.ZoneGraveyard},
		{name: "Serra Paragon", typeLine: "Creature — Angel", oracle: "ecd8d7f4-7b11-4097-afc0-ef3c81edd90c", zone: game.ZoneGraveyard},
		{name: "The Eighth Doctor", typeLine: legend, oracle: "0956bc16-ff04-4e96-8059-ef62afa2405f", zone: game.ZoneGraveyard},
		{name: "The Fourth Doctor", typeLine: legend, oracle: "c19fdee3-5fbc-4e2d-ac23-85b46eacafdc", zone: game.ZoneLibrary, anyTurn: true},
		{name: "The Holodeck", typeLine: "Legendary Artifact", oracle: cardsth.TheHolodeckOracleID, zone: game.ZoneGraveyard},
		{name: "Zefram Cochrane, Warp Pioneer", typeLine: legend, oracle: "fea67446-f413-4a8c-b79a-49172e798fff", zone: game.ZoneLibrary},
		{name: "Hauken's Insight", typeLine: "Legendary Enchantment", oracle: "16d2a56a-7181-4ef3-866b-10dd8615d9e9#1", zone: game.ZoneExile, free: true,
			seeded: func(b *castTable, _ *game.Player, src, card uuid.UUID) {
				onCard(b, card, func(c *game.Card) { c.ExiledWith = game.PermissionCardRef(b.ref(src)) })
			}},
		{name: "Cemetery Illuminator", typeLine: "Creature — Spirit", oracle: "14fe4531-96cd-415b-aa4a-b41fd271d902", zone: game.ZoneLibrary, anyTurn: true, entered: illuminatorExiled},
		{name: "Maralen, Fae Ascendant", typeLine: "Legendary Creature — Elf Faerie Noble", oracle: "114e1d2c-cefc-4e2a-922e-3b2ceed1871d", zone: game.ZoneExile, free: true, anyTurn: true,
			alt: cardslu.MaralenFaeAscendantFreeCastKey,
			seeded: func(b *castTable, _ *game.Player, src, card uuid.UUID) {
				onCard(b, card, func(c *game.Card) {
					c.ExiledWith = game.PermissionCardRef(b.ref(src))
					c.ExiledWithTurn = b.g.Turn.Seq
				})
			}},
		{name: "As Foretold", typeLine: "Enchantment", oracle: "e4b3e0af-5caa-47c1-b5be-c56a875cbb15", zone: game.ZoneHand, free: true, anyTurn: true,
			alt: effects.GrantedAltCostZeroUpToTimeCounters, entered: counters(game.CounterTime, 1)},
		{name: "Chandra, Pride of Avishkar", typeLine: "Legendary Planeswalker — Chandra", oracle: "729728c8-24d4-4995-b0d5-abcd49601f4c", zone: game.ZoneHand, free: true, emblem: true,
			alt: effects.GrantedAltCostFreeAnySpellOnceYourTurn},
		{name: "Charred Foyer // Warped Space", typeLine: "Enchantment — Room", oracle: effectstest.CharredFoyerOracle, zone: game.ZoneExile, free: true, anyTurn: true,
			alt: effects.GrantedAltCostZeroFromExileOnceEachTurn, room: true, entered: unlocked, seeded: mayCast},
		{name: "Cramped Vents // Access Maze", typeLine: "Enchantment — Room", oracle: effectstest.CrampedVentsOracle, zone: game.ZoneHand, free: true,
			alt: effects.GrantedAltCostLifeFromHandOnceYourTurn, room: true, entered: unlocked},
		{name: "Darksteel Monolith", typeLine: "Artifact", oracle: "fdd3482d-7bce-411b-80c4-956a12fc143d", zone: game.ZoneHand, free: true, anyTurn: true,
			alt: "granted-zero-colorless-spell-from-hand"},
		{name: "Demon of Fate's Design", typeLine: "Enchantment Creature — Demon", oracle: "53716e0b-4d4e-40b0-8370-38e11f73d195", line: "Enchantment", zone: game.ZoneHand, free: true,
			alt: effects.Cmdr2S43GrantedAltCostLifeEnchantmentOnceYourTurn},
		{name: "Dragon's Smile", typeLine: "Artifact — Vehicle", oracle: "e7611ef9-e5fc-45eb-bc3f-4358a27107fd", zone: game.ZoneExile, free: true,
			alt: effects.GrantedAltCostZeroFromExileOnceYourTurn, seeded: mayCast},
		{name: "Grenzo, Crooked Jailer", typeLine: legend, oracle: "d257eb29-2a47-47f1-a6fa-21eaaf1540b1", zone: game.ZoneExile, free: true, anyTurn: true,
			alt: effects.GrantedAltCostZeroNotOwnedMV3OnceEachTurn,
			seeded: func(b *castTable, p *game.Player, src, card uuid.UUID) {
				onCard(b, card, func(c *game.Card) { c.Owner, c.Controller = b.g.Seats[2].ID, b.g.Seats[2].ID })
				mayCast(b, p, src, card)
			}},
		{name: "Tlincalli Hunter", typeLine: "Creature — Scorpion Scout", oracle: "79b69b38-c01d-499a-a865-8c1cecf9fae0", zone: game.ZoneExile, free: true, anyTurn: true,
			alt: effects.GapB217GrantedAltCostZeroCreatureFromExile, seeded: mayCast},
		{name: "Vision, Spectral Synthezoid", typeLine: legend, oracle: "1a44261a-2b6a-45dc-91a4-b2eb219ba6fb", line: "Artifact", zone: game.ZoneHand, free: true,
			alt: cardsv.GrantedAltCostVisionSpectral},
		{name: "Zaffai and the Tempests", typeLine: legend, oracle: "3f8a8650-0e38-4926-8f48-526351e6a863", line: "Instant", zone: game.ZoneHand, free: true,
			alt: effects.GrantedAltCostFreeInstantOrSorceryOnceYourTurn},
		{name: "One with the Multiverse", typeLine: "Enchantment", oracle: "06bb4272-25d1-46db-8585-15f919267e1e", zone: game.ZoneHand, free: true,
			alt: effects.Cmdr2S43GrantedAltCostFreeHandOrTopOnceYourTurn},
	}
}

// A card that says "play a land or cast ..." counts both with the one use.
func TestOnceEachTurnPermissionALandPlayedSpendsTheUse(t *testing.T) {
	for _, c := range castUses() {
		switch c.name {
		case "Evelyn, the Covetous", "Hauken's Insight", "Kagha, Shadow Archdruid", "Serra Paragon", "The Eighth Doctor", "The Fourth Doctor", "The Holodeck":
		default:
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			play := func(b *castTable) error {
				spell := b.c.line
				b.c.line = "Legendary Artifact Land"
				id := b.spell(b.me, b.src)
				b.c.line = spell
				return b.g.CastSpell(b.me.ID, id, b.params(b.me))
			}
			land := newCastTable(t, c)
			if err := play(land); err != nil {
				t.Fatalf("the land: %v", err)
			}
			land.resolve()
			land.mustRefuse(land.me, land.src, "after the land")

			spell := newCastTable(t, c)
			spell.mustCast(spell.me, spell.src, "the spell")
			spell.resolve()
			if err := play(spell); err == nil {
				t.Fatal("a land after the spell")
			}
		})
	}
}

func eachCastUse(t *testing.T, body func(b *castTable)) {
	t.Helper()
	for _, c := range castUses() {
		t.Run(c.name, func(t *testing.T) { body(newCastTable(t, c)) })
	}
}

// The cast spends the use at once: no second spell while the first waits on
// the stack, none after it resolves.
func TestOnceEachTurnPermissionSpentByTheCast(t *testing.T) {
	eachCastUse(t, func(b *castTable) {
		b.mustCast(b.me, b.src, "the first spell")
		b.mustRefuse(b.me, b.src, "with the first on the stack")
		b.resolve()
		b.mustRefuse(b.me, b.src, "after the first resolved")
	})
}

// A cast that could not be paid for or was announced wrongly is no cast (CR
// 601.2, CR 730.1), and one that was taken back never happened.
func TestOnceEachTurnPermissionFailedCastLeavesTheUse(t *testing.T) {
	eachCastUse(t, func(b *castTable) {
		id := b.spell(b.me, b.src)
		p := b.params(b.me)
		p.DiscardIDs = []uuid.UUID{b.me.Hand.Cards[0].InstanceID}
		if err := b.g.CastSpell(b.me.ID, id, p); err == nil {
			b.t.Fatal("a spell with no such cost was cast by discarding")
		}
		if !b.c.free {
			if err := b.g.CastSpell(b.me.ID, id, b.params(b.me)); err == nil {
				b.t.Fatal("cast with no mana")
			}
		}
		snap := b.g.Clone()
		if err := b.cast(b.me, id); err != nil {
			b.t.Fatalf("after the failed casts: %v", err)
		}
		b.lock(func() { b.g.RestoreFrom(snap) })
		b.seats()
		if err := b.cast(b.me, id); err != nil {
			b.t.Fatalf("after the cast was undone: %v", err)
		}
		b.mustRefuse(b.me, b.src, "the use is spent")
	})
}

// The use belongs to the object: a card that left and came back has a new one
// (CR 400.7), and so has a second copy.
func TestOnceEachTurnPermissionIsTheObjects(t *testing.T) {
	eachCastUse(t, func(b *castTable) {
		b.mustCast(b.me, b.src, "the first spell")
		b.resolve()
		if !b.c.emblem {
			b.returned(b.me, b.src)
			b.mustCast(b.me, b.src, "after the card left and came back")
			b.resolve()
			b.mustRefuse(b.me, b.src, "a second spell with the new object")
		}
		// The second copy, under another name so the legend rule (CR 704.5j)
		// takes neither.
		b.c.name += " II"
		b.src = b.push(b.me)
		b.mustCast(b.me, b.src, "with a second copy")
		b.resolve()
		b.mustRefuse(b.me, b.src, "both uses are spent")
	})
}

// The count survives a save, on the stack and off it, and starts over with the
// next turn it may be used on.
func TestOnceEachTurnPermissionSavedAndNextTurn(t *testing.T) {
	eachCastUse(t, func(b *castTable) {
		b.mustCast(b.me, b.src, "the first spell")
		restore := func() {
			b.g = effectstest.RestoreThroughJSON(b.t, b.g)
			b.seats()
		}
		restore()
		b.mustRefuse(b.me, b.src, "restored with the first on the stack")
		b.resolve()
		restore()
		b.mustRefuse(b.me, b.src, "restored after it resolved")

		b.turnOf(1)
		if b.c.anyTurn {
			b.mustCast(b.me, b.src, "on the next player's turn")
			b.resolve()
			b.mustRefuse(b.me, b.src, "a second on that turn")
		} else {
			b.mustRefuse(b.me, b.src, "on another player's turn")
		}
		b.turnOf(0)
		b.mustCast(b.me, b.src, "on your next turn")
		b.resolve()
		b.mustRefuse(b.me, b.src, "a second on your next turn")
	})
}
