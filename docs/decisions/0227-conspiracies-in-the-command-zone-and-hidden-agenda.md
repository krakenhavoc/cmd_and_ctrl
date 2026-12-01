# ADR 0227 — Conspiracies in the command zone, and hidden agenda

**Status:** Accepted · 2026-11-24 · S82 — Card coverage: sets outside Standard, newest first. Everything here follows the Comprehensive Rules (CR 315, 702.106, 905.4) on a C2 table; nothing in it needs an owner decision. Draft-time abilities do need one, and it is asked on [#6102](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6102), not answered here ([What this does not decide](#what-this-does-not-decide)).
**Amended 2026-11-30:** draft-time abilities, the owner's call on #6102: option (a), carried out in C2's own draft and handed to that draft's games. See [Draft-time abilities (amendment 2026-11-30)](#draft-time-abilities-amendment-2026-11-30).
**Issue:** [#6102](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6102) (Conspiracy Draft cards). This ADR builds the half of it that needs no decision.
**Numbering:** checked on 2026-11-24 after `git fetch --all --prune`, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 538 remote branches. `develop` ends at 0225 and `feat/6103-subgames` holds 0226 (subgames and dexterity cards, since merged to `develop`), so this is **0227**.
**Builds on:** [ADR 0064](0064-emblems.md) (the second command-zone container), [ADR 0069](0069-face-down-objects.md) (face-down kinds), [ADR 0172](0172-companion-a-card-outside-the-game.md) (a card that starts the game outside the library, and a special action derived from the card), [ADR 0191](0191-a-sideboard-is-the-outside-the-game-pool.md) (a deck's sideboard rides into the game), ADR 0041 P3 (the closure ratchet) and #522 (snapshots additive within a version).

---

## Context

The engine had no conspiracy card type, nothing that starts the game with a card in the command zone other than a commander, and no hidden agenda. The rules, from the pinned text:

- **CR 315.2 / 905.4.** At the start of a game, before decks are shuffled, each player may put any number of conspiracy cards from their sideboard into the command zone. Those with hidden agenda go in face down.
- **CR 315.3.** They stay in the command zone. They are not permanents, can't be cast and can't be in a deck. If one would leave the command zone, it stays.
- **CR 315.5, 315.5b.** While face up, a conspiracy's statics apply and its triggers trigger. Face down it has no characteristics.
- **CR 315.6, 315.7.** Its owner is the player who put it in and its controller is its owner. You may look at your own face-down conspiracy, and nobody else may.
- **CR 702.106a, 702.106f.** Hidden agenda: as it goes into the command zone, turn it face down and secretly choose a card name. Double agenda chooses two different names.
- **CR 702.106c, 116.2j.** Any time you have priority you may turn your face-down conspiracy face up, revealing the name. This is a special action.
- **CR 702.106d.** "The chosen name" means the name its own hidden agenda chose (CR 607.2d).
- **CR 702.106e.** A player who leaves the game reveals their face-down conspiracies, and every face-down conspiracy is revealed at the end of the game.

None of the conspiracy cards in CNS and CN2 has a draft-time ability: those are on the creatures, spells and land of the sets. So the conspiracy cards can be built on a Commander table exactly as printed.

## Decision

### 1. Where a conspiracy is: the emblem container

A conspiracy goes into `Player.Emblems`, the container ADR 0064 made "the other half of this player's command zone". It is the command zone, every reader of `Command.Cards` means "commander card", no `ZoneRef` resolves to it and the card index does not cover it. So nothing can move, cast, target or sacrifice a conspiracy, which is CR 315.3 enforced by the container rather than by a check. Its statics already join the layer pass (`emblemContinuousEffectsLocked`), its triggers the harvester (`harvestFromEmblemsLocked`) and its cost modifiers the CR 601.2f pass (`appendEmblemCostModifiersLocked`), so a face-up conspiracy works from there with no new walk. CR 800.4a's sweep already takes the container with a leaving player.

`game.IsConspiracy(c)` (the printed type line's first word is `Conspiracy`) tells the two kinds apart. `EmblemsForPlayer` skips conspiracies and `ConspiraciesOf` reads only them.

**Why not a new `Player` container.** It would be a new route from `Game` to cards, a new `census:IntrinsicAbilityCards` line, and that ceiling may only fall without the owner's approval (ADR 0216 needed it for the planar deck). The emblem container already has every property CR 315 asks for.

### 2. Which conspiracies go in

Every conspiracy card in a player's sideboard goes in, as the deal begins and before the libraries are shuffled (`placeConspiraciesLocked`, called at the top of `dealAndBeginLocked`). Listing a conspiracy in the deck's sideboard is the choice to put it in (CR 315.2's "may"), as listing a companion is the choice to reveal it (ADR 0172). Its `IsSideboard` mark is cleared, its owner and controller are the player (CR 315.6), and it leaves the sideboard, so a wish can never fetch it. A conspiracy listed in the main deck is not moved: the deck checker's business, as for any card a format does not allow.

### 3. Face down: a new face-down kind

A hidden agenda conspiracy is face down with `FaceDownConspiracy` (`"conspiracy"`). It is not a CR 708.2 permanent state, so it has no 2/2 body. Its owner is its one viewer (CR 315.7), which `faceDownViewersLocked`'s default answer already gives, since its controller is its owner. `printedTextKeyOf` answers `""` for it, so it has no catalog entry, and with that no static, trigger or cost modifier, until it is turned face up (CR 315.5b). A face-up conspiracy is public: every seat is a knower.

A card declares hidden agenda in its catalog entry, `Spec.HiddenAgenda` (`effects.HiddenAgendaOneName`, or `HiddenAgendaTwoNames` for double agenda), filed as `CardDef.HiddenAgenda`. A conspiracy with no catalog entry goes in face up and does nothing on its own, like any uncatalogued card.

### 4. The name is chosen before any hand is dealt

The name prompt is the ordinary `choose_card_name` prompt, in its keyed form, with the tail `conspiracy/agenda-named` (an on-disk key), which stores the answer on the conspiracy's `ChosenName` (and `ChosenSecondName` for a double agenda; a second answer equal to the first is asked again). The prompt is **private**: every other viewer sees "Secretly choosing a hidden agenda name" with no source and no name suggestions. The answer is not an event, because the event log is public.

CR 905.4 puts conspiracies in before the libraries are shuffled, so the name is chosen without a hand in view. **The deal waits.** When an agenda prompt is open, `dealAndBeginLocked` records the starting seat in `Game.PendingDealSeat` and returns; the last answer deals (`dealIfAgendasChosenLocked`). Keeping or mulliganing is refused meanwhile (`ErrDealPending`). A player who leaves meanwhile has their prompts dropped, and the deal goes on without them. `PendingDealSeat` is plain data, carried by `Clone`, `RestoreFrom` and the snapshot (additive within v9, `pendingDealSeat`, `omitempty`), so a table waiting on a name is a restore point.

### 5. The reveal: a special action

`reveal_agenda` (`SpecialActionRevealAgenda`) is CR 116.2j, one more kind of the one special-action verb, in its tables and nowhere else: its zone is the command zone, its card is looked up among the actor's own conspiracies, its window is "any time you have priority" (the dispatcher's priority check; legal under split second, as turn_face_up is), it is free, and its offer is derived from the card being a face-down conspiracy (`RevealAgendaOffer`), never declared. The performer turns the card face up, makes every seat a knower, gives it a new timestamp and recomputes the layers. The log line is the special action's own label, "Reveal hidden agenda: <name>". The legal-move enumerator offers it like the companion's row.

### 6. Revealing at the end and on leaving (CR 702.106e)

`revealHiddenAgendasLocked` makes every seat a knower of each face-down conspiracy, and logs a reveal naming the chosen name: for every seat as the game ends (beside the foretold-card reveal), and for the leaving player's before CR 800.4a's sweep. The card stays face down: revealing is showing.

### 7. On the wire and in the client

`PlayerView.conspiracies` is the seat's conspiracy cards as `CardView`s, in the order they went in. A face-up one is public. A face-down one is redacted for every viewer but its owner by the ordinary non-knower redaction, so another seat sees a face-down back with no name and no `chosen_name`; once revealed, or revealed at the end, everyone sees the card and its name. The owner's face-down conspiracy carries the reveal row in `special_actions`, stripped for every other viewer.

The client's `ConspiracySlot` shows them beside the commander and companion, as `CompanionSlot` does, with the chosen name as a caption and, on your own face-down one, a Reveal button built from the server's row (`L.revealAgenda`). The group is `L.conspiracies`.

### 8. Cards

A conspiracy card is one file and one `init()` like any other, keyed by oracle ID. Its "the chosen name" abilities read `effects.HasTheChosenName`, `CreaturesYouControlWithTheChosenName`, `SpellsWithTheChosenNameYouCast` and `YouCastASpellWithTheChosenName` (`effects/hidden_agenda.go`), which compare with `game.CardNameMatches` / `game.SpellOrLandHasName` as every chosen name is compared. The first four, all `Full`: Weight Advantage (face up), Immediate Action, Brago's Favor and Iterative Analysis (hidden agenda).

## What this does not decide

**Draft-time abilities.** Many CNS and CN2 creatures, spells and one land have abilities that work during the draft, or read values noted while drafting (CR 905.2): "reveal this card as you draft it and note …", "draft this card face up", "before you shuffle your deck to start the game, … exile a card you drafted that isn't in your deck". C2's tables are Commander and constructed tables with no draft, and ADR 0222's booster draft is a 1v1 limited format that does not draft these sets. Whether that text is inert outside a Conspiracy Draft (as ante text is, #5724), is built into a draft, or something else, is the owner's call, and the options are on #6102. None of those cards is built here. *Decided 2026-11-30: see the amendment below.*

## Draft-time abilities (amendment 2026-11-30)

**Owner decision (#6102, 2026-11-30): option (a).** The draft-time text is implemented in C2's own bot draft, the set draft of [ADR 0222](0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) (and its cube draft, which deals the same cards), and the actions taken and values noted during that draft are carried into that draft's games. Outside a draft these cards are blank-valued, as ante is (#5724): Garbage Fire deals 0, Pyretic Hunter enters with no counters, Cogwork Tracker has nobody to chase. The alternatives were (b) the text inert everywhere and (c) leaving the 27 cards out.

The rules followed, from the pinned text:

- **CR 905.2a.** "During a draft, there is no active player or system of priority. If multiple players wish to take an action at the same time during the draft and can't agree on an order, those actions are taken in a random order."
- **CR 905.2b.** "Some cards instruct players to reveal them as they're drafted and then note some information, such as a number or color. This information can be referred to by other abilities during the game. Any player can look at this information at any time during the draft or game. After the information is noted, the drafted card is turned face down and added to the player's drafted cards pile."
- **CR 905.2c.** "Some cards instruct players to draft them face up. Each such card remains face up until the draft is complete, an effect instructs the player who drafted it to turn it face down, or the card leaves that player's drafted cards pile. While the card is face up, all players may look at it."
- **CR 905.1c.** A player may look at "cards that are currently revealed as described in rule 905.2b, and cards that have been drafted face up as described in rule 905.2c", and at nothing else of another player's.

### 1. Two halves, two places

A card's draft-time text is a rule of the draft, not of the game, so it lives in the draft: a table in `server/internal/draft/conspiracy.go` keyed by oracle id says whether the card is revealed as drafted, drafted face up, and what is noted. The card's catalog file holds only what it does in a game. The draft never imports the catalog, and the catalog never sees the draft.

### 2. What the draft keeps

Each seat keeps its notes (`game.DraftNote`: the noting card's name, a kind, and the value: a number, a draft seat, a card name, a list of creature types, colours or keywords, a removed card, a guess). The draft keeps a log of every card revealed as drafted (`Reveal`). A card drafted face up is marked on its drafter's pile until the draft is complete or an effect turns it face down. "How many cards you've drafted this draft round, including this card" counts each card as it is taken, so the second card of a pick-two pick counts two. "The player who passed it to you" is the seat the pack came from; a card in a pack its drafter opened was passed by nobody, and nothing is noted.

### 3. What every seat sees

`View.Reveals` (every reveal, with its note) and each seat's `PlayerView.FaceUp` and `PlayerView.Notes` are the same for every viewer. They are the only card fields of a view that are not the viewer's own, and the hidden-information tests allow exactly those (CR 905.1c). The client shows them on the draft's seat list.

### 4. Carrying the notes into the games

`game.DraftRecord` (the draft seat and the notes) is set on `Player.Draft` by the draft's match before its game starts (`Game.SetDraftRecord`). It is plain data: carried by `Clone`, the snapshot (additive within v9, `seats[].draft`), a restart and the next game of a best-of-three, and it adds no closure route. A noted player is found at the table by draft seat; one who is not at this table (a draft of eight plays one against one) is nobody here. The game view shows each player's notes as `draft_notes` (CR 905.2b: any player may look at them during the game), and the board shows them on the seat's marker column.

### 5. Blank outside a draft

A player seated any other way has no record. A reader returns 0 for "the highest number you noted" and nothing for "a player you noted" or "a name you noted". That is the printed text with nothing noted, so these cards ship `Full` with no caveat, as the ante cards do.

### 6. Built in slices, by draft-action shape

The seam and the cards that need nothing more (the noted round count: Pyretic Hunter, Garbage Fire, Lurking Automaton, Custodi Peacekeeper; the noted passer: Cogwork Tracker) are the first slice, with the draft half of Aether Searcher ("reveal the next card you draft and note its name"). Each further shape of draft action is its own slice on the same seam, and adds its calls below this line.

### 7. "As you draft a card, you may …" (face-up cards used on a pick)

Noble Banneret, Paliano Vanguard and Smuggler Captain note a card's name or creature types and turn face down; Cogwork Grinder and Animus of Predation remove the card from the draft (face down and face up) and stay face up.

- **Using one is part of the pick.** `draft_pick` carries `use`, the face-up cards the drafter uses; the view lists them as `actions`. Each is used on the first card of the pick it fits, in the order the cards were named, and only on a card drafted after it was (so in pick two a card taken first can be used on the second). A use that cannot be made refuses the pick and changes nothing. The pick timer's auto-pick uses nothing: "you may" defaults to no.
- **A removed card is drafted, then leaves the pile** (CR 905.2c, 905.1d): it counts toward "cards you've drafted this draft round", is not in the pool, and is never in a deck. Removed face down, nobody sees it and its note has no name; removed face up, it is revealed and its note keeps its name, type line and printed keywords (Scryfall's, lower case), which is what Animus of Predation reads.
- **A bot uses them by a plain rule**: a noting card on the first card it fits (Smuggler Captain only on a rare or mythic), a removing card only in the last third of a round's picks (Animus of Predation only on a creature card with a keyword). Not tuned; it never breaks a pick.

### 8. Draft-time text that changes the picks

Cogwork Librarian, Leovold's Operative, Agent of Acquisitions, Archdemon of Paliano, Lore Seeker and Canal Dredger (`server/internal/draft/conspiracy_flow.go`).

- **A seat holds a queue of packs.** CR 905.1a's one pack per seat no longer holds once a pack is added or a last card is passed to a Canal Dredger, so a seat drafts from the pack at the front of its queue and the step goes on until every pack and queue is empty. A pack keeps the seat that passed it (Cogwork Tracker's note).
- **Extra cards and the whole pack are uses of the pick** (`use`, as in §7): a Librarian or an Operative adds one card to the pick; the Librarian then leaves the pile and goes into the pack it drafted from (it is passed on, and can be drafted again); the Operative turns face down and its drafter passes the next pack it receives without drafting from it, in this round or the next (it may look at it, `looking`). The Agent takes every card of the pack in the order named, each drafted in turn, then turns face down; for the rest of the round every pack its drafter receives is passed on undrafted.
- **Archdemon of Paliano.** While it is face up and owed random cards, the view hides the pack (`random`, `pack_size`) and the pick is `random`: the cards are drawn from the draft's seed and where the pick falls. Three cards drafted that way turn it face down; two face-up Archdemons count the same cards. A face-up card used on a random pick is used only if it fits the cards drawn, and cards that draft more of the pack (Librarian, Operative, Agent) can't be used while drafting at random: the drafter can't look at the pack to choose them. *Call:* this is weaker than printed for that one pairing; a random extra card was the alternative and reads less like the card.
- **Lore Seeker.** "You may add a booster pack" is a flag of the pick (`add_pack`), offered when the pack holds a Lore Seeker; the pack is drawn from the draft's own pack source on its own stream and goes to the front of the drafter's queue. In a cube draft it is another pack cut from the cube's list, which may repeat a card another pack holds. A source that can't make a pack adds none.
- **Canal Dredger.** When a pack has one card left to pass, it goes to a seat that drafted a Canal Dredger instead of the next seat: the first such seat counting from the seat it would have gone to, in the passing direction, which may be the passer. *Call:* the rules let the passer choose among several Dredger drafters; C2 picks the nearest rather than asking.
- **Bots:** always add Lore Seeker's pack, take a whole pack of ten or more with the Agent, and an extra card with the Librarian or Operative in a round's first four picks. The pick timer's auto-pick uses nothing, but drafts at random when it must.

### 9. Colours chosen as a card is drafted

Regicide and Paliano, the High City (`server/internal/draft/conspiracy_colors.go`): "The player to your right chooses a color, you choose another color, then the player to your left chooses a third color."

- **A chain of three prompts**, one open at a time, asked of the seat to the drafter's right (the next lower seat number: packs pass left to the next higher one, CR 905.1b), the drafter, then the seat to its left; in a draft of two the other seat is both. The view's `prompts` shows a seat only the choice it is asked now, and a `draft_choice` frame answers it. Each colour is noted for the drafter as it is chosen (`color` notes, public by CR 905.2b).
- **They do not hold up the picks** (CR 905.2a: a draft has no priority). A bot answers at once. A person's choice still open after the next pick step, and every open choice at the end of the draft, is answered by the bot's rule, as the pick timer picks for a person: the drafter takes the colour it has drafted most of, another seat the colour the drafter has drafted least of.
- In a game, Regicide targets a creature of any colour its caster noted for Regicide, and Paliano taps for any colour its controller noted for it; with none (outside a draft) Regicide has no legal target and Paliano adds no mana.

### 10. Looking at what others draft or hold

Cogwork Spy, Spire Phantasm, Illusionary Informant and Whispergear Sneak (`server/internal/draft/conspiracy_look.go`).

- **What a seat looks at is its own** (`View.Seen`): CR 905.1c lets a player look beyond its pack and picks only as such an ability says, so nobody else is shown it. Spire Phantasm's next card is the exception: "that player reveals the drafted card", to all (`reveals`).
- **"The next card drafted from this booster pack"** is watched by the pack's cards: once the pick that drafted the Spy or the Phantasm is made, the next card any seat drafts from what is left of that pack answers it. A pack with nothing left is never drafted from again: the Spy sees nothing, and the Phantasm's guess is never right. In pick two the watch starts after the pick, so the second card of the same pick is not "the next card".
- **The Phantasm's guess** is made with the pick (`guess`, a card left in the pack: the guesser has just seen them). A seat that names none, a bot, or the pick timer guesses the rarest card left.
- **Informant and Sneak** turn face down with a `draft_action` any time during the picks. The Informant watches the chosen seat's next drafted card. *Call:* the Sneak's "any booster pack not being looked at by another player" is read as a pack waiting in a seat's queue behind the one it holds; a pack a seat has picked from and is about to pass is still that seat's for the moment and is not offered. Unopened packs are offered as well.
- **Bots** never turn an Informant or a Sneak face down: the look changes nothing a bot uses.
- In a game, Spire Phantasm's enters trigger is an intervening "if" on a right guess (CR 603.4); the other three are their bodies (flying on the Spy and the Informant).

### 11. "Before you shuffle your deck to start the game"

Arcane Savant, Caller of the Untamed and Volatile Chimera exile drafted cards before the game; Aether Searcher's game half searches for a noted name (`server/internal/game/draft_pregame.go`).

- **"A card you drafted that isn't in your deck" is a sideboard card of a drafted player.** CR 100.4b: "In limited play involving individual players, all cards in a player's card pool not included in their deck are in that player's sideboard." A draft's match seats the rest of the pool as the sideboard (ADR 0222), so a player with a draft record has exactly those cards there; one without has drafted nothing and is not asked.
- **Asked as the deal begins, beside the hidden agenda names.** A card declares it with `Spec.DraftPregameExile` (`CardDef.DraftPregameExile`). For each such card in a drafted player's library, the deal asks a choose_cards question over the sideboard cards that fit (none or one; for the Chimera none or three or more, a registered set rule), and waits for every answer before any library is shuffled, the way it waits for an agenda name (CR 905.4's "before decks are shuffled"). The answer reveals the card and moves the picked cards from the sideboard to exile, recorded on the player's draft record as exiled "with cards named" that card (`DraftRecord.Exiled`, snapshot additive). Each game of a match asks again (`PregameAsked` is the game's).
- **In a game,** the Savant's enters trigger copies one such card still in exile (chosen when several) and offers a free cast of the copy during the resolution (CR 707.12, 608.2g); the Caller's {X} ability makes a token copy of one whose mana value is X, chosen as the ability resolves (*call*: X is defined by the card, CR 107.3c, so an X no such card has makes nothing, rather than choosing the card as the ability is activated); the Chimera picks one at random and becomes an indefinite copy that grants itself the ability back (CR 707.9a). Aether Searcher's search is Agency Outfitter's shape ("search your library as well as your hand?", then none or one card with a noted name), its free cast offered during the resolution, the library search's shuffle after it.

### 12. Deal Broker's trade

"Immediately after the draft, you may reveal a card in your card pool. Each other player may offer you one card in their card pool in exchange. You may accept any one offer." (`server/internal/draft/conspiracy_trade.go`)

- **One trade per Deal Broker drafted, in seat order, at the start of the build**, the first moment after the draft (CR 905.1d: the pool is the cards drafted "after the draft and all actions that may be taken during or after the draft"). Three stages: the drafter reveals a pool card or declines; every other seat offers one pool card or none; the drafter accepts one offer or none, and the two cards change pools.
- **Beside the build, not before it.** A seat may submit a deck while a trade is open; a deck that played a card a trade takes away must be built again (a bot's is rebuilt at once). A trade still open when the build ends is declined, so a slow trade never holds up the rounds.
- **The revealed card is public; an offer is shown to the drafter and to the seat that made it.**
- **Bots** never reveal (they would have to judge offers), and offer the pool card they rate lowest, never a basic land.

With §12 every card of the group is built; the roadmap seam row is implemented.

## Consequences

- Conspiracy cards with hidden agenda or plain face-up text can now ship `Full` with no caveat, one file each, as long as their own abilities are expressible.
- The emblem container now holds two kinds of object. Any new reader of `Player.Emblems` that means "emblem" asks `IsConspiracy` (or `IsEmblem`) first.
- One more face-down kind, one more special action, one more on-disk tail key and one more snapshot field. No closure-census line, no snapshot version bump.

## Amendment (2026-11-30, #5458): conspiracies that change the start of the game

**Status:** Accepted · 2026-11-30 · S82 — Card coverage: sets outside Standard, newest first. **Decided by:** the owner, 2026-11-30, option (a) of the question in `s82/skipped.json` (group `conspiracy-pregame-rules`): "build all 5 (deck-size change and 'card pool' read against the submitted deck; Sovereign's Realm's outside-the-game basics via the sideboard rules of ADR 0191)."

### Context

Five conspiracies were left out because they change the start of the game or the deck, which a Commander table does not obviously have room for. CR 315.1 says conspiracies are "used only in limited play"; a C2 table is constructed, so the owner was asked whether to read their deck and pool clauses against the deck a player submits, or to leave the construction-only ones out. The rules, from the pinned text:

- **CR 315.5a.** "Abilities of conspiracy cards may affect the start-of-game procedure."
- **CR 103.5.** "Each player draws a number of cards equal to their starting hand size, which is normally seven. (Some effects can modify a player's starting hand size.) … To take a mulligan, a player shuffles the cards in their hand back into their library, draws a new hand of cards equal to their starting hand size …"
- **CR 100.2a / 903.5a.** A constructed deck's minimum is 60; a Commander deck's minimum and maximum are both 100.
- **CR 400.11a.** "Cards in a player's sideboard are outside the game."

The official rulings for these cards could not be read: this session's network refused api.scryfall.com. The build follows the printed text and the CR.

### Decision

1. **Start-of-game rules are catalog data**, `Spec.Pregame` (`game.ConspiracyPregame`), read only off a **face-up** conspiracy (CR 315.5b) once the conspiracies are in the command zone (`game/conspiracy_pregame.go`):
   - `StartingHandSize` (Sovereign's Realm, five): the opening hand and every mulligan's new hand, and the London mulligan's "until the opening hand would be zero" bound (CR 103.5).
   - `ExtraHands` (Backup Plan, one): after the opening hand the owner draws one more hand of seven per copy, into the hand. An option pick (`conspiracy/keep-one-hand`, an on-disk key) whose options carry each hand's cards asks which to keep; the cards of every other hand are shuffled into the library and forgotten. "Before taking mulligans": keep and mulligan are refused with `ErrDealPending`, and the enumerator offers neither, while one is open. A seat that leaves unanswered keeps its first hand.
   - `ChooseNumber` (Emissary's Ploy, 1, 2 or 3): an option pick (`conspiracy/pre-deal-number`, an on-disk key) queued as the conspiracy goes in. The deal waits for it exactly as it waits for a hidden agenda's name (§4; `dealWaitsLocked` now asks both), and the answer is the conspiracy's `ChosenNumber`. The spend grant reads it (`effects.YouMaySpendManaAsAnyColorToCastCreatureSpellsWithTheChosenManaValue`, CR 609.4b).
2. **Deck rules are the deck checker's** (`internal/deck/conspiracy_deck.go`), read off the oracle text of the conspiracies in the deck's sideboard, which is where a conspiracy that goes into the command zone is listed (§2): "Your minimum deck size is reduced by five" lowers the minimum by five per copy (a Commander deck may then hold 95 to 100 cards; the maximum stays 100), and "Your starting deck can't have basic land cards" refuses each basic land card in the deck (`basic_land_not_allowed`). A conspiracy in the main deck changes nothing.
3. **"Your card pool" is the submitted deck.** As the deal begins the engine records, per seat, whether any card of it started the game outside the library and the command zone: a sideboard card that is not a conspiracy, a companion, an Attraction or a sticker sheet (`Player.CardPoolOutsideAtStart`, snapshot `cardPoolOutsideAtStart`, additive within v9, `omitempty`). Worldknit's grant reads `CardPoolStartedInLibraryOrCommandZoneForEffect`.
4. **A conspiracy's activated ability** functions from the command zone (CR 315.5) and is activated through the path an emblem's uses (#5868): `ActivateCatalogAbility` already finds it in the emblem container. The owner's `PlayerView.conspiracies[i].zone_abilities` carries the rows, stripped for every other seat as the reveal row is, and `ConspiracySlot` shows a button per row (`L.conspiracyAbility`).
5. **"From outside the game" is the sideboard** (ADR 0191). Sovereign's Realm's ability stores a standing, until-end-of-turn permission over the sideboard with `PermissionFilter{LandsOnly, BasicOnly}` (`BasicOnly` is new, additive, CR 205.4c) and no count; each basic land played through it is a land drop (CR 305.2). A player who wants to use it lists basic lands in their sideboard.

### Consequences

- Emissary's Ploy, Sovereign's Realm, Worldknit, Backup Plan and Advantageous Proclamation ship `Full`.
- Two more on-disk option-pick keys, one `Spec` slot, one `Player` field and snapshot key, one permission-filter field, one deck-check code and one label. No closure-census line, no snapshot version bump.
