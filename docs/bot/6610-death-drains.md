# Death drains (#6610, #6595, S75)

An aristocrats deck kills by sacrificing creatures to its death
triggers. A judged window (`judged-ebe19919-1539-s0`) had Teysa Karlov on
the battlefield and Zulaport Cutthroat, Blood Artist and Carrion Feeder
in hand: cast all three and every sacrifice drains a seat for 4. The bot
cast Sorin. The catalog now says what one death does on twelve drains
(`lose_life_each_opponent`, `damage_each_opponent`, `life_gain`, a target
entry's `life_loss`), Teysa declares `death_extra_triggers` 1, and the
engine marks a "Sacrifice a creature:" row with no other cost
`sacrifice_outlet` ([ADR 0241's amendment](../decisions/0241-how-often-a-trigger-fires.md#amendment-2026-12-15-what-one-death-does)).
With `Config.DeathDrains` (on), `death_drain.go`:

- adds a drain to the kill search: with a free outlet on the battlefield
  or among a line's casts, every creature the bot has after the line dies
  (fodder first, then payoffs, then doublers and the commander; the
  outlet never), each death draining through every payoff on the
  battlefield as it dies, times one plus the doublers. Each opponent
  loses the each-opponent drains, and the target drains finish the seats
  closest to dead first. The drain is the other way a line goes: its
  creatures die instead of attacking, so it is a kill when it ends more
  seats than the attack alone would;
- once the battlefield alone drains out more seats than the attack
  would, sacrifices to the outlet, the cheapest fodder first, with the
  reason `drain kill: sacrifice for the death triggers …`;
- aims a drain trigger's target player (Blood Artist) at the opponent
  closest to dead;
- prices a drain permanent's cast by one death's drain and life times
  the deaths it expects over its next two turns (one a turn while it has
  a creature, plus up to three tokens when it has an outlet), times its
  doublers, and adds the life those drains gain to Sanguine Bond's
  `life_gain` firings (`engine_yield.go`).

`BaselineConfig()` turns it off; `heuristic-nodeathdrains` seats today's
heuristic without it. The measurement is in
[the measurement](../bot-measurements/6610-death-drains.md).

**"Another creature" payoffs (#6918).** Syr Konrad, the Grim, Pitiless
Plunderer and sixteen other payoffs fire only when *another* creature
dies, so their own death drains nothing. Their death_payoff row declares
`death_payoff_others_only`. With `Config.DrainOthersOnly` (on) the kill
search does not count such a row on its own source's death, sacrifices
those payoffs last among the payoffs, never sacrifices the last body that
still drains (`drainsWithout`), and a sweep's drain loss leaves the dying
payoff's own death out. Before this, the bot fed Konrad to Woe Strider
for a "1 each" drain he no longer made and left the target at 1 (lost
game A 13016 sw, #3615 round 13). `BaselineConfig()` turns it off;
`heuristic-noothersonly` seats today's heuristic without it.

**Life an opponent gains back per sacrifice (#6724).** Carmen, Cruel
Skymarcher gains her controller 1 life whenever a player sacrifices a
permanent. Her row declares `fires: opponent_sacrifice`, `life_gain: 1`
(the frequency #7023 added for Bloodroot Apothecary; her controller's
own sacrifices are left out, so it is a lower bound). In judged21's
`judged-521bde34-1496-s3` the bot, with Teysa, Bastion of Remembrance and
Spawning Pit out and Carrion Feeder in hand, sacrificed Teysa for a "2
each" drain kill at a seat on 2 with Carmen: the seat went to 1 and every
later sacrifice netted nothing. With `Config.DrainCountsSacrificeGain`
(on, `sacrifice_gain.go`) the drain count takes back from each opponent
its `opponent_sacrifice` life gain for every creature the count
sacrifices, and a creature outlet (Carrion Feeder) can die to another
outlet that stays (`spareOutlets`; one outlet is always kept). The bot now
casts the Feeder ("lethal line: Carrion Feeder kills heuristic1") and
sacrifices it before Teysa. `BaselineConfig()` turns it off;
`heuristic-blindsacgain` seats today's heuristic without it.

**A leave trigger's returns drain too (#7737).** Reveillark's leave
trigger declares `fires` `self_leaves` and a `graveyard_return` of two
creature cards with `max_power` 2. With `Config.DrainCountsReturns` (on,
`drain_returns.go`) the death count brings the bot's graveyard creature
cards the return can take into the count as pending bodies, each card
once, drain payoffs first: they join when their returner dies, as many as
its returns times its death multiplier (Teysa's extra trigger), and die
after it. A returned body's own return is not counted, so the count ends,
and a returner dies first of its rank. In judged-ef0fdf40-1387-s3 the bot
now sacrifices Reveillark to Carrion Feeder under Teysa: Blood Artist,
Cruel Celebrant and Elas il-Kor come back and drain heuristic0 out from 12.
`BaselineConfig()` turns it off.

**The outlet's own death (#6724).** Carrion Feeder's "Sacrifice a
creature" can sacrifice the Feeder itself. The count above keeps one
outlet back, so in judged34's `judged-298702df-1662-s0` the bot passed
with the last opponent on 2: Typhoid Rats, then the Feeder, are two
Vindictive Vampire triggers. With `Config.DrainCountsOutletDeath` (on,
`outlet_last_death.go`), when the ordinary count finds no kill, a second
count ends with the outlet sacrificed to itself. It takes only as many
deaths as the kill needs, so an "another creature" payoff is still there
for the last one, and it needs the self-sacrifice to be a legal move, so
"sacrifice another creature" outlets are left out. It reads the
battlefield only, not a line that casts a piece first. `BaselineConfig()`
turns it off; `heuristic-without:DrainCountsOutletDeath` seats today's heuristic without
it.

**What a drain kill counts and refuses (#6610).** With
`Config.SacrificeKills` (on, `sac_kill.go`), the drain kill above:

- counts the creature tokens a creature's own death makes (Elenda, the Dusk
  Rose, Hangarback Walker) as fodder, at most 100. The counters the other
  deaths put on Elenda are added first, so she is sacrificed last of the
  fodder. A body whose own death row pays (Pitiless Plunderer) goes after
  the plain ones;
- neither counts nor sacrifices a creature that would be exiled instead of
  dying, or whose death triggers nothing (Rest in Peace, Kalitas,
  Hushbringer, read off the rows' `stops_deaths`). Leyline of the Void
  exiles cards only, so tokens still count;
- leaves out a seat that can't lose life or be damaged, one whose own Blood
  Artist gains it life on each death, and one with hexproof unless the
  each-opponent drains alone kill it;
- is refused when the deaths would kill the bot first: the outlet's life
  cost, an opposing Syr Konrad, or a payoff of its own that must draw (each
  draw is counted as a life too, for Midnight Reaper).

`BaselineConfig()` turns it off; `heuristic-nosacrificekills` seats today's
heuristic without it. The measurement is in
[bot-measurements](../bot-measurements/6610-what-a-drain-kill-counts.md).

**A drain that wins the game, at any window (#6610).** The drain kill
above starts only in the bot's main phase with an empty stack, and counts
the creatures on the battlefield. With `Config.DrainWinsNow` (on,
`drain_win.go`), whenever the bot has priority and a free outlet's
sacrifice is on offer, it plays the sacrifices through once: fodder
(tokens first), then each creature whose `self_dies` row makes creature
tokens and those tokens, the ones that grow with each death
(`source_counters`: Elenda, the Dusk Rose) last, then the payoffs, then
the doublers and the commander. When every opponent left is dead before
the bodies run out it makes the first sacrifice, with the reason `drain
win: …`. It spends the whole board, so a kill that leaves an opponent is
not one; that stays with the drain kill.

The count errs toward "not a win". Triggers on the stack count nothing,
one death's targeted drains all go to one opponent, what the opponents
gain per sacrifice, death or entering creature comes first, and the
outlet's life, the opponents' drains and the bot's own death draws must
leave it alive with a library. A payoff with no declared amount and an
outlet's ping count nothing. A creature whose death a declared row stops is
left out, and so is a seat with hexproof from the targeted drains. For a
board the wire doesn't show, after a sacrifice that left no drain on the
stack and no opponent lower the bot makes no other that turn: such a board
costs it one creature. The count is one pass of at most 200
deaths, not a search. `BaselineConfig()` turns it off;
`heuristic-without:DrainWinsNow` seats today's heuristic without it. It is
measured in [6610-drain-that-wins.md](../bot-measurements/6610-drain-that-wins.md).
