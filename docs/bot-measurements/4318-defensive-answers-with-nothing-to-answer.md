# Defensive answers with nothing to answer (#4318, S75)

`heuristic-noidleanswers` is today's heuristic with `PriceAnswerOnlyRows`
off. It restores only the previous prices of answer-only defensive rows,
while retaining response saves and value-activation pricing. Compare it
with `heuristic` on the same seeds and rotated chairs; the pool2 decks
include Selfless Spirit and Ranger-Captain of Eos. Count their activations
with an empty stack from decision logs, and check the Cards table for
responses still taken. The whole-engine tests keep both creatures through
an idle postcombat main phase and sacrifice Selfless Spirit to save two
creatures from a real Wrath of God.

The 2026-10-26 comparison used develop `587c02cdf` plus #4318, the
four pool2 decks, seeds 2000–2047, rotation and lockstep. All four seats
used either `heuristic` or `heuristic-noidleanswers` (48 games each).
All 96 games ended with a winner and none stalled. Empty-stack
sacrifices fell from **14 to 0**: Selfless Spirit 8 → 0 and Ranger-Captain
6 → 0. Thirteen old sacrifices were in postcombat main and one was in
another empty-stack window. Activations with a nonempty stack fell from
4 to 0; those counts alone do not say whether an answer was useful.
The separate whole-engine Wrath regression confirms a useful response
still works. The labelled suite retained 42/42 agreement with no errors
or timeouts.

The Cards table's activation-use games, among games where offered:

| Deck / card | Back-out | Fixed |
|---|---:|---:|
| boros-voltron / Selfless Spirit | 6 / 7 | 0 / 7 |
| mono-white-weenie / Selfless Spirit | 5 / 6 | 0 / 6 |
| mono-white-weenie / Ranger-Captain of Eos | 7 / 9 | 0 / 9 |

| Deck | Back-out wins / 48 (Wilson 95%) | Fixed wins / 48 (Wilson 95%) |
|---|---|---|
| boros-voltron | 9, 18.8% (10.2–31.9%) | 10, 20.8% (11.7–34.3%) |
| mono-white-weenie | 27, 56.2% (42.3–69.3%) | 26, 54.2% (40.3–67.4%) |
| mono-green-stompy | 7, 14.6% (7.2–27.2%) | 6, 12.5% (5.9–24.7%) |
| wubrg-dragons | 5, 10.4% (4.5–22.2%) | 6, 12.5% (5.9–24.7%) |

The four-seat null is 25%. These wide intervals do not establish a
strength gain. Reports, the streaming counter and compressed decision
logs are local under `data/arena-4318/` (gitignored).
