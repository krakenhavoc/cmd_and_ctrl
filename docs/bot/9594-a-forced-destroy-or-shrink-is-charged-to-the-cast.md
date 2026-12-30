# A forced destroy or shrink of the bot's own is charged to the cast (#9594)

**Under `Config.TeamTriggerLosses`** (`aiseat/heuristic/forced_own_harm.go`, beside
[#8643](8643-the-teammates-permanents-under-the-bots-own-triggers.md)'s
`forcedOwnExileCost`; without it: `heuristic-without:TeamTriggerLosses`). It has no switch
of its own: `config_*` was another lane's held file when it landed. The measurement is in
[../bot-measurements/9594-a-forced-destroy-or-shrink-is-charged-to-the-cast.md](../bot-measurements/9594-a-forced-destroy-or-shrink-is-charged-to-the-cast.md).

A trigger's target is chosen as it goes on the stack (CR 603.3d), and a mandatory
target is chosen even when every legal one is the bot's own. The pick was already
priced right (`destroy_targets.go`, `shrink_picks.go`): Nekrataal, Bone Shredder and
Skinrender take the cheapest creature. The cast wasn't: `fuel.go` priced it as the bare
body. #8643 charged a forced exile and
[#9585](9585-a-forced-bounce-returns-the-cheapest-own-permanent.md) a forced bounce;
`forcedOwnHarmCost` charges the rest, and all three walk the board through
`forcedOwnPickCost`.

What each costs is what the pick then takes:

- **destroy** ("destroy target" in the trigger's text, as #8643 reads its exile): the
  permanent, less what its death pays;
- **-1/-1 counters**, read from the row's declared target entry, a lasting harm whose
  Pump is -n/-n (`effects.LastingShrink`; Skinrender now declares
  `LastingShrink(0, 3)`): what the counters take off a creature, or all of one they kill;
- **damage**, read from the declared `Damage` (`effects.DamageToTarget`, Flametongue
  Kavu's 4): nothing unless it kills.

No card text is matched with a regular expression (#8956's ratchet). "Up to", an
opponent-only target, "you control", "may", and a trigger with an opposing permanent to
take all cost nothing, as before.

On the real engine (`botarena/forced_own_harm_test.go`: Atraxa, a 1/1 Elf, opponents
with only lands), Nekrataal's cast drops from +2.45 to +1.00 and Skinrender's from +3.25
to +1.80. With an opponent's Grizzly Bears to take, or Nekrataal with only Atraxa (black)
legal, nothing changes. Flametongue Kavu into the bot's own 7/7 is unchanged.
