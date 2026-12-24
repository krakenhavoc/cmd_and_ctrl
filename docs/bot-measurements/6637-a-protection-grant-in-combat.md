# A protection grant in combat (#6637, S75)

`Config.GrantCombatSaves` (`combat_grant.go`). `grantSave` (#4312)
priced Mother of Runes and every other targeted protection,
indestructible or toughness grant only against removal on the stack.
After blockers are declared nothing is on the stack, so the grant was
never priced as a save there. The block price did not count a grant the
bot holds either. In `judged-1ac349a3-605-s2` Thalia, Heretic Cathar 3/2
first strike did not block Danitha, Sword of Hope 2/2 first strike (a
trade, CR 510.4), though an untapped Mother of Runes makes Thalia take
no damage from white (CR 702.16e). With the switch on:

- With nothing on the stack, in the declare blockers or first-strike
  damage step, a grant on the bot's creature that would die to the
  combat damage there saves it when it is protection from a colour every
  creature dealing that damage shares, indestructible (CR 702.12b), or
  toughness enough with no deathtouch among them. The save is priced at
  the creature. Protection's colour is the colour of what deals that
  damage (`combatGrantThreat` in the choice price).
- A lone new blocker that the block would lose counts as living when the
  bot controls an untapped grant it can pay for now that saves it, and
  no blocker already declared needs that grant.

`heuristic-nocombatgrants` turns it off. The judged window passes. The
judged blocks go from 24 to 25 of 32 (78%, 61–89), and the suite from
752 to 753 of 915 on develop `6a5763715`.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-nocombatgrants` (develop `fc6fbe719` plus #6797/#6796, #6791 and this) | 1000–1007 | 80 | 39 / 39, 50.0% (39.2–60.8), 2 draws | none: 39 split |
| `boteval strength --seeds 24` against the pin, the same stack | 1000–1023 | 144 | 92 / 52, 63.9% (55.8–71.3), Elo +99 (+40 to +158); with #6797/#6796 alone 93 / 51, develop 86 / 58 | 24 current, 4 pinned, 44 split |

The head to head is an exact mirror: Mother of Runes is in one deck and
the window is rare. The change is kept for the judged window it fixes
and the save it now makes, with no regression.
