# ADR 0249 — Oathbreaker as a format

**Status:** Accepted · 2026-12-27 (proposed 2026-12-26) · S75 — Agents at the table: a current seat, quieter turns, sharper bots (owner-requested addition, epic [#8520](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8520))
**Accepted because:** the owner read oathbreakermtg.org/rules and /faq on 2026-12-26 (HTTP 200) and checked rules 1–9 against them on [#8522](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8522#issuecomment-8106442272). Rules 1–5, 7 and 8 are confirmed. Rule 6 was too narrow and is now official rule 906.10, built as written (§9). Rule 9 is not on the page, and the owner decided it (no commander damage). Rule 11 is confirmed by 906.3b and 906.4b and the FAQ. Lane oath6 added 906.3c and 906.13 (§9). No rule is left unverified.
**Issue:** [#8522](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8522)
**Owner decisions:** Ian, 2026-12-26 12:45 ET, recorded on #8520: build Oathbreaker as well as Two-Headed Giant, Emperor and Star. Ian, 2026-12-26 14:40 ET, recorded on #8522: "your commander" in card text means the Oathbreaker only (§7). Ian, 2026-12-26 18:45 ET, recorded on #8522: no commander damage in Oathbreaker (rule 9).
**Numbering:** checked on 2026-12-26 at 17:55Z over `docs/decisions/` on all 874 remote heads. 0247 was the highest anywhere. Lane var2hg1 took **0248** for Two-Headed Giant (#8521), so this is **0249**. The comments on #8521 and #8522 record both choices.
**Lanes:** oath2 built the format row, the deck check and import, the card flag and its snapshot and view fields, and the client (`feat/oath2-*`). oath1 built this ADR, the engine rules and the bot (`feat/oath1-*`). oath3 checked the CR numbers and added the e2e spec and the bot's timing (`feat/oath3-*`). oath4 made "your commander" the Oathbreaker alone (`feat/oath4-*`). oath5 added partner Oathbreakers (§8) and four more curated decks (`feat/oath5-*`). oath6 brought the rules in line with the owner's reading of the official page: rule 906.10 for the Oathbreaker's return, plus 906.3c and 906.13 (§9, `feat/oath6-*`). #8522 records the split.
**Builds on:** [ADR 0222](0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) (a format is a row: starting life, seats, deck rules), [ADR 0115](0115-commanders-die.md) (the CR 903.9a return as a state-based action), [ADR 0072](0072-protection.md) §4 (a Preemptive built-in replacement), [ADR 0041](0041-game-persistence.md) (additive snapshots, the closure ratchet) and [ADR 0148](0148-capacity-limits-for-a-public-launch.md) (capacity).

---

## Context

Oathbreaker is a multiplayer format that sits on top of Commander's machinery. Each player has two command-zone cards: a planeswalker (their *Oathbreaker*) and an instant or sorcery (their *signature spell*). Decks are 60 cards and players start at 20 life.

**Oathbreaker is not in the Comprehensive Rules.** Its rules and banned list belong to the format, at [oathbreakermtg.org/rules](https://oathbreakermtg.org/rules/) and [oathbreakermtg.org/banned-list](https://oathbreakermtg.org/banned-list/). Wizards' format page, [magic.wizards.com/formats/oathbreaker](https://magic.wizards.com/en/formats/oathbreaker), points to the same banned list.

### How the sources were read

The cloud sessions that wrote this ADR could reach none of oathbreakermtg.org, magic.wizards.com or media.wizards.com, because the network policy refused all three.

- **The Oathbreaker rules.** The first draft paraphrased them from search-engine extracts on 2026-12-26, and marked each one *(verify)*. That evening the owner read [oathbreakermtg.org/rules](https://oathbreakermtg.org/rules/) and its FAQ (2026-12-26, HTTP 200) and checked each rule on [#8522](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8522#issuecomment-8106442272). Each rule below now cites its official number (906.x), and the marks are gone. Where a rule is quoted, the quote is the owner's from that reading. Rule 9 has no official number: neither page mentions commander damage, so the owner decided it.
- **The banned list** is read from data, not from the page. Scryfall's `legalities.oathbreaker` follows the format's list, and the deck check reads that key the way every format's card pool is read (ADR 0222 §2). In the dump on branch `work/s82-cards` (commit `383662320e`, 2026-12-08), 210 card names are `banned` in Oathbreaker. Most are the acorn and Un cards Commander also bars. The Oathbreaker-specific names include Sol Ring, Mana Vault, Dark Ritual, High Tide, Ad Nauseam, Doomsday, Natural Order, Tooth and Nail, Primal Surge, Lion's Eye Diamond, Expropriate, Biorhythm, Painter's Servant and Saheeli, the Gifted. A ban that changes reaches C2 with the next dump, and a curated deck that rots fails at Load (`realdump_oathbreaker_manual_test.go`), as the Standard decks do.
- **CR numbers.** Lane oath1 could not download the pinned text, so it cited only CR numbers the tree already quotes for the same rule. On **2026-12-26** lane oath3 checked every CR number in this ADR and in the Oathbreaker code against the pinned text, `MagicCompRules 20260925.txt`. The copy used is `cr.txt` on branch `work/s82-cards`, effective September 25, 2026. Results:
  - **They match:** 903.3 (the designation is an attribute of the card, kept across zone changes), 903.4 (colour identity), 903.5b (singleton, basic lands aside), 903.8 (cast from the command zone, {2} more per earlier cast), 903.9a (the state-based return from a graveyard or exile), 903.9b (the hand and library replacement), 903.10a (21 combat damage from one commander) and 616.1 (the order in which replacements are applied).
  - **One fix:** the rule that every card must sit inside the commander's identity is **CR 903.5c**, not 903.4. 903.4 only defines colour identity. The deck check's comments now cite 903.5c for that rule.
  - **Why "by analogy":** CR 903.3 lets only a creature, a Vehicle or a Spacecraft be a commander, so a planeswalker Oathbreaker is a commander by the format's rule alone. Oathbreaker uses these rules **by analogy**: they govern Commander, and the format borrows them.
  - **For the owner question below:** CR 903.3d (controlling or casting "a commander") and 903.3e (the characteristics of "your commander") are the rules a "your commander" card reads.

### The format's rules, as read

1. A deck is **exactly 60 cards**, the Oathbreaker and the signature spell among them (906.6a). It is **singleton** except for basic lands (906.6b: different English names, basic lands aside).
2. Each player starts at **20 life** (906.8).
3. The **Oathbreaker** is a planeswalker card (906.3). A double-faced card counts only with a planeswalker front face (906.3a). The **signature spell** is an instant or sorcery card within the Oathbreaker's colour identity (906.4). Every card in the deck is within the Oathbreaker's colour identity (906.6c, 906.6d). Every card is vintage legal and none is banned (906.6f).
4. Both start face up in the command zone (906.7).
5. Each is cast from the command zone and pays a **separate tax**: {2} more for each earlier cast of *that* card from the command zone (906.9 for the Oathbreaker, 906.11 for the signature spell). Casting the Oathbreaker doesn't make the signature spell cost more, and the other way round.
6. **The Oathbreaker's return (906.10):** "If an Oathbreaker would be exiled from anywhere or put into its owner's hand, graveyard, or library from anywhere, its owner may put it into the command zone instead. This replacement effect may apply more than once to the same event." It is optional, it works from any zone, and it is a replacement: the Oathbreaker never reaches the graveyard or exile when its owner says yes. The first draft read this as Commander's return from the battlefield. The owner's reading found that too narrow, and §9 builds it as written.
7. The **signature spell** can be cast only while its owner's Oathbreaker is on the battlefield under their control (906.11, 906.4a).
8. If the signature spell would go anywhere other than the stack or the command zone, it **goes to the command zone instead**. This is not a choice: 906.12 says "must". It also "takes precedence over other replacement effects such as buyback" (906.12a).
9. There is **no commander damage**. Neither official page mentions commander damage either way. This rule is the **owner's decision** (Ian, 2026-12-26 18:45 ET, recorded on #8522), not an official rule.
10. **"Your commander" means the Oathbreaker.** Rule 906.14: "If another rule or effect refers to your commander, it instead refers to your Oathbreaker." The owner read it at oathbreakermtg.org/rules on 2026-12-26 and posted it on #8522.
11. **Partner Oathbreakers.** 906.3b: "If using the Partner mechanic, you may have two Oathbreakers." Each has **its own signature spell**, limited to **its own** Oathbreaker's colour identity (906.4b). The FAQ says that makes four command-zone cards and 56 in the library, and that only the signature spell of the Oathbreaker on the battlefield can be cast. The deck sits inside the two Oathbreakers' combined identity, and each card's tax is its own.
12. **The legend rule.** Oathbreakers are subject to the legend rule (906.3c).
13. **Outside the game.** Abilities that refer to cards owned outside the game don't function (906.13).

## Decision

### 1. A format row, not a table option

Oathbreaker changes deck construction, so it is a **format** (ADR 0222 §1), not a table option like Planechase or Archenemy. `TableSettings.Format = "oathbreaker"`:

| Field | Value | Why |
|---|---|---|
| `StartingLife` | 20 | rule 2 |
| `MaxSeats` | `MaxPlayers` (4) | a multiplayer format, sized like Commander under ADR 0148's caps |
| `CommanderExpected` | true | the commander UI, the deck picker's command-zone section |
| `Deck` | exactly 60, at most 1 copy, legality `oathbreaker` | rules 1 and 3, and the banned list |
| `Oathbreaker` | true | turns on the signature-spell rules below |
| `NoCommanderDamage` | true | rule 9 |
| `Matches` | false | free-for-all, like Commander |

Commander's own row is unchanged, so every Commander table, deck and snapshot reads exactly as before.

### 2. Two commanders to the engine

Both command-zone cards carry `Card.IsCommander`. The signature spell also carries a new flag, `Card.IsSignatureSpell`. The engine asks `(*Card).SignatureSpell()`, which is the flag *and* `IsCommander` *and* not a token. A copy of the spell, or a card that loses commander status, is no longer a signature spell.

Carrying `IsCommander` means Commander's paths work unchanged:

- **Casting from the command zone, and the tax (rule 5).** `Player.CommanderCasts` is keyed by card instance, so the two taxes were already separate. The tax is CR 903.8's {2} per earlier cast, by analogy.
- **The Oathbreaker's return (rule 6)** is rule 906.10, a replacement from every zone into the command zone. Commander's own built-in, CR 903.9b's, already does that for a hand and a library. At an Oathbreaker table it also covers a graveyard and exile (§9). CR 903.9a's state-based return (ADR 0115) is kept only as the fallback for a move that cannot stop to ask.
- **Colour identity** is read as CR 903.4 reads it, by analogy. Every card must sit inside it, as CR 903.5c requires of a commander's deck, and the deck's identity is the union of the two cards'. Because the signature spell must sit inside the Oathbreaker's identity, that union is the Oathbreaker's own.

### 3. The signature spell's two rules

- **Rule 7, the cast.** The spell is refused unless its caster controls *their own* Oathbreaker on the battlefield: a commander card of theirs, controlled by them, that is not the signature spell. An opponent's Oathbreaker doesn't count. The check lives inside `CastGateLocked`. That is the one function the cast, `legal.castMovesForCard` (the bot) and `protocol.stampLegalTargets` (the client's castable flag) all ask, so none of the three can disagree. The reason a player reads is *"You can cast your signature spell only while your Oathbreaker is on the battlefield under your control."*
- **Rule 8, the return.** It has two parts:
  - The **stack exit** (`routeStackCardToGraveyardLocked`) sends a signature spell to its owner's command zone *before* any resolution exit is gathered, so buyback, rebound and "exile it instead" never get offered. That is the format's precedence rule, and it covers a spell that resolves, is countered or fizzles.
  - Every other move (exiled off the stack, discarded, milled, tucked) goes through `signatureSpellZoneReplacement`. That is a built-in replacement, appended to `BuiltinReplacements` (a CR 616 prompt names built-ins by index, so they are only ever appended), and it is **Preemptive**: it applies before any other replacement with no ordering prompt, as protection's damage prevention does (ADR 0072 §4). It is mandatory, so the spell never reaches a graveyard or exile, and so CR 903.9a's question is never asked about it.

### 4. No commander damage

`FormatSpec.NoCommanderDamage` gates three places: the combat tally (`damage_tail.go`), "counts as commander damage" (`commander_damage_counts_as.go`) and the 21-damage loss (`sbaLossCauseLocked`). At every other table the gate is open, so nothing changes.

### 5. The snapshot

The only new state is `Card.IsSignatureSpell`, carried as `isSignatureSpell,omitempty`. It is additive within v9 (#522): absent means "not a signature spell", which is right for every older file. An older binary drops it and restores the card as a plain commander. The shape file is updated in the same change, and no fixture is touched. Nothing new is reachable from `Game` but the one bool, and the closure ratchet is unchanged: the new built-in replacement is a value in an existing slice, not a new route to a func.

### 6. The bot

The heuristic bot needs no Oathbreaker logic of its own. It reads the legal moves, and the cast gate keeps the signature spell out of them until the Oathbreaker is down. Once the spell is back in the command zone it is offered again, at its new tax. Two curated decks let a bot sit at an Oathbreaker table and let the arena play the format (`decks/oathbreaker.go`):

- **Torch and Bolt**: Chandra, Torch of Defiance with Lightning Bolt, mono-red.
- **Wildspeaker Stampede**: Garruk Wildspeaker with Overrun, mono-green.

Every non-basic card in both is Full in the catalog and legal in Oathbreaker against the dump.

### 7. "Your commander" is the Oathbreaker (rule 10, owner decision)

The first build let card text see the signature spell, because it carries `IsCommander`. The owner settled it on #8522 (Ian, 2026-12-26, quoting rule 906.14): a card that refers to "your commander" means the Oathbreaker only.

The engine now has two readings of the designation:

- **The format's own rules read `IsCommander`**, so the signature spell keeps them: it is cast from the command zone (CR 903.8 by analogy), it pays its own tax (`Player.CommanderCasts`, keyed by card), it goes home (§3), and it is cleared on a copy.
- **Card text reads `(*Card).CommanderForEffect()`**, which is `IsCommander` less a signature spell. At every other table it equals `IsCommander`, so nothing else changes. Every catalog row and effect helper that reads a commander now asks it: "your commander", "commanders you control", "a commander spell" and "noncommander". So do the engine's `…ForEffect` accessors: `OwnedCommandersForEffect`, `CommandersOfForEffect`, `YourCommandersForEffect`, `OwnCommandersInCommandZoneForEffect`, `GreatestCommanderManaValueForEffect` and `CommandersAllRevealedForEffect`. The commander colour identity that Command Tower, Arcane Signet and Commander's Plate read, the "spend only on your commander" mana restriction, "commanders you own" granted costs, "cast as your commander", the per-player commander limit and the Shedding Snake tax reset read it too.
- **"For each time you've cast your commander from the command zone"** is `Game.CommanderCastsForEffect`: the sum of `Player.CommanderCasts` less the signature spell's entries. It is used by Commander's Insignia, Hatut Zeraze, Jeska and every reader of the shared `SocB3CommanderCastsFromCommandZone` (Echo Storm, Font of Magic, The Swarmlord, Vanguard of the Restless and others).
- **Command Beacon** ("put your commander into your hand from the command zone") skips the signature spell. It had taken any card in the command zone.
- **Commander damage** is already off at an Oathbreaker table (§4). Where the engine credits damage to "your commander", it now picks only from the Oathbreaker.

Nothing new is stored, and the snapshot is unchanged. The engine computes the reading from the existing flags.

### 8. Partner Oathbreakers (rule 11, #8561)

- **Deck check** (`deck/oathbreaker.go`). Two Oathbreakers are accepted when `commanderPairViolation` accepts them as commanders: Partner, Partner with, and the other pairing keywords, in Oathbreaker's words. Each gets one signature spell, so a pair needs exactly two. Each spell must sit inside its own Oathbreaker's identity (`signature_spell_pairing` when no pairing fits), and every main-deck card inside the pair's combined identity (CR 903.5c's rule, by analogy).
- **Which spell is whose** is `game.PairSignatureSpells`, called by both the deck check and the engine: by colour identity, and when both pairings fit, in listed order (the first spell listed goes with the first Oathbreaker listed). The text import already keeps the command-zone rows in listed order, and seating keeps that order in the command zone.
- **Engine.** `Player.SignatureSpellOathbreakers` maps each spell's instance ID to its Oathbreaker's. It is written as the game begins (`pairSignatureSpellsLocked`, from `stampSignatureSpellsLocked`), only for a player with two Oathbreakers and two spells. The cast gate reads it: such a spell needs that one Oathbreaker on the battlefield, under its owner's control. Without an entry the gate keeps rule 7's "your Oathbreaker", which is the same rule for a player with one. A blink re-keys the map with the commander tallies (`rekeyCommanderTalliesLocked`, CR 400.7 and CR 903.3 by analogy).
- **Snapshot.** `seats[].signatureSpellOathbreakers` is additive within v9 (#522) and recorded in `snapshot_shape/v9.txt`. A file without it restores a player whose spells need any Oathbreaker of theirs, which is right for every file written before it: none held a partner pair, because the deck check refused one. An older binary drops the key the same way, so after a rollback a partner pair's spell would be castable with either Oathbreaker out. That is looser than rule 11, and only a rollback meets it.
- **No client change.** Each spell already shows its SIG badge and its own tax. The pairing is not on the wire yet; the castable flag already says which spell can be cast.
- **Curated decks** (`decks/oathbreaker_more.go`): *Kenrith Siblings*, Will Kenrith with Counterspell and Rowan Kenrith with Lightning Bolt (blue-red), plus three single-Oathbreaker decks so every colour has one: *Knight-Errant's Muster* (Elspeth, Knight-Errant with Swords to Plowshares), *Seeker's Foundry* (Tezzeret the Seeker with Counterspell) and *Majesty's Graveyard* (Liliana, Death's Majesty with Infernal Grasp). Every non-basic card is Full and legal in Oathbreaker against the dump.

### 9. The official rules oath6 matched (906.10, 906.3c, 906.13)

- **906.10, the Oathbreaker's return (rule 6).** `commanderZoneReplacement` is CR 903.9b's optional built-in, and at a Commander table it covers a hand and a library only (ADR 0115). At an Oathbreaker table it also covers a **graveyard and exile** for an Oathbreaker (`oathbreakerReturnReplacesLocked`: a commander card that is not a signature spell, at a table whose format row has `Oathbreaker`). So a destroyed, exiled, discarded, milled, countered or state-based-dead Oathbreaker is asked before it moves. If its owner says yes, it goes straight to the command zone and never reaches the graveyard or exile. "May apply more than once to the same event" is the built-in's existing behaviour for CR 903.9b.
  - **A "no" is final for that move.** `ReplacementEvent.oathbreakerDeclined` records it, and the resume clears the card's CR 903.9a mark, so the state-based action doesn't ask the same question again. A keyed CR 616 frame carries the flag (`replacementEventSnapshot.oathbreakerDeclined`, additive in v9, recorded in `snapshot_shape/v9.txt`). A file without the key restores a frame whose owner hasn't declined, which is right for every earlier file.
  - **A cost asks first too** ([#8655](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8655)). A spell's or an activated ability's cost that would sacrifice, discard or exile the Oathbreaker asks its owner before anything is paid, through the same pre-payment question a cost that returns a commander to hand uses (#1397, `cost_commander_choice.go`). The answer rides each move of the payment, so on a yes the Oathbreaker never reaches the graveyard or exile, and a no is final: CR 903.9a doesn't ask again. Tests: `game/oathbreaker_cost_return_test.go`.
  - **A mana ability asks first when a player activates it directly** ([#8675](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8675)). Ashnod's Altar, Phyrexian Altar or a Food Chain-style exile, activated with no resolution running and no prompt open, parks before anything is paid, the way a CR 602 cost does. The answer activates it again, so on a yes the Oathbreaker never reaches the graveyard or exile and no "dies" trigger sees it. The parked activation is a third announcement kind, written as `pendingChoices[].parked.mana` (additive in v9, `docs/snapshots.md`).
  - **A mana ability inside a payment or a resolution is the one fallback.** One activated to answer a prompt (a "pay {1}" paid with mana) or by an effect mid-resolution has no window to ask in (CR 605.3a), and its mana is wanted now. The auto-tapper's own sources don't pass through the player's activation either. An Oathbreaker paid to one of those lands first, and CR 903.9a's state-based action offers the command zone afterwards, as at a Commander table. No curated deck can pay a mana ability with its own Oathbreaker.
  - **What a player sees:** the existing "Send commander to command zone instead?" prompt, now asked before the move. The bot already answers it (it always takes the command zone), so it needed no change. Commander tables are untouched.
- **906.3c, the legend rule (rule 12).** Nothing in the engine exempts an Oathbreaker. The CR 704.5j check reads every legendary permanent, and a test pins that it reads the Oathbreaker.
- **906.13, outside the game (rule 13).** `outsidePoolOpenLocked` is the one gate every reach outside the game asks: a wish, learn, a companion's {3}, a sideboard pick and a card named from the collection. It is now closed for every player at an Oathbreaker table. The deck check's sideboard message says a sideboard is never used in Oathbreaker.

## Calls made here

- **"Your commander" in card text is the Oathbreaker alone** (§7). This was an open owner question in the first build, which counted both. The owner settled it on 2026-12-26 with rule 906.14.
- **One Oathbreaker per deck, or a partner pair** (§8, #8561). The first build took one; oath5 added pairs. When both pairings of a pair's spells fit by identity, the listed order decides.
- **Seats.** Up to four, as in Commander. The format is often played with more, but ADR 0148's caps decide that, not this ADR.

## Consequences

- An Oathbreaker table can be made in the create form. A pasted list is checked against the format, and the engine enforces rules 5 to 13 without a sandbox action.
- The sandbox fallback is intact: a player can still move any card by hand. A hand move of a signature spell into a graveyard goes home, as the format says it should.
- When the format's banned list changes, C2 follows it with the next Scryfall dump.

## Verification

- `game/oathbreaker_test.go`, one test per engine rule:
  - the format row;
  - 20 life and the stamp;
  - no stamp at a Commander table;
  - the cast refused without the Oathbreaker and allowed with it;
  - an opponent's Oathbreaker doesn't count;
  - a resolved signature spell goes home, with its own tax;
  - a countered or exiled one goes home with no CR 903.9a prompt;
  - the Oathbreaker itself is still offered the command zone, before the move (906.10);
  - no commander-damage loss;
  - a snapshot round trip.
- `game/oathbreaker_cost_return_test.go` (§9, #8655 and #8675): a sacrifice, discard or exile cost, and a mana ability's sacrifice or exile activated directly, ask before anything is paid, yes and no; a mana ability inside a resolution falls back to CR 903.9a; a Commander table's mana sacrifice is unchanged; a parked mana activation survives a restore. `cards/effects/tests/a/ashnods_altar_oathbreaker_8675_test.go` does the same with the catalog's Ashnod's Altar.
- `game/oathbreaker_official_rules_test.go` (§9):
  - an Oathbreaker that would be exiled or destroyed is asked before it moves, and both answers land it where they say;
  - a state-based death, a discard and a mill are asked before the move too ("from anywhere");
  - a move that lands it unasked still gets CR 903.9a's offer;
  - a Commander table still exiles first and asks afterwards;
  - the legend rule applies to the Oathbreaker;
  - the outside-the-game pool is closed at an Oathbreaker table and open at a Commander table.
- `game/oathbreaker_partner_test.go` (§8): the pairing by identity and by order, the pairing stamped at the start, each spell cast only with its own Oathbreaker, a blinked Oathbreaker keeping its spell, and the snapshot round trip with and without the key. `deck/oathbreaker_partner_test.go`: a pair validates, its library is 56 cards, non-partners are refused, one spell each, each spell inside its own Oathbreaker's identity, the deck inside the combined identity, and the seating order.
- `decks/oathbreaker_test.go` and `realdump_oathbreaker_manual_test.go`: the curated decks by the numbers, Full, parsed, and legal against the dump.
- The deck-check tests are oath2's (`deck/oathbreaker_test.go`).
- `game/oathbreaker_your_commander_test.go` (§7):
  - `CommanderForEffect` is the Oathbreaker and not the spell, and the spell keeps `IsCommander`;
  - the cast count counts only the Oathbreaker, while the spell's own tax still climbs to {4};
  - every "your commander" accessor, identity included, skips the spell;
  - the mana restriction and the granted cost skip it;
  - there is no commander-damage loss;
  - a mid-game snapshot restore keeps the flag, both taxes, the reading and the cast gate.
- `cards/effects/tests/o/oathbreaker_your_commander_8522_test.go`: Commander's Insignia, Command Beacon and Commander's Plate read the Oathbreaker alone. All three fail on the first build.
