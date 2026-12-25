# ADR 0246 — Playing around open counter mana

**Status:** Accepted · 2026-12-24 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (#7978).
**Numbering:** checked on 2026-12-24 after fetching every remote branch (862 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0245 (`claude/elegant-galileo-v5ekgu`), so this is **0246**.
**Builds on:** ADR 0033 §3 (a policy reads the view) and its rule that a policy keeps nothing between games, ADR 0136 (the turn plan) and ADR 0126 §5 (the end step before the bot's turn).

## Context

In the bot74 counterspell audit (32 four-seat all-heuristic games, develop `9a10afcfa`, seeds 7400100–107, 7400200–207, 7400300–307 and 7400400–407) a commander cast was countered 19 times in 10 games. In seed 7400407 Lord Windgrace was cast three times into a blue seat that had every land untapped and five or six cards in hand: Force of Negation, then Unwind, then Counterspell, each recast paying more tax. Dragonlord Ojutai went the same way in five games.

The bot can't see hands, but it does see three things about each opponent: its untapped sources of blue mana, its hand size, and the counters it has cast this game (the public log's `counter` entries). Nothing in the policy read them when it chose what to cast and when.

The owner decided on 2026-12-24 that the heuristic should play around open counter mana: add a per-opponent "may hold a counter" estimate from those signals, and use it in cast order and timing.

## Decisions

1. **A per-opponent estimate, from public information only.** `counterChance` (`aiseat/heuristic/counter_wary.go`) is the chance one opponent holds a counter it can cast now:
   - **zero** for a seat with no card in hand or no untapped mana source; for a seat that may be blue, with no untapped source of blue; and for a seat whose commanders are all visible and none of them is blue, unless it has countered a spell this game (Mana Tithe). The wire carries no colour identity, so the commanders' colours stand in for the deck's;
   - otherwise `1 − (1 − q)^hand`, where `q` is the chance one unseen card is a counter: `counterCardShare` (0.03 before any is seen: a blue precon holds two to eight in 99 cards, and some none), plus `counterSeenShare` (0.06) for each counter the seat has cast this game, up to three. The counters a seat has shown are the strongest signal, so one blue seat with no counter seen stays under the bar;
   - halved (`counterOneManaShare`) with one mana open: Spell Pierce and Swan Song cost one, but Counterspell, Arcane Denial and Mana Drain cost two.

   The table's risk is the chance at least one opponent counters, `1 − Π(1 − chance)`.
2. **Counters seen are kept for one game.** The log holds only the last `PublicLogMax` entries, so the policy counts each new `counter` entry once (by `seq`) into a memo keyed by game and seat, as `libMarks` and `enterSeen` are. The counter's caster is the owner of the countering card where it now is (a graveyard, or the stack), and the entry's seat otherwise. The memo is dropped on a new game and on `Reset`, so ADR 0033's rule that a policy learns nothing across games stands: this is memory of the game in front of it, all of it public.
3. **It bears on key spells in the bot's own main phase.** With the stack empty, a decision to cast a key spell is rewritten when the risk is at least `counterWaryRisk` (0.40). A key spell is the commander from the command zone, or a spell from hand of four mana or more priced at 4.0 or more.
   - **Bait first.** If another cast clears the pass bar, isn't itself a key spell of the same cost or more, and costs less, it is cast first. That holds when the key spell can still be paid after it, or when the key spell would wait anyway. A counter spent on the bait is a counter the key spell doesn't meet. The estimate is read again in the next window, with the blue seat's mana as it is then.
   - **Otherwise weigh the wait.** Casting now is worth `(1 − r)·v − r·t`, where `v` is the cast's price and `t` is the extra tax a countered commander adds (`2 × SpellPerMana`, CR 903.8; zero for a card from hand). Casting a turn later is worth `counterWaitShare·v·(1 − r·counterWaitRiskShare)`: a turn's tempo (0.75), with half the risk expected to remain, since a blue seat often taps out on its own turn. If the later cast is worth more, the key spell waits. It gives way to the best other cast if there is one; if not, the bot passes.
4. **The wait has limits, so the bot doesn't turn passive.** One key spell waits at most `counterMaxWaits` (two) turns a game. Nothing waits with the bot at 10 life or less. When no seat can plausibly counter (no blue open, no cards, none seen) the risk is zero and the decision is the one the policy made before. The rewrite never touches instant-speed windows: a flash key spell already waits for the end step before the bot's turn (`flash_hold.go`).
5. **A switch and nothing on the wire.** `Config.WaryOfOpenCounters` is on in `DefaultConfig` and off in `BaselineConfig`, and the arena seats it off as `heuristic-without:WaryOfOpenCounters`. The estimate reads fields the view already carries (`hand.count`, battlefield `tapped` and `mana_abilities`, command-zone `is_commander` and `colors`, the log's `counter` entries). No protocol field, snapshot field or catalog row changes, and `SnapshotSchemaVersion` does not move.

## Consequences

- The constants were tuned once against the strength suite: at the first estimates (0.06 a card, 0.04 a counter seen, a 0.25 bar) the bot baited or held its commander in four judged positions where the blind judges wanted it cast on curve (`judged-10dea004-1326-s0`, `judged-29aa56f7-757-s1`, `judged-f3bcd77c-332-s1`, `judged-fe5a3743-629-s1`), and one of them counted a seat with no blue open because it had countered earlier. They are still first estimates, measured in the arena as #3615's section A asks, and open to tuning on later evidence. A deck built around counters raises its own chance as its counters are seen.
- A pitch counter (Force of Will, Force of Negation, Fierce Guardianship) can be cast with no mana open, and the estimate misses it on purpose: counting a seat with no mana would make the bot wait on every blue seat all game, the passivity decision 4 rules out.
- The bait reads the pass bar, not whether an opponent would counter the bait. A cheap spell nobody would counter still goes first, which costs nothing when the key spell remains payable.
- Seats are told apart only by what they show. A seat with blue sources from a Treasure or a five-colour land but no blue commander is not counted unless it counters something.

## Amendment: a bait passes the wait test (#8142, 2026-12-25)

Decision 3's bait skipped another key spell only when it cost as much as the key spell or more, so a cheaper key spell was cast as bait without the wait test it would meet as the decision. In the bot107 audit (main `d9dddd940`, 39 four-seat games on blue and white tables), 6 of 78 bait casts were the commander from the command zone. In seed 10702003, turn 6, Satya, Aetherflux Genius went first before Blaster Hulk at 79% risk. Flare of Denial countered it, so the next cast cost two more.

`Config.BaitPassesWaitTest` (`counter_wary_bait.go`) puts a bait candidate that is a key spell through the same test: the cast now, `(1 − r)·v` less `r` times a commander's extra tax, against `counterWaitShare·v·(1 − r·counterWaitRiskShare)` a turn later. If the later cast is worth more, the candidate is skipped, unless it has already waited `counterMaxWaits` turns. The test lives in `counterWaitTest`, which decision 3's own wait now calls too. Off, the arena's `heuristic-without:BaitPassesWaitTest`, any cheaper cast that clears the pass bar is bait, as before.
