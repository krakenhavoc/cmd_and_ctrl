# An opponent's search and a cast engine before its fuel (#6696, S75)

#6696's last two judged misses from round 9. Two switches, both described
in [bot.md](../bot.md), both on in `DefaultConfig` and off in
`BaselineConfig`:

- `Config.FlashBeforeSearch` (`flash_before_search.go`):
  `judged-2474832b-1063-s2`. The bot held Archivist of Oghma ("Whenever an
  opponent searches their library, you gain 1 life and draw a card") with
  an opponent's Harrow on the stack. It is now cast in response.
- `Config.PriceCastEngines` (`cast_engines.go`):
  `judged-8aa5d3bb-658-s2`. The bot cast Mulldrifter with Vedalken Archmage
  and Jhoira's Familiar castable the same turn. It now casts the Archmage,
  then the Familiar, which draws a card and makes a Thopter with the Sai on
  its battlefield.

What the cards now declare: `searches_library` on the instants and
sorceries whose own instruction is "Search your library", `fires:
"opponent_search"` on Archivist of Oghma and Wan Shi Tong, Librarian, and
a `you_cast` row on the permanents whose whole trigger is "Whenever you
cast a <kind> spell, draw a card" or "…, create a P/T creature token"
([ADR 0241](../decisions/0241-how-often-a-trigger-fires.md#amendment-2026-12-23-an-opponents-search-and-more-kinds-of-spell)).
`cards/coverage/search_cast_purpose_test.go` checks each against the
oracle text.

**Suite.** 2170 of 2635 before, 2172 after; the two positions are the only
change. Their frozen views were stamped with the new declarations of the
cards in them and nothing else. As a check, a scratch copy of the suite
with every frozen view stamped the same way was run too (not committed):
2174, no position lost, and two more known misses pass
(`judged-09c63e31-2207-s1`, `judged-eac0a6d6-998-s3`).

**What was dropped.** The first version also priced an engine by the
matching spells left in hand for later turns. On the stamped copy it lost
three positions by putting an engine down over a better play
(`judged-08e2ac41-743-s2`, `judged-d0696d58-2743-s0`,
`judged-fc0563dd-338-s0`), and a fourth, `judged-a0f75f6e-1600-s2`, by
crediting an instant with an engine it would set off later just the same.
Only this turn's casts count now, and an instant or a card with flash gets
no credit.

**Games** (on `2dbb523405`; `boteval strength`: lockstep, every deal in both
seatings; 12 deals a table from seed 1000 unless the row says otherwise;
Wilson intervals):

| measurement | tables | games | result | 95% CI | Elo |
|---|---|---:|---|---|---:|
| against `heuristic-without:PriceCastEngines` | wide | 48 | 21 / 20, 7 draws, 51.2% | 36.5–65.7% | +8 |
| against `heuristic-without:PriceCastEngines` | four `thopter-battle` | 24 | 15 / 9, 62.5% | 42.7–78.8% | +89 |
| against `heuristic-without:PriceCastEngines` | Grand Larceny, Quick Draw, Miracle Worker, Creative Energy | 24 | 12 / 12, 50.0% | 31.4–68.6% | 0 |
| against `heuristic-without:FlashBeforeSearch`, seeds 1000–1011 | two tables of wide decks holding the two cards | 48 | 21 / 25, 2 draws, 45.7% | 32.2–59.8% | −30 |
| the same, seeds 2000–2023 | the same | 96 | 46 / 50, 47.9% | 38.2–57.8% | −14 |
| both together | the same | 144 | 67 / 75, 2 draws, 47.2% | 39.2–55.4% | −20 |
| against the pin (`--seeds 4`) | curated | 24 | 17 / 7, 70.8% | 50.8–85.1% | +154 |

Every head-to-head interval holds 50%: the games cannot tell either switch
from noise. `FlashBeforeSearch` read below even on its first 48 games, so 96
more were played; it still leans that way (of the 72 deals the same side won
both seatings of 6, 1 with the switch and 5 without), which is not
significant either. The switches are kept for the two judged positions and
because no suite position is lost. The cards sit in few decks, and the windows are rare inside a game,
so games on this scale say little about either.

**Limits.** An ability is read as a search only when it declares the lands
it puts onto the battlefield, so an opponent's ability that tutors to hand
still leaves the Archivist held.
