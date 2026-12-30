# ADR 0040 — The mana pipeline: restricted, derived, scaled and gated mana (S32)

**Status:** Accepted · 2026-09-11 · Sprint S32 · Issue #352

## Context

The card-coverage roadmap ranks the mana pipeline **#2 of 24 missing
mechanics** across the next 2000 Commander cards — 98 cards it is the
sole blocker for, 183 it appears in, **115 it is the dominant blocker
for** — and until #352 it was the only entry in the top ten with no
tracking issue. Exotic Orchard, the highest-ranked card the catalog
did not have in the entire format (rank 9), sits in it.

Everything the engine knew about mana was declarative. A
`ManaAbility` had a cost (tap, sacrifice, sacrifice-another, and
since #267 life), a fixed `Produced` string, and an optional rider.
`ManaToken` had a `Restrictions []string` field that had been sitting
there since S15 carrying the comment *"a list of opaque tags the cost
validator can honour"* — and in the four sprints since, nothing had
ever written one and nothing had ever read one.

Five card families were unwritable as a result, and they are not one
thing:

| Sub-gap | Cards |
|---|---|
| a mana component in a *mana* ability's cost | the 10 Signets, the 10 Odyssey filter lands, Cabal Coffers |
| spend restrictions | Ancient Ziggurat, Eldrazi Temple, Shrine of the Forsaken Gods, Delighted Halfling, Cavern of Souls |
| colours derived from the board | Exotic Orchard, Reflecting Pool, Fellwar Stone, Mox Amber |
| scaled amounts | Cabal Coffers, Gaea's Cradle, Nykthos, Serra's Sanctum |
| activation gates | Temple of the False God, Mox Opal, the Tainted and Verge cycles |

A sixth — mana produced by a resolving *spell* — landed with batch 01
(#341): `AddManaForEffect` and the `AddMana` primitive, for Dark
Ritual and Mana Drain's refund. It covers a fixed produced string and
is untouched here.

## Decisions

### 1. Restricted mana ships whole or not at all

This is the load-bearing decision and it is a rule, not a mechanism.

A spend restriction has two halves: stamping the tag on production,
and refusing the payment at spend time. The production half is ten
lines. Shipping it alone would turn "add {C}{C}, spend only on
colorless Eldrazi" into plain `{C}{C}` on a land with no drawback —
Eldrazi Temple, Shrine of the Forsaken Gods and Delighted Halfling
would each ship **strictly better than printed**, which is the #259
rule and the one direction this project refuses.

So the enforcement came first, and the cards came after it.

### 2. Restrictions are tags, not closures

`ManaToken.Restrictions` stays `[]string`, with a small closed
vocabulary: `purpose:cast`, `purpose:activate`, `colorless`,
`type:X`, `subtype:X`, `supertype:X`. All must hold (AND).

**Why not a predicate func:** a restricted token is *game state*. It
sits in the pool across an undo boundary, `clone.go` deep-copies it,
and the client may one day want to render it. A func clones as a
pointer, compares to nothing, and logs as an address. Tags read in an
event log and in a test failure.

**An unknown tag denies.** A card file that invents a tag the matcher
does not know makes its mana unspendable rather than unrestricted.
Failing closed is the only safe default when the failure mode in the
other direction is "the card is better than printed".

### 3. `ManaSpendContext` — one struct threaded through every payment

`ManaPool.attemptSpend` needed to know *what* the mana is being paid
for. `ManaSpendContext` carries the purpose (cast / activate / unknown)
and the object's types, subtypes, supertypes and colours, built by
`ManaSpendForCast(Card)` / `ManaSpendForAbility(Card)`.

`CanPayFor` / `SpendManaFor` / `MissingFor` take it; the existing
`CanPay` / `SpendMana` / `Missing` survive as shorthands passing the
**zero** context, which matches no restriction at all. That is the
conservative default: a caller that has not said what it is paying
for gets no restricted mana. It also means every spend path that was
not updated fails safe rather than permissively.

Updated call sites, all of them: `applyCastCostLocked` and
`applyAutoTapLocked` (cast), `payAbilityManaCostLocked` (CR 602
abilities), `ActivateManaAbility` (the new mana component),
`legal.canPay` (move enumeration), and the `/auto-tap` preview
endpoint — so the "missing {R}{R}" breakdown a player sees matches
the payment the engine would attempt.

`payCostLocked` (pay-unless / may-pay) deliberately keeps the zero
context: such a cost is neither a cast nor an activation, and no
restriction the catalog writes today would admit it.

### 4. The solver spends restricted mana FIRST

`spendOrder` filters the pool to tokens the context permits and sorts
them most-restricted-first, pool order breaking ties. Restricted mana
is use-it-or-lose-it; spending the Ziggurat {G} before the Forest {G}
is the play a human makes, and the only one that does not waste it.

This finally implements the "restriction-first" heuristic the S15
comment on `CanPay` has claimed since the file was written — every
token compared equal because nothing ever set `Restrictions`.

### 5. `ProducedFunc` covers derived AND scaled with one slot

Both families are "the produced string is not known until activation":
Exotic Orchard's colours come from the opposing board, Cabal Coffers'
count from your Swamps. One `func(*Game, controller, source) string`
serves both, evaluated after the cost is paid (CR 605.3b — a mana
ability resolves the instant it is activated, all of it).

Returning `""` is a first-class answer meaning "produced no mana".
That is the printed behaviour for Exotic Orchard facing no opposing
lands and for Gaea's Cradle with an empty board: the source still
taps, nothing arrives.

**The recursion guard.** Deriving "what could that land produce"
SKIPS any ability that itself has a `ProducedFunc`. Two Exotic
Orchards, or an Orchard and a Reflecting Pool, would otherwise recurse
until the stack ran out. CR 106.7 answers the circular case with "no
mana" and so does this; where the real rules would resolve a one-way
chain it is one colour short, which is the weaker-than-printed
direction and is declared on all four card files.

**Producible mana is read from two sources** — the card's mana
abilities (catalog, intrinsic or the synthetic basic-land shape)
unioned with `Card.ProducedMana`, Scryfall's `produced_mana` stamped
at deck import. Neither alone is enough: the catalog knows 300-odd
cards, and a decklist's other 60 lands only have the Scryfall field.

### 6. A `Condition` predicate for activation gates

`func(*Game, controller, source) bool`, checked before any cost is
validated (CR 602.5), returning `ErrConditionNotMet`. A failed gate
taps nothing and spends nothing.

Both this and `ProducedFunc` are **read-only and run under `g.mu`** —
held for write by `ActivateManaAbility`, for read by the auto-tapper.
A public locking mutator inside one deadlocks; the doc comments say
so on both the `game` and `effects` copies.

### 7. The auto-tapper refuses two new source kinds

> **Amended 2026-10-06** ([ADR 0011](0011-mana-pool-and-auto-tapper.md),
> #2392, #2215): life costs and declared damage riders are planned now, in a
> pain tier. A mana ability's own mana cost is auto-paid when it is
> activated with `auto_tap`. A Signet is still not a planned source for a
> spell.

`autoTapAbilityFor` already skipped sacrifice costs, life costs and
riders on one principle: *no further player decisions, no hidden
costs*. Two more now join them.

- **A mana cost is recursive.** Funding a Signet's `{1}` means solving
  a second cost to pay the first. The activation path deliberately
  refuses to auto-tap into a mana ability anyway — a mana ability
  resolves with no priority window, and "tap three lands to filter
  one" is a decision with consequences the planner cannot weigh. The
  player floats the mana and clicks, which is how a Signet is played
  on paper.
- **Restricted output is a decision, not a resource.** Spending a
  Ziggurat {G} on the cast in front of you may be right, or may waste
  the only mana that could have cast the creature you were saving it
  for.

Both are simplifications in the **weaker**-than-printed direction:
the cards stay fully hand-activatable from the ability menu, and mana
already floated from them pays for a cast exactly like any other —
that is what the spend context is for.

`materializePlanLocked` re-evaluates the gate and the derived output
rather than carrying them over from planning, so planner and executor
can never disagree, and it stamps restrictions defensively even
though the filter above means it should never see one. *"The
auto-tapper is the one path that mints unrestricted copies of
restricted mana"* is precisely the bug #259 warns about, and one line
is cheaper than trusting a filter two files away.

### 8. Restrictions ride the `PendingChoice`, not just the ability

A pipe slot (`{W|U|B|R|G}`) does not mint its token at activation —
it queues a `PendingChoiceMana` and the token appears later, in
`ResolveManaChoice`, by which time the ability shape is out of scope
and the source may have been sacrificed. `PendingChoice.ManaRestrictions`
carries them across.

This is **new game state** and is deep-copied in `clone.go` beside
`ColorOptions`, for the reason every slice there is: an undo that
shared the backing array would let the restored game mutate the live
one — and the thing being shared decides what the mana may legally
pay for.

## Consequences

- **21 cards.** The ten Signets, Cabal Coffers, Gaea's Cradle, Temple
  of the False God, Mox Opal, Exotic Orchard, Reflecting Pool, Mox
  Amber, Delighted Halfling, Shrine of the Forsaken Gods and Eldrazi
  Temple are new; **Fellwar Stone was fixed**, replacing a declared
  over-permissive simplification (full five-colour pipe regardless of
  the board) that was the only batch-01 simplification pointing the
  #259 direction.

- **The bulk of the remaining group is now data.** Of the 96 cards
  still naming the mana pipeline as their dominant blocker, at least
  29 need no further engine work: the ten Odyssey filter lands, the
  seven Duskmourn Verges, the four Tainted lands, Nimbus Maze,
  Prismatic Lens, Castle Garenbrig, Spire of Industry, Great Hall of
  the Citadel, Cabal Stronghold, Circle of Dreams Druid and Elvish
  Archdruid.

- **Still blocked, and on other mechanics.** "As this enters, choose a
  creature type" (Cavern of Souls, Secluded Courtyard, Unclaimed
  Territory) is roadmap rank 12, not this. Chrome Mox needs imprint;
  Chromatic Lantern and The World Tree need a layer-6 static that
  grants a mana ability to other permanents; Nykthos needs devotion;
  Gilded Lotus needs "three mana of any ONE colour", which is one
  colour pick producing N tokens rather than N independent picks.

- **`ManaAbilityCost` is complete but for counters.** S15 left a note
  that "mana / life / counter sub-costs land with later sprints when a
  catalog card demands them". #267 took life; this takes mana. No
  catalog card has yet demanded counters.

## Addendum (#742): one colour pick, N tokens

"Three mana of any ONE colour" (Gilded Lotus, Lotus Field) is now
expressible, without a new ability field. The produced-mana grammar
takes a count after a colour inside a pipe brace: `"{W3|U3|B3|R3|G3}"`
is one `mana_pick` whose answer mints three tokens of the picked
colour, and the counts may differ per colour (`"{G4|U1}"` is Nyx
Lotus's devotion). The counts ride on `ProducedManaEntry.Amounts` and
`PendingChoice.ManaAmounts`, reach the wire as
`PendingChoiceView.color_amounts`, and are carried by clone and the
snapshot. Three rules keep the rest of the pipeline unchanged:

- A single-option count (`"{G3}"`) is expanded by the parser into three
  ordinary `{G}` slots, so nothing downstream sees an amount for the
  common case, and a zero count drops its option.
- `ResolveManaChoice` and `AddManaForEffect` mint the picked colour's
  amount; an ordinary pick has no entry and mints one.
- ~~`AddManaForEffect` still narrows a pick to the commander's colour
  identity by default.~~ *Superseded 2026-09-17, see the addendum
  below:* `AddManaForEffect` offers the printed colours with the
  commander's identity listed first, and
  `AddManaOptions{NarrowToCommanderIdentity: true}` (and the `AddMana`
  primitive's field of the same name) is the effect-side twin of the
  mana ability's narrowing flag, for printed "in your commander's color
  identity" text. No effect in the catalog sets it.
- ~~**The auto-tapper plans around a one-colour-N-mana source.** Its model
  is one slot, one mana, one colour choice per slot, and a Gilded Lotus
  planned as three any-colour slots could be booked for `{W}`, `{U}` and
  `{B}` at once, a plan the one-colour activation cannot honour.~~
  *Superseded 2026-09-18 by the #779 addendum below — it turned out to
  matter within a day: the planner is what `legal`, the cast gate and
  the lobby preview all ask, so "plans around it" read as "this board
  cannot pay".*

## Addendum (#779): the auto-tapper plans a one-colour-N-mana source

The planner models a "N mana of any one color" permanent as **one
candidate per offered colour**, each with the pick already flattened
into that colour's amount — three `{U}` slots for a Gilded Lotus booked
blue, four `{G}` slots for a Nyx Lotus with devotion G4. The solver then
reasons about it with the model it already had (one slot, one mana, one
colour), and nothing in the search had to learn a new shape.

- **The candidates are alternatives.** They share a `CardID`, and
  `tapPlan.hasCard` stops the solver taking two: a permanent taps once
  and makes one pick, so a lone Gilded Lotus funds `{U}{U}{U}` and never
  `{W}{U}`.
- **The plan carries the colour.** `plannedTap.OneColor` reaches
  `materializePlanLocked`, which mints that colour rather than
  re-deriving one. The two halves of the tapper disagreeing about a
  colour is the #273 failure, and a multi-token pick is where it would
  do the most damage.
- **Surplus floats.** A Lotus booked for `{U}{U}` leaves its third slot
  in the spare tally, `recruitGeneric` spends it on the generic half of
  the same cost, and anything still left sits in the pool until the step
  ends (CR 106.4). It is never booked as payment for a requirement of a
  different colour.
- **A stale plan drops before the tap.** A colour the source no longer
  offers (a Nyx Lotus whose devotion moved in response) drops the source
  the way the CR 903.4f narrowing and the counter-cost re-check do:
  tapping a permanent for no mana is worse than not tapping it.
- **Two one-colour slots on one ability is still declined.** That would
  be a cross product of candidates for a shape no printed card has.

This closes the gap #779 reported: `legal.canPayExcluding`, the strict
cast gate and the lobby's `writeAutoTapPreview` all ask the same
planner, so all three said "cannot pay" about a board that pays.

## Addendum — 2026-09-17: "any color" offers all five, identity first

**Owner decision.** A mana source whose printed text says "any color" or
"any one color" offers **all five colours**, with the controller's
commander colour identity listed first. Nothing is narrowed away. Before
this, the engine narrowed every multi-option ("pipe") slot to the
commander's identity by default, and a card had to opt out with
`IgnoreCommanderIdentity`. Birds of Paradise, Treasure, Lotus Petal and
the other "any color" sources that had not opted out showed a mono-green
deck a single `{G}` button, which is narrower than the printed card.

- **Default: order, don't narrow.** `game.manaPickOptionsFor` is the one
  list that `ActivateManaAbility`, `AddManaForEffect` and the auto-tapper
  (both the planner and the executor) read. It keeps the printed option
  set and moves the identity's colours to the front, keeping printed
  order within each group. Under a Golgari commander, Birds offers
  `B, G, W, U, R`, and a Scrubland offers `B, W`. With no identity (the
  player owns no commander, or a placeholder with no colours), the
  printed order is left alone.
- **The identity is read wherever the commander is.**
  `commanderIdentityFor` finds every card the player owns with
  `IsCommander` in the command zone, on the stack, on the battlefield, in
  the graveyard, in exile, in hand or in the library, and returns the
  union of their identities (partners combine). CR 903.4a fixes colour
  identity before the game begins, so casting the commander does not
  change it. Before this, only the command zone was read, so once the
  commander was cast the ordering fell back to printed WUBRG and the four
  narrowing cards offered all five colours.
- **`NarrowToCommanderIdentity` replaces `IgnoreCommanderIdentity`** as
  its inverse, on `ManaAbilityShape`, `effects.ManaAbility`,
  `AddManaOptions` and `effects.AddMana`. Only Command Tower, Arcane
  Signet, Commander's Sphere and Path of Ancestry set it, because their
  text says "any color in your commander's color identity". The
  ~~intersection keeps its no-overlap fallback to the raw set. With no
  identity at all it also returns the raw set, which is stronger than
  CR 903.4f (a colourless or missing commander means these cards add
  nothing). That behaviour predates this addendum and is tracked in
  #844.~~ *Superseded 2026-09-17 by the #844 amendment below: the
  intersection may now come back empty, which means the ability adds no
  mana, and the no-overlap fallback is gone.*
  `TestOnlyCommanderIdentityCardsNarrow` pins the list, and the
  dump-gated `TestNarrowToCommanderIdentityMatchesOracleText` checks that
  a catalog card narrows exactly when its oracle text has the clause.
- **Why the order does the work.** The client renders `color_options` in
  the order sent, so the identity colours are the first buttons.
  `legal.EnumerateFor` lists the answers in that order, and every bot
  policy breaks ties on the lowest index. The heuristic still prefers the
  colour its hand needs, then falls back to the first (identity) colour.
  The auto-tapper's `pickColorForSlot` falls back to `options[0]` for a
  slot that only pays generic mana, so a generic cost is paid in an
  identity colour. A coloured requirement outside the identity, such as
  a stolen card's `{W}`, is now payable from Birds, as printed.
- **Auto-tap source order changes under an identity.** Birds, Treasure
  and the Signet-style rocks used to narrow to one option under a
  mono-colour commander, so they scored like a basic
  (`restrictivenessScore` 1, `tierForGeneric` 2). They now keep five
  options (score 5, tier 1), exactly as in a game without a commander.
  For a generic cost the solver taps them before basics and keeps the
  basics for coloured pips. A plan that pays an off-identity pip from
  Birds beside a basic still materialises correctly: the restrictive
  basic is booked first, and `TestAutoTapBirdsPaysOffIdentityPipBesideABasic`
  covers it.
- **Two- and three-colour lands** (guildgates, shocks, temples,
  tri-lands, original duals) offer every printed colour, identity first.
  In a legal deck this changes nothing: CR 903.5c keeps an off-identity
  land out of the deck, so the identity already covers the land's
  colours and the old intersection was a no-op. Only a land whose
  colours fall outside its controller's identity (a stolen land, or a
  deck that breaks CR 903.5c) now offers its full printed set instead
  of a narrowed one.
- **No wire change.** `color_options` keeps its shape. Only its order,
  and the width it has for the formerly narrowed cards, change.

## Amendment — 2026-09-17 (#844): identity mana with no identity

**CR 903.4f.** "If an ability refers to the colors or number of colors
in a commander's color identity, that quality is undefined if that
player doesn't have a commander. That part of the ability won't do
anything." The official rulings on Command Tower, Arcane Signet,
Commander's Sphere and Path of Ancestry agree, and a **colourless**
commander (Kozilek, Butcher of Truth; Karn, Silver Golem) leaves the
same nothing to add. Until this amendment `manaPickOptions` handed back
the printed five in both cases, so those four cards were stronger than
printed for a commanderless or colourless deck (#259's direction).

- **The identity is a tri-state, computed once.**
  `commanderIdentityFor` returns `commanderIdentity{State, Colors}`,
  and callers read `State`, never `len(Colors) == 0`:
  - `identityNoCommander` — the player owns no commander in any zone.
    CR 903.4f's own case: the quality is undefined.
  - `identityKnown` — the commander's colour data is authoritative.
    `Colors` **may be empty**, and that is a real answer: a colourless
    commander's identity names no colours.
  - `identityUnknown` — a commander is there, but nothing on it says
    what its identity is. A data gap, not a rules state.
  The per-card read is `printedIdentityOf`, which answers "what
  colours" and "is that authoritative" together: Scryfall's stamped
  `color_identity` (CR 903.4 itself, both faces of a DFC folded in),
  then — the #844 half — **an imported card's empty `color_identity`,
  which is authoritative too**, then `Effective().Colors`, then the
  printed mana cost. A card counts as imported when it carries a
  Scryfall printing (`ScryfallID` / `OracleID`), which `deck.ToGameCard`
  stamps on every card of every real deck and the develop environment's
  spawner. Only a placeholder — the demo seed, a token, a test fixture
  — has neither, and only then, with no colour found anywhere, is the
  answer unknown.
- **The missing-data choice: fall back to the printed set, and log it
  once.** An unknown identity leaves a narrowing card at its printed
  colours, exactly as before this amendment, with one `slog.Warn` per
  process naming the player and the rule. The alternative — treating a
  data gap as colourless — would switch Command Tower off for a whole
  table on a bad import, and a silently dead land is a worse failure
  than a slightly generous one. Real decks cannot reach it: every card
  they contain comes from a Scryfall record.
- **One narrowing function, and an empty list means "adds no mana".**
  `manaPickOptions(options, identity, narrow)` either orders the
  printed set by the identity (every other source, the 2026-09-17
  owner decision above) or intersects with it. The intersection is
  allowed to be empty — no commander, colourless commander, or a
  printed colour set that the identity does not cover — and empty is
  the seam's representation of "this slot adds nothing". Nothing else
  in the engine reads the identity to decide what a source offers.
- **The no-overlap fallback is deleted.** It returned the raw printed
  set when the intersection came back empty. No catalog card could
  reach it (all four narrowing cards print five colours, and an
  identity is a subset of WUBRG), and for a hypothetical narrowed card
  with a narrower printed set the fallback is also the wrong answer:
  "any color in your commander's color identity" can only add a colour
  the identity names.
- **A dead source is not offered.** `ManaAbilityAddsNoMana(g, player,
  card, ability)` is the one predicate three surfaces read:
  `legal.EnumerateFor` drops the `activate_mana_ability` move (a bot
  tapping Command Tower for nothing would just lose a land), the view
  stamps `mana_abilities[i].adds_no_mana` and the client greys the row
  with "adds no mana: no commander color identity", and the auto-tapper
  skips the source through the same narrowing — `gatherTapSources`
  drops a slot the narrowing empties and refuses to plan a source left
  with none, and `materializePlanLocked` drops it before tapping.
- **The activation itself is still accepted.** A player who fires the
  ability anyway taps the source and gets nothing, which is what the
  rulings say; the engine does not invent an error for it. What
  changed is that no mana token is minted and **no `mana_pick` is
  queued** — an empty picker is not a choice anyone can answer. The
  client carries a floor for that too: `colorPromptAnswerable` skips a
  colour prompt with no options rather than opening a modal over the
  board.
- **Wire.** One new optional field, `mana_abilities[i].adds_no_mana`.
  `color_options` is unchanged in shape and is never empty on a
  `mana_pick`.
- **Unaffected readers of the identity.** Deck legality (CR 903.5c) is
  `deck/validate.go`, which reads `cards.Card.ColorIdentity` off the
  Scryfall record before a game exists and never calls this seam.
  Nothing in the catalog counts "the number of colors in your
  commander's color identity", and Path of Ancestry's creature-type
  half is a declared caveat (its scry rider is unimplemented), so the
  three mana paths above are the whole reader list.

## Amendment — 2026-09-18 (#787): one symbol model, and the life half

**CR 107.4.** Ten hybrid Phyrexian symbols — `{W/U/P}` through
`{G/U/P}` — were an `unknown token` to `ParseCost`. Every card
printing one was uncastable (`legal/cast.go` dropped it under the #289
guard, the engine refused it with `ErrUnparseableCost`) and read mana
value **0** where CR 202.3g says each Phyrexian symbol counts as 1.
Ajani, Sleeper Agent; Lukka, Bound to Ruin; Nahiri, the Unforgiving;
Tamiyo, Compleated Sage — four cards in the dump, importable into any
deck today, and every `ManaValueLE` / cascade / `SpellManaValueAtLeast`
read of them was wrong in both directions at once.

- **No fourth symbol kind.** `ColorRequirement` already carried a
  colour-option SET and two independent flags, and the ten symbols are
  the existing pieces composed: `Options {"W","U"}` **and**
  `Phyrexian`. `{W}`, `{W/U}`, `{W/P}`, `{W/U/P}` and `{2/W}` are one
  struct with different fields set, so `ManaValue` (CR 202.3f/g), the
  pool solver, the auto-tapper, the cost-modifier splice and the
  colour readers all needed **no change** — five lines of parser and
  the symbol was expressible. The rule the shape encodes is that a
  Phyrexian symbol is not a colour-count: it is an alternative
  PAYMENT, and it composes with however many colours the symbol names.
- **Colour is not read from the parse.** `EffectiveColors`,
  `printedColors` and `printedIdentityOf` scan the raw cost string for
  `W U B R G`, so `{G/W/P}` was already both colours (CR 202.2d) and a
  two-colour identity (CR 903.4) before this change, and still is. The
  parse fix does not touch that path; the tests pin it so a future
  parse-based colour reader cannot quietly disagree.
- **The life half is announced, not inferred.** CR 601.2b makes "how
  do you intend to pay each hybrid and Phyrexian symbol" part of
  announcing the spell, so it is `CastSpellParams.PhyrexianLife` — an
  announce-time parameter beside `Face`, `XValue` and the alternative
  cost, not a `PendingChoice`, for the reason `Face` is not one: the
  choice machinery resumes replacement, search and trigger frames and
  has no frame for a half-validated cast. On the wire it is one
  optional integer, `cast_spell`'s `phyrexian_life`.
- **A count, not a list of symbols.** The engine strikes out the
  symbols a life payment can actually save first — the ones no
  spendable token in the pool matches, then the rest in printed order
  — so a caster who says "one" never has the engine spend the life on
  a pip they could have paid. Choosing between two symbols the pool
  can both pay changes nothing but which colour is left floating.
- **2 life each, through the one cost-shaped life path.** `#806` made
  paying life a real loss that runs the CR 614 window and settles it
  without a prompt (CR 601.2h pays a spell's costs as one indivisible
  step). This calls `PayLifeForEffect` and writes no life total of its
  own. An over-claim — more symbols than the cost prints, or more life
  than CR 119.4 allows — is `ErrInvalidParam` **before** anything is
  paid, so a refused cast costs neither mana nor a point.
- **The auto-tapper plans the mana half only.** A claimed symbol
  leaves the cost before `autoTapLocked` sees it; tapping a land for a
  pip the caster said they would pay with life is exactly the
  stranding the unparseable-cost short-circuit already avoids.
- **What the enumerator offers is the MANA payment.**
  `legal.EnumerateFor` now offers these casts at all, which it could
  not before, and it offers them priced in mana. It advertises no life
  payment, which is deliberate: #695's complaint is life-component
  offers shown below the life total and then rejected, and the way not
  to widen it is not to advertise one.
- **What changes for symbols that already parsed.** Two things, both
  reads. A missing-symbol breakdown now spells the Phyrexian tail —
  `{W/P}` reported as `{W}` before and reports `{W/P}` now — so the
  payment the engine did not take is visible in the message. And
  `cascadeHit` stops bailing on a compleated planeswalker: an
  unreadable cost was never a cascade hit, and a mana value of 4 now
  is one.
- **Still the board's gap.** No client button asks the question, so a
  player clicking Gitaxian Probe from hand pays `{U}`. The five cards
  whose caveats said "Phyrexian mana isn't supported" now say that,
  which is the true statement. An ACTIVATED ability's mana cost has no
  announce to carry the claim at all (Birthing Pod's `{1}{G/P}`,
  Solphim's `{1}{R/P}{R/P}`), and both stay declared. *(Closed by the
  2026-09-18 (#917, #916) amendment below.)*

## Amendment — 2026-09-18 (#782): "could produce" asks the ability, now

**CR 106.7.** "The type of mana a permanent could produce at any time
includes any type of mana that an ability of that permanent would
produce if the ability were to resolve at that time." Decision 5 above
built that as *"the card's mana abilities unioned with
`Card.ProducedMana`, Scryfall's `produced_mana`"*, with the recursion
guard skipping every ability that had a `ProducedFunc`. Both halves
broke once #742 put a whole family of chosen-colour lands in the
catalog, and they broke in opposite directions at once:

- **Too many colours.** Scryfall lists all five for every
  chosen-colour land — checked in the dump for Thriving Isle, Sea Gate
  and Uncharted Haven — because all five are printable outcomes. An
  Exotic Orchard facing an opponent's Thriving Isle that **chose red**
  could tap for white, black or green. The printed card allows blue or
  red. That is stronger than printed, the direction #259 refuses.
- **No colours at all.** A card built from the catalog with no
  Scryfall record — a token, a demo seed, a test fixture — got
  nothing, because a Thriving Isle's whole mana ability is a
  `ProducedFunc` and the guard skipped every one of them. A Reflecting
  Pool next to only an Uncharted Haven added no mana.

**One function, `(*Game).ProducibleManaLocked`, in
`game/producible_mana.go`.** It asks each of the permanent's mana
abilities what it would add NOW: the `ProducedFunc` if there is one,
then `manaPickOptions` — the same narrowing `ActivateManaAbility`,
`AddManaForEffect`, `legal.EnumerateFor` and the auto-tapper read. So a
chosen colour, a commander-identity narrowing (#844/#875's tri-state)
and a plain "any colour" all answer exactly as the tap would, by
construction rather than by a second implementation kept in step.
`effects.producibleFrom` is gone; the three derivations share one
`producibleAcross(g, match)` wrapper.

- **The catalog answer wins; Scryfall is the fallback.**
  `produced_mana` answers only when `ManaAbilitiesForCard` has nothing
  at all — an imported land with no spec and no basic land type, where
  the array is the only thing that knows anything. A card whose
  abilities answer "nothing" answers nothing, because falling through
  there would defeat both the chosen-colour read and the recursion
  guard. (It did: two imported Exotic Orchards facing each other both
  offered Scryfall's five colours straight through the guard.)
- **The guard is declared, not inferred.**
  `ManaAbility.DerivesFromOtherSources` marks the three abilities that
  read what OTHER permanents could produce — Exotic Orchard, Fellwar
  Stone, Reflecting Pool — and `ProducibleManaLocked` skips exactly
  those. CR 106.7 answers the circular case with "no mana" and so
  does the guard. The alternative, a re-entrancy counter, is undo
  state on a snapshotted struct if it lives on `Game` and a data race
  between two games in one process if it does not.
  `TestDerivedManaAbilitiesDeclareTheGuard` holds the catalog to the
  flag in both directions, reading the constructor's name off the
  closure's code pointer, so a new derived card cannot forget it and
  nothing else can claim it.
- **Every other `ProducedFunc` is now evaluated.** The chosen-colour
  lands (the Thriving cycle, the Gates, Uncharted Haven, Crossroads
  Village, Mirage Mesa, Valgavoth's Lair), the scaled ones (Cabal
  Coffers, Gaea's Cradle, Elvish Archdruid), devotion (Nyx Lotus,
  Karametra's Acolyte), a creature's power (Marwyn), Mox Amber's
  colours, the Urza lands' conditional {2}. **This retires one of
  decision 5's declared simplifications:** a Reflecting Pool DOES now
  see a Cabal Coffers' black, when there is a Swamp to make it.
- **A land with no chosen colour yet produces nothing**, and an
  unchosen Thriving Isle produces its printed colour alone — the same
  "empty means the weaker outcome" rule every other reader of
  `Card.ChosenColor` follows (#742).
- **Costs and timing are still ignored**, which is the other half of
  CR 106.7 and was already right: a tapped opposing Island still
  offers {U}, a Temple of the False God its controller cannot activate
  still offers {C}, and a Signet with an empty pool still offers its
  two colours.
- **Undo.** A pure read. Nothing is cached, nothing is stamped on a
  card, and no new field is snapshotted — the one new field,
  `DerivesFromOtherSources`, is on `ManaAbilityShape`, which is the
  catalog's shape and not game state.


## Amendment — 2026-09-18 (#917, #916): the same announce for an activation, and a board control for both

The #787 amendment above left two gaps open on purpose and named
them. This closes both.

### #917 — an activated ability announces the life half too

**CR 602.2b** asks the activator exactly what CR 601.2b asks the
caster: "how do you intend to pay each hybrid and Phyrexian symbol",
in one indivisible announcement, before any cost is paid. So the
answer has the same shape and the same name —
`ActivateAbilityParams.PhyrexianLife`, wire `phyrexian_life`, a count
of symbols paid with 2 life each — and it is not a `PendingChoice`
for the same reason the cast's is not.

- **One strike-and-pay helper, two callers.** `phyrexian_mana.go` now
  holds the pair `(*Game).strikePhyrexianLifeLocked` (validate the
  claim, reduce the cost, price it, stamp `PaidCost.LifePaid`) and
  `(*Game).payPhyrexianLifeLocked` (hand the life to
  `PayLifeForEffect`). `applyCastCostLocked` and
  `payAbilityManaCostLocked` call them in that order with the pool
  spend between, and nothing about a Phyrexian symbol is decided
  anywhere else. The cast path's old private
  `validatePhyrexianLifeLocked` took a `CastSpellParams`, which is why
  it could not be shared; the shared one takes the parsed cost, the
  spend context, the count, the payer and the `PaidCost` — everything
  both announcements have and nothing either one alone does.
- **The rules are unchanged because the code is the same code.**
  2 life per symbol (CR 107.4f); the symbols a life payment can save
  struck first (`PhyrexianLifePlan`, unchanged, now exported so the
  read-only preview can share it too); an over-claim or a CR 119.4
  breach refused **before** anything is paid; the life paid before the
  pool is spent, because the fallible half goes first (CR 119.8 can
  still refuse it). Permissive mode waives the mana and still pays the
  life, as it does for a cast.
- **`PaidCost.LifePaid` sums.** ADR 0020's #958 addendum made it the
  record of what an announcement paid, so an ability printing both a
  `Life` component and a Phyrexian symbol records the total rather
  than the printed component alone.
- **The auto-tapper plans the mana half**, free: the strike happens
  before the auto-tap branch inside `payAbilityManaCostLocked` — the
  same ordering `applyAutoTapLocked` makes for a cast, for the same
  reason. Tapping a land for a pip the activator said they would pay
  with life is stranding it.
- **The enumerator offers the life option, and the cast list still
  does not.** `legal.affordablePayment` solves an ability's mana
  component for the (X, symbols-by-life) pair: mana first, always, and
  life only when the mana half alone cannot pay, taking the first —
  cheapest — count that works. That is a deliberate asymmetry with the
  cast list, and what makes it safe is what #695 asked for: the offer
  is bounded by the life total (CR 119.4) and by the ability's own
  printed `Life` component, so an offered activation is one the engine
  accepts (#544). Without it Birthing Pod is simply never offered to a
  seat with no green source, which is the gap #917 names.
- **A claim against an ability with no mana component is refused**,
  not dropped, exactly as an `x_value` on a costless ability is: it
  means the client is firing the wrong ability.
- **Cards.** Birthing Pod's caveat loses its activation half and keeps
  only the board-button one. Solphim's names the one reason left —
  `AbilityCost` still has no discard component — rather than two.

### #916 — a board control to pay it

- **The offer comes from the server, as a count.**
  `phyrexian_symbols` rides `CardView` (the printed cast cost),
  `alternative_costs[i]` (an offer replaces the cost, so it replaces
  the ceiling) and `activated_abilities[i]`. Shipped rather than
  re-derived for the reason `demands_x` is: a client that parsed the
  mana string to find out would be a second parser of a syntax whose
  last extension (#787) is the bug this whole line of work started
  from. Stamped with the other cast clauses on the viewer's own
  castable cards and stripped with them, so nobody but the announcer
  is told the ceiling.
- **One stepper, two prompt chains.** `PhyrexianCostModal` offers
  "pay N with life", default 0, bounded by the symbol count and by
  CR 119.4 — the SAME bound the engine enforces (`2N <= life`, so
  paying down to exactly 0 is offered, because the engine accepts it).
  A narrower client rule would hide a legal announcement and a wider
  one would collect a value the announce gate rejects, so there is one
  rule and `maxPhyrexianLife` is it. The prompt does not open at all
  when the cost prints no symbol, or when CR 119.4 leaves 0 as the
  only answer: a modal with one answer is a click, not a choice.
- **Where it sits.** After the X picker in both chains, and before the
  convoke picker (cast) and the mode picker (activation). X first
  because an `{X}` cost has no size until X is announced and the
  stepper's readout prices what is left; everything that follows is a
  choice the cost's size does not change.
- **The preview shows the mana half.** `GET /auto-tap-preview` takes
  `?phyrexian=<n>` and strikes through `game.PhyrexianLifePlan` before
  planning — the same strike the payment makes, reading the same pool
  — so the readout answers "what does this still cost me in mana" as
  the player steps the claim up. It clamps an over-claim rather than
  400ing: refusing a malformed announce is the announce gate's job,
  not a read-only preview's.
- **Cards.** Birthing Pod, Gitaxian Probe, Gut Shot, Mental Misstep
  and Phyrexian Metamorph lose their "the board has no button"
  caveats and are `CompletenessFull` — five cards out of `caveats` and
  into `full`, and the census is regenerated.
- **Still open.** The bot's cast enumerator still advertises no life
  payment for a CAST (above), and Solphim's ability still waits on an
  activation-cost discard component.

## Amendment — 2026-09-23 (#1323): the recursion guard becomes CR 106.7's own reachability rule, and the three cards go to full

Found by the *Aang is so flashy* deck triage (#1306): Fellwar Stone facing an
opposing Exotic Orchard or Reflecting Pool saw nothing from it, even on a
board with no cycle at all. The #782 amendment's guard — "an ability that
reads OTHER permanents' producible mana is skipped
(`ManaAbilityShape.DerivesFromOtherSources`)" — was unconditional: any
`DerivesFromOtherSources` ability contributed nothing to a derivation,
whether or not asking it would actually loop.

**There is no CR 106.6b.** The #782 amendment (and every comment written
against it since) cited "CR 106.6b" for the circular case. Checked against
the pinned edition (`MagicCompRules 20260819.txt`), 106.6 has one subrule,
106.6a, about replacement effects that scale a mana-producing ability's
output — nothing about circularity. The circular case is the LAST SENTENCE
of **106.7 itself**: "If that permanent wouldn't produce any mana under
these conditions, **or no type of mana can be defined this way**, there's no
type of mana it could produce." A "could produce" chain that loops back on
itself is exactly a type that "can't be defined this way" — evaluating it
never bottoms out — so the rule answers it the same way it answers every
other undefined case: nothing. Every citation of "106.6b" in this file, in
`game/producible_mana.go`, `game/effect_hooks.go`, `effects/spec.go` and the
three card files is corrected to 106.7 by this amendment.

**The official ruling settles what "weaker than printed" would have meant,
and the answer is: it wouldn't have meant anything, because there IS no
stronger answer.** Exotic Orchard's own ruling (WotC, 2009-02-01) gives the
worked example directly:

> "Lands that produce mana based only on what other lands 'could produce'
> won't help each other unless some other land allows one of them to
> actually produce some type of mana. For example, if you control an Exotic
> Orchard and your opponent controls an Exotic Orchard and a Reflecting
> Pool, none of those lands would produce mana if their mana abilities were
> activated. On the other hand, if you control a Forest and an Exotic
> Orchard, and your opponent controls an Exotic Orchard and a Reflecting
> Pool, then each of those lands can be tapped to produce {G}."

A genuine circle with no real land anywhere in it produces **nothing**, full
stop — not "one colour short of what the real rules would resolve," which is
what every version of these three cards' doc comments claimed before this
amendment. That claim was simply wrong: there is no printed resolution for a
pure cycle to fall short of. The engine's answer for that case was already
correct; only the CITATION and the CAVEAT WORDING were not.

### The fix has to leave `mana_derivation.go`'s closures, because the ancestor path doesn't fit through them

The three derived abilities (Exotic Orchard, Reflecting Pool, Fellwar Stone)
used to be `ProducedFunc` closures built by `ProducedFromOpponentLands()` /
`ProducedFromOwnLands()`, which called a package-level `producibleAcross`
that in turn called the exported `game.ProducibleManaLocked` for each
candidate. Answering "one-way chains resolve, cycles don't" needs the set of
instance IDs currently ON THE PATH from the original query threaded the whole
way down that call chain — and `ProducedFunc`'s fixed shape, `func(*Game,
controller, source uuid.UUID) string`, used by every OTHER mana ability in
the catalog too, has no fourth argument to carry it. Widening that type to
thread a path set through thirty-odd unrelated cards' closures for three
cards' benefit was rejected outright.

So the three derived abilities declare a NEW field instead —
`ManaAbilityShape.DerivedMatch func(candidate Card, controller uuid.UUID)
bool` plus `DerivedColorsOnly bool` — a plain predicate ("a land an opponent
controls", "a land you control") rather than a closure that does its own
board walk. `game/producible_mana.go` owns the walk and the recursion
entirely: `producibleManaVisitingLocked(c, visiting)` marks `c.InstanceID`
on entry and (`defer`) UNMARKS it on return, so `visiting` tracks the
ANCESTOR PATH — the textbook-correct shape for cycle detection in a
reachability walk — rather than "every permanent this query has ever asked
about." `derivedManaLocked` scans the battlefield for `DerivedMatch` and
recurses back into `producibleManaVisitingLocked` for each candidate with the
SAME map. A candidate currently on the path — the circular case — contributes
nothing; everything else is an ordinary chain and resolves.
`ProducibleManaLocked(c)`, the public entry point, is now a one-line wrapper
seeding a fresh empty set.

(A permanently-growing "seen" set — never unmarked — turns out to answer the
same TOP-LEVEL question correctly too, because this aggregation is a
monotone union with nothing ever discarded: a colour found via any one path
is retained by that path's own return value regardless of what a redundant,
masked reference elsewhere would separately have found. An adversarial
four-controller board built specifically to try to break that property
during this amendment's own review gave an identical answer under both
implementations. The ancestor-path version ships anyway, because it is
correct by construction rather than by an argument specific to one
aggregation shape, and it is what the code says on its face.)

**One shared implementation for both readers.** A real ACTIVATION (someone
taps Fellwar Stone for actual mana) goes through the identical
`derivedManaLocked` call, from `manaAbilityProducedLocked` and
`ActivateManaAbility`'s produced-string computation, each seeding the path
with the activating permanent's OWN instance ID before recursing — the same
seed `producibleManaVisitingLocked` gives itself at the top of an ordinary
CR 106.7 query. Two Reflecting Pools cross-referencing each other at real
activation time is exactly as unbounded a recursion as the same board asked
about abstractly, and it needed the identical guard.

### What actually changes for the three cards

- **Exotic Orchard / Fellwar Stone** ("a land an opponent controls"): now see
  through an opposing derived land to whatever IT could derive, as long as
  that chain doesn't loop back to an already-visited permanent — exactly the
  official ruling's second worked example (a Forest on your side lights up
  every land in the chain).
- **Reflecting Pool** ("a land you control"): the SAME controller running a
  Pool and an Orchard is no longer a false cycle — the Pool's own-lands match
  reaches the Orchard, but the Orchard's opponent-lands match (relative to
  the SAME controller) does not reach back to the Pool, so the chain resolves
  through a real opposing land.
- A genuine circle — two Exotic Orchards facing each other, two Reflecting
  Pools, or an Orchard and a Pool that end up asking about each other, with
  no real land anywhere in the loop — still answers "no mana" for every
  permanent in it, matching the ruling's FIRST worked example exactly. This
  is the printed card's own behaviour, not a simplification, so **all three
  cards move to `CompletenessFull` with no caveat.**

`TestFellwarStoneSeesThroughAnOpposingExoticOrchard`,
`TestOwnOrchardAndPoolSeeThroughEachOther` and
`TestFellwarStoneVersusFellwarStoneIsNotACycle` are the one-way-chain proofs;
`TestTwoExoticOrchardsStillSeeNothing` (the original #782 test, unchanged) is
the guard's own back-out proof — it still passes, because a genuine
3-permanent circle still resolves to nothing, which is now documented as the
rule's own answer rather than an engine limitation.

## Amendment — 2026-09-23 (#1370): `PreRider`, for a printed order Rider cannot express

**The bug.** Empowered Autogenerator — "{T}: Put a charge counter on this
artifact. Add X mana of any one color, where X is the number of charge
counters on this artifact." — computed X as `existing charge counters + 1`,
a guess at what its own counter placement was about to do, and placed the
counter through `Rider`, which this pipeline runs AFTER `ProducedFunc`
(§5's "evaluated after the cost is paid"). With no counter doubler in play
the guess and the read agree by arithmetic accident: `existing + 1` and
`(existing + 1 placed, then read)` are the same number. With a Doubling
Season on the board they diverge — the placement lands doubled, the guess
does not — and the ability added less mana than the charge counters on the
card, at the moment it finished resolving, actually justify.

**Rider's contract only covers half the printed sentences.** Every mana
ability that has used `Rider` so far — the painland cycle's "Add {C}. This
land deals 1 damage to you," Ancient Tomb's "Add {C}{C}. This land deals 2
damage to you" — prints the "Add …" clause FIRST and the side effect
SECOND, so "compute output, mint mana, then run the rest" is exactly
printed order. Empowered Autogenerator prints the other order: the
non-mana instruction comes first and the output depends on its result.
`Rider` has no way to say that, because by the time it runs the output is
already computed and the mana is already in the pool.

**`ManaAbilityShape.PreRider` / `effects.ManaAbility.PreRider`** is Rider's
mirror image: the same signature (`func(g *Game, controller, source
uuid.UUID) error`), run at the same point in `ActivateManaAbility` `Rider`
occupies, just BEFORE the produced string is computed instead of after. A
card declares one or the other for a given clause, matching whichever side
of "Add …" its own printed sentence puts the instruction on — never both,
and nothing in the catalog needs both today.

**The mutation a PreRider makes cannot go through the ordinary counter
path.** `AddCounterForEffect` / `AddCounterThenForEffect` open a real CR 614
window that can PAUSE on a CR 616 ordering prompt when two different
counter replacements apply (Doubling Season beside a Hardened Scales) — the
`#1282` continuation shape this file's sibling ADRs already lean on
elsewhere. A mana ability's resolution has no such pause available
(CR 605.3b: one indivisible step, no stack, no priority window inside it) —
exactly the reasoning §6's `Condition` / `ProducedFunc` read-only contract
and `produce_mana.go`'s `mustSettleNow` on `RepEventProduceMana` already
rest on for the mana side of the same activation. `PreRider` needs the
identical guarantee on the COUNTER side, and there was no synchronous,
non-pausing counter-placement entry point to give it one.

**`AddCounterMustSettleNowForEffect` / `AddCounterByMustSettleNowForEffect`**
(`counter_tail.go`) are that entry point: the same `RepEventCounter` window
every other counter placement opens, with `mustSettleNow` set. Two or more
applicable counter doublers settle on the gathered order instead of
queuing a prompt — the same escape an eliminated chooser already takes
(CR 616.1f) and the same posture `payLifeAsCostLocked` takes for a life
payment as a cost. Unlike the `...ThenForEffect` continuation shape, this
returns the settled delta SYNCHRONOUSLY, because `mustSettleNow` forecloses
the one case (`errReplacementPending`) a continuation exists to survive.

**Hardened Scales was never the risk here, and that is worth stating
precisely rather than assuming.** It replaces placement of a `+1/+1`
counter on a creature (`hardened_scales.go`'s `AppliesTo`); Empowered
Autogenerator places a `charge` counter on an artifact, so Hardened Scales'
predicate never matches this card at all, with or without the fix.
Doubling Season has no such name or type restriction — CR-uncategorised
"counters" — and is the doubler that actually interacts.

**Where the fix lands, precisely:**

- `game.ManaAbilityShape.PreRider` (`effect_hooks.go`) and
  `effects.ManaAbility.PreRider` (`spec.go`), wired through in
  `carddef.go`.
- `ActivateManaAbility` (`mutations.go`) runs `ab.PreRider` right after
  `EventManaAbilityActivated` and before `Produced` / `ProducedFunc` /
  `ProducedForPaid` is evaluated, marking `needStateChecks` exactly as
  `Rider` does.
- `game.AddCounterMustSettleNowForEffect` /
  `AddCounterByMustSettleNowForEffect` (`counter_tail.go`).
- `empowered_autogenerator.go`: `b39AutogeneratorCharge` moves from
  `Rider` to `PreRider` and calls the new settle-now entry point;
  `b39AutogeneratorOutput` drops the `+ 1` guess and reads the board.

No card moves off `CompletenessFull` and none gains a caveat — this
corrects what "no simplification" already claimed rather than narrowing it.
`TestB39AutogeneratorReadsCounterCountAfterDoublingSeason` and
`TestB39AutogeneratorUnaffectedByHardenedScalesAlone`
(`batch39_test.go`) are the proof, alongside the unchanged
`TestB39AutogeneratorAddsOneOnItsFirstTapAndGrows` for the no-doubler case.

## Amendment — 2026-09-24 (#1443): the colour of a pipe slot, named before the tap

**The gap.** #1438 made a left-click on a mana source tap it for mana. For
a source whose output is a choice of colours, the colour was still asked
AFTER the activation, as the `mana_pick` §8 queues: a painland was two
picks (the ability, then the colour), and Birds of Paradise / Command Tower
asked in the centred prompt with the source already tapped, so the
question could not be cancelled. The client could not offer the colour up
front itself without guessing, because the list is the server's: Command
Tower's is narrowed at activation (CR 903.4f, the #844 amendment above) and
every pipe is ordered identity first (the 2026-09-17 addendum above).

**Decision 1 — the view publishes the list the prompt would carry.**
`ManaAbilityView.color_options` (`[][]string`) is, per ability, one list per
PICKING slot of its output, in output order. `game.ManaAbilityColorOptions`
computes it: the output as every "what would this make" reader reads it
(`manaAbilityProducedLocked` with the largest counter payment, as
`ManaAbilityAddsNoMana` does), parsed, and each slot of printed width > 1
passed through `manaPickOptions` — the one narrowing-and-ordering function
the activation's own `mana_pick` uses. A slot that narrows to nothing adds
no mana and asks nothing, so it contributes no list. The test that pins the
agreement compares the published list with the queued prompt's
`ColorOptions` for Birds (two identities), Command Tower (two), Arcane
Signet and a painland (`TestUpfrontColorOptionsMatchTheManaPickPrompt`).

**Decision 2 — the activation takes the answer up front, and refuses a bad
one before paying.** `ManaAbilityParams.Colors` (wire: `color` for one slot,
`colors` for several) names one colour per picking slot. It is checked
right after the activation gates and before any cost is validated, against
the same `ManaAbilityColorOptions` list: wrong count or a colour the slot
does not offer is `ErrIllegalManaColor`, with nothing tapped, paid or
produced. At materialisation a named slot is produced through
`produceManaLocked` exactly as `ResolveManaChoice` would have produced the
answered pick — the ability's restrictions, #1212's source snapshot, the
slot's amount (#742), the CR 106.12b window — and its colours join the
ones the triggered mana abilities fire on at the bottom of the activation
(ADR 0074 §3's "one branch per card" still holds: a named slot takes the
direct branch). The name is re-checked against the slot's options read
AFTER the cost, and a derived output the payment itself changed falls back
to queueing the prompt rather than minting a colour it no longer offers.

**Decision 3 — absent is unchanged.** No colour named is the two-step
activation exactly as before, and it is what the auto-tapper (which picks
its own colours, §7) and the bot seats use. The legal-move enumerator is
unchanged: it offers the activation without a colour and the bot answers
the `mana_pick` it queues, as it always has — expanding each pipe ability
into colour variants would multiply the move list for no decision the bot
does not already make one step later.

**Client.** The anchored picker #1438 opens at the card now offers FINAL
results: each ability with `color_options` is expanded into one option per
distinct answer (a painland is `{C}`, `{R}` and `{W}`, the coloured two
carrying the damage rider; Birds its five colours in the server's order;
Command Tower the identity's; Mystic Gate WW / WU / UU), and the pick is
sent with its colour. One live result taps at once, so a mono-identity
Command Tower is one click. Escape, an outside click or a second click on
the card still closes the picker with nothing sent — and since every
colour is now chosen there, nothing is tapped. An ability with no
`color_options` (an older server) stays one option and the server asks
after the tap, as before.

Where it lands: `game/mana_color_upfront.go` (`ManaAbilityColorOptions`,
the check), `ActivateManaAbility` (`game/mutations.go`), the
`activate_mana_ability` dispatcher (`actions/actions.go`),
`stampManaIdentity` (`protocol/view.go`); `client/src/lib/manaSource.ts`
(`manaAbilityOptionsFor`, `colorCombos`, `manaColorParams`),
`ManaSourcePicker.svelte`, `Board.svelte`, `PlayerPanel.svelte`.

## Amendment — 2026-09-24 (#1547): mana spend riders

**The gap.** §2 made a spend *restriction* data on the token: where the mana
may go. The other half of "mana with text on it" was still missing — what the
mana does once it has gone somewhere. "And that spell can't be countered"
(Cavern of Souls, Delighted Halfling, Boseiju, Who Shelters All), "if that mana
is spent on a creature spell, it gains haste" (Hall of the Bandit Lord), "when
that mana is spent to cast a red instant or sorcery spell, copy that spell"
(Pyromancer's Goggles), "…that creature enters with an additional +1/+1
counter" (Biophagus), and the scry and life-gain triggers on Path of Ancestry
and Scaled Nurturer. ADR 0068 (#761) made the payment a record
(`StackItem.Paid.Mana`) and #1212 snapshotted the source onto each token; what
neither had was a way for a token to carry an instruction from the moment it
is made to the moment it is spent.

**Decision 1 — a rider is data on the token, for §2's reasons.**
`ManaToken.Riders []ManaSpendRider` (`game/mana_spend_rider.go`). A rider is a
`Kind` — `cant_be_countered`, `haste`, `enters_with_counters`, `trigger` — a
`When` filter in §2's tag vocabulary, the kind's payload (counter kind and
count, or a trigger key), a `Production` id and an `Applied` stamp. It sits in
a pool across undo, rides the snapshot, and is read back after the source that
made it has gone, which is exactly why §2 refused closures for restrictions.
The one part that must be code — what a "when that mana is spent" trigger
*does* — is named by a string key into a process-lifetime registry the catalog
fills at init (`RegisterManaSpendTrigger`, called by
`effects.WhenManaSpent`). The key survives the snapshot; the new binary
rebuilds the closure, the way a catalog hook is rebuilt from an oracle ID. A
key this binary does not know fires nothing.

**Decision 2 — a rider is not a restriction, and the two filters are stated
separately.** `Restrictions` decide whether a token may pay at all; `When`
decides whether the rider fires once it has. Hall of the Bandit Lord's {C} pays
for anything and hastes only a creature; Cavern's coloured mana pays only for a
creature of the chosen type, so its rider's filter is just "a spell". A
consequence worth stating: a rider does NOT hide an ability from the
auto-tapper (§7). A planned Goggles is still a red source.

The filter vocabulary grows by two, both needed by a printed clause and both
available to restrictions too: `color:X` ("a red instant or sorcery", built by
`ManaRestrictColor`) and `|` alternation within one keyed tag ("an instant or
sorcery", `ManaRestrictAnyType`), because tags AND and the clause is an OR. An
unknown tag still denies, so an unreadable filter fires nothing.

**Decision 3 — it fires at the one place a payment becomes a stack object.**
`applyManaSpendRidersLocked` runs right after the item is registered, in
`castSpellLocked` and in the CR 602 activation path, against the SAME
`ManaSpendContext` the payment was solved under, so a rider's filter and the
restriction that let the token pay can never disagree about what the object
is. Manual payment and the auto-tapper reach it identically: the auto-tapper
only puts mana in the pool — `materializePlanLocked` mints through
`produceManaLocked` with the ability's riders, exactly as a click does — and the
spend is the ordinary strict-mode spend either way. A colour pick carries the
riders on `PendingChoice.ManaRiders`, §8's reason for `ManaRestrictions`.

Firing stamps `Applied` on the rider's copy in `StackItem.Paid.Mana`, and that
copy is the record every reader consults:

| Kind | Reader |
|---|---|
| `cant_be_countered` | `spellCantBeCounteredLocked` — the one gate every counter verb asks (`CounterTargetForEffect`, the to-zone and to-library counters, and the `put_in_library` prompt's `counterableSpellOnStackLocked`), in front of #1318's shared stack exit |
| `enters_with_counters` | `applyCastEntryCountersLocked` — seeded onto the entry event beside the card's own CR 614.1c clauses, so a counter doubler sees it |
| `haste` | a layer-6 gather over `Card.Provenance.Mana` (#1212 carries the payment onto the permanent, CR 400.7d) — built fresh each pass from data, so nothing is registered and the snapshot stays a restore point; not `live`, so an ability removal strips the keyword in layer 6 rather than silencing it as a source |
| `trigger` | queued on `PendingTriggers` at the spend, with the spell or ability as its `Payload[0]`; the state check at the end of the cast places it above the spell (CR 603.3) |

**Decision 4 — "that mana" is one production.** `produceManaLocked` stamps one
`Production` id on every rider it mints, and firing deduplicates on it: a Mana
Reflection that doubles a Goggles' {R} is still one Goggles activation and one
copy, and a doubled Biophagus pick is still one extra counter. Two separate
activations are two.

**What does not fire a rider, deliberately.**

- An `OnPaper` payment — permissive mode, the table's default, and `ForceCast`.
  The engine spent nothing, so no token pays. Weaker than printed, ADR 0068 §3's
  posture; every rider card declares the strict-mana caveat, as the converge and
  #1212 cards do.
- A mana ability's own mana cost (a Signet's {1}): no stack object to mark or
  copy, and no printed rider asks about one.
- A pay-unless tax (`payCostLocked`): the zero context admits no filter.
- A copy of a spell: CR 707.10, the copy was not cast and `copiedPaidCost`
  carries no tokens, so a Goggles copy is neither uncounterable nor
  re-triggering.
- The manual `CounterSpell` sandbox action, which honours neither the printed
  "can't be countered" nor the rider: it is the table's override, not a rules
  verb.

**Snapshot.** Additive: `riders` on every token home (pool, payment record,
provenance) and `manaRiders` on a pending choice, recorded in
`testdata/snapshot_shape/v7.txt` (current once #1555 bumped to v7);
`PendingChoice.ManaRiders` is `carried` in the drift test. No bump. A file written before this change has no riders and
restores as it always did. A binary from before it reading a newer file drops
them, which makes those spells counterable and that creature slow again. That
is weaker than printed and local to the riders, not the whole-board loss that
forced v2, v5 and v6.

**Cards.** Cavern of Souls, Delighted Halfling, Path of Ancestry and Scaled
Nurturer lose their "rider is inert" caveats for the strict-mana one; Pyromancer's
Goggles, Hall of the Bandit Lord (a declared batch-28 skip until now), Boseiju,
Who Shelters All and Biophagus are new. Tests:
`cards/effects/mana_spend_rider_test.go`, `game/mana_spend_rider_test.go`.

**Still open** ([#1552](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1552)):
a reader GRANTED by another permanent over someone else's cast — Lux
Artillery's sunburst, Coin of Mastery's per-artifact-mana counters — and
Satoru's "no mana was spent to cast them". Opal Palace (a count read off the
command-zone tally) and Generator Servant (haste until end of turn) fit this
shape with one more field each and are not catalogued.

> **Amended by [ADR 0109](0109-rule-gates-land-types-mana-and-cost-components.md)** (2026-10-02):
> its §11 closes #1552. A replacement on any permanent reads the entering
> spell's spend with `Game.EntrySpentForEffect(ev)`; sunburst is a keyword
> counted on the resolving stack card, so a granted instance counts; a
> keyword given to a spell keeps its duration on the permanent; and the
> rider gains two shapes, `spell_gains` (a keyword grant to the spell at the
> spend, `Keywords` and `UntilEndOfTurn`) and a counted enters-with-counters
> rider (`Count`, a registry key, Opal Palace); an effect's mana carries riders
> through `AddManaOptions.Riders` (Domri, Chaos Bringer's +1). Restore now refuses a rider
> kind or a count key the binary cannot read (`snapshot_mana_riders.go`), so
> the next rider kind is refused by every binary from this one on (Delivery
> PR 10, #1552).

## Amendment — 2026-10-03 (#1600): costs that say which mana pays them, and mana for one-colour or gold spells

**The gap.** §2 made a spend restriction data on the TOKEN: where the mana may
go. Nothing on a COST could say which mana may pay it, so Throne of Eldraine's
"{3}, {T}: Draw two cards. Spend only mana of the chosen color to activate this
ability", Crypt Rats' "{X}: … Spend only black mana on X" and Crimson
Hellkite's red twin had no home. And the tag vocabulary had `color:X` but no
"monocolored", so Throne's own mana ("Spend this mana only to cast monocolored
spells of that color") would have admitted a gold spell of that colour, and
Pillar of the Paruns' "only to cast a multicolored spell" had no tag at all.

### Decision 1 — the cost clause is data on `AbilityCost`, resolved by the pricer

`AbilityCost.SpendOnly *ManaSpendOnly` (`game/spend_only.go`): `Colors`
(uppercase WUBRG), `ChosenColor` ("of the chosen color", read off the source's
`Card.ChosenColor`, #742) and `XOnly` ("on X"). Data, not a func, for §2's
reasons and because the ADR 0041 closure ratchet admits no new func-typed route
from `Game`. Cards build it with `effects.SpendOnlyManaOfTheChosenColor()` and
`effects.SpendOnlyOnX(colors...)`, composed with `Plus`; `Register` refuses a
clause with no mana to restrict, "on X" with no {X}, no colour, a non-colour,
and a clause beside a waterbend cost (which part of a restricted cost a tap
pays is a question no printed card asks).

The one ability pricer, `AbilityManaCostForTargetsForEffect` (#1184), resolves
the clause against the source and stamps it on the `ParsedCost` it returns
(`ParsedCost.SpendOnly`), after the cost modifiers, so a tax is restricted with
the rest of "the cost to activate this ability". Every reader of an ability's
price already gets it from that function — the activation, `internal/legal`,
the view's row and the auto-tap preview — so the clause travels with the price
and no caller has to remember it.

`String()` and the mana value ignore it. The cost is still {3}: the row shows
{3}, a reducer eats its generic, a Trinisphere floor reads 3.

### Decision 2 — FOLD it into coloured symbols at the one place payment is read

"Spend only white mana on {3}" pays exactly like {W}{W}{W}. So instead of
teaching the pool solver, the auto-tapper, the plan executor and the
missing-mana breakdown a new rule one by one — the #1927 lesson is that four
readers of one rule drift — the restricted part is FOLDED into coloured
requirements (`ParsedCost.foldSpendOnly`) before any of them sees the cost, and
each already pays a coloured requirement correctly. The whole-cost form folds
the generic and narrows each coloured symbol to the colours it shares with the
clause; "on X" folds `XSlots × X` and nothing else.

The fold lives in `costAsPaidByLocked` — the function #1600's any-colour
amendment (ADR 0066, 2026-10-02) already made THE reading of "how may this
player pay this cost", called at the top of every payment and every
affordability probe. It now takes the announced X, because "on X" restricts
`XSlots × X` mana; the compiler found every caller. So the CR 602 activation
and its auto-tap (`payAbilityManaCostLocked`), `internal/legal`'s one probe
(`canPayExcluding`, which the activation moves and their X search ask) and the
auto-tap preview (`costAsPaidForPreview`) fold it identically, and the view's
`legal_actions` — the enumerator's digest — agrees by construction. The
agreement test asks one board all three (`TestThroneOfEldraineViewBotAndPaymentAgree`).

A symbol no colour may pay — "the chosen color" with no colour chosen, or a
`{B}` tax on a white-only cost — is given the option `"none"`, which no mana
has. That is the weaker direction every chosen-colour reader takes.

### Decision 3 — under "spend mana as though it were any color", any mana pays it

The fold runs BEFORE the any-colour widening, in the same function, so the
folded symbols widen like a printed `{W}`. That is the rules answer. CR 609.4b:
an "as though it were mana of any color" effect "affects only how the player
may pay a cost. It doesn't change that cost, and it doesn't change what mana was
actually spent". "Spend only mana of the chosen color to activate this ability"
is a rule about how the cost may be paid. The Celestial Dawn rulings
(2004-10-04) say it in as many words: white mana spent as though it were
another colour may pay "an ability that can only be activated by spending
another color of mana", and only "a spell or ability [that] checks the actual
color of the mana … can tell the difference". Nothing in Throne's, Crypt Rats'
or the Hellkite's text checks the actual colour spent, so under Chromatic Orrery
any mana pays them — real mana of the colour first, since the solvers try a
widened symbol's printed colour before anything else. A `"none"` symbol is not
widened: with no chosen colour there is no colour to spend anything as though
it were.

The MANA side is the opposite case and keeps binding: "spend this mana only to
cast …" is a restriction on the mana, which CR 609.4b does not touch (the
Mycosynth Lattice ruling: the Lattice "doesn't remove restrictions on the
mana"; ADR 0066's amendment). So under the Orrery the Throne's draw takes any
mana and its four mana still casts only monocolored spells of the chosen colour.

### Decision 4 — `monocolored` and `multicolored` tags

`ManaRestrictMonocolored` (exactly one colour, CR 105.2a) and
`ManaRestrictMulticolored` (two or more, CR 105.2b), counted over the spend
context's colours, distinct and case-blind. A hybrid spell is every colour of
its hybrid symbols (CR 202.2d), so it is multicolored; a colourless object is
neither; an object-less payment (`SpendPurposeUnknown`) is neither, as for
`colorless`. Throne's mana is `[cast, monocolored, color:<chosen>]`
(`effects.MonocoloredSpellsOfTheChosenColor()`), Pillar of the Paruns' and
Obsidian Obelisk's `[cast, multicolored]`. Both tags ride the token, so the
snapshot already carries them.

### What it does not cover

- **The same clause on a SPELL** — Drain Life's and Consume Spirit's "Spend
  only black mana on X", Soul Burn's "black and/or red". The fold would pay it
  (`costAsPaidByLocked` already receives the cast's X), but nothing stamps a
  spell's cost, and delve (CR 702.66a pays generic) and convoke would each need
  a reading of which part of the cost the clause covers.
- **Restrictions by SOURCE** — "Spend only mana produced by basic lands /
  creatures to cast this spell" (Imperiosaur, Myr Superion) and Security Rhox's
  Treasure-only alternative cost. `ManaToken.SourceKinds` (#1212) records the
  source; no cost reads it.
- **Emblazoned Golem's** "Spend only colored mana on X. No more than one mana of
  each color may be spent this way" — a distinct-colours cap.

Proof cards: Throne of Eldraine, Crypt Rats, Crimson Hellkite, Pillar of the
Paruns, Obsidian Obelisk (all full). Atalya, Samite Master's modal "{X}, {T}"
ability is writable with `SpendOnlyOnX("W")` and is not catalogued. Tracker
[#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).

## Amendment 2026-10-05 — mana you don't lose as steps end (#2166)

CR 106.4 empties every pool at each step and phase boundary, and a family of
cards changes what is lost. `emptyAllManaPoolsLocked` now calls
`sweepManaPoolLocked` (`game/mana_keep.go`), which reads three sources, none of
them stored on the pool itself:

1. **A static over the pool, derived from the battlefield.** `Spec.ManaPool`
   (`game.ManaPoolStatic`, read through `CatalogManaPool` and
   `CatalogAbilityKey`, the `CatalogHandSize` pattern): keep all mana
   (Upwelling, every player), keep chosen colours (Leyline Tyrant, Omnath), or
   *becomes colourless* (Kruphix, God of Horizons). The static leaving ends it
   at the next boundary, because nothing was written. Kruphix converts a token
   in place, so its spend restrictions and riders stay, and the colourless mana
   is "lost" and converted again at every later boundary: it stays for as long
   as Kruphix does. Keeping wins over converting: kept mana is not lost.
2. **A granted statement with a duration.** `PlayerStatic.KeepManaColors`
   (`GrantKeepManaForEffect`): The Last Agni Kai's "until end of turn, you don't
   lose unspent red mana", which covers red mana from any source.
3. **Mana marked when it is produced.** `ManaRiderKeepUntilEndOfTurn`, a mark
   that rides the token's existing rider slot (so every mint route, the colour
   pick and the snapshot already carry it; a rider of this kind never fires at a
   spend). `effects.KeepManaUntilEndOfTurn()` goes in `AddMana.Riders` or a mana
   ability's `SpendRiders`. It expires when the cleanup step begins (or at the
   next untap if none ran); the stripped token is then ordinary mana, lost or
   converted like any other. The additive snapshot shape is a rider on a pool
   token and a `keepManaColors` list on a player static; an older binary refuses
   the unknown rider kind rather than dropping the mark.

Not built: Omnath, Locus of Mana's "+1/+1 for each unspent green mana" (a layer
7 read of a pool nothing recomputes layers for) and Leyline Tyrant's dies
trigger.

## Amendment 2026-10-05 — mana that can't pay generic costs (#2170)

"This mana can't be spent to pay generic mana costs" (Jegantha, the Wellspring)
limits which SYMBOL of a cost the mana pays, a question no earlier tag asks:
the others describe the object or the purpose a payment is for.

`game.ManaRestrictNoGeneric` (`"not:generic"`) is a symbol-level tag.
`ManaSpendContext.allows` accepts it (it has no symbol to test); the solvers
that pay the generic part of a cost refuse the token: `ManaPool.attemptSpend`,
`MissingFor`, the distinct-colours pick, and the auto-tapper's pool credit
(`poolShortfalls`), which credits it to coloured symbols only. The view's
castability and `internal/legal`'s affordability probe already ask
`CanPayFor` and the top-up, so the payment, the view and the bot agree
without a fourth copy of the rule. `{N}`, `{X}`, cost increases and commander
tax are generic; coloured, hybrid, Phyrexian and `{N/C}` symbols take the mana.

Interactions. "Spend mana as though it were mana of any color" (#1600) changes
the colour, not the symbol kind (CR 609.4b): a widened coloured symbol, and a
coloured symbol a cast permission folded into `Generic`
(`ParsedCost.FoldedColored`), may take the mana, and a genuine generic symbol
may not. Kruphix's conversion copies the token and so keeps the tag; the
converted colourless mana pays `{C}` but not generic. The tag is a string in
the token's existing restriction list, so the snapshot shape is unchanged. It
is a top-level tag only: `ManaRestrictAnyOf` panics if handed it, because an
alternative inside an OR would stop restricting.

A restricted mana ability is not planned by the auto-tapper (unchanged), so
Jegantha is tapped by hand.

## Amendment 2026-10-07 — "spend only …" on a spell's own cost (#2556)

**The gap.** The 2026-10-03 amendment (#1600) gave an ABILITY's cost a
`SpendOnly` clause and folded it at the one place payment is read. A SPELL
prints the same sentences — Drain Life's and Consume Spirit's "Spend only black
mana on X", Soul Burn's "black and/or red", Imperiosaur's "Spend only mana
produced by basic lands to cast this spell", Myr Superion's "…by creatures" —
and nothing stamped them on the cast's price.

### Decision 1 — the colour clause is the same data, declared on the card and stamped by the cast pricer

`Spec.SpendOnly *game.ManaSpendOnly` (-> `CardDef.SpendOnly`, read through
`SpellSpendOnlyFor`), built with `effects.SpellSpendOnlyOnX(colors...)`. The
cast pricer, `printedCostLocked` — THE pricer the cast, its auto-tap,
`PriceCast`, `internal/legal` (through `CastPrice.Base`) and the preview all
read — resolves it against the card and stamps `ParsedCost.SpendOnly` last,
the way the ability pricer does. Every later copy of the cost (the modifiers,
the taps, the enumerator's repricing of `Base`) carries it, and
`costAsPaidByLocked` folds it for the announced X, so the cast, `applyAutoTapLocked`,
`canPayExcluding` and `costAsPaidForPreview` pay it identically with no solver
changed. `String()` ignores it, so the price shown stays `{X}{1}{B}`. Under
Chromatic Orrery any mana pays it (Decision 3 of the 2026-10-03 amendment).

Only the "on X" form is declared on a spell: the whole-cost form and "the
chosen color" read an ability source's state that a spell does not have, and
`Register` refuses them. It is also refused beside `Delve` or `TapCost`
(convoke / waterbend), both of which settle `{X}` into generic before anyone
pays it. The one reachable overlap — a spell given delve by a Teval — is
handled rather than refused: `delveBudget` leaves the restricted X out of the
generic it can eat, and `delveAdjusted` folds X into coloured requirements
before it subtracts. A second one, a spell given improvise by an Inspiring
Statuary, was missed until #9407 and is handled the same way (amendment of
2026-12-28).

### Decision 2 — a SOURCE restriction rides the spend context, not the cost

"Produced by basic lands" is not a colour, so it cannot be folded into a
`ColorRequirement`. It is a property of the payment, and the payment already
threads a `ManaSpendContext` through the pool solver, the auto-tapper's top-up,
`internal/legal`'s probe and the preview. So `Spec.SpendOnlySources
game.ManaSourceKinds` (-> `CardDef.SpendOnlySources`) is read into
`ManaSpendContext.SourceOnly` by `ManaSpendForCast`, and two places read it:

- **The pool.** `ManaSpendContext.allowsToken` refuses a token whose recorded
  `SourceKinds` (#1212, snapshotted when the mana was made) share no kind with
  `SourceOnly`; a token with none recorded (mana from a spell) never
  qualifies. The one `allows(tok.Restrictions)` call in `spendOrder` and the
  one in `poolShortfalls` became `allowsToken`.
- **The planner.** `autoTapTopUpLocked`, the one entry point every auto-tap payer
  uses, adds every permanent (and hand source) of the payer's whose
  `manaSourceKindsOf` misses `SourceOnly` to the `excluded` set the gatherers
  already honour, so the plan is built from qualifying sources only and
  `planFundsLocked` never refuses a plan it chose itself.

`ManaSourceKinds` gained `ManaSourceBasicLand` (a land with the Basic
supertype). Mana kinds are read as the mana is made, so a Dryad Arbor counts as
a creature's mana and an animated Mutavault does while it is one.

### What it does not cover

- **Emblazoned Golem's** "Spend only colored mana on X. No more than one mana of
  each color may be spent this way" — a distinct-colours cap, plus a kicker
  `{X}` that is not the printed mana cost. A `ColorRequirement` is one symbol
  and the solvers match them independently, so "each of a different colour" has
  no shape. Still waiting.
- **Security Rhox's** Treasure-only alternative cost: the source restriction now
  exists as `SpendOnlySources`, but it is declared per card, not per alternative
  cost, and the card is not catalogued. It would need the restriction on
  `AlternativeCost`.
- **Soul Burn's** "the amount of {B} spent on X" is counted as the least it could
  have been (the black spent, less every mana that paid something other than
  X), because `PaidCost.Mana` records the whole payment and not which cost
  component each token paid. The card says so in its caveat. Exact accounting
  needs the payment to record the component. *Superseded by
  [ADR 0068](0068-the-mana-spent-on-a-spell.md)'s 2026-10-16 amendment (#3941):
  the payment records the mana that paid X, and Soul Burn is Full.*

Proof cards: Drain Life, Consume Spirit (full); Imperiosaur, Myr Superion
(full); Soul Burn (caveat). Tracker
[#887](https://github.com/krakenhavoc/cmd_and_ctrl/issues/887).

## Amendment 2026-10-13 — mana that lasts until end of combat, and a spend purpose for turning a permanent face up (#3172)

Two additions to the same machinery, both small, both made for caveated cards.

**`ManaRiderKeepUntilEndOfCombat`** is `ManaRiderKeepUntilEndOfTurn`'s sibling
(2026-10-05 amendment above): a mark on the token, not a spend instruction.
`sweepManaPoolLocked` keeps a marked token across every step boundary whose
new step lies in the combat phase (`stepPhase`) and strips the mark at the
first boundary outside it, after which the token is ordinary and lost (or kept
by a static) like any other. Firebending is `AddMana` with
`effects.KeepManaUntilEndOfCombat()` in `Riders`. Avatar Roku and the Dragon
token it makes are the proof cards.

**`SpendPurposeTurnFaceUp`** / **`ManaRestrictTurnFaceUp`** (`"purpose:turn_face_up"`)
is `SpendPurposeUnlock`'s sibling: the cost of the turn-face-up special action
(CR 116.2g, morph, megamorph, disguise, a manifested creature's mana cost) is
paid with this purpose, so mana restricted to "turn a permanent face up"
pays it and mana restricted to casting does not. `specialActionSpendContext`
maps the kind; the legal-move enumerator prices with the same function. The
three object-property restrictions (colorless, monocolored, multicolored)
read "the object being paid for", and a face-down permanent is not one, so
`ManaSpendContext.hasPaidForObject` keeps them off the new purpose. Creeping
Peeper is the proof card.

Not done, and why: **Damping Sphere's land half** ("if a land is tapped for two
or more mana, it produces {C} instead") still waits. The RepEventProduceMana
window opens once per mana SLOT (`{C}{C}` is two slots, two windows), so a
replacement cannot see the activation's total. It needs the window to carry
the activation's slot count, and the preview the auto-tapper takes through
`producedManaPreviewLocked` has to agree with it. The card keeps its caveat.

## Amendment 2026-10-16 — restricted mana is planned for a cast it admits (#3874)

**The gap.** §7 kept every mana ability with restricted output out of the
auto-tapper: "restricted output is a decision, not a resource", because spending
a Ziggurat {G} on the cast in front of you might waste the only mana that could
have cast the creature you were saving it for. That holds when the planner does
not know what the mana is for. It does not hold when the spell being cast is known
and the restriction admits it: the restriction is then a filter the cast already
passes. Cavern of Souls named for Elf, tapped for an Elf, is the mana the card
exists to make, and its rider ("that spell can't be countered") fires. Under §7 a
board of Cavern of Souls and nothing else read as unable to cast an Elf through
auto-pay, and the Pay button tapped a Forest beside the Cavern instead of the
Cavern. ADR 0068's #3853 amendment (B2) ranks rider sources but left the candidate
set alone, so it could not reach these two cards.

**The decision.** The picker (`autoTapAcceptsBesidesManaCost`) admits a mana
ability with restricted output when, and only when, `autoTapAdmitsRestricted`
says so:

1. **The payment is a cast** (`ManaSpendContext.Purpose == SpendPurposeCast`).
   Every cast payer names its spell (`ManaSpendForCast*`). An activation, a
   prompt's cost, a combat tax and the context-free entry points
   (`AutoTapForCost`) admit nothing, as §7 left them. An activation could be
   admitted by the same matcher, but the issue scoped this to casts and an
   activation's spend context carries no wish to rank by. Eldrazi Temple's
   "activate abilities of colorless Eldrazi" half is still hand-tapped for an
   activation.
   *Superseded for activated abilities by the
   [2026-12-24 amendment](#amendment-2026-12-24--restricted-mana-is-planned-for-an-activated-ability-it-admits-7847).*
2. **The restrictions, resolved for this source as the mint resolves them**
   (`restrictionsFor`, so Cavern's chosen type is read at planning time), **admit
   the spell** under `ManaSpendContext.allows`, the matcher the pool solver spends
   by. A Cavern with no type named admits nothing.
3. **No symbol-level tag.** `ManaRestrictNoGeneric` (Jegantha) is a question about
   which symbol the mana pays, which `allows` does not answer and the planner's
   slot arithmetic does not ask. Such a source stays hand-tapped.

#2455's costed planner takes no restricted output (`autoTapWish.withoutRestricted`):
it books a source's mana either to the cost or to fund a Signet's `{1}`, and
restricted mana may pay only the spell, so a costed plan that used it would be
refused after planning. Weaker, never wrong.

**Ranking.** An admitted source is ranked like any other. Its rider fires, so
`tapSource.RiderRank` is -1 and it comes before a basic land that pays the same
pip (B2). A new key, `tapSource.Restricted`, sits just below `RiderRank` in both
comparators (in the generic recruit, below the colour reading and above the hand's
demand): restricted mana this cast may spend goes before mana any cast could
spend. It is §4's rule for the pool ("the solver spends restricted mana first")
applied to sources. So for a creature spell, Ancient Ziggurat pays before the
Forest beside it, and the Forest stays up for the instant. Neither key outranks
the thrift tiers (sacrifice, hand, energy, pain, frozen).

**The bound.** This is the one change in the auto-pay wish that adds candidates,
so whether a cast is payable now depends on the spell. Three readers decide it,
and each asks under the cast's own spend context:

- the cast gate (`applyAutoTapLocked`, and `castManaShortLocked` for an assisted
  cast) plans under `ManaSpendForCastParams`;
- the legal-move enumerator (`canPayExcluding`) probes under
  `ManaSpendForCastFrom`, through `AutoTapTopUpForEffectExcluding`, so the bot's
  moves and the client's offers agree with auto-pay;
- the `/autotap` preview plans and describes under the same context
  (`AutoTapPlanToppingUp`, `describePlanLocked`).

The executor re-finds every planned ability through the same picker, so it now
takes the context the plan was made in (`materializePlanInLocked`; the clone that
`planFundsLocked` runs and the assist payment pass it as well). The context-free
`materializePlanLocked` re-finds no restricted ability. The minted token keeps its
restriction (the `restrictionsFor` line in the executor, belt-and-braces under §7,
is now load-bearing), and the cast's payment spends it under the same context.

`TestRestrictedCandidatesKeepThePayabilityBound` (game) checks this over six boards,
eleven costs and five spells:
the enumerator's probe and a real auto-paid `CastSpell` on a clone always agree;
payable with no context implies payable for the cast; and for a spell no
restricted row on the board admits, the answer is exactly the context-free one.
`TestRestrictedManaCastsAreOfferedExactlyWhenAutoPayCanPay` (legal) dispatches
every offered cast of a Cavern-only and a Halfling-only board.

**Cards.** Cavern of Souls and Delighted Halfling (both already Full): the Elf
named for and the legendary spell are paid by the coloured half and can't be
countered. A Goblin, or a nonlegendary spell, is paid by other mana, or refused
when nothing else can pay. Ancient Ziggurat, Eldrazi Temple's cast half, and the
rest of the restricted-mana group follow the same rule.
`cards/effects/autotap_restricted_test.go` pins the two printed cards.

**Still not done**, when this amendment was written: the bot's own turn planner
(`aiseat/heuristic` `manaSourceOf`) left restricted rows out of its estimate of
the mana it has. [ADR 0136's amendment of 2026-10-16](0136-planning-the-turns-mana.md#amendment-2026-10-16-restricted-mana-counts-for-the-casts-it-admits-3976)
(#3976) counts them for the casts they admit, through the matcher above.

## Amendment 2026-10-19 — a two-mana hybrid symbol is paid with its colour or with two of anything (#4177)

The parser read `{2/B}` into a `ColorRequirement` with `NumericAlt` 2 from the first (above), and the mana value reads it (CR
202.3f), but nothing PAID it with the two generic: the pool solver and the auto-tapper booked the colour half only, so Beseech the
Queen, Karn, Gilded Guardian and Spectral Procession could not be cast without their colours (CR 107.4e, 601.2b).

The pool solver walks the symbols that name one colour first, then the two-mana hybrids (`requirementRuns`, `widenedLast`), so a
hybrid never holds the one {B} a plain {B} needed. A hybrid no mana of its colour paid comes back unpaid and `foldUnpaidTwobrid`
turns it into `NumericAlt` generic (`allocateRest`, `MissingFor`). The auto-tapper's `solveColored` tries the hybrid's coloured
slots first and, last, defers it to the generic recruit as `NumericAlt` mana. Both choose the colour whenever it can be had,
which is the cheaper payment; the choice is not offered to the player.

**Snapshot and wire impact.** None.

Tests: `game/twobrid_payment_test.go`, `cards/effects/beseech_twobrid_test.go`. Back-out: drop the `foldUnpaidTwobrid` call in
`allocateRest` and the pool tests fail; drop the deferral branch in `solveColored` and the auto-pay tests fail.

## Amendment 2026-10-22 — one mana of each colour on X, and a source restriction on an alternative cost (#2575)

**The gap.** The 2026-10-07 amendment (#2556) left two shapes of the "Costs that only some mana can pay" row open. Emblazoned
Golem's "Kicker {X}. Spend only colored mana on X. No more than one mana of each color may be spent this way" is a cap on
how many mana of one colour pay X, and a `ColorRequirement` is one symbol that the solvers match independently, so "each of
a different colour" had no shape. Security Rhox's "You may pay {R}{G} rather than pay this spell's mana cost. Spend only mana
produced by Treasures to cast it this way" restricts the source of the mana for one alternative cost (CR 118.9), and
`Spec.SpendOnlySources` restricted every way of casting the card.

### Decision 1 — the cap is a choice of colours, made where the cost is read

`ManaSpendOnly.Distinct` ("no more than one mana of each color may be spent this way"), built on a spell with
`effects.SpellSpendOnlyColoredOnXOneOfEach()` (the five colours, "on X", distinct). Paid, an X of n under the cap is one
mana of each of n different colours: it is exactly the cost {C1}{C2}…{Cn} for some n-colour subset of WUBRG, which every
solver already pays. Which subset is the caster's choice of which mana to spend (CR 601.2h), the choice the pool solver
already makes for them between a `{W/U}` and a `{U}`.

Two designs were weighed. Teaching the pool solver, the auto-tapper and the missing-mana breakdown a requirement set that
may not repeat a colour is a matching problem with a per-colour capacity in each of them, and the #1927 lesson is that
readers of one rule drift. A colour-subset choice at announce puts a new field on the wire and a picker in the client for
a choice CR 601.2b does not ask for. Neither was taken. Instead:

- **The fold stays pure and is handed the subset.** `foldSpendOnly` writes a `Distinct` clause as one single-colour
  requirement per colour of the clause, in order, listed in `Required` (not the counted run); more restricted mana than
  colours adds one requirement no mana pays (`noManaColor`), so X = 6 is never payable.
- **The subset is chosen in `costAsPaidByLocked`**, which every payment and probe already calls with the announced X
  (`distinctSpendChoices`, `distinctColorsAsPaidLocked`): the first subset in WUBRG order that the floating pool pays on
  its own; failing that, the first that the pool and an auto-tap plan pay together (`autoTapTopUpLocked`); failing both,
  the first, for the shortfall. The cast's auto-tap (`applyAutoTapLocked`), its payment (`applyCastCostLocked`), the
  assisted cast (`castManaShortLocked`), `internal/legal`'s probe (`canPayExcluding`) and the `/autotap` preview all read
  the cost there, so they choose alike and cannot disagree about whether the cast is payable.
- **Exclusions.** The auto-tap probe must plan around what the payment's auto-tap may not touch, or a locked Plains would
  be chosen for white and then refused. `costAsPaidByExcludingLocked` takes the exclusion set; the cast's auto-tap, the
  assisted cast, the enumerator (`CostAsPaidByExcludingForEffect`) and the preview (`CostAsPaidByExcluding`) pass theirs.
  The plain `costAsPaidByLocked` passes none, and is what the pool-only payment after the taps reads, where the pool test
  decides first.

Under Chromatic Orrery the chosen requirements are widened like any folded symbol (Decision 3 of the 2026-10-03
amendment): the cap and "colored mana" are both rules about how the cost may be paid (CR 609.4b).

Kicker {X} needs nothing new: the kicker's mana joins the price before the cast pricer stamps the clause, so the restricted
X is the kicker's. No X ceiling is declared for the cap: the restricted mana is what is left of X after a cost reduction
(`XMana`, #2701), so a Golem kicked at X = 6 under a {3} reduction (its printed {2} first, then one of X) pays five mana on X and is legal. The counters are `effects.XCountersIfKicked` (CR 614.1c, CR 107.3m).

`Register` refuses `Distinct` on an ability cost (no printed ability has it, and the activation's auto-tap is not read with
its exclusions). The listed requirements are not marked as the mana that paid X (`ManaToken.ForX`, ADR 0068's 2026-10-16
amendment); no card with this clause reads that record.

### Decision 2 — the source restriction moves onto the alternative cost

`AlternativeCost.SpendOnlySources` (`game.ManaSourceKinds`; `effects.SpendOnlyManaFromTreasures` is the Treasure kind).
`ManaSpendForCastParams` reads the claimed offer off the card's own alternative costs (`AlternativeCostByKey`) and puts
its kinds in `ManaSpendContext.SourceOnly`, where the card-wide restriction already rode. From there the 2026-10-07
machinery holds the payment to it unchanged: the pool refuses a token whose recorded source is not a Treasure
(`allowsToken`), and the auto-tapper excludes every source that could not make one (`excludeNonQualifyingSourcesLocked`).
The enumerator now builds its spend context from the announcement it prices (`ManaSpendForCastParams(card, announce)`,
which names the offer) instead of from the zone alone, so the bot is offered the {R}{G} exactly when Treasures can pay it.
`Register` refuses the field on an offer with no mana, beside a card-wide `SpendOnlySources` (one payment has one
`SourceOnly`), and on a granted offer, which the cast does not read it from.

### Decision 3 — Soul Burn needs nothing more

The 2026-10-07 amendment's third gap, "the amount of {B} spent on X", was closed by
[ADR 0068](0068-the-mana-spent-on-a-spell.md)'s 2026-10-16 amendment (#3941): the pool solver records which mana paid
the X run, and Soul Burn is Full. Nothing in this amendment changes that.

**Snapshot and wire impact.** None. `ManaSpendOnly.distinct` and `AlternativeCost.SpendOnlySources` are catalog data; the
folded requirements and the chosen subset are recomputed at every reading.

**Cards.** Emblazoned Golem and Security Rhox (Full).

Tests: `game/spend_only_distinct_test.go` (the fold, the choices, the pool choice) and
`cards/effects/mana_caps_and_alt_sources_test.go` (refusal of two of one colour, X above five, auto-pay choosing blue,
black and red off an Island, a Swamp and a Mountain, the enumerator's kicked X = 1 off three Plains, a locked Plains,
the Rhox's Treasure-only payment from the pool and by auto-pay, the enumerator's offer, both restores, and the
registration refusals). Back-outs: drop the `Distinct` branch in `foldSpendOnly` and the refusal tests fail; return the
first subset unconditionally in `distinctColorsAsPaidLocked` and the auto-pay tests fail; pass no exclusions in
`applyAutoTapLocked` and the locked-Plains test fails; drop the `SourceOnly` line in `ManaSpendForCastParams` and the
Rhox tests fail; build the enumerator's context from the zone alone and it offers the {R}{G} off a Mountain and a Forest.

## Amendment 2026-11-27 — mana a chosen player adds, in a colour they choose (#6101)

Spectral Searchlight: "{T}: Choose a player. That player adds one mana of any color they choose." Choosing a player is
not targeting (CR 115.10a), so the ability is a mana ability (CR 605.1a) and resolves as it is activated (CR 605.3b).
Until now every mana ability filled its activator's pool and asked only its activator. The owner decided on #6101
(2026-11-27) to build it: the ability pauses until the chosen player has named the colour.

### Decision 1 — the activator names the player with the activation

`ManaAbilityShape.ChosenPlayerAdds` (data, `effects.ManaAbility.ChosenPlayerAdds`) marks the row. The activation takes
`ManaAbilityParams.ChosenPlayer` (`chosen_player` on the wire): any player still in the game, the activator included;
none is the activator. It is checked before anything is paid, refused on any other row, and refused beside an up-front
colour when it names someone else. The view publishes `chosen_player` on the row and no `color_options`, so the client
asks for the player first.

### Decision 2 — another player is asked a new choice kind

Choosing yourself is Birds of Paradise (a colour named up front, or a `mana_pick`). Choosing anyone else pays the cost
and queues one `PendingChoiceManaForPlayer` (`mana_pick_for_player`) for that player: `Chooser` the chosen player,
`FromPlayer` the activator. `ResolveManaChoice` answers it as it answers a `mana_pick`, and the mana enters the
chooser's pool (CR 106.4). The activator stays the one who tapped the source: a CR 106.12b replacement sees them
(`produceManaTappedByLocked`), the triggered mana abilities see them as the controller (CR 605.1b), and the run's
`EventManaAbilityResolved` names them. The kind blocks the table like a `mana_pick` (`choiceGateDecisions`), and a
departing chooser takes it with them (`choiceDepartureDecisions`, CR 800.4a): the cost stays paid. A disconnected
chooser answers when they are back, since the choice is in the snapshot like every other. The legal-move enumerator and
the bot seat answer it as a `mana_pick`.

### Decision 3 — the auto-tapper never plans it

`autoTapAcceptsBesidesManaCost` refuses a `ChosenPlayerAdds` row, whoever it would choose: its contract is "no further
player decisions", and the player and another seat's colour are both decisions.

**Snapshot and wire impact.** One new choice-kind string, carried by the existing snapshot fields; no
`SnapshotSchemaVersion` bump. The wire additions are additive (docs/protocol.md). No closure: the census is unchanged.

**Cards.** Spectral Searchlight (Full).

Tests: `cards/effects/tests/so/spectral_searchlight_test.go` (choosing yourself, choosing an opponent and the opponent's
colour, refusals before payment, a chooser who leaves, a restore with the pick open, the chosen seat's legal moves, use
mid-payment under a Rhystic Study tax, never auto-tapped) and the bot's answer in `aiseat/heuristic/choices_test.go`.

## Amendment 2026-11-30 — a printed output for a chosen player (#5458, S82)

Two printed cards choose a player for a fixed output: Valleymaker's "{T}, Sacrifice a Forest: Choose a player. That
player adds {G}{G}{G}." and Victory Chimes' "{T}: A player of your choice adds {C}." Nothing is left to pick, so the
2026-11-27 amendment's pause (Decision 2) has no question to ask.

### Decision 4 — a fixed output goes straight to the chosen player

`ChosenPlayerAdds` on a row whose produced string has only single-type slots (`fixedManaSlots`) adds that mana to the
chosen player's pool as the activation resolves (CR 605.3b; CR 106.4: "When an effect instructs a player to add mana,
that mana goes into a player's mana pool"), through `produceManaTappedByLocked` with the activator as the one who
tapped the permanent (`produceForChosenPlayerLocked`). The activator stays the controller for triggered mana abilities
(CR 605.1b) and the one `EventManaAbilityResolved` names, as in Decision 2. Choosing yourself, or naming nobody, is an
ordinary fixed production. A colour named up front is still refused for another player. Decisions 1 and 3 are
unchanged: the player is named with the activation, refused before anything is paid when they are not in the game, and
the auto-tapper never plans the row. The client already asks for the player first (`chosen_player` on the row) and sends
no colour for anyone else; nothing on the wire changes.

**Snapshot and wire impact.** None. No closure: the census is unchanged.

**Cards.** Victory Chimes and Valleymaker (Full). Tests: `game/mana_chosen_player_fixed_test.go` (the chosen
opponent's pool, choosing yourself, refusals before payment, never auto-tapped) and the two cards' tests under
`cards/effects/tests/u/`.

## Amendment 2026-12-22 — the overshoot fit keeps restricted mana (#7358)

**The gap.** The #3604 overshoot fit in the generic recruit swaps a pick that makes more mana than the cost needs for one
that fits, but only among candidates `sameGenericGroup` calls interchangeable. That group compared every ranking key
above the colour tier except `Restricted` (#3874, §4's "restricted mana first"). So a board of Mishra's Workshop
(`{C}{C}{C}`, artifact spells only) and Sol Ring, paying a {2} artifact, ranked the Workshop first, and the fit then
swapped it for Sol Ring. Sol Ring's two mana, usable for any spell, was spent instead of the Workshop's
artifact-only mana, which the cast could have paid with a spare {C} left floating for the step.

**The decision.** `sameGenericGroup` also compares `Restricted`. Restricted mana the cast may spend is never swapped for
mana any spell could use, and the reverse is never swapped in either. The fit still applies within a group: a non-
restricted {1} beside an Island still taps the Island (#3604), and a non-artifact {2} still taps Sol Ring and leaves the
Workshop, because the Workshop is not a candidate for a spell it does not admit. `sameSiblingGroup` and `fullerSibling`
read the same predicate, so a sibling of one permanent with a different restriction is no longer moved onto or swapped
in the first pass either. That closes a path where a restricted booking could be moved onto unrestricted mana.

**What it does not cover.** The full #7358 board also holds a card in the command zone (Anzrag, {2}{R}{G}). The
held-cards climb then counts the Workshop's artifact-only mana as mana left for a spell it cannot pay, and puts Sol Ring
back on develop. That is #7325's fix (`stampScarceDemand`), a separate change. This amendment is the ordering part only.

**Snapshot and wire impact.** None. No `SnapshotSchemaVersion` bump, no closure, no protocol change.

Tests: `game/autotap_overshoot_test.go`, `TestAutoTapOvershootFitKeepsRestrictedWorkshop` (the Workshop pays a {2}
artifact alone and Sol Ring stays up; a non-artifact {2} still taps Sol Ring).

## Amendment 2026-12-24 — restricted mana is planned for an activated ability it admits (#7847)

**Owner decision (2026-12-24, on [#7847](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7847)):** yes. Auto-pay may
plan restricted mana for an activated ability when the mana's own restriction admits it, as it does for a cast since
#3874. This extends the 2026-10-16 amendment, whose first demand was that the payment is a cast.

**The gap.** Walking Ballista's {4} beside two Powerstones and two Islands was not offered, though those four mana pay it.
With one land to spare the ability was offered and auto-pay tapped the Island a held Opt needed, beside a Powerstone that
pays an equip and can never pay for Opt. The restriction is as much a filter the payment already passes for an ability
whose source is known as it is for a spell.

**The decision.** `autoTapAdmitsRestricted` admits a restricted row for a cast, or for an activation whose spend context
names its source (`ManaSpendContext.plansRestricted`: purpose `activate` with an `Object`). The other two demands stand:

1. **The matcher decides.** `ManaSpendContext.allows` answers from the context the payment is spent under, so mana for
   casts only (Ancient Ziggurat, Herd Heirloom, Cavern of Souls) is never planned for an ability, whatever its source's
   types, and Eldrazi Temple's {C}{C} only for a colorless Eldrazi's.
2. **No symbol-level tag.** `ManaRestrictNoGeneric` (Jegantha) stays hand-tapped.

It covers every activated ability with a mana cost: equip, level up, cycling and channel from the hand, and a mana
ability's own cost (a Signet's {1}, CR 605.1a), which is planned as its own payment when the player activates it. A
prompt's cost, a combat tax and the special actions (unlock, turn face up, foretell) plan no restricted mana, as before.
*Superseded for the special actions and a cumulative upkeep by the
[2026-12-27 amendment](#amendment-2026-12-27--restricted-mana-is-planned-for-the-special-action-or-upkeep-it-names-8364).*
Another player's land under Piracy stays a source for casts only (#6204). The costed planner still takes none.

**Ranking.** `tapSource.Restricted` as in the 2026-10-16 amendment: among sources the thrift tiers rank equal, mana only
this ability (and its like) may spend goes before mana any spell could. That is what leaves the Island up for Opt.
Mana that would also cast a held card (Secluded Courtyard, a creature of its type in hand) is left for it when something
else pays, by [ADR 0136's #7676 amendment](0136-planning-the-turns-mana.md), which judges the held cards under any payment.

**The bound.** Whether an activation is payable now depends on its source and its row, so all of these ask under one
context: `payAbilityManaCostLocked`, `ActivateManaAbility`, the enumerator (`abilitySpend`, and its mana-ability arm) and
the `/autotap` preview. Two gaps closed with it:

- `ActivateManaAbility` carried its plan out with no context, and rebuilt the context to spend under. It now plans, taps
  and spends under one.
- The preview built its context without the row's origin. It now uses `ManaSpendForAbilityRow`, as the payer does.

**The enumerator's source memo.** One pass prices many activations through one gather (`ManaSourceMemo`, #6736). An
activation's gather is now keyed by which of the seat's distinct restriction lists its context satisfies, so activations
that admit the same mana share a walk, and a board with no restricted source makes the one walk it made before.

**Snapshot and wire impact.** None. No closure: the census is unchanged.

Tests: `legal/restricted_activation_autopay_test.go` (the issue's boards in both battlefield orders, the refusals,
a Signet, channel, and a sweep of random boards that dispatches every offered move),
`game/autotap_restricted_test.go`, `game/autotap_source_memo_test.go` and
`lobby/auto_tap_preview_restricted_ability_test.go`. Back-out: refuse `SpendPurposeActivate` in `plansRestricted` and the
boards fail.

## Amendment 2026-12-25 — a computed output is planned in a costed plan while the pool is empty (#8133)

**The gap.** #2455's costed planner funds a mana ability's own mana cost (a Signet's {1}) from the plan's other
sources, but it refused every computed output (`ProducedFunc`), because Doubling Cube's reads the very pool the plan
fills. That refusal also took Cabal Coffers, Magus of the Coffers, Cabal Stronghold, Nykthos, Crypt of Agadeem and 11
more rows of the shape "{N}, {T}: Add an amount the board decides". A cast only they make payable was refused as unpaid,
and the preview and the move list called it unpayable: Coffers and five Swamps make eight mana and could not pay
{4}{B}{B}. The player had to float the {2} and click the land.

**The decision.** `autoTapCostedPrice` admits a computed output. The gather plans one only while the payer's own pool is
empty (`costedComputedOutputOK`, asked in `gatherSourcesRaw`'s costed pass and in the zone pass). The output is read
when the plan is made. With the pool empty, an output that reads the pool (the Cube) makes nothing and is no source. One
that reads the board reads what the activation will: the Swamp count and devotion count permanents, and no tap changes
them. The executor re-finds the planned ability without the test, once the plan's own mana is in the pool. A plan whose
output changes in between (a counted permanent the same plan sacrifices) fails the clone check every auto-tapped
payment already runs (`planFundsLocked`), so it is refused with nothing tapped rather than paid wrong.

**Never stronger.** The candidates are rows a player may activate by hand, the cost is the same, and the costed
planner's other refusals stand: a derived or paid-for output, a rider, restricted output, a CR 614 mana replacement on
the board, and mana floating while a computed output would be read. A cost the plain sources pay is planned as before,
because the costed planner runs only when they find no plan or a payment that #6779's retries improve on. So Coffers
and two Swamps now pay {5} where five Swamps did, which keeps three Swamps up.

**Snapshot and wire impact.** None. No closure: the census is unchanged.

The held cards' judge (ADR 0136) asks the same planner, so it now sees the big rows too. A {1} beside Nykthos, three
Islands and devotion 4 is paid with an Island, not Nykthos's {C}, and a held {3}{U} stays castable. The same goes for Cabal
Stronghold's {C} beside five Swamps, with a held {4}{B}{B}.

Tests: `cards/effects/tests/cm/costed_computed_output_test.go` has the Coffers, Nykthos and held-card boards, which fail on
develop. Its guards are Coffers left untapped for a {1}{B}, and Doubling Cube never planned, with or without mana
floating. `game/autotap_costed_test.go`'s `TestComputedOutputIsPlannedOnlyWithAnEmptyPool` replaces
`TestComputedOutputIsNotPlanned`.

## Amendment 2026-12-26 — an effect's cost has a purpose of its own (#8371)

**The gap.** Every cost an effect or a rule asks a player to pay, other than a cast, an activation and the purposes the
2026-10-13 amendment and #6189 named, was paid and priced under the zero context. That covers a pay-unless or may-pay
prompt (ward, "counter it unless its controller pays", Rhystic Study), an attack or block tax, a pay-to-prevent, a
pay-to-cancel, a ransom, the planar die and Ignore's cost. The zero context is `SpendPurposeUnknown`, which every
restriction refuses. That is right for mana made only for something (#352). But it is weaker than printed (CR 106.6)
for the three clauses that forbid only a cast: Powerstone's "can't be spent to cast a nonartifact spell"
(`ManaRestrictNotNonartifactSpell`), Thran Turbine's "can't be spent to cast spells" (`ManaRestrictNotCast`) and
Heartwood Crafter's "can't be spent to cast spells from your hand" (`ManaRestrictNotFromHand`). #8090 admitted the named
non-cast purposes to them. These payments are known to cast nothing too, yet they had no purpose to say so. A floating
Powerstone {C} could not pay a ward {4}, so the spell was countered with the mana unspent.

**The decision.** `SpendPurposeEffectCost` (`"effect_cost"`) is that purpose, and `EffectCostSpend(purpose)` is the one
helper that builds it. It returns the payment's own purpose when it has one (a cumulative upkeep's,
`PendingChoice.PaySpendPurpose`), and `effect_cost` otherwise. The payers (`payCostWithLifeSpendLocked`, the attack and
block taxes, pay-to-prevent, pay-to-cancel, ransom, and `specialActionSpendContext`'s default arm) and the enumerator's
matching probes (the `pay` answer, the either-branch and keyed options, waterbend, `attackTaxPayment`, and the
pay-to-prevent, pay-to-cancel and ransom moves) all ask it, so an offered payment is one the engine accepts.

- **Admitted by** the three no-cast clauses, beside the purposes #8090 lists.
- **Refused by** every positive restriction, since none names it. The object tags (colorless, monocolored,
  multicolored) and every keyed tag (`type:`, `subtype:`, `nottype:` and the rest) refuse it too, because there's no
  object being paid for (`hasPaidForObject`).
- **Not stored.** `PaySpendPurpose` stays empty on these prompts and is mapped when paid, so no snapshot changes.
- **Not planned.** `plansRestricted` doesn't admit it, so the auto-tapper still taps no restricted source for these
  payments. (#8364, below, plans it for four named purposes; `effect_cost` stays out.) The mana already in the pool pays.
- **Unchanged:** `costAsPaidByLocked` (Chromatic Orrery's widening) is still asked with the zero context, which a
  narrowed grant reads as naming no spell.

**Snapshot and wire impact.** None. No closure: the census is unchanged.

Tests: `cards/effects/tests/p/powerstone_effect_cost_test.go`. It has the ward board, which fails on develop, a guard
that cast-only mana is still not offered for a ward, and a matcher table over the no-cast, positive, object and keyed
tags.

## Amendment 2026-12-27 — restricted mana is planned for the special action or upkeep it names (#8364)

**The gap.** The 2026-12-24 amendment admitted restricted mana for an activation and left "the special actions (unlock,
turn face up, foretell)" and a prompt's cost as before. Those payments already pay under their own purposes
(`specialActionSpendContextFor`: `turn_face_up`, `foretell`, `unlock`, and #6189's `cumulative_upkeep` on the upkeep
prompt), and the pool solver spends mana made for exactly them. But the planner never booked such a row. So Overgrown
Zealot beside a face-down Willbender was offered no turn-face-up move and auto-pay refused it, though tapping the Zealot
by hand paid. The same went for Karfell Harbinger and foretell, Creeping Peeper and an unlock, and Adarkar Unicorn and a
cumulative upkeep. That's 7 catalog cards. Each restriction names the payment, so no other spend could want that mana.

**The decision** (owner, 2026-12-27). `ManaSpendContext.plansRestricted` also admits the four purposes `turn_face_up`, `foretell`, `unlock`
and `cumulative_upkeep`. The other demands stand: the matcher (`allows`) decides which rows pay, so Cavern of Souls or
Ancient Ziggurat is never planned for one, and the object-property tags (colorless, monocolored) answer as the pool
solver answers them (`hasPaidForObject`). No symbol-level tag is planned. A payment
under `effect_cost` (#8371: any other pay-unless, a combat tax, the planar die, Ignore's cost) still plans none. The source memo keys these gathers by the restriction
lists they admit, as it keys an activation's (`gatherInto`).

**The bound.** The enumerator prices each special action under `SpecialActionSpendContextFor`, the context the payer
pays under, so the move offered is the payment made. The pay-unless payer (`payCostWithLifeSpendLocked`) now carries
its plan out under that context too (`materializePlanInLocked`). Before, it executed with no context, which is why the
cumulative upkeep could not find the row its plan booked.

**Snapshot and wire impact.** None. No closure: the census is unchanged.

Tests: `cards/effects/tests/r/restricted_purpose_autopay_test.go` has the four boards (the move is offered and
auto-pay taps the source), which fail on develop, and the Zealot's face-up mana refused for a creature spell.
Back-out: drop the four purposes from `plansRestricted` and those boards fail.

## Amendment 2026-12-28 — a tap or a delved card pays half of a two-mana hybrid (#9404, #9407)

**The gap.** A `{2/B}` may be announced as {2} (CR 601.2b, 107.4e), and those two are generic mana, which convoke (CR
702.51a), improvise (CR 702.126a) and delve (CR 702.66a) may pay. All three read the parsed cost, where the hybrid is one
coloured symbol, so Beseech the Queen could not be improvised or delved and Reaper King took no colourless creature. The
same step also folded a "spend only black mana on X" into plain generic, so any mana paid Consume Spirit's X once an
artifact improvised its {1}.

**The decision.** Which hybrids are announced as {2} is not asked and not on the wire. It is chosen where the taps' other
choice already is (#8374): `tapPermanentsRemainders` and `delveRemainders` list the costs the taps or cards can leave, and
the caller takes the first the pool and the lands can pay. `twobridSplits` adds the announcements to that list, those with
the fewest hybrids at {2} first, so a cost without a hybrid gives the list it gave before. Only announcements in which every
tap and every card pays something are listed. The budgets count a hybrid as two (`genericPayable`), and `settledForPayment`
keeps a restricted X coloured.

**Bound.** A chain of two tap costs (ADR 0073, 2026-10-19) takes the first announcement without asking the lands.

**Snapshot and wire impact.** No snapshot change. The auto-tap preview gains `taps`, the shape of what the taps may pay.

Tests: `game/tap_cost_remainders_test.go` checks the list against every assignment on small costs;
`legal/cast_taps_twobrid_test.go` has the casts.

## Amendment 2026-12-28 — which floating mana a payment spends first (#9742)

Section 4 has the pool spend restricted mana first. Two orders were missing.

- **Generic costs.** The generic pass went by colour only, colourless first, so Sol Ring's {C}{C} was spent before
  Ancient Ziggurat's {G}{G} and what was left could pay only for creature spells. It now takes the restricted mana the cost
  admits first, and colourless first within each group.
- **Mana that lasts.** Of two mana of one colour with as many restrictions, the one that empties at the end of the step is
  spent before one marked "until end of combat", and that before one marked "until end of turn" (Birgi, God of
  Storytelling). `spendOrder` sorts by `ManaToken.lasting`. Only marks on the mana count: a static that keeps mana keeps a
  whole colour.
- **A colour a static keeps (#9877).** Between colours, the generic pass spends mana the step's end takes before mana of a
  colour the payer's statics or grants keep (Leyline Tyrant's red, Omnath's green, The Last Agni Kai's grant), within one
  restriction tier and one wish group. With Leyline Tyrant out and {G} and {R} floating, {1} spends the {G}.
  `withPoolKeepsLocked` stamps the kept colours on the spend context; `spendGenericLasting` walks them last. From the end
  step, a grant that lasts until end of turn keeps nothing. Colourless still goes first among mana that empties alike.
- **A hybrid pip between a kept colour and one that empties (#9930).** With Leyline Tyrant out and {R} and {G} floating, in
  either order, {R/G} spends the {G}. `hybridLasting` allocates the cost again with the kept colour's runs last in their
  restriction tier, and takes that only when it pays the whole cost, keeps more kept mana and leaves a held card's colours
  (ADR 0136, #9303) no worse off. The held-card rule runs first and wins a tie.
- **Floating {C} for a held {C} card (#9822).** For an auto-paid cast, the generic pass holds back as much floating {C} as a
  held card castable in this step needs as {C} (Eldritch Immunity), as it holds back the held cards' colours
  (`spendWish.keepC`). With Mind Stone's {C} and a Plains's {W} floating, a {1} spends the {W}. With no such card,
  colourless still goes first.
- **Marks across colours (#9931).** Which mana stays past the step's end is read token by token from `sweepToken`, the
  rule the sweep runs (`stepEndKeep`), not by colour. So a Karn-style {C} marked "until end of turn" beside an unmarked
  {G} pays {1} with the {G}, and in combat a firebending {R} marked "until end of combat" goes after an unmarked colour.
  In the end step (or at the end of combat) such a mark ends with the step and the old order holds. Where a held colour
  (#9303) and the remake count (tap86, #9323) both apply, mana that empties is spent before mana that lasts, and only then
  is the remake count read.
- **Mana that empties beats restricted mana that lasts (#9931 case 2; owner decision A, 2026-12-30).** The generic pass
  (`spendGenericLasting`) spends all the mana this step's end takes before any that stays, across restriction tiers as
  well as within them, and only inside each of those two groups does restricted mana go first (§4). With Leyline Tyrant
  out, a restricted {R} (artifact spells only) and an unrestricted {G} floating, an artifact's {1} spends the {G}, which
  would be lost, and the {R} stays for a later artifact. Where nothing splits the pool (no forecast, or all of it empties
  or lasts alike) restricted mana still goes first, as §4 says. An order only: which costs can be paid doesn't change,
  and manual payment still spends the mana the player picks.

What a spell reads from its payment (#3853) still goes first. Which costs can be paid doesn't change. The auto-tapper's own
guess at the mana a plan leaves floating (`floatAfter`) isn't changed: it orders plans and never decides whether a cost can
be paid.

## Amendment 2026-12-28 — the order of mana replacements is chosen for the player (#9762)

CR 616.1 has the affected player choose the order when two or more replacement effects apply to one event. For mana the
order can matter: a Forest under Contamination and Mana Reflection makes {B}{B} if Contamination applies first and {B} if it
applies last. A production can't pause for a question (CR 605.3b, ADR 0013 §5ab), and one on every land tap would be worse
than the problem. The engine used the order the cards entered in.

**The decision, a deliberate shortcut.** The engine plays the orders out and applies the one that makes the most mana for
the player who taps, whoever controls the effects. Between orders that make as much, it takes the one that keeps the most
mana of a colour the production asked for, a colour of the player's choice included. Between those, the order the effects
were gathered in stands. A player who would rather have less mana can't choose that.

**One answer.** `bestManaReplacementLocked` (`game/produce_mana_order.go`) is asked by the real window and by the preview the
auto-tapper and the payability checks price with, so a cast that is offered can be paid for.

**Bounds.** With no replacement declared `ManaNeverMore` in play nothing is searched, since multipliers commute. A search
stops after 256 steps and keeps the best order it has found, which both readers do alike.

**Snapshot and wire impact.** None.

Tests: `cards/effects/tests/m/mana_replacement_order_test.go`.

## Amendment 2026-12-28 — a first-activation discount pays for one activation of a plan (#9681)

Tezzeret, Betrayer of Flesh: "The first activated ability of an artifact you activate each turn costs {2} less to
activate." The auto-tapper priced each source as the board stood, so before any artifact activation every artifact's mana
ability read as the first. One plan could take H.E.R.B.I.E.'s `{1}, {T}` filter as free and tap Eye of Ojer Taq beside it.
The executor tapped the Eye first, the filter cost `{1}` again, and the cast the move list had offered was refused.

**The decision.** A plan spends the discount once, on a source it makes free, and that activation counts as the turn's
first. While paying for a spell the player activates mana abilities in an order of their choosing (CR 601.2g), so this is
an order the player could have chosen.

- The ordinary gather offers at most one artifact source that the discount makes free: the first on the battlefield
  (`firstArtifactGate`, `game/autotap_first_artifact.go`). Every other one is left to the costed pass.
- The costed picker prices every mana ability as if another artifact's had gone first (`CostQuery.ArtifactActivationsBefore`).
  The executor pays what the ability really owes, which can only be less.
- The executor keeps the plan's order and its colour picks, and records the plan's other artifact activations after the
  free one (`artifactNoteDeferral`).

Weaker than printed, never stronger: a discount that only reduces a cost (a `{3}` filter to `{1}`), or a second filter,
is priced in full, and the player can still click the abilities in the order they like.

**A payment for an artifact's own ability (#9960).** The announced ability comes first: it is priced as it is activated
(CR 602.2b, then CR 601.2f), and the mana abilities that pay it are activated during that payment (CR 601.2g). So none of
them is the turn's first artifact activation, whether or not the announced one was. When the payment is for an activated
ability of an artifact on the battlefield (`artifactActivationsAheadLocked`, read off the payment's spend context), the
ordinary gather offers no source that is free only by the discount, and the executor prices each costed entry with one
activation ahead. Under Tezzeret, Jayemdae Tome's `{4}` costs `{2}`, and a Dimir Signet that pays it costs its `{1}`. The
probe and the payment read the same context, and the source memo keys the two gathers apart. A mana ability clicked by
hand is unchanged.

**Snapshot and wire impact.** None.

Tests: `cards/effects/tests/a/autotap_tap103_first_artifact_test.go`, `cards/effects/tests/a/autotap_tap104_artifact_ability_test.go`.

## Amendment 2026-12-30 — restricted mana funds a costed source whose activation it admits (#9110)

**The gap.** The #7847 amendment let auto-pay plan restricted mana for an activated ability its restriction admits, and
kept one exception: "the costed planner still takes none". A mana ability's own mana cost (a Signet's {1}, CR 605.1a)
is an activation, and Powerstone's "can't be spent to cast a nonartifact spell" doesn't stop it (CR 106.6). So a
Powerstone and Dimir Signet make {U}{B}, by hand. Auto-pay refused a {U}{B} creature, a {1}{U}{B} creature beside an
Island, and a {2} or {1}{U} artifact from them, and the move list didn't offer those casts.

**The decision.** The costed planner may book a restricted source's mana to a chain member's cost when the
restriction admits that member's activation (`costedFunder`, `autotap_costed_funders.go`). This applies #7847's owner
decision to the costed planner.

1. **The matcher decides.** A funder is a source that a gather under the costed source's activation
   (`ManaSpendForAbility`) admits and the plain gather doesn't (`tapSource.Restricted`). It funds a chain only if it
   admits every member. Mana for casts only, and Eldrazi Temple's {C}{C} for a Signet, is never a funder.
2. **It never pays the cost being paid** (`costedSrc.fundsOnly`). The coloured pass, the generic slots and the generic
   recruit all skip it for the spell's own requirements, so a payment never spends mana it may not spend. A Powerstone
   only funds, even for an artifact spell whose cost it could pay. That's weaker than it could be, never stronger.
3. **A last try.** The funders are searched only when the costed search without them finds no plan. Every plan made
   before is made exactly as before. So an Island still funds the Signet beside an idle Powerstone.
4. **One context end to end.** The plan entry names the costed entry it funds (`plannedTap.FundsFor`). The executor,
   the clone check and the preview re-find the funder's ability under that entry's activation (`plannedAbilityLocked`).
   The funding walk (`payPlannedManaCostLocked`) spends a named restricted token that activation's context allows.
5. **Held-card re-booking leaves a funder alone.** tap80's `keepFunding` (#9051) may swap a chain member's booking
   with the spell's own generic. A funder's slots are never moved, so that swap can't hand the spell a funder's mana.

**Snapshot and wire impact.** None: `plannedTap` is a plan's, never stored. No closure: the census is unchanged.

Tests: `cards/effects/tests/a/autotap_tap81_tokens_test.go`. The issue's four boards fail on develop: the {U}{B} creature
(move list, preview and cast), the {1}{U}{B} beside an Island, and the {2} and {1}{U} artifacts. The guards are a
{1}{U}{B} creature that needs the Powerstone to pay the spell, still refused, and an Island that still funds the Signet
beside a Powerstone. The file also holds tap81's audit of Treasure, Gold, Powerstone, Lotus Petal, Wild Cantor and
Jeweled Lotus payments, all already correct on develop.
