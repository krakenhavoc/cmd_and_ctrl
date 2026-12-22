package game

import (
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// granted_abilities.go — CR 113.10 and CR 613.1f: an effect that
// gives ANOTHER permanent an ability. ADR 0093 is the decision; this
// file is the seam it describes (the ADR's PR 1), and it is the whole
// of it outside three one-line hooks in the layer pass.
//
// # The shape
//
// A grant is a catalog BUNDLE (effects.AbilityGrant, the #665 bundle a
// copy's "except it has …" clause already names), registered under
// GrantKey. A layer-6 static that grants it declares the bundle's key
// in StaticAbility.GrantAbilities, and the engine appends one
// GrantedAbility — the key and the granting object — to the
// recipient's Characteristic in that static's timestamp slot. Nothing
// else is written anywhere: no closure on the recipient, no second
// field on Card, nothing persisted that a restore could not re-derive.
//
// # How a reader finds it
//
// There is still ONE lookup seam (ADR 0093 Decision 2). CatalogAbilityKey
// — the "what does this permanent DO" accessor every ability reader
// already goes through — composes the object's own key with its
// layered grants:
//
//	own                         (unchanged: no grants, the fast path)
//	own|grant:<a>|grant:<b>     (layered grants)
//	|grant:<a>                  (own abilities removed, face down, or
//	                             an uncatalogued card: the grant stays)
//
// and catalogDef answers the composite by merging each bundle into the
// card's definition, as it has since #665. So the trigger harvest, the
// cost-modifier gather and the rest see a granted ability with no
// change of their own. The two readers that DO change are the activated
// and mana ability accessors, because their rows carry an index the
// wire sends back and a granted row must be told apart from an own row
// — see ActivatedAbilitiesWithOrigins and ManaAbilitiesWithOrigins.
//
// # What "this creature" means
//
// The recipient. Every reader walks the RECIPIENT's key, so a granted
// ability is handed the host as its source everywhere: {T} taps the
// host, the host's controller activates it (CR 602.2), and CR 302.6's
// sickness check reads the host (ADR 0093 Decision 4).

// GrantedAbility is one layer-6 grant on an object: the bundle and the
// object that granted it.
type GrantedAbility struct {
	// Key is the bundle's catalog key, always in GrantKey form
	// ("grant:<name>").
	Key string
	// Source is the granting object. It is for the wire label and for
	// nothing else — the rules never ask who granted an ability, only
	// whether the object has it (CR 113.10).
	Source uuid.UUID
	// Activator is the "you" of the granting effect: the controller of
	// the static's source, or of the resolving spell or ability whose
	// duration grant this is, as the layer pass writes it. Nothing reads
	// it but a granted row that says "Only you may activate this
	// ability" (ActivatedAbilityShape.GrantorOnly, ADR 0106 §1 amendment
	// 2026-10-09, #1947). A creature that changes hands keeps the player
	// who gave it the ability, because that is who "you" was.
	Activator uuid.UUID
	// UntilEndOfTurn marks a grant a resolved effect gave a card in a
	// graveyard "until end of turn" (Cursecloth Wrappings): the cleanup
	// sweep (CR 514.2) takes it from the card. False for every other
	// grant, which lasts as long as its source or object does.
	UntilEndOfTurn bool
}

// GrantAbility appends one granted bundle to a characteristic. It is
// the ONE writer of Characteristic.GrantedAbilities, called by the
// layer engine for a static that declares StaticAbility.GrantAbilities.
// An empty key is ignored rather than recorded: a nameless grant would
// compose into a key that looks up nothing.
//
// Identical grants are NOT merged (ADR 0093 Decision 5, CR 113.2c): two
// Cryptolith Rites give a creature two instances of the ability.
func (c *Characteristic) GrantAbility(key string, source, activator uuid.UUID) {
	key = GrantKey(key)
	if key == "" {
		return
	}
	c.GrantedAbilities = append(c.GrantedAbilities, GrantedAbility{Key: key, Source: source, Activator: activator})
}

// layeredGrants returns the object's current layer-6 grants, or nil for
// every object that has none — which is every card off the battlefield
// (no effective characteristic) and nearly every card on it.
func layeredGrants(c *Card) []GrantedAbility {
	if c.effective == nil {
		return nil
	}
	return c.effective.GrantedAbilities
}

// ownAbilityKey is the object's OWN abilities' catalog key: its printed
// and copy-granted abilities (CatalogKey), or "" when a CR 613.1f
// removal applies to it. Since ADR 0093 that is what AbilitiesRemoved
// means — "its own abilities are gone" — and a layered grant is not
// one of them.
func ownAbilityKey(c *Card) string {
	if c.lostAllAbilities() {
		return ""
	}
	return catalogKeyOf(c)
}

// AbilityKeyFromLKI is CatalogAbilityKey for a harvest that holds a
// last-known-information snapshot instead of a live permanent: the LTB
// harvest, whose permanent has already left the battlefield and lost its
// layer cache. CR 603.10a judges a leaves-the-battlefield trigger on
// what the permanent looked like while it was still there, so the own
// half is read against the snapshot's AbilitiesRemoved and the granted
// half is the snapshot's GrantedAbilities.
//
// `identity` supplies what the snapshot does not carry — the oracle ID,
// token key, face and copy grants the catalog is keyed by. This and
// CatalogAbilityKey are the only two places the composition is written.
func AbilityKeyFromLKI(identity Card, lki Characteristic) string {
	own := ""
	if !lki.AbilitiesRemoved {
		own = withRemovedRows(CatalogKey(identity), lki.RemovedOwnAbilities)
	}
	return composeAbilityKey(own, lki.GrantedAbilities)
}

// --- ability refs (ADR 0093 Decision 5) -------------------------------

// Ability refs name ONE row of an object's activated or mana ability
// list in a way that survives the list changing under it. The wire
// indexes are positional, and a grant appearing or disappearing between
// the view and the announcement can move a row; a ref sent back beside
// the index lets the engine refuse the move rather than fire whatever
// now sits at that index (#544).
//
//	own:<i>                   the object's own ability i, counted in its
//	                          FULL declared list (so a designation gate
//	                          opening does not renumber it)
//	land:<colour>             a CR 305.6 intrinsic land ability
//	grant:<bundle>:<i>:<n>    ability i of the nth instance of that
//	                          granted bundle on this object
//	borrow:<key>:<i>:<n>      the nth lent instance of row i of a catalog
//	                          list (ADR 0155, borrowed_abilities.go)
//	borrow:land:<colour>:<n>  the nth lent intrinsic land ability
const (
	abilityRefOwn   = "own:"
	abilityRefLand  = "land:"
	abilityRefGrant = "grant:"
)

// OwnAbilityRef is the ref of an object's own ability at index i of its
// full declared list.
func OwnAbilityRef(i int) string { return abilityRefOwn + strconv.Itoa(i) }

// IntrinsicLandAbilityRef is the ref of a CR 305.6 intrinsic land
// ability, keyed by the colour it adds.
func IntrinsicLandAbilityRef(color string) string { return abilityRefLand + color }

// GrantedAbilityRef is the ref of ability i of the nth (0-based)
// instance of a granted bundle. `key` may be in either spelling.
func GrantedAbilityRef(key string, i, n int) string {
	return abilityRefGrant + strings.TrimPrefix(key, GrantKeyPrefix) + ":" + strconv.Itoa(i) + ":" + strconv.Itoa(n)
}

// AbilityOrigin says where one row of an ability list came from.
type AbilityOrigin struct {
	// Ref is the row's stable ref.
	Ref string
	// Grant is the bundle's catalog key for a granted row; "" for the
	// object's own and intrinsic abilities.
	Grant string
	// GrantedBy is the granting object for a granted row; uuid.Nil
	// otherwise.
	GrantedBy uuid.UUID
	// Activator is the player the grant's "you" was when it was
	// written (GrantedAbility.Activator); uuid.Nil for an own or
	// intrinsic row. For a borrowed row, the borrowing static's "you".
	Activator uuid.UUID
	// Borrowed marks a row another object lent this one (ADR 0155):
	// LentBy is the lender, and Lent the whole entry — the catalog row
	// it names, the borrow it came from — pointing into the borrower's
	// layered characteristic, which a pass never writes again (the next
	// pass builds a new one). Nil for every other row. GrantedBy is the
	// borrowing static's source. Grant stays empty, so Granted() is
	// false.
	Borrowed bool
	LentBy   uuid.UUID
	Lent     *BorrowedAbility
}

// Granted reports whether the row is a layer-6 grant.
func (o AbilityOrigin) Granted() bool { return o.Grant != "" }

// AbilityOrigins is a list of row origins, parallel to the ability list
// it describes. A NIL list is the fast path and means "every row is the
// object's own ability at that same index", which is what an object with
// no grant, no designation gate and no intrinsic land ability has.
type AbilityOrigins []AbilityOrigin

// Ref returns row i's ref.
func (o AbilityOrigins) Ref(i int) string {
	if o == nil {
		return OwnAbilityRef(i)
	}
	if i < 0 || i >= len(o) {
		return ""
	}
	return o[i].Ref
}

// At returns row i's origin; the zero-grant own origin on the fast path.
func (o AbilityOrigins) At(i int) AbilityOrigin {
	if o == nil || i < 0 || i >= len(o) {
		return AbilityOrigin{Ref: OwnAbilityRef(i)}
	}
	return o[i]
}

// staleAbilityRef reports whether an announcement's ref no longer names
// the row at its index. An absent ref is accepted — one release of
// client skew, ADR 0093 Decision 5 — and so is a ref that matches.
func staleAbilityRef(ref string, index, n int, origins AbilityOrigins) bool {
	if ref == "" {
		return false
	}
	if index < 0 || index >= n {
		return true
	}
	return origins.Ref(index) != ref
}

// ActivatedAbilityOrigins is ActivatedAbilitiesWithOrigins' origin list
// alone.
func ActivatedAbilityOrigins(c Card) AbilityOrigins {
	_, o := activatedAbilityRows(&c, true)
	return o
}

// ActivatedAbilitiesWithOrigins returns the object's activated abilities
// — its own, then every layered grant's in layer-6 order — with the
// origin of each row (ADR 0093 Decision 5). Granted rows are always
// LAST, so a grant appearing never renumbers a row that was already
// there.
func ActivatedAbilitiesWithOrigins(c Card) ([]ActivatedAbilityShape, AbilityOrigins) {
	return activatedAbilityRows(&c, true)
}

// activatedAbilityRows is the one body behind ActivatedAbilitiesForCard
// and ActivatedAbilitiesWithOrigins. With wantOrigins false it builds no
// origin list and, for an object with no grant, allocates nothing.
// Takes a pointer so neither it nor the catalog-key read copies the
// card (#1498).
func activatedAbilityRows(c *Card, wantOrigins bool) ([]ActivatedAbilityShape, AbilityOrigins) {
	var own []ActivatedAbilityShape
	var ownIdx []int
	// S24 layer 6: a permanent an ability-removing effect applies to
	// has none of its OWN activated abilities, and that has to be
	// checked BEFORE the instance-carried list as well as before the
	// catalog. A Clue token's "{2}, Sacrifice this: Draw a card" is an
	// activated ability like any other, and Darksteel Mutation takes it
	// away exactly as it takes away Sol Ring's. What it does NOT take
	// is a grant with a later timestamp (CR 613.6) — the layer pass has
	// already decided which of those survived, and they are below.
	if !c.lostAllAbilities() {
		switch {
		// S21 sub-PR 4: intrinsic abilities win — a token has no oracle
		// ID for the catalog to key on, and Food / Clue / Blood ARE
		// their activated ability. Not designation-gated: a token
		// carries its own abilities and has no catalog entry to print a
		// designation on.
		//
		// ADR 0160: not under an exchanged text box, whose key answers
		// below — the carried list is the token's own text.
		case len(c.ActivatedAbilities) > 0 && c.TextBox == nil:
			own = c.ActivatedAbilities
		case CatalogActivatedAbilities != nil:
			// #521: an object with no entry has the empty key, whether
			// because it is uncatalogued or because CR 708.2a has
			// silenced it.
			if key := catalogKeyOf(c); key != "" {
				// ADR 0071: an ability gated on a designation the
				// permanent does not have is not on the permanent.
				removedRows := ownActivatedRemovals(c)
				own, ownIdx = activeOnlyIndexed(c, CatalogActivatedAbilities(key), func(a ActivatedAbilityShape) Designation {
					return a.ActiveWhen
				}, wantOrigins || removedRows)
				// #1859: a row switched off one at a time. The survivors
				// keep their declared-list index, so their refs hold.
				if removedRows {
					own, ownIdx = dropRemovedActivated(c, own, ownIdx)
				}
				// S9-10: a copy grant's bundle (CR 707.9a) is merged
				// into the composite key, so its "equal to its mana
				// cost" row is one of the object's own (The
				// Miniaturizer's Equipment token copy).
				own = withSourceManaCosts(c, own)
			}
		}
	}
	// ADR 0093 amendment 2026-10-13: a permanent's layered grants, or a
	// card's zone grants (zone_grants.go) — the same GrantedAbility data,
	// so the rows below and their refs need no second path.
	grants := abilityGrantsOf(c)
	if len(grants) == 0 || CatalogActivatedAbilities == nil {
		out, origins := own, AbilityOrigins(nil)
		if wantOrigins && ownIdx != nil {
			origins = ownOrigins(len(own), ownIdx)
		}
		return withBorrowedActivated(c, out, origins, wantOrigins)
	}
	var out []ActivatedAbilityShape
	var origins AbilityOrigins
	for gi, gr := range grants {
		abs := CatalogActivatedAbilities(gr.Key)
		if len(abs) == 0 {
			continue
		}
		if out == nil {
			out = make([]ActivatedAbilityShape, 0, len(own))
			out = append(out, own...)
			if wantOrigins {
				origins = ownOrigins(len(own), ownIdx)
			}
		}
		n := grantOccurrence(grants, gi)
		for i, a := range abs {
			// "Its cost is equal to its mana cost" (embalm from Cursecloth
			// Wrappings): one bundle serves every card, so the cost is read
			// off the card that has the row.
			a = withSourceManaCost(c, a)
			out = append(out, a)
			if wantOrigins {
				origins = append(origins, AbilityOrigin{
					Ref:       GrantedAbilityRef(gr.Key, i, n),
					Grant:     gr.Key,
					GrantedBy: gr.Source,
					Activator: gr.Activator,
				})
			}
		}
	}
	if out == nil {
		// Every grant on this object is a bundle with no activated
		// ability (a granted trigger, a granted mana ability).
		out = own
		if wantOrigins && ownIdx != nil {
			origins = ownOrigins(len(own), ownIdx)
		}
	}
	return withBorrowedActivated(c, out, origins, wantOrigins)
}

// withBorrowedActivated appends the fourth half, the rows a borrow lent
// the object (ADR 0155), after own and granted. `rows` and `origins` are
// the first halves; a nil `origins` means every row is own at its index.
// An object with no borrow gets its inputs back, after one nil test.
func withBorrowedActivated(c *Card, rows []ActivatedAbilityShape, origins AbilityOrigins, wantOrigins bool) ([]ActivatedAbilityShape, AbilityOrigins) {
	if len(layeredBorrows(c)) == 0 {
		return rows, origins
	}
	lent, lentOrigins := borrowedActivatedRows(c, wantOrigins)
	if len(lent) == 0 {
		return rows, origins
	}
	if len(rows) == 0 {
		return lent, lentOrigins
	}
	out := make([]ActivatedAbilityShape, 0, len(rows))
	out = append(out, rows...)
	out = append(out, lent...)
	if !wantOrigins {
		return out, nil
	}
	if origins == nil {
		origins = ownOrigins(len(rows), nil)
	} else {
		origins = append(AbilityOrigins(nil), origins...)
	}
	return out, append(origins, lentOrigins...)
}

// ManaAbilityOrigins is ManaAbilitiesWithOrigins' origin list alone.
func ManaAbilityOrigins(c Card) AbilityOrigins {
	_, o := manaAbilityRows(&c, true)
	return o
}

// ManaAbilitiesWithOrigins returns the object's mana abilities — its
// own declared abilities, then its CR 305.6 intrinsic land abilities,
// then every layered grant's in layer-6 order — with the origin of each
// row (ADR 0093 Decision 5).
func ManaAbilitiesWithOrigins(c Card) ([]ManaAbilityShape, AbilityOrigins) {
	return manaAbilityRows(&c, true)
}

// ManaAbilitiesWithOriginsOf is ManaAbilitiesWithOrigins without the
// receiver copy (#2113). The returned slices are read-only: a land's
// intrinsic row is shared (intrinsicLandRows).
func ManaAbilitiesWithOriginsOf(c *Card) ([]ManaAbilityShape, AbilityOrigins) {
	return manaAbilityRows(c, true)
}

// manaAbilityRows is the one body behind ManaAbilitiesForCard and
// ManaAbilitiesWithOrigins. Takes a pointer so neither it nor the
// catalog-key read copies the card (#1498).
//
// #5661: every row carries the permanent's own life surcharge
// (mana_ability_life_tax.go), so no reader can price a row without it.
func manaAbilityRows(c *Card, wantOrigins bool) ([]ManaAbilityShape, AbilityOrigins) {
	rows, origins := untaxedManaAbilityRows(c, wantOrigins)
	return taxedManaRows(rows, manaAbilityLifeTaxOf(c)), origins
}

// untaxedManaAbilityRows is manaAbilityRows before the permanent's life
// surcharge: the rows as their definitions price them.
func untaxedManaAbilityRows(c *Card, wantOrigins bool) ([]ManaAbilityShape, AbilityOrigins) {
	var declared []ManaAbilityShape
	carried := false // declared is a token's own list, not the catalog's
	switch {
	// S24 layer 6: an ability-removing effect takes the DECLARED half
	// and leaves the INTRINSIC half, and the split is the whole of
	// CR 305.7. "Enchanted permanent is a colorless Forest land"
	// removes the abilities the permanent's rules text generated — Sol
	// Ring's "{T}: Add {C}{C}", a Signet's filter — and grants the mana
	// ability that comes with the new land type. That second half is
	// not printed on the card and is not in the catalog: it is derived
	// from the effective subtypes, below, by the same effect that did
	// the removing, so it survives on the other side of this switch
	// rather than being re-granted. And since ADR 0093 a THIRD half
	// survives too — a layer-6 grant, which is not the object's own.
	case c.lostAllAbilities() && !c.effective.ManaAbilitiesKept:
		declared = nil
	// CR 708.2a: a face-down permanent has no text, so nothing it
	// carries declares a mana ability — CatalogKey is already silent,
	// and this closes the other door, a TOKEN's card-carried slice (a
	// Treasure turned face down by Cyber Conversion is not a Treasure).
	// A listed Forest still taps for {G}: that is the intrinsic half
	// below, read off the listed subtype (#1270).
	//
	// ADR 0160: unless an exchange gave it a text box (layer 3 follows
	// layer 1b); then the exchanged key below answers.
	case c.faceDownPermanent() && c.TextBox == nil:
		declared = nil
	// S21 sub-PR 1: instance abilities win — a token has no oracle ID
	// for the catalog to key on. Not under an exchanged text box (ADR
	// 0160): the carried list is the token's OWN text, which it no
	// longer has.
	case len(c.ManaAbilities) > 0 && c.TextBox == nil:
		declared = c.ManaAbilities
		carried = true
	// The OWN key, not CatalogAbilityKey: that one composes the
	// layered grants in too, and they are the third half below. And
	// CatalogKey, not c.OracleID: an MDFC back face keys on
	// "<oracle_id>#N" (#357).
	case CatalogManaAbilities != nil:
		declared = CatalogManaAbilities(catalogKeyOf(c))
	}
	intrinsic := intrinsicLandManaAbilities(c)
	grants := layeredGrants(c)
	// #7234: the planner's read (no origins) of a permanent that merges
	// its own and intrinsic rows with granted ones (every land under
	// Chromatic Lantern) answers from mergedManaMemo instead of
	// rebuilding the list. Not for a token's carried list, whose backing
	// array every clone copies, so it would never hit.
	var memoKey mergedManaKey
	memo := false
	if !wantOrigins && !carried {
		if memoKey, memo = mergedManaKeyOf(c, declared, intrinsic, grants); memo {
			if rows, ok := mergedManaMemo.get(memoKey); ok {
				return rows, nil
			}
		}
	}
	var granted []ManaAbilityShape
	var grantedOrigins AbilityOrigins
	if len(grants) > 0 && CatalogManaAbilities != nil {
		for gi, gr := range grants {
			abs := CatalogManaAbilities(gr.Key)
			if len(abs) == 0 {
				continue
			}
			n := grantOccurrence(grants, gi)
			for i, a := range abs {
				granted = append(granted, a)
				if wantOrigins {
					grantedOrigins = append(grantedOrigins, AbilityOrigin{
						Ref:       GrantedAbilityRef(gr.Key, i, n),
						Grant:     gr.Key,
						GrantedBy: gr.Source,
					})
				}
			}
		}
	}
	// ADR 0155: the fourth half, the rows a borrow lent the object.
	borrowed, borrowedOrigins := borrowedManaRows(c, wantOrigins)
	// The fast path, and the pre-ADR-0093 answer exactly: no intrinsic
	// half, no granted half and no borrowed half.
	if len(intrinsic) == 0 && len(granted) == 0 && len(borrowed) == 0 {
		return declared, nil
	}
	// Still no grant and no origins wanted: hand back the half that is
	// there without allocating, as the accessor always has.
	if len(declared) == 0 && len(granted) == 0 && len(borrowed) == 0 {
		if !wantOrigins {
			return intrinsic, nil
		}
		// #2113: the one-type land's origin row is shared too.
		if o := intrinsicLandOriginsFor(intrinsic); o != nil {
			return intrinsic, o
		}
	}
	// A declared ability and an intrinsic one can name the same
	// colour — every catalog dual land ("{T}: Add {B} or {G}") is
	// printed with the land types that would have produced the same
	// mana, and doubling it up would put two ways to make {B} in the
	// client's ability row. Keep the declared shape (it may carry a
	// rider or a pipe) and add only colours it cannot make. The
	// dedupe is against the OWN half only: a granted any-colour
	// ability is a different ability, and a Forest under Chromatic
	// Lantern has both (ADR 0093 Decision 5).
	covered := producibleColors(declared)
	out := make([]ManaAbilityShape, 0, len(declared))
	var origins AbilityOrigins
	if wantOrigins {
		origins = make(AbilityOrigins, 0, cap(out))
	}
	for i, ab := range declared {
		out = append(out, ab)
		if wantOrigins {
			origins = append(origins, AbilityOrigin{Ref: OwnAbilityRef(i)})
		}
	}
	for _, ab := range intrinsic {
		color := landTypeColorOf(ab)
		if len(declared) > 0 && covered[color] {
			continue
		}
		out = append(out, ab)
		if wantOrigins {
			origins = append(origins, AbilityOrigin{Ref: IntrinsicLandAbilityRef(color)})
		}
	}
	out = append(out, granted...)
	out = append(out, borrowed...)
	if wantOrigins {
		origins = append(origins, grantedOrigins...)
		origins = append(origins, borrowedOrigins...)
	}
	if memo {
		out = out[:len(out):len(out)]
		mergedManaMemo.put(memoKey, out)
	}
	return out, origins
}

// mergedManaMemo (#7234) holds untaxedManaAbilityRows' merged no-origins
// answer for a permanent with granted mana rows, keyed by the identity
// of every slice the merge reads: the declared catalog rows, the shared
// intrinsic rows (intrinsicLandRows, intrinsicLandOrderRows) and each
// grant's catalog rows, in order. The answer is a function of those
// slices' contents, which the catalog never changes, so the key
// VALIDATES itself as mergedDefMemo's does: a test that swaps
// CatalogManaAbilities hands back other slices and simply misses. The
// map's keys keep those slices alive, so an address is never reused for
// another slice while its entry stands. The rows handed out are SHARED
// and READ-ONLY, capacity clipped, as the catalog's own are.
var mergedManaMemo = &mergedManaCache{}

// mergedManaMemoLimit bounds the memo as mergedDefMemoLimit does: the
// distinct (card, grant set) pairs a process sees are few, and hitting
// the bound clears the memo, because a rebuild is cheap and correct.
const mergedManaMemoLimit = 1024

// mergedManaMaxGrants is the most layered grants a memo key holds; a
// permanent with more rebuilds its rows as before.
const mergedManaMaxGrants = 4

type manaRowsRef struct {
	first *ManaAbilityShape
	n     int
}

func manaRowsRefOf(rows []ManaAbilityShape) manaRowsRef {
	if len(rows) == 0 {
		return manaRowsRef{}
	}
	return manaRowsRef{first: &rows[0], n: len(rows)}
}

type mergedManaKey struct {
	declared, intrinsic manaRowsRef
	grants              [mergedManaMaxGrants]manaRowsRef
	n                   int
}

// mergedManaKeyOf is the memo key for this read, or false when the read
// is not one the memo holds: no grant with mana rows (the fast paths
// answer those without allocating), more grants than a key holds, or a
// borrow (ADR 0155), whose rows are built per read.
func mergedManaKeyOf(c *Card, declared, intrinsic []ManaAbilityShape, grants []GrantedAbility) (mergedManaKey, bool) {
	var k mergedManaKey
	if len(grants) == 0 || len(grants) > mergedManaMaxGrants || CatalogManaAbilities == nil || len(layeredBorrows(c)) > 0 {
		return k, false
	}
	any := false
	for i, gr := range grants {
		r := CatalogManaAbilities(gr.Key)
		k.grants[i] = manaRowsRefOf(r)
		any = any || len(r) > 0
	}
	if !any {
		return k, false
	}
	k.declared = manaRowsRefOf(declared)
	k.intrinsic = manaRowsRefOf(intrinsic)
	k.n = len(grants)
	return k, true
}

type mergedManaCache struct {
	mu sync.RWMutex
	m  map[mergedManaKey][]ManaAbilityShape
}

func (c *mergedManaCache) get(k mergedManaKey) ([]ManaAbilityShape, bool) {
	c.mu.RLock()
	rows, ok := c.m[k]
	c.mu.RUnlock()
	return rows, ok
}

func (c *mergedManaCache) put(k mergedManaKey, rows []ManaAbilityShape) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil || len(c.m) >= mergedManaMemoLimit {
		c.m = make(map[mergedManaKey][]ManaAbilityShape, 64)
	}
	c.m[k] = rows
}

// grantOccurrence is how many earlier entries in `grants` name the same
// bundle as grants[i] — the <n> of a granted ref.
func grantOccurrence(grants []GrantedAbility, i int) int {
	n := 0
	for j := 0; j < i; j++ {
		if grants[j].Key == grants[i].Key {
			n++
		}
	}
	return n
}

// ownOrigins builds the origin list for an own-only ability list,
// mapping each row back to its index in the full declared list when a
// designation gate filtered it (ownIdx), or 1:1 when nothing did.
func ownOrigins(n int, ownIdx []int) AbilityOrigins {
	out := make(AbilityOrigins, n)
	for i := range out {
		k := i
		if ownIdx != nil {
			k = ownIdx[i]
		}
		out[i] = AbilityOrigin{Ref: OwnAbilityRef(k)}
	}
	return out
}

// activeOnlyIndexed is activeOnly that can also report, for a filtered
// list, each survivor's index in the input. The index list is nil when
// nothing was filtered or when it was not asked for.
func activeOnlyIndexed[T any](c *Card, all []T, gate func(T) Designation, wantIdx bool) ([]T, []int) {
	gated := false
	for i := range all {
		if gate(all[i]).IsGate() {
			gated = true
			break
		}
	}
	if !gated {
		return all, nil
	}
	out := make([]T, 0, len(all))
	var idx []int
	for i := range all {
		if gate(all[i]).Active(*c) {
			out = append(out, all[i])
			if wantIdx {
				idx = append(idx, i)
			}
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, idx
}

// --- the wire's text ---------------------------------------------------

// GrantedAbilityInfo is one ability another effect gave an object, as
// the view projects it (ADR 0093 Decision 8): the bundle's printed
// text and who granted it. Granted TRIGGERS have no ability row, so
// this is the only place a player sees them.
type GrantedAbilityInfo struct {
	// Key is the bundle's catalog key.
	Key string
	// Text is the bundle's printed text (effects.AbilityGrant.Text).
	Text string
	// Source is the granting object; uuid.Nil for a copy grant
	// (CR 707.9a), which is part of the object's own copiable values
	// and has no granting object on the board.
	Source uuid.UUID
}

// GrantedAbilitiesOf lists the granted abilities an object has right
// now: its copy grants first (they are part of its own abilities, so a
// removal takes them too), then its layered grants in layer-6 order.
// A bundle with no registered text is skipped — there is nothing to
// show — and so is every grant on an object whose own abilities are
// gone, for the copy half.
func GrantedAbilitiesOf(c Card) []GrantedAbilityInfo { return GrantedAbilitiesOfPtr(&c) }

// GrantedAbilitiesOfPtr is GrantedAbilitiesOf without the copy of the
// card (#3823): the view asks it of every permanent on every frame, and
// the by-value parameter escaped, a kilobyte on the heap each time.
func GrantedAbilitiesOfPtr(c *Card) []GrantedAbilityInfo {
	grants := layeredGrants(c)
	copyGrants := c.GrantedAbilities
	if c.lostAllAbilities() || c.faceDownPermanent() {
		copyGrants = nil
	}
	if len(grants) == 0 && len(copyGrants) == 0 && len(layeredBorrows(c)) == 0 {
		return nil
	}
	var out []GrantedAbilityInfo
	for _, k := range copyGrants {
		key := GrantKey(k)
		if text := GrantTextFor(key); text != "" {
			out = append(out, GrantedAbilityInfo{Key: key, Text: text})
		}
	}
	for _, gr := range grants {
		if text := GrantTextFor(gr.Key); text != "" {
			out = append(out, GrantedAbilityInfo{Key: gr.Key, Text: text, Source: gr.Source})
		}
	}
	// ADR 0155 Decision 10: one line per borrowing static, its printed
	// clause. The lent rows themselves are in the ability menu.
	for _, b := range borrowsOf(c) {
		out = append(out, GrantedAbilityInfo{Text: b.Label, Source: b.Source})
	}
	return out
}

// GrantTextFor is a bundle's printed text, or "" when the key names no
// registered bundle.
func GrantTextFor(key string) string {
	if d := catalogDef(GrantKey(key)); d != nil {
		return d.GrantText
	}
	return ""
}

// eventTargetIsGrantActivator is TriggeredAbility.EventTargetIsGrantActivator's
// test: the row must be one of a layer-6 grant, and the event's Target the
// "you" of the grant it came from (GrantedAbility.Activator, the occurrence
// numbering triggerGrantor uses). A row with no grant, or one whose grant
// has no live record (a last-known snapshot), never passes.
func eventTargetIsGrantActivator(t TriggeredAbility, source *Card, ev Event) bool {
	if ev.Target == uuid.Nil || !strings.HasPrefix(t.row.key, GrantKeyPrefix) {
		return false
	}
	n := 0
	for _, gr := range layeredGrants(source) {
		if gr.Key != t.row.key {
			continue
		}
		if n == t.row.occurrence {
			return gr.Activator != uuid.Nil && gr.Activator == ev.Target
		}
		n++
	}
	return false
}

// manaCostReducedBy is `cost` with `n` generic mana taken off it, never
// below {0} and never touching a coloured symbol (CR 118.7, 118.7a): the price a
// granted row's ManaFromSourceReducedBy names (Sue, Everlasting Dinosaur's
// "its mana cost minus {2}", S82 seam S8-09). An empty cost, a zero
// reduction or a cost that does not parse is returned unchanged.
func manaCostReducedBy(cost string, n int) string {
	if n <= 0 || cost == "" {
		return cost
	}
	pc, err := ParseCost(cost)
	if err != nil {
		return cost
	}
	// CR 118.7: a mana component reduced to nothing is {0}.
	if out := reduceGeneric(pc, n).String(); out != "" {
		return out
	}
	return "{0}"
}

// withSourceManaCost writes a bundle row's "equal to its mana cost" or
// "{X}, where X is its mana value" mana from the card that has the row.
// One bundle serves every card, so the cost is read off that card: the
// embalm from Cursecloth Wrappings, Graywater's Fixer's encore (CR 202.3).
func withSourceManaCost(c *Card, a ActivatedAbilityShape) ActivatedAbilityShape {
	if a.Cost.ManaFromSource && a.Cost.Mana == "" {
		a.Cost.Mana = manaCostReducedBy(c.ManaCost, a.Cost.ManaFromSourceReducedBy)
	}
	if a.Cost.ManaValueFromSource && a.Cost.Mana == "" {
		a.Cost.Mana = "{" + strconv.Itoa(c.ManaValue()) + "}"
	}
	return a
}

// withSourceManaCosts is withSourceManaCost over the object's own rows. It
// copies the list only when a row needs writing, so the catalog's slice is
// never changed and an object with no such row allocates nothing.
func withSourceManaCosts(c *Card, rows []ActivatedAbilityShape) []ActivatedAbilityShape {
	var out []ActivatedAbilityShape
	for i, a := range rows {
		if (!a.Cost.ManaFromSource && !a.Cost.ManaValueFromSource) || a.Cost.Mana != "" {
			continue
		}
		if out == nil {
			out = append([]ActivatedAbilityShape(nil), rows...)
		}
		out[i] = withSourceManaCost(c, a)
	}
	if out == nil {
		return rows
	}
	return out
}
