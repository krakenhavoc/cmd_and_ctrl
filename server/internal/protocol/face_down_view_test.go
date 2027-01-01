package protocol

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// face_down_view_test.go — #95. A card the viewer does not know must
// reach them as game state and nothing else. Before this file the
// redaction zeroed the name, the costs and the faces, and left every
// field that is read off the same card text: the catalog flag, the
// target prompt, the mana abilities, the impulse grant. A face-down
// Forest that Necropotence exiled told the whole table it tapped for
// {G}.
//
// Two tests. The first is the real shape end to end: the engine's own
// face-down exile, projected for every seat. The second is the table
// the fix is actually pinned by: every zone a card can be projected
// out of, crossed with every kind of viewer, against a CardView with
// every field populated, so a field added to CardView later is
// redacted-or-allowlisted by construction rather than by memory.

// redactedCardKeys is every JSON key an unknown card may carry. Each
// one describes the game around the card, not the card: who owns and
// controls it, whether it is tapped, the damage on it, the combat
// declarations and attachments that name it, and where it sits.
// `name` is here only because the field has no omitempty; its value
// is checked separately.
var redactedCardKeys = map[string]bool{
	"instance_id":   true,
	"name":          true,
	"owner":         true,
	"controller":    true,
	"tapped":        true,
	"damage_marked": true,
	// #667: a regeneration shield is a fact about what happens to the
	// permanent next, not about which card it is. A face-down
	// creature with a shield on it is something the table has to be
	// able to see before deciding whether removal is worth casting.
	"regeneration_shields": true,
	// #9010: so is the umbra armor of the Auras attached to it: the
	// Auras are public, and the count says nothing about the card.
	"umbra_armor": true,
	// ADR 0108: "exiled if it dies this turn" names the effect's
	// source (Lava Coil), and "can't be regenerated this turn" is a
	// bit — both facts about what killing the permanent does, like a
	// shield, and neither says which card it is.
	"exiled_if_it_dies":   true,
	"cant_be_regenerated": true,
	// #6530: "detained by Lavinia of the Tenth" names the detainer, a
	// public effect in front of the table, and says nothing about which
	// card the permanent is (a face-down creature can be detained).
	"detained_by": true,
	// ADR 0187 §4: "assigns no combat damage this turn", a bit like the
	// regeneration mark above.
	"assigns_no_combat_damage": true,
	// #7610: how much combat damage a standing prevention lets through, a
	// fact about a public permanent, like the bit above.
	"combat_damage_limit": true,
	// #4692: "can't have counters put on it" is a bit another permanent
	// (Blossombind) puts there in front of the table, and says nothing
	// about which card it is.
	"cant_have_counters": true,
	// ADR 0109 §1: a resolved effect's land-type change names the
	// effect's source and its duration, facts about the object and not
	// about which card it is (and a face-down permanent is no land).
	"land_type_effects": true,
	"face_down":         true,
	// ADR 0069: WHY it is face down is public — everyone can see
	// that a permanent is a morph and that an exiled card is
	// foretold. The identity of the card under it is not.
	"face_down_kind": true,
	// #1199 / ADR 0084: that a permanent is phased out is public for
	// the same reason — everyone at the table can see the board stop
	// showing it, and a viewer who cannot identify the card still has
	// to be able to tell "phased out" from "died".
	"phased_out":            true,
	"battle_x":              true,
	"battle_y":              true,
	"attacking_target":      true,
	"attacking_target_kind": true,
	"blocking_target":       true,
	// #1706: every attacker a multi-blocker blocks, and how many it
	// can — the second read off the effective characteristic, which
	// for a face-down creature holds only what OTHER permanents give
	// it (it prints nothing, CR 708.2).
	"blocking_targets":  true,
	"block_capacity":    true,
	"blocks_any_number": true,
	"goaded_by":         true,
	// #1598: every goader, as public as the latest one.
	"goaders": true,
	// #1571: that a creature owes an attack is public — its sources
	// (goad, Grand Melee, Bident) are on the board, and a face-down
	// permanent prints no requirement of its own (CR 708.2).
	"must_attack": true,
	// #1597: likewise that it owes a block — Lure, Grand Melee and the
	// attacker's own "must be blocked" are on the board.
	"must_block":  true,
	"attached_to": true,
	"no_untap":    true,
	// #8010: a face-down permanent has no abilities of its own, so only
	// another permanent's public static (Seedborn Muse) stamps it.
	"untaps_on_others_turns": true,
	// ADR 0078: a token is publicly a token (CR 111.8), same as
	// face_down_kind or phased_out above — the ART id behind it is
	// what identifies the printing and IS redacted (scryfall_id is
	// not in this table).
	"is_token": true,
	// #3043: a token copy is publicly a token copy, like is_token.
	"token_copy": true,
	// #1339: who is defending against an attack is as public as what
	// it is attacking — it is derived from it.
	"defending_player": true,
	// ADR 0224: the band an attacker is in is announced to the table
	// (CR 508.1e), and a number names no card.
	"attack_band": true,
	// ADR 0114 §9: that a permanent is its controller's Ring-bearer is
	// public — the Ring tempted its controller in front of the table,
	// and the designation says nothing about which card it is.
	"ring_bearer": true,
	// ADR 0071 amendment (#2698): that a permanent is suspected is
	// public — it was suspected in front of the table, and it is the
	// reason the face-down creature cannot block.
	"suspected": true,
	// #5675: the pair was made in front of the table (CR 702.95b).
	"paired_with": true,
}

// assertRedacted fails on any key outside redactedCardKeys and on a
// non-empty name.
func assertRedacted(t *testing.T, label string, c CardView) {
	t.Helper()
	if c.KnownByYou {
		t.Errorf("%s: known_by_you is true on a card the viewer does not know", label)
	}
	if c.Name != "" {
		t.Errorf("%s: name %q shipped to a non-knower", label, c.Name)
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("%s: marshal: %v", label, err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatalf("%s: unmarshal: %v", label, err)
	}
	var leaked []string
	for k := range keys {
		if !redactedCardKeys[k] {
			leaked = append(leaked, k)
		}
	}
	sort.Strings(leaked)
	if len(leaked) > 0 {
		t.Errorf("%s: non-knower received identifying fields %v\n%s", label, leaked, raw)
	}
}

func TestFaceDownExileShipsNoIdentityToAnySeat(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	const oracle = "test-face-down-forest"

	prevCatalog, prevMode := game.IsCatalogCard, game.CatalogTargetMode
	game.IsCatalogCard = func(id string) bool { return id == oracle }
	game.CatalogTargetMode = func(id string) string {
		if id == oracle {
			return "creature"
		}
		return ""
	}
	t.Cleanup(func() { game.IsCatalogCard, game.CatalogTargetMode = prevCatalog, prevMode })

	// Necropotence's shape: the top card of a library exiled face
	// down, known to nobody. A basic Forest because its mana ability
	// is intrinsic to the type line — no catalog hook is needed for
	// mana_abilities to be populated, which is exactly why it leaked.
	necro := game.NewCard("Forest", me.ID)
	necro.TypeLine = "Basic Land — Forest"
	necro.OracleID = oracle
	// Foretell's shape: face down in exile, known to its owner, with
	// a cast grant whose cost is the card's foretell cost. Built by
	// hand — nothing in the engine makes one yet — because the grant
	// is the field that names the card loudest.
	foretold := game.NewCard("Forest", me.ID)
	foretold.TypeLine = "Basic Land — Forest"
	foretold.OracleID = oracle
	foretold.FaceDown = true
	foretold.KnownBy = map[uuid.UUID]bool{me.ID: true}
	foretoldGrant := game.CastPermission{Player: me.ID, Duration: game.WhileInZoneDuration(), Cost: "{1}{G}"}

	var exiled []uuid.UUID
	g.WithWriteLock(func() {
		me.Library.PushTop(necro)
		var err error
		exiled, err = g.ExileTopFaceDownForEffect(me.ID, 1)
		if err != nil {
			t.Fatalf("exile face down: %v", err)
		}
		g.Exile.PushTop(foretold)
		g.GrantCastPermissionOverCardForEffect(foretold.InstanceID, foretoldGrant)
	})
	if len(exiled) != 1 || exiled[0] != necro.InstanceID {
		t.Fatalf("exiled %v, want the seeded top card", exiled)
	}

	find := func(v GameView, id uuid.UUID) CardView {
		t.Helper()
		for _, c := range v.Exile.Cards {
			if c.InstanceID == id.String() {
				return c
			}
		}
		t.Fatalf("card %s missing from the exile view", id)
		return CardView{}
	}

	for _, seat := range []struct {
		name string
		id   uuid.UUID
	}{{"controller", me.ID}, {"opponent", opp.ID}} {
		v := ViewOfGameFor(g, seat.id.String())
		c := find(v, necro.InstanceID)
		if !c.FaceDown {
			t.Errorf("%s: face_down not set on the Necropotence exile", seat.name)
		}
		assertRedacted(t, seat.name+" / face-down exile", c)
	}

	// The owner of the foretold card reads all of it, grant included;
	// the opponent reads none of it.
	mine := find(ViewOfGameFor(g, me.ID.String()), foretold.InstanceID)
	if !mine.KnownByYou || mine.Name != "Forest" || mine.ExilePlay == nil || !mine.Auto || len(mine.ManaAbilities) == 0 {
		t.Errorf("owner lost their own face-down card's characteristics: %+v", mine)
	}
	theirs := find(ViewOfGameFor(g, opp.ID.String()), foretold.InstanceID)
	if !theirs.FaceDown {
		t.Errorf("opponent: face_down not set on the foretold card")
	}
	assertRedacted(t, "opponent / known-to-owner face-down exile", theirs)
}

// everyFieldCardView returns a CardView with every exported field
// set, so the allowlist check below sees every key the wire could
// carry. The reflection guard in the test fails when a new field is
// added and left zero here — which would otherwise let that field
// leak past the table without the table noticing.
func everyFieldCardView(owner string, knowers map[string]bool) CardView {
	one := 1
	lt := &LegalTargetsView{Cards: []string{"target"}, Min: 1, Max: 1}
	x, y := 0.25, 0.75
	return CardView{
		InstanceID:            uuid.NewString(),
		Name:                  "Hidden Name",
		Owner:                 owner,
		Controller:            owner,
		ScryfallID:            "scryfall",
		IsToken:               true,
		TokenCopy:             true,
		TypeLine:              "Legendary Creature — Test",
		Colors:                []string{"B", "R"},
		Protection:            []ProtectionView{{Printed: "red", Kind: "color", Value: "R"}},
		NegativePower:         -2,
		Power:                 3,
		Toughness:             3,
		StartingLoyalty:       4,
		Tapped:                true,
		Counters:              map[string]int{"+1/+1": 1},
		IsCommander:           true,
		IsCompanion:           true,
		IsSignatureSpell:      true,
		SignatureFor:          "8d9c0a8e-0000-4000-8000-000000000001",
		SignatureForName:      "Rowan Kenrith",
		AttractionLights:      []int{2, 6},
		Sprocket:              2,
		Stickers:              []StickerView{{Kind: "ability", Text: "Menace", TicketCost: 2, Sheet: "Night Brushwagg Ringmaster"}},
		DamageMarked:          1,
		RegenerationShields:   2,
		UmbraArmor:            1,
		ExiledWith:            "00000000-0000-4000-8000-0000000000e1",
		ExiledIfItDies:        []string{"Lava Coil"},
		CantBeRegenerated:     true,
		DetainedBy:            []string{"Lavinia of the Tenth"},
		AssignsNoCombatDamage: true,
		CombatDamageLimit:     new(int),
		RiotHaste:             true,
		LandTypeEffects:       []LandTypeEffectView{{Types: []string{"Island"}, Until: "until end of turn", Source: "Tidal Warrior"}},
		KeywordGrants:         []KeywordGrantView{{Keyword: "first strike", Creatures: []string{"00000000-0000-4000-8000-0000000000e2"}}},
		CantBeBlockedBy:       []BlockerBarView{{Kind: "power_at_most", Amount: &one}},
		CantBlockAttackers:    []AttackerBarView{{Kind: "power_at_most", Amount: 2}},
		Anthems:               []AnthemView{{Power: 1, Toughness: 1, Creatures: []string{"00000000-0000-4000-8000-0000000000e2"}}},
		FaceDown:              true,
		// An EXILE kind on purpose: a CR 708.2 permanent kind would
		// put the public 2/2 body back after the redaction (decision
		// 6), and this table is the guard for every card that is NOT
		// one. TestFaceDownPermanentShipsItsPublicBody covers that
		// cell.
		FaceDownKind: "exiled",
		PhasedOut:    true,
		Dredge:       2,
		FaceVisible:  true,
		// #8172: stamped by the filter from the unexported faceUp, never
		// trusted from the input, so every viewer's copy drops it.
		FaceUp:       &FaceUpView{Name: "Underneath", TypeLine: "Creature", Power: 6, Toughness: 5, Abilities: []string{"flying"}},
		KnownByYou:   true,
		KnownBySeats: []string{"stamped-by-the-filter"},
		// #9263: stamped by the filter on an opponent's visible library
		// top, never trusted from the input.
		LibraryTop:          true,
		knowers:             knowers,
		oracleID:            "oracle",
		BattleX:             &x,
		BattleY:             &y,
		AttackingTarget:     "defender",
		AttackingTargetKind: "player",
		DefendingPlayer:     "defender",
		AttackBand:          1,
		ProtectorPlayer:     "protector",
		Defense:             4,
		BlockingTarget:      "attacker",
		BlockingTargets:     []string{"attacker", "attacker-2"},
		BlockCapacity:       2,
		BlocksAnyNumber:     true,
		// #5396: deliberately NOT in redactedCardKeys: it is read off
		// the card's abilities, which an unknown card does not show.
		CantBlockAlone: true,
		// #6190: the clause is the card's own text, so redaction clears
		// it (redactCardForViewer) and it is not in redactedCardKeys.
		AttackCost: []CombatCostDemandView{
			{Kind: "sacrifice", Clause: "a land", Source: "Exalted Dragon", Count: 1, Candidates: []string{"land"}},
		},
		BlockCost: []CombatCostDemandView{
			{Kind: "tap", Clause: "an untapped creature you control", Source: "Hollow Warrior", Count: 1, Candidates: []string{"creature"}},
		},
		GoadedBy:   "goader",
		Goaders:    []string{"goader"},
		MustAttack: true,
		MustBlock:  true,
		// #3898: deliberately NOT in redactedCardKeys. The sentence
		// names both creatures, and the server never stamps either on
		// a face-down permanent.
		BlockRefusals:          []BlockRefusalView{{Attacker: "attacker", Reason: "flying", Message: "Serra Angel has flying."}},
		MinBlockers:            2,
		AttachedTo:             &TargetRefView{Kind: "card", ID: "host"},
		HostLostGrants:         true,
		NoUntap:                &NoUntapView{Static: true, Next: []string{"next-player"}},
		UntapsOnOthersTurns:    true,
		Auto:                   true,
		Unimplemented:          true,
		OutOfScope:             "This card can't be cast here.",
		MayMakeManaUnautomated: true,
		// ADR 0153 §5: what an opponent-caused discard does for the card.
		DiscardByOpponent: "battlefield",
		// #992: the announce surface is one embedded block now, on
		// CardView and on every castable CardFaceView alike. The
		// reflection guard below recurses into it, so a field added
		// here is still a field this table has to place.
		CastSurfaceView:    everyFieldCastSurface(lt),
		ExilePlay:          &ExilePlayView{Player: owner, CostOverride: "{1}{U}"},
		ActivatedAbilities: []ActivatedAbilityView{{Index: 0, Label: "{T}: Draw", LoyaltyCost: &one}},
		ZoneAbilities:      []ActivatedAbilityView{{Index: 0, Label: "Cycling {2}", DiscardSelf: true, ManaCost: "{2}"}},
		// #1228: the CR 605 half of the same secret — "Exile this
		// card from your hand: Add {R}" names Simian Spirit Guide.
		ZoneManaAbilities:      []ManaAbilityView{{Index: 0, Label: "Exile this card from your hand: Add {R}", ExileSelf: true, Produced: "{R}"}},
		SpecialActions:         []SpecialActionView{{Kind: "foretell", Label: "Foretell {2}", Cost: "{2}", Available: true}},
		SummoningSick:          true,
		ActivatesAsThoughHaste: true,
		EchoDue:                true,
		LoyaltyActivated:       true,
		ClassLevel:             3,
		StationMax:             8,
		Solved:                 true,
		Harnessed:              true,
		Monstrous:              true,
		Renowned:               true,
		Saddled:                true,
		CrewedBy:               []string{"crewer"},
		SaddledBy:              []string{"saddler"},
		RingBearer:             true,
		Suspected:              true,
		PairedWith:             "paired-partner",
		// S82 seam S11-04: deliberately NOT in redactedCardKeys. The
		// credit and symbol are facts of the hidden printing.
		PrintingOverride: &PrintingOverrideView{Artist: "Rebecca Guay", Set: "war", SetName: "War of the Spark"},
		Prepared:         true,
		// #781. Deliberately NOT added to redactedCardKeys: both are
		// public on a card the viewer can see and both are stripped
		// from one they cannot, because "Elf" names Cavern of Souls
		// and "G" names Coldsteel Heart. They are here so this table
		// is the thing that proves it.
		ChosenColor:  "G",
		NamedTribe:   "Elf",
		ChosenName:   "Sol Ring",
		ChosenOption: "Khans",
		ChosenNumber: 7,
		// #8217: the chosen player, stripped with the family.
		ChosenPlayerID: "chosen-seat",
		Notes:          []string{"Number 3141592653"},
		StoredDice:     []int{3, 3, 6},
		CommanderColor: "R",
		Intensity:      &one,
		ManaCost:       "{2}{U}",
		ManaAbilities:  []ManaAbilityView{{Index: 0, Label: "Add {U}"}},
		// #9899: a hand card's mana grant. Redacted with the hand.
		GrantsMana: []GrantedManaView{{Produced: "{C}{C}", Self: true}},
		// ADR 0093: the granted-ability text list. Redacted with the
		// ability rows it describes.
		// #7243: a keyword that ends this turn.
		TemporaryKeywords: []string{"trample"},
		// #9463: a shrink that ends this turn.
		TemporaryPower:     -4,
		TemporaryToughness: -4,
		// #7833: a creature only until this turn ends.
		CreatureThisTurnOnly: true,
		// #7147: a search option castable from the graveyard.
		CastsFromGraveyard: true,
		// #7566: and what it does there besides.
		GraveyardUses:      1,
		LeavesGraveyard:    true,
		GrantedAbilities:   []GrantedAbilityView{{Text: "{T}: Add one mana of any color.", SourceID: "grantor", SourceName: "Cryptolith Rite"}},
		UnautomatedLenders: []GrantedByView{{ID: "lender", Name: "Uncatalogued Elf"}},
		TextBoxFrom:        "Grizzly Bears",
		TextChanges:        []string{"black → blue"},
		// #2219: the tile's ability rows. Redacted with the ability
		// lists they are read beside.
		AbilityRows: []AbilityRowView{{Kind: "triggered", Label: "Draw a card"}},
		// ADR 0126 §6: the card's declared purpose. Redacted with the
		// ability rows: "draws two, loses two" is Night's Whisper.
		Purpose:      &PurposeView{Draws: 2},
		Abilities:    []string{"flying"},
		Restrictions: []string{"cant_block"},
		// #4692: public, see redactedCardKeys.
		CantHaveCounters: true,
		// #10268: a catalog read like the card's text, so an unknown card
		// must not carry it.
		ShutsOpponentsInstants: true,
		// ADR 0106 §2: redacted with Restrictions.
		AttackTargetRestrictions: []AttackTargetRestrictionView{{Player: "p-owner", Planeswalkers: true, Source: "Xantcha, Sleeper Agent"}},
		// ADR 0083. Public on a token the viewer can see, and a token
		// is known to every seat, so this cell can never fire in a
		// real game — it is here because the field is a catalog read
		// like mana_abilities and the table is what proves it is
		// placed rather than forgotten.
		TokenText: "When this token dies, you gain 1 life.",
		Layout:    "modal_dfc",
		// #992: both faces carry the per-face announce block, so the
		// redaction table covers a face's `legal_targets` as well as
		// the card's — a back face's target clause names the card
		// just as loudly as its mana cost does.
		Faces: []CardFaceView{
			{Name: "Hidden Name", TypeLine: "Sorcery", ManaCost: "{6}{U}", OracleText: "Front text", Power: 1, Toughness: 1, Image: "/cards/scryfall/image?face=0", ScryfallID: "borrowed-printing", Purpose: &PurposeView{Draws: 1}, CastSurfaceView: everyFieldCastSurface(lt)},
			{Name: "Hidden Back", TypeLine: "Land", ManaCost: "{1}{U}", OracleText: "Back text", Power: 2, Toughness: 2, Image: "/cards/scryfall/image?face=1", ScryfallID: "borrowed-printing", Purpose: &PurposeView{Draws: 1}, CastSurfaceView: everyFieldCastSurface(lt)},
		},
		ActiveFace: 1,
		// ADR 0103: a Room's doors and a fuse card's fused block.
		// Both identify the card, so both go with the name.
		Doors: &RoomDoorsView{Left: true, Right: false},
		Fused: &CardFaceView{Name: "Hidden // Back", ManaCost: "{6}{U}{1}{U}", CastSurfaceView: everyFieldCastSurface(lt)},
		// ADR 0145: a melded permanent's cards and a meld card's
		// combined back face both name the card.
		MeldedFrom: []CardFaceView{{Name: "Hidden Half", Image: "/cards/half/image"}},
		MeldsInto:  &CardFaceView{Name: "Hidden Whole", Image: "/cards/whole/image"},
		// ADR 0223: a mutated permanent's components name the card too.
		MergedFrom: []CardFaceView{{Name: "Hidden Component", Image: "/cards/component/image"}},
		Underneath: []CardFaceView{{Name: "Hidden Pile", Image: "/cards/pile/image"}},
		Combined:   true,
	}
}

// everyFieldCastSurface is everyFieldCardView's announce block, with
// every field of CastSurfaceView non-zero. One constructor, because
// the block is carried twice on the wire now — by the card, for the
// face that is up, and by each castable face (#992) — and the
// redaction table has to see both filled.
func everyFieldCastSurface(lt *LegalTargetsView) CastSurfaceView {
	return CastSurfaceView{
		TargetMode: "creature",
		// #6245: the types offered for a spell that names one as it is
		// cast, each with that type's legal cards.
		CastCreatureTypes: []BeholdTypeOption{{Type: "Elf", Cards: []string{"c"}}},
		ReductionColors:   []string{"W", "U"},
		LegalTargets:      lt,
		Clauses:           []LegalTargetsView{*lt, *lt},
		// #1172: the nested blocks carry every field of their own too,
		// so the nested half of the allowlist guard below is checking
		// a strip rather than a struct that was empty anyway.
		Modes: &ModeSpecView{Prompt: "Choose one", Min: 1, Max: 1, Options: []ModeOptionView{{
			Label: "mode", TargetMode: "creature", LegalTargets: lt, Clauses: []LegalTargetsView{*lt, *lt},
			Cost: "{1}{U}", Used: true,
			Purpose:   &PurposeView{Sweep: &SweepView{Matches: "creatures", How: "exile"}},
			Pawprints: 2,
		}}},
		AdditionalCost: &AdditionalCostView{DiscardCards: 1},
		AlternativeCosts: []AlternativeCostView{{
			Key: "overload", Label: "Overload {6}{U}", ManaCost: "{6}{U}", Life: 1, Energy: 1, PayLabel: "a blue card", CastsFace: 1,
			// #6256: "have an opponent gain N life" and who could be
			// given it — never set beside the prices above on a real
			// offer, but the redaction table has to see them filled.
			OpponentGainsLife: 3, OpponentOptions: []string{"p2"},
			TargetMode: "creature", LegalTargets: lt, PayOptions: lt,
			// ADR 0135 §3: an awaken offer's two clauses.
			Clauses: []LegalTargetsView{*lt, *lt},
			// #1727: never set beside pay_options on a real offer, but
			// the redaction table has to see it filled.
			SacrificeOptions: lt,
			// S9-12: an escape's battlefield half.
			ExilePermanentLabel: "a land you control", ExilePermanentOptions: lt,
			// ADR 0135 §4: an emerge offer's flag and prices.
			ReducesByManaValue: true,
			SacrificePrices:    map[string]AltCostPriceView{"x": {ManaValue: 4, Price: "{1}{U}{U}"}},
			// #3931: a harmonize offer's flag and prices.
			ReducesByPower:  true,
			TapPrices:       map[string]AltCostTapPriceView{"x": {Power: 3, Price: "{2}{R}{R}"}},
			TurnedUpTargets: []string{"x"},
			TurnUpCost:      "{3}{G}{G}",
			Discards:        true,
			// #4689.
			Behold:          true,
			CollectEvidence: 10,
			// #6084: a card-type floor and each option's types.
			CardTypesAtLeast: 4,
			PayCardTypes:     map[string][]string{"x": {"Artifact", "Creature"}},
			// #9889.
			PayOrdered: true,
			// #9954.
			PayDefault: []string{"x"},
			// #5390: never all set on a real offer, but the redaction
			// table has to see each one filled.
			CounterCostN: 6, CounterCostKind: "+1/+1", CounterCostSelf: true, CounterCostLabel: "creatures you control",
			CounterCostAmong: true, CounterCostVariable: true, CounterCostMax: 6,
			CounterCostOptions: []CounterCostOptionView{{CardID: "x", Kinds: []CounterKindCount{{Kind: "+1/+1", Count: 6}}}},
			XLockedAtZero:      true, PhyrexianSymbols: 1, PhyrexianGranted: 1,
			// #1686.
			TimingClosed:       true,
			OpensFlashRequired: true,
			// #3225.
			XMax: new(3),
			// ADR 0126 §6.
			Purpose: &PurposeView{Sweep: &SweepView{Matches: "nonland_permanents", How: "bounce", OpponentsOnly: true}},
		}},
		// #1012: the flag that says the printed cost is not one of
		// the prices this cast may claim. Redacted with the offer
		// list it is only meaningful beside.
		AlternativeCostRequired: true,
		// #6639: a hand card's printed flashback cost.
		FlashbackCost: "{2}{R}",
		// #7242: and the life it pays beside the mana.
		FlashbackLife: 3,
		// #9047: and that the owner's cast of it can't be countered.
		CantBeCountered: true,
		// #6639: jump-start's and retrace's mana.
		JumpStartCost: "{1}{U}",
		RetraceCost:   "{R}",
		// #1686: the printed cost's own timing-closed signal — see the
		// field doc for why it is independent of AlternativeCostRequired
		// (both may be true at once on a real card; this fixture just
		// needs both non-zero).
		PrintedCostTimingClosed: true,
		// #5363: and the printed claim's "only with an opens_flash cost".
		OpensFlashRequired: true,
		TapCost:            &TapCostView{Key: "convoke", Options: lt},
		Delve:              &DelveView{Options: lt, Max: 1},
		LoyaltyPay:         &LoyaltyPayView{Walkers: []LoyaltyWalkerView{{ID: "walker", Loyalty: 3}}, Max: 1},
		LandingAbilities:   []LandingAbilityView{{LoyaltyCost: -2, Exiles: true, Targets: []string{"creature"}}},
		TargetCostNotes:    []string{"This spell costs {1} more to cast for each target beyond the first."},
		PermissionTypes:    []string{"artifact", "creature"},
		PhyrexianSymbols:   1,
		PhyrexianGranted:   1,
		CastableHere:       true,
		ClosesOnPass:       true,
		OptionalCosts:      []OptionalCostView{{Index: 0, Key: "kicker", Label: "Kicker {4}", ManaCost: "{4}", MaxTimes: 1}},
		// ADR 0073 §7: the cast gate's stamp. Redacted like the rest
		// of the cost surface — a legendary-sorcery clause says more
		// about a face-down card than its mana cost does.
		CantCast: "Each player can't cast more than one spell each turn.",
		// #1389: the viewer's own exile price list.
		CastPrices: []CastPriceView{{AlternativeCost: "foretell", Label: "Foretell", Cost: "{1}{U}", Life: 1, Energy: 1, Printed: true}},
		// #2581: the viewer's own printed X ceiling.
		XMax: new(int),
		// #5458: the viewer's own defined-X values.
		XValues: []int{1, 3},
		// ADR 0150 §5: the viewer's own assist offer.
		Assist: &AssistOfferView{Max: 3, Players: []string{"p"}},
		// ADR 0202: the viewer's own splice offers.
		SpliceOffers: []SpliceOfferView{{CardID: "c", Name: "Glacial Ray", Label: "Splice onto Arcane {1}{R}", ManaCost: "{1}{R}", TargetMode: "any", LegalTargets: lt, Clauses: []LegalTargetsView{*lt, *lt}}},
	}
}

// assertEveryExportedFieldSet fails when any exported field of `v` is
// left at its zero value, RECURSING into embedded structs — which is
// what keeps the guard honest now that the announce surface is one
// embedded CastSurfaceView (#992) rather than thirteen fields listed
// in line. Without the recursion a field added to that block would be
// covered by "the embedded struct is non-zero" and could leak past
// the allowlist table without the table noticing, which is exactly
// what this guard was written to prevent.
func assertEveryExportedFieldSet(t *testing.T, path string, v reflect.Value) {
	t.Helper()
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if !f.IsExported() {
			continue
		}
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			assertEveryExportedFieldSet(t, path+"."+f.Name, v.Field(i))
			continue
		}
		if v.Field(i).IsZero() {
			t.Fatalf("everyFieldCardView leaves %s.%s zero; set it so the allowlist check covers it", path, f.Name)
		}
	}
}

func TestRedactionZoneByViewer(t *testing.T) {
	ownerID, oppID := uuid.NewString(), uuid.NewString()

	probe := everyFieldCardView(ownerID, nil)
	assertEveryExportedFieldSet(t, "CardView", reflect.ValueOf(probe))
	// #992: and the per-face block, which the walk above cannot
	// reach — `Faces` is a non-zero slice whatever is inside it.
	for i, f := range probe.Faces {
		assertEveryExportedFieldSet(t, fmt.Sprintf("CardView.Faces[%d]", i), reflect.ValueOf(f))
	}

	type outcome int
	const (
		full outcome = iota
		redacted
		absent
		skipped
	)
	zones := []string{"battlefield", "stack", "exile", "graveyard", "command", "hand", "library"}
	viewers := []struct {
		name    string
		viewer  string
		knowers map[string]bool
		want    func(zone string) outcome
	}{
		{
			name: "owner who knows it", viewer: ownerID,
			knowers: map[string]bool{ownerID: true},
			want:    func(string) outcome { return full },
		},
		{
			// Necropotence's exile, and every card in the owner's own
			// library: the owner's seat is not a knower.
			name: "owner who does not know it", viewer: ownerID,
			knowers: map[string]bool{},
			want:    func(string) outcome { return redacted },
		},
		{
			name: "opponent", viewer: oppID,
			knowers: map[string]bool{ownerID: true},
			want: func(zone string) outcome {
				if zone == "hand" || zone == "library" {
					return absent
				}
				return redacted
			},
		},
		{
			// The empty viewer is the ADMIN's omniscient debug view: it
			// knows every card on the table and sees no hand or library
			// at all (FilterViewFor's contract).
			name: "admin", viewer: "",
			knowers: map[string]bool{},
			want: func(zone string) outcome {
				if zone == "hand" || zone == "library" {
					return absent
				}
				return full
			},
		},
		{
			// #1588: a spectator sees public information only. A card
			// one seat knows and the other does not (a foretold card, a
			// hideaway card, a hand card) is a non-knower's card to
			// them, exactly as it is to the opponent.
			name: "spectator, card one seat knows", viewer: SpectatorViewerID,
			knowers: map[string]bool{ownerID: true},
			want: func(zone string) outcome {
				if zone == "hand" || zone == "library" {
					return absent
				}
				return redacted
			},
		},
		{
			// Nobody knows it: Necropotence's exile.
			name: "spectator, card no seat knows", viewer: SpectatorViewerID,
			knowers: map[string]bool{},
			want: func(zone string) outcome {
				if zone == "hand" || zone == "library" {
					return absent
				}
				return redacted
			},
		},
		{
			// Every seat knows it: a public card.
			name: "spectator, card every seat knows", viewer: SpectatorViewerID,
			knowers: map[string]bool{ownerID: true, oppID: true},
			want: func(zone string) outcome {
				if zone == "hand" || zone == "library" {
					return skipped
				}
				return full
			},
		},
	}

	for _, zone := range zones {
		for _, vw := range viewers {
			t.Run(zone+"/"+vw.name, func(t *testing.T) {
				card := everyFieldCardView(ownerID, vw.knowers)
				// KnownByYou is stamped by the filter, never trusted
				// from the input.
				card.KnownByYou = false
				zv := func(kind string) ZoneView {
					z := ZoneView{Kind: kind, Cards: []CardView{}}
					if kind == zone {
						z.Cards = []CardView{card}
						z.Count = 1
					}
					return z
				}
				v := GameView{
					Seats: []PlayerView{
						{ID: ownerID, Hand: zv("hand"), Library: zv("library"), Graveyard: zv("graveyard"), Command: zv("command")},
						{ID: oppID, Hand: zv("-"), Library: zv("-"), Graveyard: zv("-"), Command: zv("-")},
					},
					Battlefield: zv("battlefield"),
					Stack:       zv("stack"),
					Exile:       zv("exile"),
				}
				out := FilterViewFor(v, vw.viewer)
				var got []CardView
				switch zone {
				case "battlefield":
					got = out.Battlefield.Cards
				case "stack":
					got = out.Stack.Cards
				case "exile":
					got = out.Exile.Cards
				case "graveyard":
					got = out.Seats[0].Graveyard.Cards
				case "command":
					got = out.Seats[0].Command.Cards
				case "hand":
					got = out.Seats[0].Hand.Cards
				case "library":
					got = out.Seats[0].Library.Cards
				}

				switch vw.want(zone) {
				case skipped:
				case absent:
					if len(got) != 0 {
						t.Errorf("card present, want it withheld: %+v", got[0])
					}
				case full:
					if len(got) != 1 {
						t.Fatalf("got %d cards, want 1", len(got))
					}
					want := card
					want.knowers = nil
					want.KnownByYou = true
					// #671: the filter stamps known_by_seats on the
					// owner's own hand and nowhere else.
					want.KnownBySeats = nil
					// #8172: face_up is the filter's stamp, never the input's.
					want.FaceUp = nil
					// #9263: and so is library_top.
					want.LibraryTop = false
					if zone == "hand" && vw.viewer == ownerID && vw.knowers[oppID] {
						want.KnownBySeats = []string{oppID}
					}
					if !reflect.DeepEqual(got[0], want) {
						t.Errorf("knower's copy altered:\n got %+v\nwant %+v", got[0], want)
					}
				case redacted:
					if len(got) != 1 {
						t.Fatalf("got %d cards, want 1", len(got))
					}
					assertRedacted(t, zone+"/"+vw.name, got[0])
					// The allowlisted state must survive, or the board
					// stops being observable (S13.5).
					if got[0].InstanceID != card.InstanceID || got[0].Controller != ownerID || !got[0].Tapped || !got[0].FaceDown {
						t.Errorf("public state lost in redaction: %+v", got[0])
					}
				}
			})
		}
	}
}

// TestFaceDownPermanentShipsItsPublicBody is ADR 0069 decision 6 —
// the one cell the table above deliberately does not cover.
//
// CR 708.2 makes a face-down permanent a 2/2 colourless creature with
// no name, and that body is PUBLIC: an opponent has to see it to
// block it, target it and count it. The #646 redaction strips name,
// type line, colours and P/T because on an ordinary hidden card those
// fields name it — on this one they ARE the projection and name
// nothing, so they are put back after the redaction.
//
// What must still be gone is everything that identifies the card
// underneath: the art, the cost, the faces, the ability lists, the
// catalog flags.
func TestFaceDownPermanentShipsItsPublicBody(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]

	// A manifested Griselbrand: a 7/7 legendary Demon with keywords
	// and a mana cost, so every field that could leak is loud.
	loud := game.NewCard("Griselbrand", me.ID)
	loud.TypeLine = "Legendary Creature — Demon"
	loud.OracleID = "oracle-grissy"
	loud.ScryfallID = "scryfall-grissy"
	loud.ManaCost = "{4}{B}{B}"
	loud.Colors = []string{"B"}
	loud.Power, loud.Toughness = 7, 7
	loud.Keywords = []string{"flying", "lifelink"}
	id := loud.InstanceID
	g.WithWriteLock(func() {
		me.Library.PushTop(loud)
		if _, err := g.ManifestForEffect(me.ID); err != nil {
			t.Fatalf("manifest: %v", err)
		}
	})

	find := func(viewer uuid.UUID) CardView {
		t.Helper()
		for _, c := range ViewOfGameFor(g, viewer.String()).Battlefield.Cards {
			if c.InstanceID == id.String() {
				return c
			}
		}
		t.Fatalf("manifested card missing from %s's battlefield view", viewer)
		return CardView{}
	}

	theirs := find(opp.ID)
	if !theirs.FaceDown || theirs.FaceDownKind != "manifested" {
		t.Errorf("opponent: face_down=%v kind=%q, want true/manifested", theirs.FaceDown, theirs.FaceDownKind)
	}
	if theirs.FaceVisible || theirs.KnownByYou {
		t.Error("opponent: may look at a face-down permanent they do not control (CR 708.5)")
	}
	if theirs.TypeLine != "Creature" || theirs.Power != 2 || theirs.Toughness != 2 {
		t.Errorf("opponent: %q %d/%d, want the public CR 708.2 body: Creature 2/2",
			theirs.TypeLine, theirs.Power, theirs.Toughness)
	}
	if theirs.Name != "" || len(theirs.Colors) != 0 || len(theirs.Abilities) != 0 {
		t.Errorf("opponent: name %q / colors %v / abilities %v, want a nameless colourless vanilla",
			theirs.Name, theirs.Colors, theirs.Abilities)
	}
	// Identity: still gone, and mostly never stamped, because
	// CatalogKey answers "" for a face-down permanent.
	if theirs.ScryfallID != "" || theirs.ManaCost != "" || len(theirs.Faces) != 0 ||
		theirs.Auto || theirs.TargetMode != "" || theirs.Unimplemented || theirs.OutOfScope != "" || theirs.MayMakeManaUnautomated || theirs.DiscardByOpponent != "" ||
		len(theirs.ManaAbilities) != 0 || len(theirs.ActivatedAbilities) != 0 {
		t.Errorf("opponent: the card under the back leaked: %+v", theirs)
	}

	// The controller may look (CR 708.5): they get the art and the
	// face, and face_visible says so — but the OBJECT is still the
	// nameless 2/2, because that is what it is for both of them.
	mine := find(me.ID)
	if !mine.FaceVisible || !mine.KnownByYou {
		t.Error("controller: may not look at their own face-down permanent (CR 708.5)")
	}
	if mine.ScryfallID != "scryfall-grissy" {
		t.Errorf("controller: scryfall_id = %q, want the art so the client can show them their own card", mine.ScryfallID)
	}
	if mine.Name != "" || mine.TypeLine != "Creature" || mine.Power != 2 {
		t.Errorf("controller: %q %q %d/%d, want the same CR 708.2 object the table sees",
			mine.Name, mine.TypeLine, mine.Power, mine.Toughness)
	}
}

// TestFaceVisibleTracksTheViewersRule pins the per-viewer field against
// ADR 0069's table, for the two exile kinds the engine can make today.
func TestFaceVisibleTracksTheViewersRule(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]

	necro := game.NewCard("Forest", me.ID)
	necro.TypeLine = "Basic Land — Forest"
	foretold := game.NewCard("Saw It Coming", me.ID)
	foretold.TypeLine = "Instant"
	foretold.SetFaceDown(game.FaceDownForetold)
	foretold.AddKnower(me.ID)

	g.WithWriteLock(func() {
		me.Library.PushTop(necro)
		if _, err := g.ExileTopFaceDownForEffect(me.ID, 1); err != nil {
			t.Fatalf("exile face down: %v", err)
		}
		g.Exile.PushTop(foretold)
	})

	find := func(viewer uuid.UUID, id uuid.UUID) CardView {
		t.Helper()
		for _, c := range ViewOfGameFor(g, viewer.String()).Exile.Cards {
			if c.InstanceID == id.String() {
				return c
			}
		}
		t.Fatalf("card %s missing from %s's exile view", id, viewer)
		return CardView{}
	}

	for _, tc := range []struct {
		name     string
		id       uuid.UUID
		kind     string
		ownerMay bool
	}{
		{"CR 406.3 Necropotence exile: nobody may look", necro.InstanceID, "exiled", false},
		{"CR 702.143d foretold: the owner may look", foretold.InstanceID, "foretold", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mine := find(me.ID, tc.id)
			if mine.FaceDownKind != tc.kind {
				t.Errorf("owner: face_down_kind = %q, want %q", mine.FaceDownKind, tc.kind)
			}
			if mine.FaceVisible != tc.ownerMay {
				t.Errorf("owner: face_visible = %v, want %v", mine.FaceVisible, tc.ownerMay)
			}
			theirs := find(opp.ID, tc.id)
			if theirs.FaceVisible {
				t.Error("opponent: face_visible on a face-down exiled card")
			}
			// An exiled card gets NO CR 708.2 body: it is not a
			// permanent, and inventing a 2/2 in exile would be
			// inventing a creature.
			if theirs.TypeLine != "" || theirs.Power != 0 {
				t.Errorf("opponent: a face-down EXILED card shipped %q %d/%d",
					theirs.TypeLine, theirs.Power, theirs.Toughness)
			}
		})
	}
}

// --- #1169: the hand's public half is an allowlist -------------------
//
// A hand is not a public zone the way a graveyard is: a revealed card
// (Thoughtseize, Telepathy) is ONE card the viewer has been shown, not
// a pile they may read. `keepKnownInHandZone` used to keep that true
// by clearing six announce fields from a list of field NAMES, which
// is a second list in a second place — the drift `castStamps` exists
// to end — and being a list of what to REMOVE it had gone stale
// twice: it never covered `optional_costs`, and since #992 it never
// covered the per-face blocks at all.
//
// The narrowing lives in `castStamps.publicIn` now, as an allowlist,
// and this is the guard on it: every field of CastSurfaceView has to
// be PLACED in the table below, so a field added to the block is a
// decision somebody makes rather than one nobody notices.

// castSurfaceScope is how far one announce field travels: never off
// the asking seat's frame, out to every viewer of a PUBLIC pile, or
// out to a viewer who has merely been shown one card in a hand.
type castSurfaceScope int

const (
	// surfacePrivate answers "what may YOU announce" and reaches the
	// asking seat's frame alone, in every zone (#1055).
	surfacePrivate castSurfaceScope = iota
	// surfacePublicPile is a fact about the card in a PUBLIC zone —
	// a graveyard, a library top, the command zone, exile — which
	// every player may pick up and read there, and which a viewer
	// shown one card of a HAND may not.
	surfacePublicPile
	// surfacePublicAnywhere survives even on a revealed hand card.
	surfacePublicAnywhere
)

// castSurfaceScopes places every field of CastSurfaceView. A field
// missing from this table fails the guard below rather than defaulting
// to anything: "which viewers may read this" is the question a new
// announce field has to answer, and the answer belongs beside the
// other twelve.
var castSurfaceScopes = map[string]castSurfaceScope{
	// #1055: the three that answer "what may YOU announce".
	"CastableHere": surfacePrivate,
	"ClosesOnPass": surfacePrivate,
	// #6245: per-viewer legal targets, grouped by creature type.
	"CastCreatureTypes": surfacePrivate,
	// S9-12: which colours a chosen-colour reduction (Lona) may take off
	// for the asking seat, whose modifiers it reads.
	"ReductionColors": surfacePrivate,
	"LegalTargets":    surfacePrivate,
	"Clauses":         surfacePrivate,
	// #1389: what the asking seat would be charged. A cost modifier
	// may be scoped to one player, so it is theirs alone.
	"CastPrices": surfacePrivate,
	// #2581: a count read off the asking seat's board.
	"XMax": surfacePrivate,
	// #5458: counts read off the asking seat's opponents, for that seat.
	"XValues": surfacePrivate,
	// ADR 0150 §5: who the asking seat may ask to help pay.
	"Assist": surfacePrivate,
	// S82 GAP12: which of the asking seat's planeswalkers may pay, under
	// a permission that is theirs alone.
	"LoyaltyPay": surfacePrivate,
	// #6715: what the asking seat could remove with this walker, read off
	// its own side of the board.
	"LandingAbilities": surfacePrivate,
	// ADR 0202: the splice offers are other cards in the asking seat's
	// hand.
	"SpliceOffers": surfacePrivate,
	// #2167: which types a per-type permission leaves is the holder's
	// own budget.
	"PermissionTypes": surfacePrivate,
	// #1169: cost-shaped facts about the card. Public on a public
	// pile — an escape offer is priced by a graveyard everybody can
	// count — and not on a hand card the viewer was shown one of.
	// `alternative_costs` is also a live leak of the REST of that
	// hand: a pitch offer (Force of Will) carries `pay_options`,
	// which is a list of instance IDs out of it.
	"Modes":                   surfacePublicPile,
	"AlternativeCosts":        surfacePublicPile,
	"AlternativeCostRequired": surfacePublicPile,
	// #6639: the flashback cost is printed on the card, so a viewer
	// shown the hand card reads it as it reads the mana cost.
	"FlashbackCost": surfacePublicAnywhere,
	"FlashbackLife": surfacePublicAnywhere, // #7242: printed beside FlashbackCost
	// #9047: one seat's answer about its own cast.
	"CantBeCountered": surfacePrivate,
	"JumpStartCost":   surfacePublicAnywhere,
	"RetraceCost":     surfacePublicAnywhere,
	// #1686: derived from whose turn it is, the stack, and the
	// battlefield's own grants — all public, the same reasoning
	// ActivatedAbilityView.TimingClosed's doc gives.
	"PrintedCostTimingClosed": surfacePublicPile,
	// #5363: the same public timing read, asked with the opens_flash
	// optional costs announced.
	"OpensFlashRequired": surfacePublicPile,
	"TapCost":            surfacePublicPile,
	// ADR 0100: delve's options are the caster's graveyard, a public
	// pile everybody can count, and its budget is printed arithmetic —
	// placed with TapCost, whose options are the caster's own board.
	"Delve":            surfacePublicPile,
	"PhyrexianSymbols": surfacePublicPile,
	"PhyrexianGranted": surfacePublicPile,
	"TargetCostNotes":  surfacePublicPile,
	// #1169: and the four that are not cost-shaped. `target_mode` is
	// the card's printed prompt shape and is already public on a
	// revealed card's FACES (#992); `additional_cost` and
	// `optional_costs` are printed clauses whose pickers read the
	// public battlefield; `cant_cast` is a Rule of Law on the
	// battlefield, visible to everybody in the same words.
	"TargetMode":     surfacePublicAnywhere,
	"AdditionalCost": surfacePublicAnywhere,
	"OptionalCosts":  surfacePublicAnywhere,
	"CantCast":       surfacePublicAnywhere,
}

// survivesIn reports whether a field of this scope is still set after
// the public strip for `kind`.
func (s castSurfaceScope) survivesIn(kind game.ZoneKind) bool {
	switch s {
	case surfacePublicAnywhere:
		return true
	case surfacePublicPile:
		return kind != game.ZoneHand
	default:
		return false
	}
}

// --- #1172: the same question one level down -------------------------
//
// `modes` and `alternative_costs` are surfacePublicPile above — the
// card's printed text, which a bystander reads off a graveyard — and
// each carries board-derived lists of its own that are the ASKING
// SEAT's answer. The two tables below place every field of the nested
// blocks on the same line the outer one is placed on, so a field added
// to either is a decision somebody makes rather than one nobody
// notices.
//
// The rule that decides a row: does this field come off the PRINTED
// CARD (public with its parent) or off the BOARD for one player
// (surfacePrivate, and gone from the public projection).
var modeOptionScopes = map[string]castSurfaceScope{
	// Printed text: the bullet and the shape of its prompt.
	"Label":      surfacePublicPile,
	"TargetMode": surfacePublicPile,
	// CR 702.172a, ADR 0065's 2026-09-23 amendment: Spree's per-mode
	// cost is the printed clause ("+ {1}{U} — ..."), not a board-
	// derived answer, so it travels with Label and TargetMode.
	"Cost": surfacePublicPile,
	// ADR 0097: whether this object's ability has already chosen the
	// bullet. Off the board, but the same answer for every viewer —
	// the choice was made in public — and never set on a hand card,
	// whose modes are a spell's and remember nothing.
	"Used": surfacePublicPile,
	// ADR 0126 §6: the catalog's declared purpose for the bullet, read
	// off the printed card like Label, which says the same in words.
	"Purpose": surfacePublicPile,
	// CR 700.2i, #4786: the bullet's printed {P}, read off the card.
	"Pawprints": surfacePublicPile,
	// #1172: the legal sets. Narrowed by hexproof, shroud, protection
	// and "target opponent", so seat A's is not seat B's to read.
	"LegalTargets": surfacePrivate,
	"Clauses":      surfacePrivate,
}

var alternativeCostScopes = map[string]castSurfaceScope{
	// Printed price: what the offer is called, what it charges, and
	// the two derived facts about the COST string (CR 107.3b's X lock,
	// CR 107.4's symbol count).
	"Key":      surfacePublicPile,
	"Label":    surfacePublicPile,
	"ManaCost": surfacePublicPile,
	"Life":     surfacePublicPile,
	"Energy":   surfacePublicPile,
	"PayLabel": surfacePublicPile,
	// #6256: the amount "have an opponent gain N life" charges is
	// printed; who could be given it is the table, which is public
	// too (every seat sees who is still in the game).
	"OpponentGainsLife": surfacePublicPile,
	"OpponentOptions":   surfacePublicPile,
	// ADR 0152 §5: which printed face the offer casts is printed.
	"CastsFace": surfacePublicPile,
	// ADR 0135 §2: whether the price discards its cards is printed.
	"Discards": surfacePublicPile,
	// #4689: whether the price beholds its cards is printed.
	"Behold":          surfacePublicPile,
	"CollectEvidence": surfacePublicPile,
	// #6084: the card-type floor is printed on the card; each option's
	// types ride beside pay_options, the caster's own graveyard list.
	"CardTypesAtLeast": surfacePublicPile,
	"PayCardTypes":     surfacePrivate,
	// #9889: that a fixed-count graveyard exile's options come in the
	// engine's payment order follows from the printed cost; the options
	// themselves stay private (PayOptions).
	"PayOrdered": surfacePublicPile,
	// #9954: the default pick is out of the caster's own options.
	"PayDefault": surfacePrivate,
	// #5390: a counter-removal price's count, kind, clause and shape are
	// printed; the options are "the creatures YOU control" and the
	// ceiling is what YOU could remove.
	"CounterCostN":        surfacePublicPile,
	"CounterCostKind":     surfacePublicPile,
	"CounterCostSelf":     surfacePublicPile,
	"CounterCostLabel":    surfacePublicPile,
	"CounterCostAmong":    surfacePublicPile,
	"CounterCostVariable": surfacePublicPile,
	"CounterCostMax":      surfacePrivate,
	"CounterCostOptions":  surfacePrivate,
	"TargetMode":          surfacePublicPile,
	"XLockedAtZero":       surfacePublicPile,
	"PhyrexianSymbols":    surfacePublicPile,
	"PhyrexianGranted":    surfacePublicPile,
	// #1172: the two board-derived lists. `legal_targets` is the
	// clause this offer leaves the spell with, resolved for the asking
	// seat; `pay_options` is "the blue cards in YOUR hand", "the cards
	// in YOUR graveyard" — not a target list (a cost does not target,
	// CR 601.2h) but one seat's all the same.
	"LegalTargets": surfacePrivate,
	"PayOptions":   surfacePrivate,
	// ADR 0135 §3: the same clause as legal_targets, one entry per
	// clause of a multi-clause rewrite (awaken), each resolved for the
	// asking seat.
	"Clauses": surfacePrivate,
	// #1727: "the creatures YOU control" for a sacrifice price — the
	// same per-seat list as pay_options, in the sacrifice picker's shape.
	"SacrificeOptions": surfacePrivate,
	// S9-12: an offer's battlefield half (Lunar Hatchling's "Exile a land
	// you control") — its words are printed; the permanents YOU control
	// that could pay are one seat's.
	"ExilePermanentLabel":   surfacePublicPile,
	"ExilePermanentOptions": surfacePrivate,
	// ADR 0135 §1: "the untapped creatures YOU control" for a tap price,
	// in the tap picker's shape.
	"TapOptions": surfacePrivate,
	// ADR 0135 §4: that an offer is emerge is printed on the card; the
	// price per creature YOU control is one seat's.
	"ReducesByManaValue": surfacePublicPile,
	"SacrificePrices":    surfacePrivate,
	"ReducesByPower":     surfacePublicPile,
	"TapPrices":          surfacePrivate,
	// #7585: what the turned-face-up trigger could target, resolved for
	// the asking seat like legal_targets.
	"TurnedUpTargets": surfacePrivate,
	// #7635: the morph, megamorph or disguise cost is printed.
	"TurnUpCost": surfacePublicPile,
	// #1686: same reasoning as PrintedCostTimingClosed above — public
	// board state, not per-viewer.
	"TimingClosed": surfacePublicPile,
	// #5363: same reasoning as TimingClosed.
	"OpensFlashRequired": surfacePublicPile,
	// #3225: the offer's X ceiling folded with the card's board-set one,
	// the same per-seat number the card's own x_max is.
	"XMax": surfacePrivate,
	// ADR 0126 §6: what the spell does when cast for this cost, read
	// off the printed card like Label.
	"Purpose": surfacePublicPile,
}

// TestHandPublicCastSurfaceIsAnAllowlist is the #1169 guard, and it is
// the reflection shape TestRedactionZoneByViewer above uses one field
// list over: every field of the block, placed by a table, checked
// against what the strip actually leaves behind.
//
// It fails three ways, and each is a thing that went wrong before:
// a field nobody placed (the list went stale), a field the hand strip
// keeps that the table says it should not (a leak), and a field the
// strip clears that the table says is public (a regression on a
// public pile, where the same function does the stripping).
func TestHandPublicCastSurfaceIsAnAllowlist(t *testing.T) {
	lt := &LegalTargetsView{Cards: []string{"target"}, Min: 1, Max: 1}
	full := everyFieldCastSurface(lt)
	assertEveryExportedFieldSet(t, "CastSurfaceView", reflect.ValueOf(full))

	typ := reflect.TypeOf(CastSurfaceView{})
	for i := 0; i < typ.NumField(); i++ {
		if _, ok := castSurfaceScopes[typ.Field(i).Name]; !ok {
			t.Fatalf("CastSurfaceView.%s is not placed in castSurfaceScopes: say whether a viewer "+
				"shown one card of somebody else's HAND may read it, and whether a bystander at a "+
				"public pile may", typ.Field(i).Name)
		}
	}

	// #1172: and every field of the two NESTED blocks, placed the same
	// way. A field nobody has placed fails here rather than defaulting
	// to public, which is the direction that leaks.
	for name, typ := range map[string]reflect.Type{
		"ModeOptionView":      reflect.TypeOf(ModeOptionView{}),
		"AlternativeCostView": reflect.TypeOf(AlternativeCostView{}),
	} {
		table := modeOptionScopes
		if name == "AlternativeCostView" {
			table = alternativeCostScopes
		}
		for i := 0; i < typ.NumField(); i++ {
			if _, ok := table[typ.Field(i).Name]; !ok {
				t.Fatalf("%s.%s is not placed: say whether it comes off the PRINTED CARD (public "+
					"with its parent on a pile) or off the board for one player (#1172)",
					name, typ.Field(i).Name)
			}
		}
	}

	// A HAND and a GRAVEYARD, through the one function that knows the
	// field list. The graveyard column is not decoration: it is what
	// stops the hand's narrowing being applied to the piles a card in
	// them is genuinely public in.
	for _, kind := range []game.ZoneKind{game.ZoneHand, game.ZoneGraveyard} {
		public := castStamps{CastSurfaceView: full}.publicIn(kind).CastSurfaceView
		got := reflect.ValueOf(public)
		for i := 0; i < typ.NumField(); i++ {
			name := typ.Field(i).Name
			want := castSurfaceScopes[name].survivesIn(kind)
			if set := !got.Field(i).IsZero(); set != want {
				t.Errorf("%s: %s set=%v, want %v", kind, name, set, want)
			}
		}
		// #1172: the nested half. On a HAND the parents are gone
		// altogether, so there is nothing to walk; on a public pile
		// they survive and each nested field has to land where its
		// table put it.
		if kind == game.ZoneHand {
			if public.Modes != nil || public.AlternativeCosts != nil {
				t.Errorf("hand: the parents of the nested blocks survived the strip")
			}
			continue
		}
		if public.Modes == nil || len(public.Modes.Options) != 1 {
			t.Fatalf("%s: `modes` did not survive the public strip; the nested check below is vacuous", kind)
		}
		assertNestedScopes(t, kind, "modes[0]", reflect.ValueOf(public.Modes.Options[0]), modeOptionScopes)
		if len(public.AlternativeCosts) != 1 {
			t.Fatalf("%s: `alternative_costs` did not survive the public strip", kind)
		}
		assertNestedScopes(t, kind, "alternative_costs[0]",
			reflect.ValueOf(public.AlternativeCosts[0]), alternativeCostScopes)

		// And the copy is a COPY: blanking the public projection in
		// place would take the nested sets off the asking seat's own
		// answer as well, because the two come out of ONE
		// castStampsFor call and share the pointer and the slice
		// header.
		if full.Modes.Options[0].LegalTargets == nil || full.Modes.Options[0].Clauses == nil {
			t.Errorf("%s: the public strip reached through into the seat's own `modes`", kind)
		}
		if full.AlternativeCosts[0].LegalTargets == nil || full.AlternativeCosts[0].PayOptions == nil ||
			full.AlternativeCosts[0].SacrificeOptions == nil || full.AlternativeCosts[0].Clauses == nil {
			t.Errorf("%s: the public strip reached through into the seat's own `alternative_costs`", kind)
		}
	}
}

// assertNestedScopes checks one nested block against its table: a
// surfacePrivate field must be gone from the public projection and
// every other field must still be there (#1172).
func assertNestedScopes(t *testing.T, kind game.ZoneKind, path string, v reflect.Value, table map[string]castSurfaceScope) {
	t.Helper()
	typ := v.Type()
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		want := table[name].survivesIn(kind)
		if set := !v.Field(i).IsZero(); set != want {
			t.Errorf("%s: %s.%s set=%v, want %v", kind, path, name, set, want)
		}
	}
}

// And end to end, which is the half a unit test over publicIn cannot
// answer: the fields the table calls pile-public must actually be gone
// from a NON-OWNER's copy of a revealed hand card — on the card and on
// its FACES, which is where the old hand-rolled list never reached.
//
// The adventure fixture from per_face_announce_view_test.go, because a
// revealed multi-face card is the case that was live: #992 publishes a
// price list per castable face, `keepKnownInHandZone` cleared the
// CARD's fields by name and nothing else, so a knower of one revealed
// adventure card read its owner's whole per-face offer list.
func TestRevealedHandCardAndItsFacesDropThePileOnlyFields(t *testing.T) {
	withFaceCatalog(t)
	withAltCostsByOracle(t, map[string][]game.AlternativeCost{
		adventureOracle:        {{Key: "overload", Label: "Overload {4}{R}", ManaCost: "{4}{R}", ClearsTargets: true}},
		adventureOracle + "#1": {{Key: "evoke", Label: "Evoke {R}", ManaCost: "{R}"}},
	})
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]

	bear := game.NewCard("Bear", opp.ID)
	bear.TypeLine = "Creature — Bear"
	g.Battlefield.PushTop(bear)

	// Revealed: the opponent is a knower, so the card survives
	// keepKnownInHandZone and the assertions below are answered by
	// the stamp rather than by the redaction of a card nobody sees.
	c := adventureCard(me.ID, me.ID, opp.ID)
	id := c.InstanceID
	me.Hand.PushTop(c)

	ownHand := ViewOfGameFor(g, me.ID.String()).Seats[0].Hand
	own := cardInSeatZone(t, ownHand, id)
	ownBack := faceOf(t, ownHand, id, 1)
	// Non-vacuity, both levels: the owner is offered a price list on
	// the card and a different one on the Adventure half.
	if keys := keysOf(own.AlternativeCosts); !sameStrings(keys, []string{"overload"}) {
		t.Fatalf("the hand's owner lost their own offers: %v", keys)
	}
	if keys := keysOf(ownBack.AlternativeCosts); !sameStrings(keys, []string{"evoke"}) {
		t.Fatalf("the hand's owner lost the Adventure half's offers: %v", keys)
	}

	theirHand := ViewOfGameFor(g, opp.ID.String()).Seats[0].Hand
	theirs := cardInSeatZone(t, theirHand, id)
	if !theirs.KnownByYou {
		t.Fatalf("the fixture hid the card from the knower; every assertion below would be vacuous")
	}
	if len(theirs.Faces) != 2 {
		t.Fatalf("the knower's copy ships %d faces, want both halves", len(theirs.Faces))
	}
	for _, probe := range []struct {
		label string
		got   CastSurfaceView
	}{
		{"the card", theirs.CastSurfaceView},
		{"faces[0]", theirs.Faces[0].CastSurfaceView},
		{"faces[1]", theirs.Faces[1].CastSurfaceView},
	} {
		v := reflect.ValueOf(probe.got)
		typ := v.Type()
		for i := 0; i < typ.NumField(); i++ {
			name := typ.Field(i).Name
			if castSurfaceScopes[name].survivesIn(game.ZoneHand) || v.Field(i).IsZero() {
				continue
			}
			t.Errorf("a knower of a revealed hand card read %s.%s off it: %+v",
				probe.label, name, v.Field(i).Interface())
		}
	}
	// And the allowlisted half really is still there, or the check
	// above would pass on a card that lost everything.
	if theirs.Faces[1].TargetMode != "any" {
		t.Errorf("faces[1].target_mode = %q on a revealed card, want the public \"any\"", theirs.Faces[1].TargetMode)
	}
}
