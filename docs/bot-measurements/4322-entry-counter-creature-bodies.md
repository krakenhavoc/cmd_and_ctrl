# Entry-counter creature bodies (#4322, S75)

The heuristic prices a creature's prospective body using reliable fixed
and X own-entry counters projected as `purpose.entry_counters`. Shared
constructors supply the metadata; neither the view nor the policy executes
a replacement callback or parses names, oracle text or row labels. Casts
use the announced X. Fixed counts also inform off-board card/fuel value;
actual battlefield evaluation never adds entry counters again.

`PriceEntryCounters` is on by default and off in the frozen baseline.
`heuristic-noentrycounters` disables this price alone for future arena
comparisons. Only +1/+1 and -1/-1 counters adjust P/T; other counter kinds,
conditional or board/payment-dependent counts and external replacements
(including counter doublers) remain unpredicted. Krasis's separate half-X
cast payout is unchanged. Metadata remains hidden with a hidden card.

Focused tests compare Hydra with a vanilla 4/4 trampler, require Mikaeus
and Krasis prices to rise with X, and preserve the zero-X and disabled
prices. The real-engine regression gives the bot five Forests and Hydra
and Burnished Hart in hand: it chooses Hart with the price off, Hydra with
it on, and the Hydra enters with four counters and survives. Projection
tests ensure catalog callbacks are never executed while viewing a card.

The 2026-10-29 UTC comparison used develop `12ad35d5c` before and after
#4322, all four seats using the same policy, seeds 2000–2095, rotation and
lockstep. Each run played 96 pool2 games with the decks below. All 192
ended with a winner, without stalls or dropped decision records. The
labelled position suite retained its agreement.

| Card | Before games cast / offered | Fixed games cast / offered | Before offer windows | Fixed offer windows |
|---|---:|---:|---:|---:|
| Kalonian Hydra | 5/15 | 11/15 | 77 | 41 |
| Mikaeus, the Lunarch | 11/17 | 17/17 | 170 | 38 |
| Hydroid Krasis | 7/10 | 7/10 | 27 | 24 |

An offered game has at least one legal cast in a recorded window. Window
counts are repeated observations within games, not independent trials.
Kalonian Hydra is absent from the fixed run's `never` list; it was already
absent on this newer baseline, unlike the original report's older sample.
The controlled choice test establishes the scoring regression directly.

| Deck | Before wins / 96 (Wilson 95%) | Fixed wins / 96 (Wilson 95%) |
|---|---|---|
| boros-voltron | 42, 43.8% (34.3–53.7%) | 43, 44.8% (35.2–54.7%) |
| mono-white-weenie | 34, 35.4% (26.6–45.4%) | 34, 35.4% (26.6–45.4%) |
| mono-green-stompy | 12, 12.5% (7.3–20.6%) | 11, 11.5% (6.5–19.4%) |
| wubrg-dragons | 8, 8.3% (4.3–15.6%) | 8, 8.3% (4.3–15.6%) |

The four-seat null rate is 25%. Stompy lost one win and dragons held;
these intervals do not establish a strength gain or prove noninferiority.
The evidence supports the card-pricing behavior change. Reports, fixed
binaries and the streaming scanner remain local under `data/arena-4322/`
(gitignored). Full decision logs stay private.
