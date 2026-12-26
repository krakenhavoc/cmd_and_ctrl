# ADR 0249 — Oathbreaker as a format

**Status:** Proposed · 2026-12-26 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (owner-requested addition, epic [#8520](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8520))
**Still Proposed because:** rules 1–9 below are paraphrased from search extracts and marked *(verify)*. On 2026-12-26 at 21:45Z lane oath4 tried again: oathbreakermtg.org and magic.wizards.com are still refused by the cloud's network policy. The owner question on "your commander" is settled (§7), so reading the rules page is the only thing left before Accepted.
**Issue:** [#8522](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8522)
**Owner decisions:** Ian, 2026-12-26 12:45 ET, recorded on #8520: build Oathbreaker as well as Two-Headed Giant, Emperor and Star. Ian, 2026-12-26 14:40 ET, recorded on #8522: "your commander" in card text means the Oathbreaker only (§7).
**Numbering:** checked on 2026-12-26 at 17:55Z over `docs/decisions/` on all 874 remote heads. 0247 was the highest anywhere. Lane var2hg1 took **0248** for Two-Headed Giant (#8521), so this is **0249**. The comments on #8521 and #8522 record both choices.
**Lanes:** oath2 built the format row, the deck check and import, the card flag and its snapshot and view fields, and the client (`feat/oath2-*`). oath1 built this ADR, the engine rules and the bot (`feat/oath1-*`). oath3 checked the CR numbers and added the e2e spec and the bot's timing (`feat/oath3-*`). oath4 made "your commander" the Oathbreaker alone (`feat/oath4-*`). #8522 records the split.
**Builds on:** [ADR 0222](0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) (a format is a row: starting life, seats, deck rules), [ADR 0115](0115-commanders-die.md) (the CR 903.9a return as a state-based action), [ADR 0072](0072-protection.md) §4 (a Preemptive built-in replacement), [ADR 0041](0041-game-persistence.md) (additive snapshots, the closure ratchet) and [ADR 0148](0148-capacity-limits-for-a-public-launch.md) (capacity).

---

## Context

Oathbreaker is a multiplayer format that sits on top of Commander's machinery. Each player has two command-zone cards: a planeswalker (their *Oathbreaker*) and an instant or sorcery (their *signature spell*). Decks are 60 cards and players start at 20 life.

**Oathbreaker is not in the Comprehensive Rules.** Its rules and banned list belong to the format, at [oathbreakermtg.org/rules](https://oathbreakermtg.org/rules/) and [oathbreakermtg.org/banned-list](https://oathbreakermtg.org/banned-list/). Wizards' format page, [magic.wizards.com/formats/oathbreaker](https://magic.wizards.com/en/formats/oathbreaker), points to the same banned list.

### How the sources were read, and what is unverified

The cloud session that wrote this ADR could reach none of oathbreakermtg.org, magic.wizards.com or media.wizards.com (the network policy refused all three). Two things follow.

- **The Oathbreaker rules** below were taken on **2026-12-26** from search-engine extracts of oathbreakermtg.org/rules, its FAQ and the Wizards format page. They were not read from the page itself. Each rule is paraphrased, never quoted, and is marked **(verify)** until someone reads the page and confirms or corrects it here. The ADR stays *Proposed* until that is done.
- **The banned list** is read from data, not from the page. Scryfall's `legalities.oathbreaker` follows the format's list, and the deck check reads that key the way every format's card pool is read (ADR 0222 §2). In the dump on branch `work/s82-cards` (commit `383662320e`, 2026-12-08), 210 card names are `banned` in Oathbreaker. Most are the acorn and Un cards Commander also bars. The Oathbreaker-specific names include Sol Ring, Mana Vault, Dark Ritual, High Tide, Ad Nauseam, Doomsday, Natural Order, Tooth and Nail, Primal Surge, Lion's Eye Diamond, Expropriate, Biorhythm, Painter's Servant and Saheeli, the Gifted. A ban that changes reaches C2 with the next dump, and a curated deck that rots fails at Load (`realdump_oathbreaker_manual_test.go`), as the Standard decks do.
- **CR numbers.** Lane oath1 could not download the pinned text, so it cited only CR numbers the tree already quotes for the same rule. On **2026-12-26** lane oath3 checked every CR number in this ADR and in the Oathbreaker code against the pinned text, `MagicCompRules 20260925.txt`. The copy used is `cr.txt` on branch `work/s82-cards`, effective September 25, 2026. Results:
  - **They match:** 903.3 (the designation is an attribute of the card, kept across zone changes), 903.4 (colour identity), 903.5b (singleton, basic lands aside), 903.8 (cast from the command zone, {2} more per earlier cast), 903.9a (the state-based return from a graveyard or exile), 903.9b (the hand and library replacement), 903.10a (21 combat damage from one commander) and 616.1 (the order in which replacements are applied).
  - **One fix:** the rule that every card must sit inside the commander's identity is **CR 903.5c**, not 903.4. 903.4 only defines colour identity. The deck check's comments now cite 903.5c for that rule.
  - **Why "by analogy":** CR 903.3 lets only a creature, a Vehicle or a Spacecraft be a commander, so a planeswalker Oathbreaker is a commander by the format's rule alone. Oathbreaker uses these rules **by analogy**: they govern Commander, and the format borrows them.
  - **For the owner question below:** CR 903.3d (controlling or casting "a commander") and 903.3e (the characteristics of "your commander") are the rules a "your commander" card reads.

### The format's rules, as read

1. A deck is **exactly 60 cards**, the Oathbreaker and the signature spell among them. It is **singleton** except for basic lands. (verify)
2. Each player starts at **20 life**. (verify)
3. The **Oathbreaker** is a planeswalker card. The **signature spell** is an instant or sorcery card within the Oathbreaker's colour identity. Every card in the deck is within the Oathbreaker's colour identity. (verify)
4. Both start face up in the command zone. (verify)
5. Each is cast from the command zone and pays a **separate tax**: {2} more for each earlier cast of *that* card from the command zone. Casting the Oathbreaker doesn't make the signature spell cost more, and the other way round. (verify)
6. The **Oathbreaker** returns like a commander: when it would leave the battlefield, its owner *may* put it into the command zone. (verify)
7. The **signature spell** can be cast only while its owner's Oathbreaker is on the battlefield under their control. (verify)
8. If the signature spell would go anywhere other than the stack or the command zone, it **goes to the command zone instead**. This is not a choice, and it takes precedence over other replacements; buyback is the example given. (verify)
9. There is **no commander damage**. (verify)
10. **"Your commander" means the Oathbreaker.** Rule 906.14: "If another rule or effect refers to your commander, it instead refers to your Oathbreaker." This one is quoted, not paraphrased: the owner read it at oathbreakermtg.org/rules on 2026-12-26 and posted it on #8522.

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
- **The Oathbreaker's return (rule 6)** is CR 903.9a and 903.9b by analogy: the optional state-based return from a graveyard or exile (ADR 0115) and the optional hand and library replacement. Nothing new.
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

## Calls made here

- **"Your commander" in card text is the Oathbreaker alone** (§7). This was an open owner question in the first build, which counted both. The owner settled it on 2026-12-26 with rule 906.14.
- **One Oathbreaker per deck.** Partner planeswalkers are left out for now. That is the strict direction, and a follow-up can add pairs.
- **Seats.** Up to four, as in Commander. The format is often played with more, but ADR 0148's caps decide that, not this ADR.

## Consequences

- An Oathbreaker table can be made in the create form. A pasted list is checked against the format, and the engine enforces rules 5 to 9 without a sandbox action.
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
  - the Oathbreaker itself is still offered the command zone;
  - no commander-damage loss;
  - a snapshot round trip.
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
