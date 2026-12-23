# A fetch before the casts, and The Great Henge's yield (#6903, S75)

Round 11's judged study (#3615) found two windows where a bigger cast was
one step away. In `judged-62464427-713-s2` (wubrg-dragons, seed 24107,
round 5) the bot cast Jegantha with five mana and Flooded Strand
uncracked; the Strand's land is the sixth mana for Tiamat under The
Ur-Dragon's discount. The turn plan counts the mana untapped sources make
now and the casts on offer now, and a fetch makes no mana itself.
`Config.FetchBeforeCasts` (`fetch_first.go`) cracks a fetch whose land
enters untapped before a cast in the bot's own main phase, so the next
window has the land's mana and the engine offers what it unlocks. The
window now passes. In `judged-9172e694-1436-s0` (gruul-counters, seed
24201, round 8) the Henge's discount was already in its move's cost
(`{3}{G}{G}` under a 4-power Hydra); the miss was its price, 0.80, since
its trigger declared no yield. It now declares #6595's `creature_enters`
row (a +1/+1 counter and a card). With that row on the wire the same
board plans The Great Henge, then Grumgully (+10.77, against
Grumgully → Ouroboroid at +6.12); the frozen position predates the
declaration, so it stays a known miss with that note.

**The Henge re-capture (lands5).** The frozen views of the 22 suite
positions that hold The Great Henge now carry its row's
`{"fires": "creature_enters", "draws": 1, "entering_counters": 1}`, as a
live view of the same board sends since #6939 (additive, as the
`help-opp` re-capture was). `judged-9172e694-1436-s0` now plans The Great
Henge, then Grumgully (+10.77), and its known-miss line is gone. No other
position changes its answer: the suite goes from 891 to 892 of 1032, the
pin stays at 454. No policy changed, so the games are the same.

A first version cracked any such fetch before any cast. Head to head
against `heuristic-castbeforefetch` on the curated tables (seeds
1000–1023, 144 games, develop `49a28e9e7`) it won 69 of 144, 47.9%
(39.9–56.0), Elo −14, with 2 deal pairs won both ways against 5 for
casting first, most on table A, whose simic-ramp casts Lotus Cobra and
Tatyova: cracking first spent the landfall the payoff would have taken.
The rule now keeps the cast first when a landfall payoff is on offer, and
when every nonland card in hand and in the command zone is already on
offer (the land's mana unlocks nothing). `judged-10dea004-1326-s0`'s
note already allowed cracking Prismatic Vista before recasting Syr
Konrad; its accept list now says so too.

Measured on develop `11a61a107` plus the change, 2026-12-18 UTC,
lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --baseline heuristic-castbeforefetch` | 1000–1023 | 144 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52) | 4 current, 5 baseline, 63 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137 (+33 to +241) | 9 current, 0 pinned, 15 split |

The head to head is noise. The rule is kept for the decision it fixes,
with no regression in the games or the suite: 814 of 1005 (develop 813),
the pin 443.
