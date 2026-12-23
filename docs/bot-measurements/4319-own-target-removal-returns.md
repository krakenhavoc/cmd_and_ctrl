# Own-target removal returns (#4319, S75)

A removal target's declared `returns` now prices an own permanent as a
loss plus the return, rather than a helpful pick. Such an own-target cast
also loses its generic mana-value proxy and still pays for the card spent.
An own commander pays its tax-and-tempo loss, capped at its board value.
Opposing-target prices are unchanged, and `NetRemoval=false` restores the
old behavior. Own-target pricing requires `PriceTargetPurposes`.

Token bodies receive credit when replacing an ordinary creature. They
receive no credit against a land, mana rock, planeswalker or commander:
the existing body weights alone would otherwise still prefer turning
Sol Ring into a 3/3. This conservative rule preserves those resources;
it does not model rescuing a doomed permanent or future death triggers.
A profitable ordinary creature conversion remains allowed, including a
1/1 mana creature. Position tests cover these choices and prefer removing
an opposing 6/6. An ungated whole-engine regression uses the real Generous
Gift, Sol Ring, enumerator and view, and reproduces the own-goal with
`NetRemoval` off.

The 2026-10-29 UTC evaluation used develop `fd4b401d3` plus #4319,
all four seats using the fixed heuristic, rotation and lockstep. Each pool
played 48 games: std seeds 1000–1047 and pool2 seeds 2000–2047, with the
decks listed below. All 96 ended with a winner, without stalls or dropped
decision records. The full bot package tests, labelled suite, real-engine
regression and `go vet` passed.

| Pool | Generous Gift casts | Beast Within casts | Own-target casts | Own targets |
|---|---:|---:|---:|---|
| std | 6 | 8 | 3 | 1/1 Human, Saproling and Soldier tokens |
| pool2 | 20 | 8 | 1 | 1/1 Human token |

No applied cast of either spell hit an own land, rock, planeswalker,
commander or larger creature. The four remaining own-target casts are
profitable token-body conversions, consistent with allowing the issue's
Elvish Mystic example. The issue's literal zero-own-target count was not
reached: four profitable conversions remain by design.

| Pool | Deck | Wins / 48 (Wilson 95%) |
|---|---|---|
| std | esper-control | 13, 27.1% (16.6–41.0%) |
| std | mono-black-aristocrats | 10, 20.8% (11.7–34.3%) |
| std | mono-red-aggro | 16, 33.3% (21.7–47.5%) |
| std | simic-ramp | 9, 18.8% (10.2–31.9%) |
| pool2 | boros-voltron | 22, 45.8% (32.6–59.7%) |
| pool2 | mono-green-stompy | 5, 10.4% (4.5–22.2%) |
| pool2 | mono-white-weenie | 18, 37.5% (25.2–51.6%) |
| pool2 | wubrg-dragons | 3, 6.2% (2.1–16.8%) |

The four-seat null rate is 25%. This is a behavior validation with wide
intervals and no paired back-out comparison; it does not establish a
strength gain. Reports and the streaming scanner are local under
`data/arena-4319/`; final runs are in `final/`. Full decision logs stay
private. Earlier provisional runs are excluded from these counts.
