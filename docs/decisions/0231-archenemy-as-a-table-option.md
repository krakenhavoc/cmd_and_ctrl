# ADR 0231 — Archenemy as a table option (CR 904)

**Status:** Accepted · 2026-12-03 · S82 — Card coverage: sets outside Standard, newest first ([#6479](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6479), GAP7 seam S7-19). Drafted in `s82/GAP7PLAN.md` on 2026-12-02; the owner answered its five questions (Q4) the same day.
**Numbering:** checked on 2026-12-03 after `git fetch --all --prune`, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 1,864 remote heads: the highest in use is 0230, so this is **0231**.
**Builds on:** [ADR 0216](0216-planechase-as-a-table-option.md) (a table option that deals a deck in the command zone from the card database), [ADR 0207](0207-attractions.md) (a second deck per player outside the card index), [ADR 0227](0227-conspiracies-in-the-command-zone-and-hidden-agenda.md) (a card whose abilities function from the emblem container), [ADR 0203](0203-the-initiative-and-dungeons.md) (a command-zone object that leaves once its ability has left the stack), [ADR 0041](0041-game-persistence.md) (additive snapshots, the closure ratchet) and [ADR 0075](0075-table-settings-and-host-controls.md) (table settings).

---

## Context

102 scheme cards (Archenemy, Archenemy: Nicol Bolas, Duskmourn Commander, the Duels schemes, the Unknown Event) were uncatalogued: C2 had no scheme deck, no archenemy and no way to set a scheme in motion. The rules, from the pinned text:

- **CR 314.2.** Scheme cards stay in the command zone, in the scheme deck and face up. They are not permanents and can't be cast; one that would leave the command zone stays.
- **CR 314.4, 904.8.** A face-up scheme's statics affect the game, its triggers trigger and its activated abilities may be activated.
- **CR 314.5, 904.7.** Its owner is the player who started the game with it; a face-up scheme's controller is its owner.
- **CR 314.7.** "This scheme" is the scheme card that is the ability's source (an exception to CR 109.2).
- **CR 701.32.** To set a scheme in motion, move it off the top of your scheme deck and turn it face up. Only the archenemy may, one at a time.
- **CR 701.33.** Only a face-up ongoing scheme may be abandoned: turn it face down and put it on the bottom of its owner's scheme deck.
- **CR 704.6e, 314.6, 904.10.** A face-up non-ongoing scheme, with no triggered ability of any scheme on the stack or waiting, goes face down to the bottom of its owner's scheme deck (a state-based action).
- **CR 904.3, 904.6, 904.9, 904.11.** The archenemy has a scheme deck of at least twenty, takes the first turn, and immediately after their precombat main phase begins sets the top scheme in motion (a turn-based action that doesn't use the stack). An ongoing scheme stays face up until abandoned.
- **CR 904.13 (Archenemy Commander option).** The archenemy starts with 60 life (904.13b); the scheme deck must have at least ten cards, all with different English names (904.13d). 904.13b also gives the opposing team a shared life total of 60.
- **CR 904.12.** Supervillain Rumble: every player is an archenemy with their own scheme deck.

## The owner's answers (Q4, 2026-12-02)

(a) Build Archenemy. (b) Yes: a team member's only opponent is the archenemy, through a table-level team map. (c) The archenemy starts at 60 life in a four-seat game. (d) Supervillain Rumble in a later slice. (e) The closure census ceiling may rise by what this ADR needs (+1 or +2), named in the PR.

## Decision

### 1. The option

`TableSettings.Archenemy` (`archenemy`, `omitempty`): `0` off, `-1` (`ArchenemyRandom`) for an archenemy chosen at random as the game starts, or `1..n`, the seat the host chose. One integer answers both "is it on" and "who" (draft §§1–2 had a mode string and a separate seat; Rumble, when it comes, takes a value of its own). It is locked at `Start` like `Planechase` (`ErrArchenemyLocked`), validated by `SettingsPatch.Validate`, logged as the `archenemy` settings line, and on the wire as `TableSettingsView.archenemy`. Planechase and Archenemy can be on together.

**Not offered yet.** The lobby refuses to turn it on (`ErrArchenemyNotOffered`, 400) until the team map (§6) and the client (§7) land: the engine half is built and tested, the table option is not playable by a person until then.

### 2. Who is the archenemy

The seat the setting names, or, for `-1`, one drawn on the keyed `archenemy` stream at `Start`, so a seeded game picks the same seat. `Start` refuses a seat that is not at the table (`ErrArchenemySeat`). The archenemy takes the first turn (CR 904.6): an Archenemy table rolls for nothing, and `dealAndBeginLocked` seats the archenemy as the starting player (`archenemyStartingSeatLocked`, after Power Play's override).

### 3. The scheme deck

As Planechase's: `game.SchemeCards` (`SchemeCardSource`), installed in `main.go` from `deck.Collection.SchemeCards` (every playable printing with Scryfall layout `scheme`, one per oracle ID, in oracle-ID order). Only the schemes the catalog gives an ability join (`playableSchemeTemplates`), so a table never meets one that would do nothing. The pool is shuffled on the archenemy's own `scheme_shuffle` stream and the twenty nearest the top kept (CR 904.3's twenty). One card per oracle ID makes every name different, and `Start` refuses fewer than ten (CR 904.13d, `ErrSchemeDeckTooSmall`), or no source at all (`ErrNoSchemeCards`), before anything moves. No deckbuilding in this slice; a scheme deck from a deck list is a later option this does not block. A restart (CR 727) deals a fresh one.

### 4. State: one new route

- **`Player.Archenemy`** (plain data) marks the archenemy. Per player rather than draft §4's `Game.Archenemy`, so Rumble is "every player is one" with nothing to move.
- **`Player.SchemeDeck`** is the scheme deck: face down, bottom first, top last, kind `ZoneCommand`, outside the card index exactly as `Player.AttractionDeck` is. No `ZoneRef` resolves to it, so nothing but `archenemy.go` moves a scheme (CR 314.2 enforced by the container). It is the one new route from `Game` to cards: **`census:IntrinsicAbilityCards` 78 → 79**, the +1 owner answer Q4(e) allows.
- **A face-up scheme is in `Player.Emblems`**, the container ADR 0227 put face-up conspiracies in, and so adds no route. It is the command zone, outside the card index; its statics already join the layer pass, its triggers the harvester and its cost modifiers the CR 601.2f pass. Its owner and controller are the archenemy (CR 314.5), so "you" on a scheme is read off its controller like any permanent's. `game.IsScheme` (type line `Scheme` or `Ongoing Scheme`) tells it apart: `EmblemsForPlayer` skips it and `SchemesOf` reads it.

Both fields are carried by `Clone` and the snapshot (`seats[].archenemy`, `seats[].schemeDeck`, additive within v9 and written only for the archenemy); CR 800.4a's sweep takes the scheme deck with a leaving archenemy (the face-up schemes go with `Emblems`).

### 5. Set in motion, the bottom, abandon

- **Set in motion** (`SetSchemeInMotionForEffect`, CR 701.32) pops the top of the scheme deck, turns it face up for every seat, stamps its timestamp, puts it in the owner's command zone and emits **`EventSetInMotion`**. Only an archenemy may (701.32a). The turn-based action (`setSchemeInMotionForActiveSeatLocked`, CR 904.9) runs as the precombat main phase begins, after the Saga, Attraction and Contraption actions, at the same boundary, so the "When you set this scheme in motion" trigger is drained with theirs. A card that says "set the top scheme in motion" calls the same function.
- **The bottom** (`nonOngoingSchemeSBALocked`, CR 704.6e) is a state-based action with the dungeon's and the phenomenon's shape: it waits while any scheme's ability is waiting, on the stack or paused on a question (`roomAbilityOutstandingLocked` over every scheme), and while any question is open.
- **Abandon** (`AbandonSchemeForEffect`, CR 701.33) turns a face-up ongoing scheme face down onto the bottom and emits **`EventAbandonScheme`**; anything else is refused (701.33a). A scheme turned face down loses its counters.

The card side is `effects.WhenYouSetThisSchemeInMotion`, `effects.AbandonThisScheme` and `effects.ThisSchemeIsFaceUp` (`effects/effects_archenemy.go`), and `game.AddCounterToSchemeForEffect` for "put a doom counter on this scheme". The test harness is `effectstest.NewSchemeGame`.

### 6. Teams and life

- **Life.** The archenemy starts at 60 (CR 904.13b, owner answer Q4(c)); everyone else at the table's starting life. CR 904.13b's shared 60-life team total (Two-Headed Giant's CR 810.8–810.9) is not built: the owner's answer named only the archenemy's life, and shared life is the Two-Headed Giant work that stays out of scope.
- **The team map is not in this slice.** Owner answer Q4(b) makes the archenemy a team member's only opponent. The engine reads "opponent" as "another player" in well over a hundred places (and the card helpers more), with no single predicate to teach. Every scheme is the archenemy's, and the archenemy's opponents are every other player under either reading, so no scheme card needs the map; it is slice 2b, with its own PR, and the option stays unoffered (§1) until it lands.

### 7. Wire and client

`GameView.archenemy` (`ArchenemyView`: `archenemy`, the archenemy's player ID; `deck_count`; `schemes`, the face-up schemes as ordinary `CardView`s, public to every viewer), the settings key, and two log kinds, `set_in_motion` ("P1 set I Call for Slaughter in motion") and `abandon_scheme` ("P1 abandoned Fear My Authority"). `docs/protocol.md` and `client/src/lib/protocol.ts` carry them; `gameLog.ts` gives both lines a tone. The landscape scheme card beside the planar zone, the lobby control, labels and a hint are slice 3.

### 8. Bot

Slice 5. The bot as archenemy needs no choice beyond the schemes' own prompts, which it already answers as any prompt.

## Slices

1. Option, state, deck, set in motion, the bottom, abandon, the wire: **this ADR's PR** (with the scheme cards of batches f214 and f215 on the same branch).
2. (2b) The team map (done, amendment 2026-12-29), then the option offered with the client.
3. The client.
4. The other scheme batches (f216–f224), each Full or skipped with its clause.
5. The bot.
6. Supervillain Rumble (CR 904.12), owner answer Q4(d).

## Consequences

- A scheme is a catalog card like any other: one file, one `init()`, keyed by oracle ID, its "When you set this scheme in motion" a `WhenYouSetThisSchemeInMotion` row. It needs no walk of its own; a rule gate that reads only the battlefield and the face-up planes (the untap restrictions, for one) learns face-up schemes when a scheme needs it.
- `census:IntrinsicAbilityCards` is 79.

## Amendment 2026-12-04: changing how a scheme is set in motion (GAP7 seam S7-23, #6479)

The scheme half of S7-23 ("cross-mode references"), for batch f216: abilities that change a set in motion rather than simply being one. All plain data and plain walks (`game/archenemy_cross_mode.go`); no new route from `Game` to a func, and no census count moves.

- **"The next time you would set a scheme in motion, set N schemes in motion instead"** (Plots That Span Centuries) is a one-shot replacement (CR 614.5) kept as N in `Player.SchemesInMotionInstead`, oldest first (snapshot `schemesInMotionInstead`, additive in v9). `SetSchemeInMotionForEffect`, the one path every set in motion takes, uses the oldest up and sets N in motion one at a time (CR 701.32c); each of those is a set in motion of its own, which a second pending replacement may still replace. An empty scheme deck sets nothing and leaves the replacement waiting.
- **"Set that scheme in motion again"** (My Laughter Echoes) is `SetThatSchemeInMotionAgainForEffect`, CR 701.32b on a named scheme: face up, it stays where it is and `EventSetInMotion` is emitted again; face down in the deck, it is taken out and turned face up. A pending replacement replaces it too.
- A face-up scheme's "you may play an additional land on each of your turns" counts for its controller (CR 314.4, 314.5) through the catalog's `AdditionalLandPlays` (`game/archenemy_sources_f216.go`).

The wire does not change: a pending replacement is not shown. The other S7-23 references (the interplanar battlefield, The Archenemy's Charm setting a scheme in motion at a table with no archenemy, conspiracies, the Unknown Event's plane effects) are GAP7 batch f245, which also waits on seam S7-22, and are not built here.

## Amendment 2026-12-29: the team map (slice 2b, #10028)

Owner answer Q4(b) is built on ADR 0248's team seam, the way Emperor (ADR 0250) uses it. No new seam, no new route from `Game` and no census count moves: `Player.Team` is plain data.

- **Teams.** `assignTeamsLocked` seats the archenemy as team 1 (`ArchenemyTeamID`), alone, and every other player as team 2 (`ArchenemyOpponentsTeamID`), at `Start` and on a restart, once the archenemy is chosen. `teamsInPlayLocked` is true at an Archenemy table under way, so `IsOpponent`, `AreTeammates` and every reader ADR 0248 slice 2b moved onto them follow CR 102.3: a team member's only opponent is the archenemy. `InstallSchemeDeckForTest` seats them too.
- **Nothing is shared.** `Game.Teams` stays empty, so the teams share no life, poison, turns or trigger ordering (`sharedTeamLocked` is false), and §6's life stands: the archenemy at 60, the team at the table's starting life each. CR 904.13b's shared 60-life team total is still not built. A team member's hand is not shown to their teammates: CR 810.5's and 809.7's hand review are Two-Headed Giant's and Emperor's.
- **Attacks.** `mayAttackPlayerLocked` already refuses a teammate (CR 102.3), so a team member's attack targets are the archenemy and its planeswalkers and battles. A creature the archenemy goaded must attack a player other than the archenemy if able (CR 701.15b); it isn't able, so it attacks the archenemy.
- **The end of the game.** Each player loses alone (CR 800.4a): `teamLeavesWithLocked` takes no teammate out, as for an Emperor general. The game ends when one side is left (`lastTeamStandingLocked`): when the archenemy leaves, the whole team wins, a member who had already lost included (CR 104.2c); when the last team member leaves, the archenemy wins. The departure that ends the game keeps the board (ADR 0060 Decision 5), so an archenemy who leaves no longer takes the schemes with them: the game is over. A card that says a team member wins the game makes that player alone the winner, as at a free-for-all table.
- **Wire.** `PlayerView.team` is sent at an Archenemy table; `GameView.teams` and `TurnView.active_team` are not. The bot reads the wire's teams as unshared ones (`tableTeams`).

The option stays unoffered (§1) until the client slice (3) lands.
