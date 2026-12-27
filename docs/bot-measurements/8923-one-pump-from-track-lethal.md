# An opponent one pump from lethal commander damage or poison (#8923, S75)

`Config.OneDrawFromTrackLethal` (`heuristic/one_draw_tracks.go`; off =
`heuristic-without:OneDrawFromTrackLethal`) carries look6's
[`OneDrawFromLethal`](8587-one-card-from-lethal.md) (#8587, ADR 0247 §3) onto
the other two ways the bot dies: commander damage (CR 704.6c, 903.10a) and
poison (CR 704.5c). It is on in `DefaultConfig` and off in `BaselineConfig`.
The field is in `config_lethal.go`, after `OneDrawLethalShare`, and one line
is added at the end of `threatRemovalValue`. It adds no seam, no wire field
and no catalog change.

**What changes.** `OneDrawFromLethal` reads only the life track. An opposing
commander that had dealt the bot 17 and hit for 3 was priced as a body and its
commander cap, one Giant Growth from killing the bot. Nothing in removal read
poison at all, so an infect creature whose next hit gave the bot its tenth
poison counter was priced as a body. Now, for an opposing creature:

| track | met now | one pump short |
|---|---|---|
| commander damage: a commander's hit past the bot's best blocks (`blocksThrough`) plus the damage it has dealt | reaches the limit (21, or the table's) | short by at most one pump's reach |
| poison: its seat's infect and toxic swing past the bot's blocks, plus the bot's poison, with the creature and without | reaches the limit with it, not without | short by at most one pump with it, by more without, and an infect attacker to pump |
| removal priced at least | `LethalClockFloor` (10) | 10 × min(1, chance / `OneDrawLethalShare`) |

**The chance** reads public information only. Burn and a hasty body add no
commander damage or poison, so only a pump counts:

| what the view shows | reach | chance | floor |
|---|---:|---:|---:|
| a pump seen in that hand (`KnownByYou`) | what its purpose declares | 0.85 | 10 |
| nothing seen, hand 5, library 60, a green commander (or none visible) | 3 | 1 − 0.96⁶ = 0.22 | 4.3 |
| the same under a commander with no green | 3 | 1 − 0.98⁶ = 0.11 | 2.3 |
| short by 4 or more, nothing seen | | 0 | 0 |

The base rates (4 and 2 cards in 99 that pump one attacker by 3 from hand) are
rough Commander figures in the style of ADR 0246's counter density.

**Fair play.** `TestOneDrawTrackReadsNoHiddenCard`
(`one_draw_tracks_internal_test.go`) carries two Giant Growths with their
purposes in the opponent's unseen hand and two in its library (one marked
known), and the chance and both floors are unchanged at every commander
damage from 14 to 18 and every poison count from 4 to 8.
`TestCommanderTrackReadsNoUnseenPump` (`one_draw_tracks_test.go`) holds that
an unseen Growth doesn't move a removal pick.

**In a window.** `TestRemovalTakesTheCommanderOnePumpFromCommanderDamage`: four
seats, the bot at 40 life holds Murder and has taken 17 from seat 1's 3/3 green
commander; seat 2 has a 6/6.

| seat 1's hand | switch | decision |
|---|---|---|
| Giant Growth seen | on | Cast Murder targeting Elf Commander |
| Giant Growth seen | off | Cast Murder targeting Hill Giant |
| unseen | on and off | the same pick |

`TestRemovalGoesAtACommanderOneHitFromLethal` pins `RemovalByThreat`, and its
helper `noRemovalThreat` now turns this switch off too: at 19 commander damage
the commander's hit is lethal now, which this switch prices on its own path.

**Head to head.** `boteval strength --current heuristic --baseline
heuristic-without:OneDrawFromTrackLethal --no-suite`, on develop `f4e4bc1b9`
plus this change, lockstep, rotation, turn budget 60, each deal in both
seatings, with the flattened `work/s82-cards` dump (35 `reversible_card`
printings flattened, art-series rows dropped).

| tables | seeds | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both / split / with a draw | stalls |
|---|---|---:|---:|---|---|---|---:|
| curated (3 tables) | 1000–1047 | 288 | 144 | 50.0% (44.3–55.7) | +0 (−40 to +40) | 0 / 144 / 0 | 0 |
| precon (6 tables) | 1000–1015 | 192 | 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 96 / 0 | 0 |

On the curated tables every deck won as often on both sides and the mean turn
of a win was 10.6 on both, and 12.2 on both on the precon tables. No arena deck plays infect or toxic, so the poison
track is neutral there by construction.

**Against the pin.** `boteval strength --seeds 4` against `heuristic-pinned` at
`7f9090ce8b6f`: develop `f4e4bc1b9` and this branch played the same 24 games
(the same winner on the same turn), 14 of 24 (58.3%, 38.8–75.5%), Elo +58 (−79
to +196), pairs 6 (4/2) and 6 split, 0 stalls. The suite scored 2764 / 2958 on
both, with 0 new misses.

**Verdict: on.** It is neutral in games, and it fixes a price that was plainly
wrong: a commander one pump from lethal commander damage, and any creature
that kills the bot by poison next turn, were priced as bodies.
