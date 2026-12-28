package game

import (
	"errors"

	"github.com/google/uuid"
)

// token_create.go is the engine's ONE token-creation path (#762).
//
// CR 111.1: "a token is a marker used to represent any permanent
// that isn't represented by a card." CR 701.7b: "to create one or
// more tokens ... is to put the specified numbers and kinds of those
// tokens onto the battlefield." Three entry points used to say that
// in Go — a straight creation, a creation with entry options, and a
// creation attacking — each with its own copy of the mint-and-push
// loop, and none of them opening a replacement window. Nothing could
// double a token, nothing could swap what kind it was, and a created
// token skipped the battlefield-entry replacements every other
// permanent gets: no enters-tapped, no enters-with-counters, no ETB
// hook.
//
// # Two events, in the order the rules apply them
//
// CR 701.7b makes "create N tokens" ONE event, so a doubler modifies
// the instruction rather than each token:
//
//  1. RepEventCreateTokens — the creation instruction. Opened ONCE
//     however many tokens it makes and whatever kinds they are.
//     Parallel Lives, Anointed Procession, Doubling Season, Primal
//     Vigor and Mondrak multiply its counts; Academy Manufactor
//     rewrites its kind set. Two Anointed Processions are two
//     objects contributing ONE declared effect, so #792's
//     identical-window skip applies and nobody is asked to order
//     them — the answer is ×4 either way. A Doubling Season and an
//     Academy Manufactor are DIFFERENT effects and the affected
//     player really is asked, because the orders differ: doubling a
//     Clue and then making one of each is two of each kind, and
//     making one of each and then doubling is also two of each —
//     but a Manufactor applied to a Clue that Doubling Season has
//     already turned into two Clues makes two of each, while a
//     Manufactor that goes first turns one Clue into one of each and
//     the Season then doubles all three.
//
//  2. One ordinary battlefield ENTRY per token the first event
//     settled on, through enterBattlefieldThroughPipelineLocked —
//     the one effect-side entry primitive #478 built for the
//     library search, the exile return and the reanimation. A token
//     is a fourth caller of it and nothing more: a RepEventMove with
//     no old zone, finished by the same
//     executeEntryToBattlefieldLocked, carrying the rest of its
//     batch on the same entryTail. That is where enters-tapped
//     (Urabrask, Kismet, Thalia), enters-with-counters (Renata,
//     Arwen, Dragonstorm Globe) and fireETBHookLocked reach a token
//     for the first time.
//
//     When the first event settled on more than one token, those
//     entries are ONE simultaneous entry (#4867, entry_batch.go): every
//     token's window runs against the board before any of them entered,
//     then they all land and are announced together (CR 608.2f,
//     603.6a). Only a creation of one token, or of tokens created
//     blocking, takes the walk below.
//
// The split is the rules' own: CR 616.1's "would create" replacements
// apply to the instruction, and entry replacements apply to each
// permanent as it enters. Collapsing them into one event would make a
// doubler and an enters-tapped effect compete for an ordering prompt
// the rules never offer.
//
// # Both halves can PAUSE, so the batch is a value carried forward
//
// A creation whose window queues a CR 616 ordering prompt returns
// with NOTHING created; the resume makes the tokens when the prompt
// is answered. An individual token's ENTRY can pause the same way
// (two distinct enters-tapped effects on one opponent's token), and
// it resumes through #478's entry frame — there is no second token
// resume. The tokens behind it in the batch ride that entry's
// entryTail rather than the next line of a loop, which is the same
// idiom discardCardsLocked uses for an exit and for the same reason:
// a batch carried forward as a value is what makes an undo across the
// prompt land where a clean run would.
//
// tokenTail is the CREATION half of that, for the window in step 1,
// which has no entry to hang a tail on yet. A caller that has more to
// do with the tokens it made — "create a token, then sacrifice it" —
// hands it over as a registered tail (CreateTokensKeyedForEffect)
// instead of reading the returned IDs on the next line.

// TokenGroup is one KIND of token inside a creation instruction: a
// template, how many of it, and the creation-time entry options the
// instruction asked for.
//
// A group is the unit a replacement rewrites. "Create three 1/1
// Soldiers" is one group of three; Academy Manufactor turns one group
// of Clues into three groups (Clue, Food, Treasure) of the same
// count; a doubler multiplies every group's count.
type TokenGroup struct {
	// Template is the printed token, straight out of the token table
	// or built by a copy effect. Every token in the group is minted
	// from it.
	Template Card

	// Count is how many of Template the instruction creates. Zero or
	// negative means the group makes nothing, which is what a
	// cancelled group looks like.
	Count int

	// Entry is the creation's own entry clause — "create a TAPPED
	// Treasure", "create a 1/1 Soldier with a +1/+1 counter on it",
	// "…with haste". Properties of the CREATION, not of the token:
	// two cards can make the same printed Powerstone and only one of
	// them says "tapped".
	Entry TokenEntryOptions

	// Attacking is what this group's tokens are created attacking — a
	// player, a planeswalker or a battle — when it differs from group
	// to group (#2727). CR 508.4 lets the controller choose what each
	// token put onto the battlefield attacking attacks, so a card that
	// asks for the split (effects.CreateTokensAttackingYourChoice)
	// puts each share in its own group, and the instruction stays one
	// creation for the CR 701.7b window: a doubler multiplies each
	// share, and "whenever one or more tokens are created" fires once.
	// uuid.Nil defers to TokenCreation.Attacking. A target that can no
	// longer be attacked creates the group's tokens not attacking
	// (CR 508.4a).
	Attacking uuid.UUID
	// AttackOpponent limits creation-time attack choices to this player or their planeswalkers.
	AttackOpponent uuid.UUID

	// CreatedWith links every token of this group to the permanent
	// OBJECT whose ability creates it (#1997, CR 607.1d), stamped as
	// each is minted (Card.CreatedWith): Tombstone Stairwell's "tokens
	// created with this enchantment". A doubler's extra tokens are made
	// by the same instruction, so they carry it too. The zero value
	// links nothing, which is every other creation.
	CreatedWith PermissionCardRef

	// Blocking is the attacking creature this group's tokens are created
	// BLOCKING (CR 506.3d, 509.4): Brimaz's "create a 1/1 Cat Soldier
	// creature token with vigilance that's blocking that creature". It
	// is stampEntryBlockerLocked's, once the token has landed: never
	// declared as a blocker, so no "whenever this blocks" trigger fires
	// for it, and an attacker that has left combat by then leaves the
	// token on the battlefield not blocking (the instruction's other
	// part still happens). Single-token entry only: a creation whose
	// tokens block enters them one at a time even when it makes several
	// (#4867), and a Together creation ignores it.
	Blocking uuid.UUID

	// Tag is the caller's name for this group (#4867), told to the
	// creation's keyed tail with every token minted from it (TokenTags):
	// encore's "for each opponent, create a token ... that attacks that
	// opponent" is ONE creation of one group per opponent, tagged with
	// that opponent, so its tokens enter together and its tail still
	// knows which token attacks whom. A count replacement keeps the tag
	// (Doubling Season's second token is that opponent's too), and so does
	// a kind replacement; a replacement that ADDS a group (Xorn's
	// Treasure, Peregrin Took's Food) adds an untagged one, which is not
	// the creation's own token. uuid.Nil tags nothing.
	//
	// Only a keyed tail reads it, and every tail that does is a key of its
	// own, so a binary from before the tag refuses a file that has one.
	Tag uuid.UUID
}

// TokenCreation is one "create N tokens" instruction — the whole
// input to CreateTokensKeyedForEffect, and what the CR 701.7b
// replacement window is opened on.
type TokenCreation struct {
	// Controller is the player the tokens are created under the
	// control of ("create one or more tokens UNDER YOUR CONTROL").
	Controller uuid.UUID

	// Groups is what the instruction creates, one entry per kind.
	Groups []TokenGroup

	// Attacking is the player the tokens are created attacking
	// (Hanweir Garrison, Parhelion II). CR 506.3c: a permanent PUT
	// onto the battlefield attacking was never DECLARED as an
	// attacker, so no "whenever ~ attacks" trigger fires and the
	// declaration lock-in leaves it alone. uuid.Nil, or a player who
	// is not seated, creates the tokens not attacking rather than
	// erroring — the ability has already resolved, and the tokens are
	// the part of it that can still be delivered.
	Attacking uuid.UUID

	// Together settles all entries before landing any token. Since
	// #4867 that is the default for every creation that makes more than
	// one token (ADR 0061 amendment 2026-11-05), so the field changes
	// nothing a caller can see; it stays because it is written to disk
	// (the creation's tokenTogether) and the callers that set it read as
	// the rule they implement.
	Together bool
	// AttackChoicesLabel names the per-token choices made after count replacements.
	AttackChoicesLabel string

	// Source is the card whose effect is creating the tokens, stamped
	// on the emitted EventTokenCreated. uuid.Nil for a creation with
	// no source card (a test fixture, an admin verb).
	Source uuid.UUID
}

// tokenTail is the CREATION event's answer to lifeTail, damageTail
// and a route's keyed batch run: the rest of whatever asked for the creation,
// run with the IDs of the tokens that actually landed, once both
// pipelines have settled. The per-token ENTRY leg does not need one —
// it rides #478's entryTail, the tail every other effect-side entry
// already carries.
//
// It is cleared THROUGH the pointer as it runs (runTokenTailLocked),
// which is why cloneReplacementResume gives an undo snapshot its own
// copy: sharing the struct would let the live game's run consume the
// snapshot's continuation, so undoing the answer to a CR 616 prompt
// and answering it again would make the tokens and skip the rest of
// the card.
type tokenTail struct {
	// keyed is the continuation as data (#4253 slice 3): a registered
	// tail, told the tokens that landed as TailOutcome.IDs. report is a
	// synchronous door's result, written as the creation finishes and
	// read on the door's next line (CreateTokensForEffect); a creation
	// that paused has returned by then, so a restore point drops it. A
	// paused creation is data. #4361 S12 deleted the closure form, whose
	// last caller was a permanent-spell copy whose control changed on
	// the stack (spell_copy.go; its records now ride the tail).
	keyed  KeyedTail
	report *[]uuid.UUID
}

// TokenCount is the total number of tokens the instruction currently
// creates, across every group. Card-facing: a replacement that only
// applies to a real creation ("if one or more tokens WOULD BE
// created") asks this rather than reading TokenGroups.
func (ev *ReplacementEvent) TokenCount() int {
	if ev == nil {
		return 0
	}
	n := 0
	for _, grp := range ev.TokenGroups {
		if grp.Count > 0 {
			n += grp.Count
		}
	}
	return n
}

// MultiplyTokens multiplies every group's count — the whole of what a
// token doubler does (CR 701.7b: "twice that many of those tokens are
// created instead"). Parallel Lives, Anointed Procession, Doubling
// Season, Primal Vigor and Mondrak all call it with 2.
//
// Multiplicative by construction, which is what CR 616.1 makes two
// doublers: applying ×2 and then ×2 to the same event is ×4, whatever
// order the affected player puts them in.
func (ev *ReplacementEvent) MultiplyTokens(n int) {
	if ev == nil || n < 0 {
		return
	}
	for i := range ev.TokenGroups {
		if ev.TokenGroups[i].Count > 0 {
			ev.TokenGroups[i].Count *= n
		}
	}
}

// ReplaceTokenKinds rewrites WHAT the instruction creates, keeping
// each group's count and entry clause: every group becomes one group
// per template.
//
// Passing no templates is a no-op rather than a cancellation: an
// effect that means "create nothing instead" cancels the event.
func (ev *ReplacementEvent) ReplaceTokenKinds(templates ...Card) {
	ev.ReplaceTokenKindsWhere(nil, templates...)
}

// ReplaceTokenKindsWhere is ReplaceTokenKinds narrowed to the groups
// whose template satisfies `pred` — Academy Manufactor's "if you
// would create a Clue, Food, or Treasure token, instead create one of
// each", which must leave the Soldiers alone when the same
// instruction makes both. A nil predicate rewrites every group.
func (ev *ReplacementEvent) ReplaceTokenKindsWhere(pred func(Card) bool, templates ...Card) {
	if ev == nil || len(templates) == 0 {
		return
	}
	out := make([]TokenGroup, 0, len(ev.TokenGroups))
	for _, grp := range ev.TokenGroups {
		if pred != nil && !pred(grp.Template) {
			out = append(out, grp)
			continue
		}
		for _, tmpl := range templates {
			out = append(out, TokenGroup{Template: tmpl, Count: grp.Count, Entry: grp.Entry, Attacking: grp.Attacking, AttackOpponent: grp.AttackOpponent, CreatedWith: grp.CreatedWith, Blocking: grp.Blocking, Tag: grp.Tag})
		}
	}
	ev.TokenGroups = out
}

// TokenTemplatesMatch reports whether any group's template satisfies
// `pred` — the shape every "if you would create a <kind> token"
// replacement needs (Academy Manufactor's Clue / Food / Treasure,
// Xorn's Treasure, Divine Visitation's creature token).
//
// Card-facing read-only helper: a replacement must never mutate the
// event from AppliesTo.
func (ev *ReplacementEvent) TokenTemplatesMatch(pred func(Card) bool) bool {
	if ev == nil || pred == nil {
		return false
	}
	for _, grp := range ev.TokenGroups {
		if grp.Count > 0 && pred(grp.Template) {
			return true
		}
	}
	return false
}

// abandonTokenCreationLocked is the terminal outcome of a creation
// that made NOTHING — cancelled by a CR 614.10 null replacement, or
// abandoned because its ordering prompt was taken away. It runs the
// caller's continuation with no IDs.
//
// A caller sequencing work behind the tokens has to be told even when
// the answer is "none", or it waits forever; that is the call #808
// made for the life tail and #853 for the route tail. The SUCCESS
// path runs the same continuation from the keyed batch
// (enterCreatedTokensKeyedLocked), with the IDs that landed.
//
// Caller must hold g.mu.
func (g *Game) abandonTokenCreationLocked(ev *ReplacementEvent) error {
	if ev == nil {
		return nil
	}
	return runTokenTailLocked(g, ev.tokenTail, nil)
}

// runTokenTailLocked runs a creation's continuation exactly once. The
// continuation is cleared before it runs, so a tail that re-enters the
// pipeline on the same tail value cannot run itself twice.
//
// Only the ABANDON path uses it; the success path threads the
// continuation down the batch as a value (see
// applyResolvedTokenCreationLocked).
//
// Caller must hold g.mu.
func runTokenTailLocked(g *Game, tail *tokenTail, created []uuid.UUID) error {
	if tail == nil {
		return nil
	}
	if tail.report != nil {
		*tail.report = created
	}
	keyed := tail.keyed
	tail.keyed = KeyedTail{}
	return g.runKeyedTailLocked(keyed, created, 0)
}

// CreateTokensKeyedForEffect is the engine's one token-creation entry
// point with a continuation: it opens the CR 701.7b replacement window
// on `spec`, and once the window settles it enters every token the
// instruction ended up creating, each through the ordinary
// battlefield-entry pipeline.
//
// `then` is the rest of the effect as data (#4253 slice 3): a
// registered tail (RegisterTail), told the tokens that landed as
// TailOutcome.IDs, in creation order. It runs from the landing whether
// or not anything paused, inline when nothing did and from the CR 616
// resume when something did. A question the creation or a token's
// entry asks on the way (a CR 616 ordering prompt between two token
// replacements) is then a restore point. #4361 S12 deleted the closure
// door, CreateTokensThenForEffect. A caller with nothing to do
// afterwards passes the zero tail.
//
// Caller must hold g.mu.
func (g *Game) CreateTokensKeyedForEffect(spec TokenCreation, then KeyedTail) error {
	var tail *tokenTail
	if !then.IsZero() {
		tail = &tokenTail{keyed: then}
	}
	return g.createTokensWithTailLocked(spec, tail)
}

// createTokensWithTailLocked is the one body of the token doors.
//
// Caller must hold g.mu.
func (g *Game) createTokensWithTailLocked(spec TokenCreation, tail *tokenTail) error {
	groups := make([]TokenGroup, 0, len(spec.Groups))
	for _, grp := range spec.Groups {
		if grp.Count > 0 {
			groups = append(groups, grp)
		}
	}
	ev := &ReplacementEvent{
		Kind:                    RepEventCreateTokens,
		Actor:                   spec.Controller,
		Source:                  spec.Source,
		TokenController:         spec.Controller,
		TokenGroups:             groups,
		TokenAttacking:          spec.Attacking,
		TokenTogether:           spec.Together,
		TokenAttackChoicesLabel: spec.AttackChoicesLabel,
	}
	ev.tokenTail = tail
	if len(groups) == 0 {
		// Nothing to create. Still a terminal outcome: a caller
		// sequenced behind the tail has to be told.
		return g.abandonTokenCreationLocked(ev)
	}
	return g.createTokensLocked(ev)
}

// createTokensLocked runs the CR 701.7b window for ev and, once it
// settles, creates what the window left. Shared by the inline path
// above and by the CR 616 resume
// (applyResolvedReplacementEventLocked), so a paused creation and an
// unpaused one cannot drift apart.
//
// Caller must hold g.mu.
func (g *Game) createTokensLocked(ev *ReplacementEvent) error {
	if p := g.playerByIDLocked(ev.TokenController); p != nil && p.Eliminated {
		// CR 800.4b: no token is created for a player who has left, so
		// nothing replaces the creation, nothing sees one enter, and the
		// caller's continuation hears that none was made.
		g.clearReplacementEventLocked(ev.ID)
		return g.abandonTokenCreationLocked(ev)
	}
	out, err := g.applyReplacementsLocked(ev)
	if errors.Is(err, errReplacementPending) {
		// A prompt is queued and the resume owns the creation now.
		// NOTHING has been created: no token exists, no event was
		// emitted, and the caller's continuation is still owed.
		return nil
	}
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		g.clearReplacementEventLocked(ev.ID)
		return err
	}
	defer g.clearReplacementEventLocked(ev.ID)
	if out == nil || out.Canceled {
		// CR 614.10 with a null replacement: the tokens are simply
		// not created. The caller's continuation still runs.
		return g.abandonTokenCreationLocked(ev)
	}
	return g.applyResolvedTokenCreationLocked(out)
}

// applyResolvedTokenCreationLocked mints the tokens a settled
// RepEventCreateTokens describes and enters them: together, as one
// simultaneous entry, when there is more than one (#4867).
//
// Caller must hold g.mu.
func (g *Game) applyResolvedTokenCreationLocked(ev *ReplacementEvent) error {
	for _, grp := range ev.TokenGroups {
		if grp.AttackOpponent != uuid.Nil {
			return g.startSettledSplitLocked(ev)
		}
	}
	batch := make([]stagedToken, 0, ev.TokenCount())
	attacking := ev.TokenAttacking != uuid.Nil && g.playerByIDLocked(ev.TokenAttacking) != nil
	for _, grp := range ev.TokenGroups {
		target := uuid.Nil
		switch {
		case grp.Attacking != uuid.Nil:
			if g.classifyAttackTargetLocked(grp.Attacking) != AttackTargetNone {
				target = grp.Attacking
			}
		case attacking:
			target = ev.TokenAttacking
		}
		for i := 0; i < grp.Count; i++ {
			tok := g.mintTokenLocked(grp, ev.TokenController)
			if g.tokenCreationBannedLocked(ev.TokenController, &tok) {
				// S8-20: a token this player can't create is not created.
				continue
			}
			if target != uuid.Nil {
				tok.AttackingTarget = target
			}
			batch = append(batch, stagedToken{card: tok, entry: grp.Entry, blocking: grp.Blocking, tag: grp.Tag})
		}
	}
	if len(batch) == 0 {
		return g.abandonTokenCreationLocked(ev)
	}
	// The caller's continuation is taken as a VALUE and threaded down
	// the batch, not passed as the clearable pointer the event holds.
	// The pointer is the right shape for a tail that lives on a
	// snapshot-restored event; this one rides the batch's own run,
	// which is built here, so clearing the event's would make a
	// replayed answer skip the rest of the card. Reaching here and
	// reaching abandonTokenCreationLocked are mutually exclusive, so
	// the continuation still runs exactly once per run.
	var done tokenDone
	if ev.tokenTail != nil {
		done = tokenDone{keyed: withTokenTags(ev.tokenTail.keyed, batch), report: ev.tokenTail.report}
	}
	if ev.TokenTogether || (len(batch) > 1 && !stagedTokensBlock(batch)) {
		// #4867, ADR 0061 amendment 2026-11-05: the tokens one
		// instruction creates are created at the same time (CR 701.7a,
		// CR 608.2f), so they enter in ONE event: each newcomer sees the
		// others enter (CR 603.6a) and a "one or more" trigger counts one
		// event (CR 603.2c). The default for every creation of more than
		// one token, whatever the window left it making.
		return g.enterCreatedTokensTogetherLocked(batch, ev.Source, done)
	}
	// A creation of one token enters it on its own: a one-member batch
	// is the same entry, and this path keeps its existing frame. So does
	// a creation of tokens put onto the battlefield blocking (Brimaz
	// under a doubler): a paused simultaneous entry's members have no
	// field for what a token blocks, and adding one would be lost by a
	// binary from before it, so those tokens still enter one at a time.
	// #4253 slice 3: the rest of the batch is data, so a token's entry
	// question is a restore point.
	return g.enterCreatedTokensKeyedLocked(batch, nil, ev.Source, done)
}

// stagedTokensBlock reports whether any token of a batch is put onto
// the battlefield blocking (TokenGroup.Blocking).
func stagedTokensBlock(batch []stagedToken) bool {
	for _, st := range batch {
		if st.blocking != uuid.Nil {
			return true
		}
	}
	return false
}

// stagedToken is one minted-but-not-yet-entered token: the object
// itself plus the creation's entry clause for it.
type stagedToken struct {
	card  Card
	entry TokenEntryOptions
	// blocking is the attacker the token is put onto the battlefield
	// blocking, applied after it lands (TokenGroup.Blocking).
	blocking uuid.UUID
	// tag is its group's TokenGroup.Tag.
	tag uuid.UUID
}

// withTokenTags appends a (token, tag) pair to a creation's keyed tail's
// Carry for every minted token whose group was tagged (TokenGroup.Tag),
// after whatever the caller carried; TokenTags reads them back. A
// creation with no tagged group, or no keyed tail, is told nothing more.
// The pairs are written now, once the CR 701.7b window has settled and
// before any token enters, so an entry question that pauses the batch
// carries them on disk inside the tail it already writes.
func withTokenTags(t KeyedTail, batch []stagedToken) KeyedTail {
	if t.IsZero() {
		return t
	}
	var pairs []uuid.UUID
	for _, st := range batch {
		if st.tag != uuid.Nil {
			pairs = append(pairs, st.card.InstanceID, st.tag)
		}
	}
	if len(pairs) == 0 {
		return t
	}
	t = copyKeyedTail(t)
	t.Carry = append(t.Carry, pairs...)
	return t
}

// TokenTags is the token-to-tag map a tagged creation told its keyed tail
// (TokenGroup.Tag, #4867): the (token, tag) pairs after the first `own`
// entries of the tail's Carry, which are the caller's. A token that did
// not land is in the map too; read it against o.IDs, the tokens that did.
func TokenTags(o TailOutcome, own int) map[uuid.UUID]uuid.UUID {
	carry := o.Tail.Carry
	if own < 0 || own > len(carry) {
		return nil
	}
	carry = carry[own:]
	out := make(map[uuid.UUID]uuid.UUID, len(carry)/2)
	for i := 0; i+1 < len(carry); i += 2 {
		out[carry[i]] = carry[i+1]
	}
	return out
}

// mintTokenLocked builds one token object from a group's template.
// Everything per-instance is reset (a fresh InstanceID, no counters,
// no knowers) and everything the CREATION asked for that belongs on
// the object rather than on the entry event is stamped here.
//
// Caller must hold g.mu.
func (g *Game) mintTokenLocked(grp TokenGroup, controller uuid.UUID) Card {
	tok := grp.Template
	tok.InstanceID = uuid.New()
	tok.Owner = controller
	tok.Controller = controller
	tok.Counters = nil
	tok.CounterStampedAt = nil
	tok.LostLastCounter = false
	tok.KnownBy = nil
	// CR 123.1, 707.2: stickers are not copiable values (ADR 0208).
	tok.Stickers = nil
	// #1997: assigned, not inherited — a copy of a linked token is not
	// linked, since the template is the copied token.
	tok.CreatedWith = grp.CreatedWith
	tok.settleRoomToken()
	if grp.Entry.Tapped {
		// Additive, not an assignment: a caller that pre-stamped
		// Tapped on the template (the older idiom — Mary Read's
		// Treasure, Hashaton's Zombie) must keep entering tapped.
		// The ENTRY event carries the same instruction, so this
		// clause and an enters-tapped replacement settle in one field
		// and neither can lose the other.
		tok.Tapped = true
	}
	if len(grp.Entry.Keywords) > 0 {
		// Fresh slice: the template's Keywords slice is shared by
		// every token minted from it, so appending in place would
		// leak the grant onto the next one.
		kw := make([]string, 0, len(grp.Template.Keywords))
		kw = append(kw, grp.Template.Keywords...)
		kw = append(kw, grp.Entry.Keywords...)
		tok.Keywords = kw
	}
	tok.spreadCopyExceptions()
	for _, seat := range g.Seats {
		tok.AddKnower(seat.ID)
	}
	// ADR 0078 decision 1/2: stamp a Scryfall TOKEN PRINTING id at
	// creation, after the replacement window (this runs from
	// applyResolvedTokenCreationLocked, on the settled template) and
	// before battlefield entry. Guarded on an empty ScryfallID so a
	// token COPY — whose template already carries the copied card's
	// printing id (TokenCopyTemplate, CR 707.2) — keeps that art
	// rather than being matched against the generic pool. OracleID is
	// deliberately left alone: nothing here touches it.
	if tok.ScryfallID == "" && TokenArtResolver != nil {
		if id := TokenArtResolver(TokenArtRequest{
			Template:   grp.Template,
			Controller: controller,
			GameID:     g.ID,
		}); id != "" {
			tok.ScryfallID = id
			// This id names ART, not identity — see Card.TokenArtOnly.
			tok.TokenArtOnly = true
		}
	}
	// S82 GAP9 (Q25 b): what the token's artwork shows, from the printing
	// it is drawn with, or nothing when it has none (token_art_tags.go).
	if tok.Printed == nil {
		tok.Printed = tokenArtFacts(tok.ScryfallID)
	}
	return tok
}

// dropEnteringTokenLocked removes a staged token that will never
// enter. A token exists only on the battlefield (CR 111.1), so one
// whose entry was replaced away or abandoned simply ceases to be.
// No-op for an ID that was never staged, which is every entry that is
// a real card coming out of a real zone.
//
// Caller must hold g.mu.
func (g *Game) dropEnteringTokenLocked(id uuid.UUID) {
	for i := range g.enteringTokens {
		if g.enteringTokens[i].InstanceID != id {
			continue
		}
		g.enteringTokens = append(g.enteringTokens[:i], g.enteringTokens[i+1:]...)
		return
	}
}

// takeEnteringTokenLocked pops the staged token `id` and returns it.
// ok is false when nothing is staged under that ID — the ordinary
// answer for every entry that is a real card coming out of a real
// zone.
//
// Caller must hold g.mu.
func (g *Game) takeEnteringTokenLocked(id uuid.UUID) (Card, bool) {
	for i := range g.enteringTokens {
		if g.enteringTokens[i].InstanceID != id {
			continue
		}
		tok := g.enteringTokens[i]
		g.enteringTokens = append(g.enteringTokens[:i], g.enteringTokens[i+1:]...)
		return tok, true
	}
	return Card{}, false
}

// enteringTokenLocked reads a staged token without removing it, so
// LookupCardForEffect can answer for a token whose entry window is
// open. That is what lets Urabrask the Hidden, Kismet and Thalia read
// the entering permanent's controller and card types the same way
// they read a creature entering from a hand.
//
// Caller must hold g.mu.
func (g *Game) enteringTokenLocked(id uuid.UUID) (Card, bool) {
	for i := range g.enteringTokens {
		if g.enteringTokens[i].InstanceID == id {
			return g.enteringTokens[i], true
		}
	}
	return Card{}, false
}

// TokenCreationAwaitingAnswerForEffect reports whether a creation
// instruction for tokens under `controller` is paused in its CR 701.7b
// window on a prompt — a "may" replacement's yes/no or a CR 616
// ordering — and so has not created anything yet.
//
// A paused creation returns to its caller with nothing made, and the
// caller carries on (createTokensLocked), so a second instruction in the
// same resolution can open its window while the first still waits.
// "The first time you would create one or more tokens each turn"
// (Moonlit Meditation) asks this beside the turn tally, because the
// waiting instruction is the first time and the tally has not seen it.
//
// `except` is the instruction being asked about, which is never its own
// "earlier" one: its window is re-gathered after its own prompt is
// answered, and that prompt may still be in the queue.
//
// Read-only. Caller must hold g.mu.
func (g *Game) TokenCreationAwaitingAnswerForEffect(controller uuid.UUID, except ReplacementEventID) bool {
	for _, pc := range g.PendingChoices {
		if pc == nil || pc.replacementResume == nil || pc.replacementResume.ev == nil {
			continue
		}
		ev := pc.replacementResume.ev
		if ev.ID != except && ev.Kind == RepEventCreateTokens && ev.TokenController == controller {
			return true
		}
	}
	return false
}
