package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap9_h042_cards_test.go — S82 GAP9 batch h042 (owner answer Q25 (b)): the
// token-reaching art cards, on the token illustrations added to the art tags.
// Knight of the Kitchen Sink (loose lips), Sly Spy x2, Don't Try This at Home.

const (
	h042Knight     = "2e4009bf-6afc-43b6-8812-1f1d3b20d8e2"
	h042SpyRight   = "8ca76d15-a3b8-424e-920a-66d28da6ef62"
	h042SpyLeft    = "25aa7281-faf7-44a0-8969-112f40419796"
	h042DontTryOID = "850e5010-9cd1-42bf-9309-14058714cc75"
)

func h042Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// h042Art is a printing whose art is known to show `tags` (none for a known
// artwork that shows nothing).
func h042Art(tags ...string) *game.PrintedFacts {
	return &game.PrintedFacts{IllustrationID: uuid.NewString(), ArtTagged: true, ArtTags: tags}
}

// h042Creature puts a 2/2 with that printing on the battlefield.
func h042Creature(g *game.Game, owner uuid.UUID, name string, p *game.PrintedFacts) uuid.UUID {
	id := effectstest.B12Creature(g, owner, name, "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
			c.Printed = p
		}
	})
	return id
}

// h042TokenArt draws every token with one printing whose art shows `tags`
// (known), for the rest of the test; printing "" draws tokens with no art.
func h042TokenArt(t *testing.T, printing string, tags ...string) {
	t.Helper()
	prevResolver, prevTags := game.TokenArtResolver, game.PrintingArtTags
	t.Cleanup(func() { game.TokenArtResolver, game.PrintingArtTags = prevResolver, prevTags })
	game.TokenArtResolver = func(game.TokenArtRequest) string { return printing }
	game.PrintingArtTags = func(id string) (string, []string, bool) {
		if id != printing {
			return "", nil, false
		}
		return "ill-" + printing, tags, true
	}
}

// h042Token creates one 2/2 creature token for `owner`.
func h042Token(t *testing.T, g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	g.WithWriteLock(func() {
		made, err := g.CreateTokensForEffect(owner, game.Card{Name: name, TypeLine: "Token Creature — " + name, Power: 2, Toughness: 2}, 1, game.TokenEntryOptions{})
		if err != nil || len(made) != 1 {
			t.Fatalf("create token: %v %v", made, err)
		}
		id = made[0]
	})
	return id
}

func TestH042CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		h042Knight: "Knight of the Kitchen Sink", h042SpyRight: "Sly Spy", h042SpyLeft: "Sly Spy",
		h042DontTryOID: "Don't Try This at Home",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s (%s) is not in the catalog", name, oracle)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", oracle, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- Knight of the Kitchen Sink (loose lips) --------------------------------

func h042Knight2(g *game.Game, owner uuid.UUID) uuid.UUID {
	knight := effectstest.PushCatalogPermanent(g, owner, "Knight of the Kitchen Sink", "Artifact Creature — Cyborg Knight", h042Knight, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, knight)
		c.Power, c.Toughness = 2, 2
	})
	return knight
}

func TestH042KnightIsAFirstStrikerWithProtectionFromLooseLips(t *testing.T) {
	g, me, _ := h042Table(t)
	knight := h042Knight2(g, me.ID)
	for _, kw := range []string{"first strike", "protection from loose lips"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, knight, kw) {
			t.Errorf("no %q", kw)
		}
	}
	q, ok := game.ParseProtectionQuality("protection from loose lips")
	if !ok || q.Kind != game.ProtectionQualityArtTag || q.Value != "open-mouth" {
		t.Fatalf("parsed %+v %v", q, ok)
	}
	for _, tc := range []struct {
		name string
		ch   game.Characteristic
		want bool
	}{
		{"an open mouth", game.Characteristic{SourceArtTagged: true, SourceArtTags: []string{"fire", "open-mouth"}}, true},
		{"a closed mouth", game.Characteristic{SourceArtTagged: true, SourceArtTags: []string{"fire"}}, false},
		{"unknown art", game.Characteristic{}, false},
	} {
		if got := q.Matches(&tc.ch); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestH042KnightIsProtectedFromOpenMouthedSourcesDamageAndTargets(t *testing.T) {
	for _, tc := range []struct {
		name      string
		p         *game.PrintedFacts
		protected bool
	}{
		{"open mouth", h042Art("open-mouth", "teeth"), true},
		{"known, no open mouth", h042Art("sword"), false},
		{"unknown art", &game.PrintedFacts{IllustrationID: uuid.NewString()}, false},
		{"no printing", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp := h042Table(t)
			knight := h042Knight2(g, me.ID)
			src := h042Creature(g, opp.ID, "Source", tc.p)
			effectstest.Pr6Damage(t, g, src, knight, 1)
			if dealt := effectstest.Pr6Marked(g, knight) > 0; dealt == tc.protected {
				t.Errorf("damage dealt=%v, protected=%v", dealt, tc.protected)
			}
			var targetable bool
			g.WithWriteLock(func() {
				kc := effectstest.FindBattlefieldCardForTest(g, knight)
				sc := effectstest.FindBattlefieldCardForTest(g, src)
				targetable = game.CanBeTargetedBy(kc, game.ZoneBattlefield, game.SourceObject(opp.ID, sc))
			})
			if targetable == tc.protected {
				t.Errorf("targetable=%v, protected=%v", targetable, tc.protected)
			}
		})
	}
}

// A token is judged by the art it is drawn with; one with no printed art has
// no open mouth.
func TestH042KnightReadsATokensArt(t *testing.T) {
	for _, tc := range []struct {
		name      string
		printing  string
		tags      []string
		protected bool
	}{
		{"a token drawn with an open mouth", uuid.NewString(), []string{"open-mouth"}, true},
		{"a token drawn with a shut mouth", uuid.NewString(), []string{"fang"}, false},
		{"a token with no printed art", "", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h042TokenArt(t, tc.printing, tc.tags...)
			g, me, opp := h042Table(t)
			knight := h042Knight2(g, me.ID)
			tok := h042Token(t, g, opp.ID, "Goblin")
			effectstest.Pr6Damage(t, g, tok, knight, 1)
			if dealt := effectstest.Pr6Marked(g, knight) > 0; dealt == tc.protected {
				t.Errorf("damage dealt=%v, protected=%v", dealt, tc.protected)
			}
		})
	}
}

func TestH042KnightCantBeBlockedByAnOpenMouth(t *testing.T) {
	g, me, opp := h042Table(t)
	knight := h042Knight2(g, me.ID)
	mouth := h042Creature(g, opp.ID, "Mouth", h042Art("open-mouth"))
	shut := h042Creature(g, opp.ID, "Shut", h042Art())
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(knight, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	effectstest.BrRefusal(t, g.DeclareBlocker(mouth, knight), game.BlockReasonProtection)
	if err := g.DeclareBlocker(shut, knight); err != nil {
		t.Errorf("a creature with a shut mouth was refused: %v", err)
	}
}

// A source that has left is judged by its art as it last existed.
func TestH042KnightIsProtectedFromADepartedOpenMouth(t *testing.T) {
	g, me, opp := h042Table(t)
	knight := h042Knight2(g, me.ID)
	src := h042Creature(g, opp.ID, "Source", h042Art("open-mouth"))
	effectstest.P1Destroy(t, g, src)
	if _, ok := effectstest.BattlefieldCard(g, src); ok {
		t.Fatal("the source did not die")
	}
	effectstest.Pr6Damage(t, g, src, knight, 1)
	if effectstest.Pr6Marked(g, knight) != 0 {
		t.Error("an open-mouthed source that has since left dealt damage")
	}
}

// --- Sly Spy -----------------------------------------------------------------

// h042SpyHits attacks with a Sly Spy until it deals combat damage, and
// returns the creatures its trigger offers as targets (nil when it offers
// none, so the trigger has no target and is removed).
func h042SpyHits(t *testing.T, g *game.Game, me, opp *game.Player, spy uuid.UUID) *game.PendingChoice {
	t.Helper()
	effectstest.DeclareAttack(t, g, opp.ID, spy)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	return effectstest.LatestPickTarget(g, me.ID)
}

func TestH042SlySpyDestroysOnlyACreatureFacingItsWay(t *testing.T) {
	for _, tc := range []struct {
		oracle, right, wrong string
	}{
		{h042SpyRight, "facing-right", "facing-left"},
		{h042SpyLeft, "facing-left", "facing-right"},
	} {
		t.Run(tc.right, func(t *testing.T) {
			h042TokenArt(t, "") // tokens with no printed art
			g, me, opp := h042Table(t)
			spy := effectstest.B12Push(g, me.ID, "Sly Spy", "Creature — Human Spy", tc.oracle, 2, 2)
			facing := h042Creature(g, opp.ID, "Facing", h042Art(tc.right, "open-mouth"))
			away := h042Creature(g, opp.ID, "Away", h042Art(tc.wrong))
			faceless := h042Creature(g, opp.ID, "Faceless", h042Art())
			unknown := h042Creature(g, opp.ID, "Unknown", &game.PrintedFacts{IllustrationID: uuid.NewString()})
			artless := h042Token(t, g, opp.ID, "Spirit")
			p := h042SpyHits(t, g, me, opp, spy)
			if p == nil {
				t.Fatal("the combat damage trigger asked for no target")
			}
			if !effectstest.HasID(p.PickTargetCards, facing) {
				t.Errorf("the creature %s is not offered", tc.right)
			}
			for name, id := range map[string]uuid.UUID{"facing the other way": away, "faceless": faceless, "unknown art": unknown, "an artless token": artless} {
				if effectstest.HasID(p.PickTargetCards, id) {
					t.Errorf("a creature %s is offered", name)
				}
			}
			effectstest.PickCard(t, g, me.ID, facing)
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
			effectstest.PassPriorityAroundTable(t, g)
			if g.Battlefield.Contains(facing) {
				t.Error("the creature facing its way survived")
			}
			for _, id := range []uuid.UUID{away, faceless, unknown, artless} {
				if !g.Battlefield.Contains(id) {
					t.Error("another creature was destroyed")
				}
			}
		})
	}
}

// A token drawn with art facing the right way is a legal target, and the
// trigger may be declined.
func TestH042SlySpyReachesATokenAndMayDecline(t *testing.T) {
	h042TokenArt(t, uuid.NewString(), "facing-right")
	g, me, opp := h042Table(t)
	spy := effectstest.B12Push(g, me.ID, "Sly Spy", "Creature — Human Spy", h042SpyRight, 2, 2)
	tok := h042Token(t, g, opp.ID, "Soldier")
	p := h042SpyHits(t, g, me, opp, spy)
	if p == nil || !effectstest.HasID(p.PickTargetCards, tok) {
		t.Fatal("the token drawn facing right is not offered")
	}
	effectstest.PickCard(t, g, me.ID, tok)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(tok) {
		t.Error("declining the trigger still destroyed the token")
	}
}

// --- Don't Try This at Home ---------------------------------------------------

func h042DontTry(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, owner, "Don't Try This at Home", "Enchantment", h042DontTryOID, false)
}

func h042DamagePlayer(t *testing.T, g *game.Game, source, player uuid.UUID, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(source, player, n); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
}

func TestH042DontTryAddsOneToAHotSourceYouControl(t *testing.T) {
	for _, tc := range []struct {
		name  string
		p     *game.PrintedFacts
		mine  bool
		extra int
	}{
		{"your hot source", h042Art("fire", "hot"), true, 1},
		{"your source, not hot", h042Art("water"), true, 0},
		{"your source, unknown art", &game.PrintedFacts{IllustrationID: uuid.NewString()}, true, 0},
		{"your source, no printing", nil, true, 0},
		{"an opponent's hot source", h042Art("hot"), false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp := h042Table(t)
			h042DontTry(g, me.ID)
			owner := me.ID
			if !tc.mine {
				owner = opp.ID
			}
			src := h042Creature(g, owner, "Source", tc.p)
			victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 0, 9)
			effectstest.Pr6Damage(t, g, src, victim, 2)
			if got := effectstest.Pr6Marked(g, victim); got != 2+tc.extra {
				t.Errorf("a permanent was dealt %d, want %d", got, 2+tc.extra)
			}
			life := effectstest.LifeOf(g, opp.ID)
			h042DamagePlayer(t, g, src, opp.ID, 2)
			if got := life - effectstest.LifeOf(g, opp.ID); got != 2+tc.extra {
				t.Errorf("a player was dealt %d, want %d", got, 2+tc.extra)
			}
		})
	}
}

// A token is hot when the art it is drawn with is; one with no printed art
// is not.
func TestH042DontTryReadsATokensArt(t *testing.T) {
	for _, tc := range []struct {
		name     string
		printing string
		tags     []string
		extra    int
	}{
		{"a token drawn hot", uuid.NewString(), []string{"explosion", "hot"}, 1},
		{"a token drawn cold", uuid.NewString(), []string{"water"}, 0},
		{"a token with no printed art", "", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h042TokenArt(t, tc.printing, tc.tags...)
			g, me, opp := h042Table(t)
			h042DontTry(g, me.ID)
			tok := h042Token(t, g, me.ID, "Elemental")
			life := effectstest.LifeOf(g, opp.ID)
			h042DamagePlayer(t, g, tok, opp.ID, 3)
			if got := life - effectstest.LifeOf(g, opp.ID); got != 3+tc.extra {
				t.Errorf("dealt %d, want %d", got, 3+tc.extra)
			}
		})
	}
}

// Two copies each add one (CR 616.1: each replacement applies once).
func TestH042TwoDontTrysAddTwo(t *testing.T) {
	g, me, opp := h042Table(t)
	h042DontTry(g, me.ID)
	h042DontTry(g, me.ID)
	src := h042Creature(g, me.ID, "Source", h042Art("hot"))
	life := effectstest.LifeOf(g, opp.ID)
	h042DamagePlayer(t, g, src, opp.ID, 1)
	if got := life - effectstest.LifeOf(g, opp.ID); got != 3 {
		t.Errorf("dealt %d, want 3", got)
	}
}

func TestH042DontTrySacrificeDealsTwiceTheHotCardsInYourGraveyard(t *testing.T) {
	g, me, opp := h042Table(t)
	dont := h042DontTry(g, me.ID)
	for i, p := range []*game.PrintedFacts{h042Art("hot"), h042Art("fire", "hot"), h042Art("water"), {IllustrationID: uuid.NewString()}, nil} {
		effectstest.PushGraveyardMaterial(me, game.Card{InstanceID: uuid.New(), Name: "Card " + string(rune('A'+i)), TypeLine: "Sorcery",
			Owner: me.ID, Controller: me.ID, Printed: p})
	}
	// An opponent's hot card does not count.
	effectstest.PushGraveyardMaterial(opp, game.Card{InstanceID: uuid.New(), Name: "Their Fire", TypeLine: "Instant",
		Owner: opp.ID, Controller: opp.ID, Printed: h042Art("hot")})
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Giant", 9, 9)
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.ActivateCatalogAbility(me.ID, dont, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}}); err == nil {
		t.Fatal("the ability was activated with {R} for {1}{R}")
	}
	if !g.Battlefield.Contains(dont) {
		t.Fatal("a refused activation sacrificed the enchantment")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, dont, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(dont) || !me.Graveyard.Contains(dont) {
		t.Fatal("the enchantment was not sacrificed")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.Pr6Marked(g, victim); got != 4 {
		t.Errorf("the target was dealt %d, want 4 (two hot cards)", got)
	}
}
