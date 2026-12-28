# A creature cast that completes next turn's kill (#9879, S75)

`Config.CastSetsUpKill` (`set_up_kill_cast.go`; off = `heuristic-without:CastSetsUpKill`)
is on in `DefaultConfig` and off in `BaselineConfig`, with `SetUpKillBonus` 6.
The fields are in `config_lethal.go`, after `NextKillBonus`. It came out of
look20's audit in the #8362 look-ahead series: when the bot sets up a lethal
attack for next turn, does it put out the one more threat that makes it lethal?

**What changes.** A creature cast in the bot's own main phase is worth 6 more
when it turns the bot's next swing (`nextSwing` and `killTracks`: life, poison
or commander damage, past the seat's best blocks) at a live opponent from short
to lethal. A seat the swing already kills, or one the all-in push kills this
turn before combat, gets nothing. Ogre 3/3, Orc 3/3 and Hawk 2/2 (flying) faced
a seat on 4 behind three 1/1 ground creatures. Before the change the bot cast a
5/5 (+5.33), or Teferi (+4.60), over the 2/2 flier that kills that seat next
turn. Now it casts the flier (+8.76).

**The audit.** I played 24 four-seat heuristic games on develop `86e0720c4`:
the three curated tables, seeds 102010100–07, 102010200–07 and 102010300–07,
`--lockstep --rotate --block-grace 0 --oracle-text`, with full decision logs.

- A crude count of next turn's swing (the board, the seat's creature count as
  blocks) found 7 windows where a creature in hand would complete a kill and
  the seat cast something else. All 7 were explained otherwise: a flash
  creature held for the end step, a lethal line this turn, or a hard cast the
  mana couldn't pay. So the arena rarely shows this miss.
- Holding attackers back: no seat lost an attacker in its own swing that its
  next turn's kill needed. Every board shrink that broke a set-up kill came
  from removal or a wipe on an opponent's turn.
- Keeping a pump or a haste source: I didn't find a team pump spent where
  waiting would have killed. Akroma's Will, Craterhoof Behemoth and
  Purphoros were cast or activated in lethal lines or as combat pumps. One
  Craterhoof Behemoth was cast as a lone 5/5 after Farewell (seed 102010103,
  round 8), but its deck had nothing wider coming.

**Head to head.** `boteval strength --baseline heuristic-without:CastSetsUpKill
--no-suite` on the branch, with lockstep, rotation, turn budget 60, and each
deal in both seatings:

| tables | games | switch on wins | share (95% CI) | Elo | deals won by one side in both seatings | stalls |
|---|---:|---:|---|---|---:|---:|
| curated, seeds 1000–1023 | 144 | 72 | 50.0% (41.9–58.1) | +0 (−56 to +56) | 2 of 72 (on 1, off 1) | 0 |
| precon, seeds 1000–1007 | 96 | 47 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 3 of 48 (on 1, off 2) | 0 |
| **all** | 240 | 119 | 49.6% | −3 | 5 of 120 | 0 |

**Against the pin.** `boteval strength --seeds 4`: 15 of 24 (62.5%,
42.7–78.8), Elo +89, 0 stalls. Develop `86e0720c4` played the same 24 games
with the same winner on the same turn. The suite is 2799 of 2988 with 0 new
misses, the same as develop.

The first build gave the bonus before combat to a seat the all-in swing
already kills. That took `finisher-lethal-d97e91d9-1266-s0` from Overrun to
Old Gnawbone (+15.83 against +10.92). The precombat check on `lethalPushNow`
fixed it, and every number above is from the fixed build.

**Kept** because it fixes a clearly wrong cast, it's neutral in games, and
nothing regresses.
