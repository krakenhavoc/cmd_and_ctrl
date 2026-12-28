package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 801.11 (#9609) for the count families em12 moved off the census
// list: "If a spell or ability requires information from the game, it
// gets only information from within its controller's range of
// influence." As in TestEmperorSharedCountHelpersCountOnlyWithinRange,
// one matching permanent sits on every seat of a six-seat Emperor table
// and seat 0, a general with range 1, sees its own and seats 1 and 5.
// Off the variant every helper counts the whole table, as printed.

// rangeSeats are the seats a general on seat 0 sees.
var rangeSeats = []int{0, 1, 5}

// familyCase is one moved family. put dresses each seat's permanent;
// setup, when set, runs after they are on the battlefield (to attach
// them, or to point them at a player); count reads the helper as viewer
// would. A family that counts only opponents' permanents says so.
type familyCase struct {
	name      string
	put       func(c *game.Card)
	setup     func(g *game.Game, viewer uuid.UUID) uuid.UUID
	count     func(g *game.Game, viewer, setupID uuid.UUID) int
	opponents bool
}

func plain(*game.Card) {}

// attachAllTo puts a host for viewer on the battlefield and attaches
// every counted permanent to it.
func attachAllTo(g *game.Game, viewer uuid.UUID) uuid.UUID {
	host := uuid.New()
	g.Battlefield.PushTop(game.Card{
		InstanceID: host, Name: "Host", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: viewer, Controller: viewer,
	})
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Name == "Counted" {
			c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
		}
	}
	return host
}

// attackAll has every counted permanent attack viewer, or a player when
// viewer is attacked by its own (any non-nil target marks an attacker).
func attackAll(g *game.Game, viewer uuid.UUID) uuid.UUID {
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Name == "Counted" {
			c.AttackingTarget = viewer
		}
	}
	return uuid.Nil
}

// sourceFor puts a "Source" permanent for viewer on the battlefield, not
// itself counted by an "other" count.
func sourceFor(typeLine string) func(g *game.Game, viewer uuid.UUID) uuid.UUID {
	return func(g *game.Game, viewer uuid.UUID) uuid.UUID {
		id := uuid.New()
		g.Battlefield.PushTop(game.Card{
			InstanceID: id, Name: "Source", TypeLine: typeLine,
			Power: 1, Toughness: 1, Owner: viewer, Controller: viewer,
		})
		return id
	}
}

func lookupBF(g *game.Game, id uuid.UUID) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == id {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

func aura(c *game.Card)      { c.TypeLine = "Enchantment — Aura" }
func equipment(c *game.Card) { c.TypeLine = "Artifact — Equipment" }

func familyCases() []familyCase {
	return []familyCase{
		// Attachments to one permanent.
		{name: "B18AurasAttachedTo (Kor Spiritdancer, Evershrike, Kestia and 8 more)", put: aura, setup: attachAllTo,
			count: func(g *game.Game, v, host uuid.UUID) int { return effects.B18AurasAttachedTo(g, v, host) }},
		{name: "Cmdr2B19AurasAttachedTo (Thran Golem, Timber Paladin and 2 more)", put: aura, setup: attachAllTo,
			count: func(g *game.Game, v, host uuid.UUID) int { return effects.Cmdr2B19AurasAttachedTo(g, v, host) }},
		{name: "OldB572AurasAttachedTo (Gatherer of Graces)", put: aura, setup: attachAllTo,
			count: func(g *game.Game, v, host uuid.UUID) int { return effects.OldB572AurasAttachedTo(g, v, host) }},
		{name: "S82AfrB08EquipmentAttachedTo (Bruenor, Goblin Gaveleer, Loxodon Punisher and 2 more)", put: equipment, setup: attachAllTo,
			count: func(g *game.Game, v, host uuid.UUID) int { return effects.S82AfrB08EquipmentAttachedTo(g, v, host) }},
		{name: "S82SncEquipmentAttachedTo (Balan, Brass Knuckles)", put: equipment, setup: attachAllTo,
			count: func(g *game.Game, v, host uuid.UUID) int { return effects.S82SncEquipmentAttachedTo(g, v, host) }},
		{name: "GapB105AurasAndEquipmentAttached (Champion of the Flame)", put: aura, setup: attachAllTo,
			count: func(g *game.Game, _, host uuid.UUID) int {
				return effects.GapB105AurasAndEquipmentAttached(g, lookupBF(g, host))
			}},

		// Counts over the whole board.
		{name: "Cmdr2B19AurasOnTheBattlefield (Aura Gnarlid)", put: aura,
			count: func(g *game.Game, v, _ uuid.UUID) int { return effects.Cmdr2B19AurasOnTheBattlefield(g, v) }},
		{name: "S82OldB523CreaturesOnTheBattlefield (Altar Golem)", put: plain,
			count: func(g *game.Game, v, _ uuid.UUID) int { return effects.S82OldB523CreaturesOnTheBattlefield(g, v) }},
		{name: "S82OldB565SnowPermanentsOnTheBattlefield (Rimefeather Owl)", put: func(c *game.Card) { c.TypeLine = "Snow Creature — Bear" },
			count: func(g *game.Game, v, _ uuid.UUID) int { return effects.S82OldB565SnowPermanentsOnTheBattlefield(g, v) }},
		{name: "OldB664CreaturesOfColorOnTheBattlefield (Yavimaya Kavu)", put: func(c *game.Card) { c.Colors = []string{"G"} },
			count: func(g *game.Game, v, _ uuid.UUID) int {
				return effects.OldB664CreaturesOfColorOnTheBattlefield(g, v, "G")
			}},
		{name: "OldB826GreenCreatures (An-Havva Constable)", put: func(c *game.Card) { c.Colors = []string{"G"} },
			count: func(g *game.Game, v, _ uuid.UUID) int { return effects.OldB826GreenCreatures(g, v) }},
		{name: "S82OldB744DauthiWarlordPower (Dauthi Warlord)", put: func(c *game.Card) { c.Keywords = []string{"shadow"} },
			count: func(g *game.Game, v, _ uuid.UUID) int { return effects.S82OldB744DauthiWarlordPower(g, v) }},
		{name: "NonlandPermanentsNamedWithLetter (Monkey Monkey Monkey)", put: plain,
			count: func(g *game.Game, v, _ uuid.UUID) int { return effects.NonlandPermanentsNamedWithLetter(g, v, "C") }},
		{name: "OldB755CreaturesOnTheBattlefieldOtherThan (Mogg Squad)", put: plain, setup: sourceFor("Enchantment"),
			count: func(g *game.Game, _, src uuid.UUID) int {
				return effects.OldB755CreaturesOnTheBattlefieldOtherThan(g, lookupBF(g, src))
			}},
		{name: "OtherEnchantmentsOnTheBattlefield", put: func(c *game.Card) { c.TypeLine = "Enchantment" }, setup: sourceFor("Creature — Bear"),
			count: func(g *game.Game, _, src uuid.UUID) int {
				return effects.OtherEnchantmentsOnTheBattlefield(g, lookupBF(g, src))
			}},
		{name: "OldD025SharedCreatureTypeCount (Alpha Status)", put: plain, setup: sourceFor("Creature — Bear"),
			count: func(g *game.Game, v, host uuid.UUID) int {
				return effects.OldD025SharedCreatureTypeCount(g, v, lookupBF(g, host))
			}},
		{name: "GapB63CountersAmongPlayersAndPermanents", put: func(c *game.Card) { c.Counters = map[string]int{game.CounterPlusOne: 1} },
			count: func(g *game.Game, v, _ uuid.UUID) int {
				return effects.GapB63CountersAmongPlayersAndPermanents(game.CostQuery{Game: g, Controller: v})
			}},

		// Attacking creatures.
		{name: "S82BroB20AttackingCreatures (Mishra, Fumiko)", put: plain, setup: attackAll,
			count: func(g *game.Game, v, _ uuid.UUID) int { return effects.S82BroB20AttackingCreatures(g, v) }},
		{name: "AfrB18TotalPowerOfAttackingCreatures (Klauth)", put: plain, setup: attackAll,
			count: func(g *game.Game, v, _ uuid.UUID) int { return effects.AfrB18TotalPowerOfAttackingCreatures(g, v) }},
		{name: "S82OldB545OtherAttackingOfSubtype (Cenn's Heir)", put: plain, setup: attackAll,
			count: func(g *game.Game, v, _ uuid.UUID) int {
				return effects.S82OldB545OtherAttackingOfSubtype(g, v, uuid.New(), "Bear")
			}},
		{name: "TrekB46AttackingNonFaerieCreatures", put: plain, setup: func(g *game.Game, v uuid.UUID) uuid.UUID {
			attackAll(g, v)
			return sourceFor("Creature — Faerie")(g, v)
		},
			count: func(g *game.Game, _, src uuid.UUID) int {
				return effects.TrekB46AttackingNonFaerieCreatures(g, lookupBF(g, src))
			}},

		// Opponents' permanents.
		{name: "HobB7ArtifactsByOpponents (Viridian Lorebearers, Sardian Avenger and 2 more)", put: func(c *game.Card) { c.TypeLine = "Artifact Creature — Golem" }, opponents: true,
			count: func(g *game.Game, v, _ uuid.UUID) int { return effects.HobB7ArtifactsByOpponents(g, v) }},
		{name: "GapB82OpponentCreaturesWithPower4", put: func(c *game.Card) { c.Power = 4 }, opponents: true,
			count: func(g *game.Game, v, _ uuid.UUID) int {
				return effects.GapB82OpponentCreaturesWithPower4(game.CostQuery{Game: g, Controller: v})
			}},
		{name: "S82OldB862OpponentsPermanentsCount (Angry Mob)", put: plain, opponents: true,
			count: func(g *game.Game, v, _ uuid.UUID) int {
				return effects.S82OldB862OpponentsPermanentsCount(g, v, game.Card.IsCreature)
			}},
		{name: "S82BnsB51CowardsOpponentsControl", put: func(c *game.Card) { c.TypeLine = "Creature — Coward" }, opponents: true, setup: sourceFor("Creature — Goblin"),
			count: func(g *game.Game, _, src uuid.UUID) int {
				return effects.S82BnsB51CowardsOpponentsControl(g, lookupBF(g, src))
			}},
	}
}

// wantSeen is how many of the counted permanents viewer (seat 0) should
// count: those on the seats it sees, or on every seat off the variant,
// less its own and its teammates' for an opponents-only family.
func wantSeen(g *game.Game, fc familyCase, emperor bool) int {
	v := g.Seats[0].ID
	n := 0
	for i, p := range g.Seats {
		if emperor && !containsSeat(rangeSeats, i) {
			continue
		}
		if fc.opponents && !g.IsOpponent(v, p.ID) {
			continue
		}
		n++
	}
	return n
}

func containsSeat(seats []int, i int) bool {
	for _, s := range seats {
		if s == i {
			return true
		}
	}
	return false
}

func readFamily(g *game.Game, fc familyCase) int {
	v := g.Seats[0].ID
	pushCounted(g, fc.put)
	var id uuid.UUID
	if fc.setup != nil {
		id = fc.setup(g, v)
	}
	var n int
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		n = fc.count(g, v, id)
	})
	return n
}

func TestEmperorMovedCountFamiliesCountOnlyWithinRange(t *testing.T) {
	for _, fc := range familyCases() {
		t.Run(fc.name, func(t *testing.T) {
			g := effectstest.NewEmperorCatalogGame(t)
			want := wantSeen(g, fc, true)
			if got := readFamily(g, fc); got != want {
				t.Errorf("a general on seat 0 counts %d, want %d (the seats it sees)", got, want)
			}
			ffa := effectstest.NewCatalogGame(t)
			want = wantSeen(ffa, fc, false)
			if got := readFamily(ffa, fc); got != want {
				t.Errorf("a free-for-all table counts %d, want %d", got, want)
			}
		})
	}
}

// TestEmperorComparisonsOfBoardsSeeOnlyWithinRange covers the families
// that compare players' boards ("if an opponent controls more lands than
// you", "the player who controls the most creatures"). Seat 3 is out of
// seat 0's range and holds the most: at the Emperor table seat 0 can't
// see it, so the comparison comes out as if it held none. Off the
// variant it decides the comparison, as printed.
func TestEmperorComparisonsOfBoardsSeeOnlyWithinRange(t *testing.T) {
	type cmp struct {
		name string
		put  string // the type line of what seat 3 holds
		read func(g *game.Game, v, far uuid.UUID) bool
		// emperor and ffa are the answers at each table.
		emperor, ffa bool
		far          int // how many seat 3 holds; 3 when zero
	}
	land := "Basic Land — Forest"
	creature := "Creature — Wizard"
	cases := []cmp{
		{"B05OpponentControlsMoreLands (Knight of the White Orchid and 5 more)", land,
			func(g *game.Game, v, _ uuid.UUID) bool { return effects.B05OpponentControlsMoreLands(g, v) }, false, true, 0},
		{"AnOpponentHasMoreLands (Loyal Warhound, Stoic Farmer, Discerning Financier)", land,
			func(g *game.Game, v, _ uuid.UUID) bool { return effects.AnOpponentHasMoreLands(g, v) }, false, true, 0},
		{"B11OpponentControlsMoreThanYou (Keeper of the Accord, Tithe, Gift of Estates and 6 more)", land,
			func(g *game.Game, v, far uuid.UUID) bool {
				return effects.B11OpponentControlsMoreThanYou(g, v, far, game.Card.IsLand)
			}, false, true, 0},
		{"B11OpponentControlsCreatures (Defense of the Heart)", creature,
			func(g *game.Game, v, _ uuid.UUID) bool { return effects.B11OpponentControlsCreatures(g, v, 3) }, false, true, 0},
		{"OldB750AnOpponentControlsTwoOrMoreCreatures (Walking Dream)", creature,
			func(g *game.Game, v, _ uuid.UUID) bool {
				return effects.OldB750AnOpponentControlsTwoOrMoreCreatures(g, v)
			}, false, true, 0},
		{"OldB718ControlsMoreLandsThanEachOtherPlayer (Rivalry)", land,
			func(g *game.Game, v, _ uuid.UUID) bool {
				// Seat 0 holds two lands: more than each player it sees.
				return effects.OldB718ControlsMoreLandsThanEachOtherPlayer(g, v, v)
			}, true, false, 0},
		{"OldB680MostCreatures (Wild Mammoth)", creature,
			func(g *game.Game, v, far uuid.UUID) bool { return effects.OldB680MostCreatures(g, v) == far }, false, true, 0},
		{"PlayerWithMostPermanentsOfType (Thoughtbound Primoc)", creature,
			func(g *game.Game, v, far uuid.UUID) bool {
				return effects.PlayerWithMostPermanentsOfType(g, v, "Wizard") == far
			}, false, true, 0},
		{"B40CatchUpDualCondition (the Turbulent lands)", land,
			func(g *game.Game, v, _ uuid.UUID) bool {
				// Opponents control eight or more lands only when seat 3's
				// eight are seen.
				return effects.B40CatchUpDualCondition()(g, v)
			}, false, true, 8},
	}
	// Seat 0 holds two, seat 3 the most, and seats 4 and 5 (on the
	// Emperor table) one each. Seat 5 is the only opponent seat 0 sees
	// there; at the four-seat free-for-all table every other seat is an
	// opponent and seen.
	setup := func(g *game.Game, typeLine string, farN int) (v, far uuid.UUID) {
		v, far = g.Seats[0].ID, g.Seats[3].ID
		push := func(owner uuid.UUID, n int) {
			for range n {
				g.Battlefield.PushTop(game.Card{
					InstanceID: uuid.New(), Name: "Compared", TypeLine: typeLine,
					Power: 1, Toughness: 1, Owner: owner, Controller: owner,
				})
			}
		}
		push(v, 2)
		push(far, farN)
		for i := 4; i < len(g.Seats); i++ {
			push(g.Seats[i].ID, 1)
		}
		return v, far
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, table := range []struct {
				name string
				g    *game.Game
				want bool
			}{
				{"Emperor", effectstest.NewEmperorCatalogGame(t), tc.emperor},
				{"free-for-all", effectstest.NewCatalogGame(t), tc.ffa},
			} {
				g := table.g
				farN := tc.far
				if farN == 0 {
					farN = 3
				}
				v, far := setup(g, tc.put, farN)
				var got bool
				g.WithWriteLock(func() {
					g.RecomputeLayersIfStaleLocked()
					got = tc.read(g, v, far)
				})
				if got != table.want {
					t.Errorf("%s table: got %v, want %v", table.name, got, table.want)
				}
			}
		})
	}
}

// TestEmperorMovedStaticsAndEffectsCountOnlyWithinRange checks statics
// and a resolving effect from the moved families and card rows through
// the catalog: Pestilence Rats ("power equal to the number of other Rats
// on the battlefield"), Gaea's Avenger ("1 plus the number of artifacts
// your opponents control"), Relentless Rats ("+1/+1 for each other
// creature on the battlefield named Relentless Rats") and Sliver Legion
// ("+1/+1 for each other Sliver on the battlefield") are layer passes;
// Aurochs Herd's pump ("+1/+0 for each other attacking Aurochs")
// resolves from a stack item. Each counted card has power 1, and so does
// the counting card before its own count.
func TestEmperorMovedStaticsAndEffectsCountOnlyWithinRange(t *testing.T) {
	const (
		pestilenceRats = "bc6449c8-f0cd-4c07-8acf-436f97e8bbb2"
		gaeasAvenger   = "a4b60080-3f80-4aeb-8bd9-7953e77aaf75"
		relentlessRats = "104ea189-14cd-420f-afdc-57b0f827ab8e"
		sliverLegion   = "47657df2-0e58-46c8-87e2-cc752708a612"
	)
	type tc struct {
		name, oracle, cardName, typeLine string
		put                              func(c *game.Card)
		opponents                        bool
		power                            func(seen int) int
	}
	typed := func(typeLine string) func(c *game.Card) {
		return func(c *game.Card) { c.TypeLine = typeLine }
	}
	statics := []tc{
		{"S82OldB843PestilenceRatsPower (Pestilence Rats)", pestilenceRats, "Pestilence Rats", "Creature — Rat",
			typed("Creature — Rat"), false, func(n int) int { return n }},
		{"OldB888GaeasAvengerPT (Gaea's Avenger)", gaeasAvenger, "Gaea's Avenger", "Creature — Treefolk",
			typed("Artifact"), true, func(n int) int { return 1 + n }},
		{"Relentless Rats (card row)", relentlessRats, "Relentless Rats", "Creature — Rat",
			func(c *game.Card) { c.Name = "Relentless Rats"; c.TypeLine = "Creature — Rat" }, false, func(n int) int { return 1 + n }},
		{"Sliver Legion (card row)", sliverLegion, "Sliver Legion", "Legendary Creature — Sliver",
			typed("Creature — Sliver"), false, func(n int) int { return 1 + n }},
	}
	for _, s := range statics {
		t.Run(s.name, func(t *testing.T) {
			for _, emperor := range []bool{true, false} {
				var g *game.Game
				if emperor {
					g = effectstest.NewEmperorCatalogGame(t)
				} else {
					g = effectstest.NewCatalogGame(t)
				}
				fc := familyCase{opponents: s.opponents}
				pushCounted(g, s.put)
				id := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, s.cardName, s.typeLine, s.oracle, false)
				want := s.power(wantSeen(g, fc, emperor))
				if got := effectstest.LayeredCard(t, g, id).CurrentPower(); got != want {
					t.Errorf("emperor=%v: power %d, want %d", emperor, got, want)
				}
			}
		})
	}

	t.Run("OldB560PumpPerOtherAttackingAurochs (Aurochs Herd, Aurochs)", func(t *testing.T) {
		for _, emperor := range []bool{true, false} {
			var g *game.Game
			if emperor {
				g = effectstest.NewEmperorCatalogGame(t)
			} else {
				g = effectstest.NewCatalogGame(t)
			}
			v := g.Seats[0].ID
			pushCounted(g, func(c *game.Card) { c.TypeLine = "Creature — Aurochs" })
			attackAll(g, v)
			src := sourceFor("Creature — Aurochs")(g, v)
			lookupBF(g, src).AttackingTarget = g.Seats[1].ID
			item := &game.StackItem{ID: uuid.New(), Kind: game.StackItemTriggered, SourceCardID: src, Controller: v}
			var err error
			g.WithWriteLock(func() {
				g.RecomputeLayersIfStaleLocked()
				err = effects.OldB560PumpPerOtherAttackingAurochs("Aurochs — +1/+0 for each other attacking Aurochs")(g, item)
			})
			if err != nil {
				t.Fatal(err)
			}
			want := 1 + wantSeen(g, familyCase{}, emperor)
			if got := effectstest.LayeredCard(t, g, src).CurrentPower(); got != want {
				t.Errorf("emperor=%v: power %d, want %d", emperor, got, want)
			}
		}
	})
}
