# Opening audit: mulligans, the bottom and turns 1–3 (#3615, S75)

`feat/bot-r11-ramp1-1` (develop plus the owner's ramp-first rule), 224
four-seat games, all four seats `heuristic`: 56 mixed tables of four
decks drawn from the curated, wide and precon pools, four rotated games
each, seeds 123000–123223, `--lockstep --block-grace 0`, turn budget 60,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, 2026-12-21 UTC. Every game had a winner and none
stalled.

**Judged blind.** Three judges saw each position without the bot's
move; each disagreement was then reviewed a second time with it.

| area | windows | agree | judge calls the bot's move a clear mistake |
|---|---:|---:|---:|
| keep or mulligan (all 44 non-trivial mulligans, 150 hard keeps, 25 random keeps) | 219 | 178 (81%) | 9 |
| the London bottom | 54 | 36 (21 the judge's pick, 15 one it accepts) | 6 |
| own turns 1–3, the whole main phase (120 decision-rich turns) | 120 | 56 same plan | see below |

The nine clear mulligan disagreements are all two-land sevens kept
because one cheap card is castable (Soul Snare, Amulet of Vigor, Nested
Shambler): the free-mulligan family of #6702, whose ship rule measured as
noise twice, so it is not retried. In the bottom pick the bot put its
ramp under the deck: five of its six clear mistakes are a Simic Signet
(twice), Commander's Sphere, Mind Stone and Three Visits. Of the turns,
the second review cleared most differences (the judge miscounted
Admiral Brass and Disa at four mana; Aminatou and Hakbal were not legal
casts); one land choice stands (seed 123099: Prairie Stream tapped over
an untapped Breeding Pool that casts Kynaios and Tiro on curve), and the
rest are ramp-first windows the owner's rule already covers.

**Win rate by the hand kept** (896 seat-games; "expected" sums each
deck's leave-one-out win rate, so a deck's strength is taken out):

| kept | seat-games | wins | expected | win % (95% CI) |
|---|---:|---:|---:|---|
| 2 lands that make mana, no ramp | 161 | 33 | 39.9 | 20.5 (15.0–27.4) |
| 2 lands, ramp | 141 | 38 | 35.8 | 27.0 (20.3–34.8) |
| 3 lands | 334 | 83 | 86.0 | 24.9 (20.5–29.8) |
| 4 lands | 194 | 53 | 45.3 | 27.3 (21.5–34.0) |
| 5 lands | 63 | 17 | 16.4 | 27.0 (17.6–39.0) |
| no castable spell of mana value 2 or less | 141 | 27 | 31.7 | 19.1 (13.5–26.4) |
| every spell's colours made by the kept lands | 504 | 143 | 136.9 | 28.4 (24.6–32.5) |
| some spell's colours not made | 390 | 81 | 86.6 | 20.8 (17.0–25.1) |
| no mulligan | 652 | 176 | 165.0 | 27.0 (23.7–30.5) |
| one mulligan (the free one) | 190 | 35 | 45.9 | 18.4 (13.6–24.5) |
| two or more | 54 | 13 | 13.1 | 24.1 (14.6–36.9) |

Once the deck is taken out the colour split mostly goes (81 wins against
86.6 expected): three-colour precons strand more spells and lose more.
Two lands with no ramp and the free mulligan both run about seven and
eleven wins under expectation, inside the noise of one run.

## The bottom by the hand it keeps

`Config.OpeningBottom` ([bot.md](../bot/3615-which-cards-a-keep-puts-on-the-bottom.md)).
Replayed on the 40 bottom windows logged in full: the bot's pick is the
judge's or one the judge accepts in 31 (27 off) and a clear mistake in 1
(5 off). Five of them are strength-suite positions (`london-bottom`):
the suite is 933 of 1045 (judged 578 of 690), 928 off, and no other
position changes. Seed 31's arena pin is re-pinned by hand: the same
moves, a new logged reason.

| run | seeds | games | current / other | share (95% CI) | Elo | deal pairs won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| on against `heuristic-oldbottoms`, curated | 123000–123035 | 216 | 108 / 108 | 50.0% (43.4–56.6) | +0 (−46 to +46) | 0 / 0 / 108 |
| on against the pin, curated | 123000–123023 | 144 | 85 / 59 | 59.0% (50.9–66.7) | +63 (+6 to +121) | 20 / 7 / 45 |
| off against the pin, same deals | 123000–123023 | 144 | 85 / 59 | 59.0% (50.9–66.7) | +63 (+6 to +121) | 20 / 7 / 45 |

The curated decks rarely take a second mulligan, so the two policies
played the same games; the change is kept for the clear mistake it
removes, with no regression.
