# A lone blocker their board can answer (#6791, S75)

`Config.CrackBackAnswered` (`crack_answered.go`; see [bot.md](../bot.md)).
judged36's `judged-88a151a3-1431-s2` (seed 950604): at 16 commander damage
from an 8/8 flying Atraxa, the attrition plan sent Drana for 3 and left
Marshland Bloodcaster as the one flier home. The crack-back did count
commander damage (#7055). It read 7 against 20 life because the
Bloodcaster can block Atraxa. What it missed is Teferi, Master of Time on
2 loyalty beside her: he reaches 3 on the turns in between and phases the
Bloodcaster out. With the switch the swing's cost counts that opponent as
a killer (needed at home −2.95), and the bot passes, which the judge
accepts. `crack_answered_test.go` holds ten boards (the loyalty Teferi can
and cannot reach, damage that does and does not kill, mana the opponent
does not have, another seat's walker), and
`TestDranaStaysHomeWhenTeferiAnswersTheOtherFlier` pins the window with
the switch on and off.

Lockstep, both seatings of every deal, rotation, turn budget 60, on
develop `30d304d08` plus the change:

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:CrackBackAnswered`: gruul-counters, atraxa-superfriends (Teferi), otc-most-wanted, m3c-tricky-terrain (the window's decks) | 6791000–6791015 | 32 | 16 / 16, 50.0%, Elo +0; pairs 0 / 0 / 16 split |
| the same: esper-control (Teferi), atraxa-superfriends, mono-black-aristocrats, otc-most-wanted | 6791100–6791115 | 32 | 16 / 16, 50.0%, Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength --seeds 8` against the pin, switch on and off | 6791200–6791207 | 48 | 30 / 18 both, 62.5% (48.4–74.8), Elo +89, pairs 8 / 2 / 14; all 48 games the same winner on the same turn |
| strength suite, switch on and off | | 2502 positions | 2053 against 2052 (pin 750); the window is the only position that changes |

The games cannot tell it from noise: the head to heads are exact mirrors,
so the case is rare. It is kept because it removes a clearly wrong attack
with no regression in the games or the suite.

**The Kokusho window (`judged-1023ce24-1342-s0`) stays a known miss.**
#6791's comments say it needs Ouroboroid's team counters declared and the
crack-back to read them with Doubling Season. Replayed with those 18
counters put on heuristic1's three creatures by hand (27, 27 and 21
power), the bot still sends Kokusho, at +3.01. Three blockers are left for
those three attackers, so no opponent alone kills it with or without
Kokusho. The price of the seat stays the same (needed at home −0.24), and
even one more certain killer would cost only 8 / 3 = 2.67. So that seam
would not fix this window.
