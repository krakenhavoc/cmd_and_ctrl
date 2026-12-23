# Games lost holding an answer (survive1): a fog that does something else (#7169, S75)

The games and the method are survive1's: 81 all-heuristic four-seat
games on develop `a27a19a08`, seeds 153000 + 100·*t* + *g* on twenty
mixed tables, each death on an opponent's turn read for an answer or a
block that would have kept the seat alive (#3615). Twice the answer was
Take the Bait, held through every combat window of the attack that
killed its holder:
- seed 154501, round 12: mkc-blame-game on 16 life, 23 flying damage
  from Thrummingbird and Atraxa, nothing to block a flier with;
- seed 154403, round 18: mkc-deadly-disguise on 4 life, 7 lands
  untapped, Dragonlord Ojutai's 5.

Take the Bait declares `prevent | combat_grant`, so `defensiveAnswerOnly`
kept it off the shield price. **The change**, `Config.ShieldsWithExtras`
(`shield_save.go`), is in [bot.md](../bot.md#mana-held-up-for-an-instant-6596-s75):
a spell that declares `prevent` and `shields_controller` takes the
shield price whatever else it declares, and eleven catalog fogs now
declare `shields_controller`. `TestFullShieldIsCastAgainstALethalAttack`
fails with the switch off; `TestFullShieldsDeclareShieldsController`
pins the declarations.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-pureshields` | precon MKC (two decks with Take the Bait), wide 2 (group-hug's Arachnogenesis) | 153600–153615 | 64 | 31 / 33, 48.4% (36.6–60.4), Elo −11 | 2 / 3, 27 split (all five on wide 2) |
| head to head against `heuristic-pureshields` | survive1 tables 14 and 15 (the two losses above) | 154400–154415 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength --seeds 8` against the pin, with it | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| the same, develop `a27a19a08` | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| strength suite | | | 1,233 positions | 1085 both on develop and with it; the pin 489; no new miss | |

All 48 games against the pin had the same winner on the same turn on
both builds. The head to heads are noise: a lethal attack into a held
Take the Bait is rare. The change is kept because it removes a clearly
wrong decision with no regression in games or the suite.
