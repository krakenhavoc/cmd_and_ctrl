# A bite priced by the biter's damage (#6700, S75)

Round 9's judged window `judged-a8d07aa9-807-s2`: Bite Down cast with
Elvish Mystic at Aurelia, the Law Above, who has protection from
creatures through Spirit Mantle, so the damage is prevented and the card
is wasted. Bite Down declared only `remove`, so both picks were priced as
removal: the biter as an own creature lost (#6566), which also made a
1-power biter look better than Goreclaw, and the recipient as removed
whatever bit it. Bite Down and the other `effects.BitingSpell` cards now
declare their biter (`bites`, ADR 0126's amendment of 2026-12-18 for
#6700), and with `PriceBites` the other pick is priced as the biter's
damage from the biter: removal if it kills, a chip if not, nothing
through protection (bot.md
[Declared answers](../bot.md#declared-answers-adr-0142)). The judged
position's view is frozen without the declaration, so it stays a known
miss; `bite-a8d07aa9-807-s2` (area `targeting`) is the same board with
today's view of Bite Down. Today's heuristic passes it; with the switch
off it bites Aurelia (+2.75), and the pin misses it. `bites_test.go` pins
the rule: protection is worth nothing, the bigger biter kills, and an
undeclared bite or the switch off keeps the old pick.

Measured on develop `11a61a107` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, `boteval strength` (lockstep, rotation, every deal in both
seatings), Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-nobites`, curated tables B and C (mono-green-stompy runs Bite Down, gruul-counters a bite) | 1000–1023 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 (−62 to +76) | 1 / 0, 47 split |
| against the pin, curated tables | 1000–1023 | 144 | 96 / 48, 66.7% (58.6–73.8), Elo +120 (+61 to +180) | 30 / 6, 36 split |
| strength suite | | 1006 positions | 814, the pin 443; no new misses | |

Table A runs no bite, so both policies play it alike and it was left out
of the head to head. The head to head is noise; the change is kept
because it removes a clearly wrong decision with no regression.
