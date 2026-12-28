# ADR 0241 — How often a trigger fires

**Status:** Accepted · 2026-12-15 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (#6595).
**Numbering:** checked on 2026-12-15 after fetching every remote branch (2,091 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0240 (`feat/s82-gap12-log-flume`), so this is **0241**.
**Amendments:** 2026-12-15, [what one death does](#amendment-2026-12-15-what-one-death-does) (#6610, #6595); 2026-12-16, [every creature's death and a counter doubling](#amendment-2026-12-16-every-creatures-death-and-a-counter-doubling) (#6595); 2026-12-16, [an attack trigger per opponent, and the commander's rows](#amendment-2026-12-16-an-attack-trigger-per-opponent-and-the-commanders-rows) (#6659); 2026-12-18, [a ping for each attacker](#amendment-2026-12-18-a-ping-for-each-attacker) (#6724); 2026-12-18, [an attack of N creatures by any player](#amendment-2026-12-18-an-attack-of-n-creatures-by-any-player) (#6922); 2026-12-21, [a trigger at the beginning of combat](#amendment-2026-12-21-a-trigger-at-the-beginning-of-combat) (#6809); 2026-12-21, [an anthem an attack's counters switch on](#amendment-2026-12-21-an-anthem-an-attacks-counters-switch-on) (#6724); 2026-12-21, [a hit that halves a life total](#amendment-2026-12-21-a-hit-that-halves-a-life-total) (#6791); 2026-12-21, [an opponent casting a spell](#amendment-2026-12-21-an-opponent-casting-a-spell) (#6719); 2026-12-23, [a punisher on every draw, and reflected damage](#amendment-2026-12-23-a-punisher-on-every-draw-and-reflected-damage) (#6610); 2026-12-24, [combat counters equal to the source's power](#amendment-2026-12-24-combat-counters-equal-to-the-sources-power) (#7692); 2026-12-24, [life for an opponent's creature dying](#amendment-2026-12-24-life-for-an-opponents-creature-dying) (#7692); 2026-12-24, [a trigger at the beginning of the first main phase](#amendment-2026-12-24-a-trigger-at-the-beginning-of-the-first-main-phase) (#7654); 2026-12-24, [a hit's drain counted from the graveyard](#amendment-2026-12-24-a-hits-drain-counted-from-the-graveyard) (#7631); 2026-12-24, [a permanent that untaps what enters tapped](#amendment-2026-12-24-a-permanent-that-untaps-what-enters-tapped) (#7631); 2026-12-24, [an attack trigger per player, a power floor and counted damage](#amendment-2026-12-24-an-attack-trigger-per-player-a-power-floor-and-counted-damage) (#7638); 2026-12-24, [a manifest for each colorless creature spell](#amendment-2026-12-24-a-manifest-for-each-colorless-creature-spell) (#7331).
**Builds on:** ADR 0126 §6 (a declared `Purpose`, catalog data the engine never reads), ADR 0033 §3 (a policy reads the view), #3072 and #3146 (landfall payoffs and `landfallCastValue`), #3165 (creature-enter payoffs), #4979 (lifegain payoffs).

## Context

Six engine permanents in the curated decks were never cast in 30 logged all-heuristic games (#6595): Branching Evolution, Sanguine Bond, Smothering Tithe, Thopter Spy Network, Tribute to the World Tree and Rhythm of the Wild. Their value is what they add every turn, and the bot priced each as a bare permanent (0.80 to 2.00), below the land or creature it could cast instead.

The catalog already says what some triggered rows pay per event (`LandfallPayoff`, `CreatureEnterPayoff`, `LifeGainPayoff`, `DeathPayoff`), and #3146 prices a landfall payoff's cast by the lands the bot expects to put down. Nothing said how often any other row fires, so a row's declared purpose could not be turned into a per-turn yield. Two of the six have no triggered row at all: a replacement that doubles +1/+1 counters (Branching Evolution) and a static that gives riot (Rhythm of the Wild).

## Decisions

1. **A triggered row declares how often it fires.** `Purpose.Fires` (`fires` on the wire) is one of `your_upkeep`, `opponent_draw` (each card an opponent draws), `combat_damage_to_player` (each player the controller's creatures deal combat damage to), `creature_enters` (each creature that enters under its control) and `life_gain` (each life-gain event, CR 119.9). The row's other amounts are what ONE firing does, as printed: Thopter Spy Network's upkeep row is `{fires: your_upkeep, tokens: 1, creature_tokens: 1}`, its combat row `{fires: combat_damage_to_player, draws: 1}`, Smothering Tithe's `{fires: opponent_draw, tokens: 1}`.
2. **Not beside a payoff that already says when.** A row with `DeathPayoff`, `DiscardPayoff`, `LandfallPayoff`, `CreatureEnterPayoff` or `LifeGainPayoff` declares no `Fires`: each of those is already a frequency and a per-event amount. `Fires` is for rows whose per-firing effect those types cannot hold.
3. **Three per-firing fields that no printed amount could carry.** `EnteringCounters` (the +1/+1 counters a `creature_enters` row puts on the entering creature) and `DrawsAtPower` (the row draws for a creature with at least that power and puts the counters on any other: Tribute to the World Tree is `{fires: creature_enters, draws: 1, entering_counters: 2, draws_at_power: 3}`); and `LoseLifeThatMuch` (a `life_gain` row's target opponent loses the life gained: Sanguine Bond and every row built by `WheneverYouGainLifeTargetOpponentLosesThatMuch`).
4. **Two card statics for counters.** `DoublesPlusOneCounters` (Branching Evolution, and Doubling Season's counter half) on a card with a Replacement, and `CreatureEntryCounters` (Rhythm of the Wild's riot: 1) on a card with a Static. Each is the card slot's own, like `LandfallExtraTriggers`.
5. **The guard refuses what nothing reads or cannot be true** (`effects.CheckPurpose`, `checkFires`): `Fires` off a triggered row, of an unknown value, beside a payoff, or on a row that declares nothing one firing does; the per-firing fields off their frequency; the statics off the card or on a card without the engine field they describe.
6. **The heuristic prices the cast by the yield over its next turns.** `engineYieldValue` (`aiseat/heuristic/engine_yield.go`, `Config.PriceEngineYield`) adds what one firing does, in landfall's units, times the firings it expects from now to the end of its second turn after this one (landfall's window): two upkeeps; one draw a turn for each live opponent; combat damage on half of its turns, once it has or will make a creature; the two cheapest creature cards in its hand for `creature_enters`, a doubler and riot; for `life_gain`, its lifelink creatures connecting on half of its turns and the life its own declared rows gain. The arena seats it off as `heuristic-noyield`.
7. **The engine never reads any of it.** Like every `Purpose` field it is not game state, so `SnapshotSchemaVersion` does not move and no fixture changes.

## Consequences

- An engine whose yield the bot can see is cast before a creature when its hand feeds it; one with nothing to feed it is priced as before.
- The expected counts are deliberately rough and on one side of caution (one creature a turn, half the combats). A card whose yield is counted at resolution in a way none of these fields says still declares nothing, as ADR 0126 §6 requires.
- A new frequency is a new constant in `game.TriggerFrequency`, a case in `checkFires` and a case in `firingRowYield`.

## Amendment 2026-12-15: what one death does

**Context.** Decision 2 says a `DeathPayoff` row is "already a frequency and a per-event amount". It was a frequency only: the row said it pays on a death, not what it pays, so the kill search (#6610) could not count Zulaport Cutthroat or Blood Artist, and Sanguine Bond's `life_gain` yield (decision 6) saw none of the life the aristocrats decks gain from deaths (#6595: 1 cast in 9 games offered). Teysa Karlov's doubling and a free sacrifice outlet were invisible too. A judged window (`judged-ebe19919-1539-s0`) had the bot cast Sorin with Zulaport, Blood Artist and Carrion Feeder in hand and Teysa on the battlefield, a drain line that ends two seats.

**Decisions.**

1. **A death-payoff row's other amounts are what one death does**, as decision 1 has it for a `fires` row; Basri's Lieutenant (`tokens`) and Morbid Opportunist (`draws`) already read that way. Two amounts are new or newly allowed there: `LoseLifeEachOpponent` (`lose_life_each_opponent`: Zulaport Cutthroat, Bastion of Remembrance, Cruel Celebrant 1), refused anywhere but a triggered row with `DeathPayoff` or `Fires`; and the row's `Targets` entry for a target player's loss (Blood Artist and Falkenrath Noble: `{slot: 0, life_loss: 1}`). `DamageEachOpponent` (Vindictive Vampire, Syr Konrad) and `LifeGain` are the existing fields. Twelve drains declare it. A row whose trigger is narrower than "a creature you control dies" (Mirkwood Bats' tokens, Kalastria Highborn's Vampires and its mana) declares no amount.
2. **A card static for death-trigger doubling.** `DeathExtraTriggers` (`death_extra_triggers`: Teysa Karlov 1) on a card with a `TriggerDoubler`, like `InstantSorceryExtraTriggers`.
3. **The engine marks a sacrifice outlet.** An activated ability row whose whole cost is "Sacrifice a creature" or "Sacrifice another creature", perhaps with life, and nothing limiting it, carries `sacrifice_outlet` (`game.AbilityRow.SacrificeOutlet`), read off the cost, so the catalog declares nothing: Carrion Feeder, Viscera Seer, Woe Strider, Spawning Pit, Warren Soultrader, Yawgmoth. It is on the row a card in hand shows, so a line can count an outlet it has not cast yet.
4. **The heuristic** (`Config.DeathDrains`, `aiseat/heuristic/death_drain.go`) counts, in the kill search, the drains of sacrificing every creature the bot has after a line through a free outlet (fodder first, the outlet never), aims a drain trigger at the opponent closest to dead, makes the outlet's sacrifices when the board alone drains out more seats than the attack would, and prices a drain's cast, and Sanguine Bond's `life_gain` firings, by the deaths it expects (one a turn while it has a creature, plus its tokens with an outlet). The arena seats it off as `heuristic-nodeathdrains`.
5. As decision 7: nothing here is game state, so `SnapshotSchemaVersion` does not move. The strength suite's frozen views carry the new fields, additively, as a live view of the same window does.

## Amendment 2026-12-16: every creature's death and a counter doubling

**Context.** After the first amendment Sanguine Bond was still cast in 2 of 6 games offered (#6595): its `life_gain` yield counted the life the drains gain from the bot's own creatures' deaths only, though Blood Artist, Falkenrath Noble and Syr Konrad fire on every creature's death. And Bristly Bill, Spine Sower's "{3}{G}{G}: Double the number of +1/+1 counters on each creature you control" declared only that it answers with a pump, so it was priced at the flat activation price and never used in 45 windows of 24 logged games, some with five or more counters on the bot's creatures.

**Decisions.**

1. **A death payoff may see every creature's death.** `DeathPayoffAnyCreature` (`death_payoff_any_creature`) on a `DeathPayoff` row whose trigger is "whenever [this or] another creature dies": Blood Artist, Falkenrath Noble, Syr Konrad. The row's amounts are still what one death does. Refused without `DeathPayoff`.
2. **A one-shot counter doubling.** `DoublesTeamCounters` (`doubles_team_counters`) on an activated row of its controller's own whose effect is doubling the +1/+1 counters on each creature its controller controls: Bristly Bill. The amount is the board's, so it is a flag the reader counts from the view. Refused anywhere else. It is not `DoublesPlusOneCounters` (decision 4), a replacement that doubles every later placement.
3. **Neither is what `Priced` counts.** A reader that drops its proxy price for a declared purpose still sees Bristly Bill's row as declaring only its answer, so a Config that leaves the new price off prices it as before.
4. **The heuristic** counts, for a row with decision 1, the opponents' creatures it expects to die over its next turns (one a turn while they have one, as cautious as its own) beside its own, in the drain's yield and in Sanguine Bond's (`Config.DeathsAnyCreature`); and prices a decision 2 row by the counters on its creatures, times its counter doublers, at a creature's Power and Toughness weights, below passing with none (`Config.PriceTeamCounters`, `team_counters.go`). The arena seats both off as `heuristic-noengines6`.
5. As decision 7: nothing here is game state.

## Amendment 2026-12-16: an attack trigger per opponent, and the commander's rows

**Context.** A commander is cast from the command zone, and the wire stamped `ability_rows` and `purpose` on the hand, the battlefield and the stack only. So every commander's declared rows were invisible when the bot decided to cast it, and it was priced as a bare body: Tatyova's landfall payoff, Purphoros's creature-enter damage, Syr Konrad's drain, Teysa's and Veyran's doubling (#6659). Adeline, Resplendent Cathar declared nothing at all. Her value is "whenever you attack, for each opponent, create a 1/1 Human tapped and attacking", and her `*` power reads 0 off the battlefield. In 32 logged four-seat games she waited one to three turns after she was castable in 9 of 16 seat-games, and 6 blind-judged windows rejected the card cast instead of her.

**Decisions.**

1. **The command zone carries `ability_rows` and `purpose`** as the hand does (`protocol.viewOfZone`). A commander there is public (CR 903.6), so nothing is hidden by it.
2. **A new frequency, `you_attack`** (`game.FiresYouAttack`): once each combat its controller attacks with any creature (CR 508.1). It differs from `self_attacks`, which needs the source itself to attack.
3. **`PerOpponent`** (`per_opponent`): one firing does the row's amounts once for each opponent of its controller. Adeline's trigger is `{fires: you_attack, tokens: 1, creature_tokens: 1, per_opponent: true}`. Refused without `Fires` (`checkFires`), and a row with nothing else declared is still refused.
4. **The heuristic** multiplies one firing by the live opponents and prices `you_attack` like `combat_damage_to_player`: on half of its next turns, once it has or is casting a creature (`firingRowYield`). It reads the command zone's rows for its own commander's cast (`Config.PriceCommandZoneRows`). The arena seats that off as `heuristic-nocommanderrows`.
5. As decision 7: nothing here is game state. The strength suite's frozen judged views of round 7 carry the command zone's rows, additively, as a live view of the same window does.

## Amendment 2026-12-18: a ping for each attacker

**Context.** Hellrider deals 1 damage to the player each of its controller's attacking creatures attacks, as the attack is declared, before any block. With Torbran, Thane of Red Fell each ping is 3. None of the frequencies fits: `you_attack` fires once a combat and `self_attacks` once for its source. Hellrider declared nothing, so the bot's swing counted none of it, and an all-in attack that the pings made lethal looked short (#6724).

**Decisions.**

1. **A new frequency, `creature_attacks`** (`game.FiresCreatureAttacks`): once for each creature its controller attacks with.
2. **`DamageDefender`** (`damage_defender`): the damage one firing deals the player the attacking creature attacks. Hellrider's row is `{fires: creature_attacks, damage_defender: 1}`. Refused without `Fires`, on any other frequency, and when negative (`checkFires`). A trigger narrower than every creature its controller controls (Sanctum Seeker's Vampires, Tenured Inkcaster's creatures with a +1/+1 counter) declares none.
3. **The heuristic** (`Config.AttackPings`, `aiseat/heuristic/attack_pings.go`) adds, in every check that asks what its own swing deals (`lethalCombatWith`: the all-in push, the kill search, a finisher's kill), `damage_defender` for each attacker it declares, amplified as damage from the row's source (`damage_bonus.go`), while that attack is still to come. `firingRowYield` prices `creature_attacks` at nothing, as it does `self_attacks`, so the card's cast is priced as before. The arena seats it off as `heuristic-noattackpings`.
4. As decision 7: nothing here is game state.

## Amendment 2026-12-18: an attack of N creatures by any player

**Context.** Aurelia, the Law Above draws its controller a card whenever a player attacks with three or more creatures, and deals 3 damage to each of its controller's opponents (gaining 3 life) whenever a player attacks with five or more. No frequency said so, so the heuristic read her as a body and attacked wide into her at 2 life (#6922, #3615 round 13).

**Decisions.**

1. **A new frequency, `player_attacks`** (`game.FiresPlayerAttacks`): once each combat ANY player, its controller included, attacks with at least `AttackersAtLeast` creatures. The row's amounts are what one firing does for its controller, and its `DamageEachOpponent` goes to its controller's opponents, whoever attacked.
2. **`AttackersAtLeast`** (`attackers_at_least`): the threshold. Required on a `player_attacks` row and refused on any other (`checkFires`). Not an amount, so `Priced` ignores it.
3. **The heuristic** reads an opponent's such row in the attack, not in an engine's yield: the attacker that brings its declared attackers to the threshold is priced by the firing, and kept home when the firing kills the bot, is spare in a kill already made, or costs more than its attack adds (`Config.AttackPunishers`, `attack_punisher.go`; arena `heuristic-noattackpunishers`). A row of its own is not yet priced as an engine.
4. As decision 7: nothing here is game state.

## Amendment 2026-12-21: a trigger at the beginning of combat

**Context.** Strionic Resonator never copied Hakbal of the Surging Soul's "at the beginning of combat on your turn, each Merfolk creature you control explores" (`judged-5316555a-1023-s1`, #6809). #6880 prices a copy of a triggered ability by its row's declared purpose, and Hakbal's row declared none, so the copy kept the flat activation price and the bot passed with the Resonator and two Islands open.

**Decisions.**

1. **A new frequency, `your_combat`** (`game.FiresYourCombat`): once at the beginning of combat on its controller's turn.
2. **`TeamCounters` (with `TeamSubtype`) is allowed on a `your_combat` row**, beside an activated row of the controller's own and a `death_payoff` trigger. Hakbal's row is `{fires: your_combat, team_counters: 1, team_subtype: Merfolk}`: an explore puts a +1/+1 counter on the creature, or a land card into its controller's hand, a card worth at least the counter, so the counter is the floor of either outcome.
3. **The heuristic reads it in a copy only** (`Config.PriceCopiedTeamCounters`, `copy_value.go`; arena `heuristic-noengines10`): a copy of the bot's own such trigger is worth one counter per creature of the subtype it controls, times its counter doublers. `firingRowYield` has no case for it, so a cast of the card is priced as before; the yield of a combat trigger over the coming turns is not yet counted.
4. As decision 7: nothing here is game state.

## Amendment 2026-12-21: an anthem an attack's counters switch on

**Context.** Beastmaster Ascension puts a quest counter on itself for each creature its controller attacks with, and with seven or more its controller's creatures get +5/+5. Judged window `judged-1aa7416f-1626-s3` (#6724): six counters, five untapped creatures and a seat on 7 with three blockers. The attack makes the seventh counter and every attacker at least 6/7, so it kills. The trigger declared nothing, so the bot read its 1/2 Spiders as they stood and cast Austere Command on its own board.

**Decisions.**

1. **`CounterAnthem`** (`counter_anthem`: `{kind, threshold, pump}`) on a `creature_attacks` row: each firing puts one `kind` counter on the row's source, and with `threshold` or more on it every creature its controller controls gets `pump`. Beastmaster Ascension's row is `{fires: creature_attacks, counter_anthem: {kind: quest, threshold: 7, pump: {power: 5, toughness: 5}}}`. Refused without `Fires`, on any other frequency, without a kind or a threshold of at least 1, and with a pump that does not only add (`checkFires`). The anthem itself stays the card's static; the declaration is what the trigger builds toward. `Priced` ignores it, so the card's cast is priced as before.
2. **The heuristic** (`Config.CounterAnthems`, `aiseat/heuristic/counter_anthem.go`) adds the pump to its attackers in every check that asks what its own swing deals (`lethalCombatWith`), when the source's counters are below the threshold now and the creatures it declares bring them to it, while that attack is still to come. A token put onto the battlefield attacking adds no counter but gets the pump. The arena seats it off as `heuristic-nocounteranthems`.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-21: a hit that halves a life total

**Context.** Shredder, Shadow Master's "whenever Shredder deals combat damage to a player, that player loses half their life, rounded up" declared nothing. Judged window `judged-3b1af09b-2088-s1` (#6791): the bot on 14, a token copy of Shredder attacking it, and Omnath, Locus of Rage untapped. The hit takes 14 to 9 and then to 4, but the block read only the 5 damage, called 9 survivable, and took it.

**Decisions.**

1. **`HalvesLife`** (`halves_life`) on a `combat_damage_to_player` row: the player its source hits loses half their life, rounded up. Shredder, Shadow Master, Virtus the Veiled, Ebonblade Reaper, Unstoppable Slasher and Radioactive Man declare `{fires: combat_damage_to_player, halves_life: true}`. Refused without `Fires` and on any other frequency (`checkFires`). Grievous Wound and Scytheclaw, whose halving is not their own source's hit, declare none. `Priced` ignores it, so the card's cast is priced as before.
2. **The heuristic** (`Config.BlockHalvingHits`, `aiseat/heuristic/block_halving.go`) reads it when it blocks: after the combat's damage, each declared attacker that connects halves what is left, rounded up, one after another. That is what the combat takes, for the desperate test and the life curve, and a block that stops such an attacker outright saves its halving with its damage. The arena seats it off as `heuristic-nohalvinghits`.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-21: an opponent casting a spell

**Context.** #3615's judged17 study found Loran of the Third Path's destroy aimed at a 1/1 Thopter token over an opponent's Rhystic Study (`judged-e7bdc0fd-1834-s0`), and at a Saga over an opponent's Guardian Project and Elemental Bond (`judged-b602e94c-920-s3`, #6719). None of the three said how often it draws, so each was priced as a bare enchantment. Rhystic Study fires on an event no frequency names, and Elemental Bond draws only for a creature with power 3 or more and gives a smaller one nothing, which decision 3's `draws_at_power` could not say without `entering_counters`.

**Decisions.**

1. **A new frequency, `opponent_cast`** (`game.FiresOpponentCast`): once for each spell an opponent of its controller casts. The row's amounts are what one firing gives its controller when the caster does not pay. Rhystic Study's row is `{fires: opponent_cast, draws: 1}`.
2. **`draws_at_power` without `entering_counters`.** A `creature_enters` row may set `DrawsAtPower` with `Draws` alone: it draws for a creature with at least that power and does nothing for a smaller one. Elemental Bond is `{fires: creature_enters, draws: 1, draws_at_power: 3}`; `checkFires` now requires only `Draws` beside it. Guardian Project is a plain `{fires: creature_enters, draws: 1}`.
3. **The heuristic** (`Config.PriceDrawEngines`, `aiseat/heuristic/draw_engines.go`; arena `heuristic-nodrawengines`) prices an `opponent_cast` row by one firing for each opponent of its controller on each of its next turns, on the half of them the caster does not pay, for its own cast (`firingRowYield`) and as an opponent's removal target (`opposingYield`), and counts an opponent's `draws_at_power` draw on half of its firings.
4. As decision 7: nothing here is game state. The strength suite's frozen views holding the three cards carry the new fields, additively, as a live view of the same window does.

## Amendment 2026-12-21: its controller casting a spell

**Context.** #7080: a Class's level-up row is priced by the purposes of the triggers its level turns on (`level_adds`). Four Classes gate a "whenever you cast" trigger at level 3 (Stormchaser's Talent, Sorcerer Class, Leader's Talent, Bard Class), and no frequency named it, so those levels kept the flat activation price. `CastPayoff` (#6610) already says "whenever you cast a spell of a kind", but only for the damage and life loss each cast deals, and it is refused beside `Fires`.

**Decisions.**

1. **A new frequency, `you_cast`** (`game.FiresYouCast`): once for each spell its controller casts of the kind `cast_spells` names. The row's amounts are what one firing does.
2. **`CastSpells`** (`cast_spells`): `instant_or_sorcery`, `noncreature` (`CastPayoff`'s kinds), `legendary` (`game.CastSpellsLegendary`), or empty for any spell. Refused without `Fires: you_cast` and on an unknown kind (`checkFires`). `TeamCounters` is allowed on a `you_cast` row. Stormchaser's Talent 3 is `{fires: you_cast, cast_spells: instant_or_sorcery, tokens: 1, creature_tokens: 1}` with its 1/1 body; Sorcerer Class 3 `{…, damage_each_opponent: 1}`, the floor of its "the number of instant and sorcery spells you've cast this turn"; Leader's Talent 3 `{fires: you_cast, team_counters: 1}`; Bard Class 3 `{fires: you_cast, cast_spells: legendary, impulse: 2}`. `Priced` ignores both fields.
3. **The heuristic** (`Config.PriceClassLevelCasts`, `aiseat/heuristic/class_level_casts.go`; arena `heuristic-noclasscasts`) prices such a level row by one firing for each spell of that kind in its hand, at most two a turn over `engineTurns`; an impulsed card at half a card in hand.
4. As decision 7: nothing here is game state.

## Amendment 2026-12-22: a first striker's hit that grows the swing

**Context.** Drana, Liberator of Malakir has flying and first strike, and "whenever Drana deals combat damage to a player, put a +1/+1 counter on each attacking creature you control". The trigger resolves in the first-strike damage step (CR 510.4), so every attacker without first strike deals its regular damage a point bigger. Judged window `judged-dc8e04b7-1840-s2` (#6724, #3615 judged18): a seat on 14 with a 2/2 and a 1/1 lifelinker untapped and no flier. The all-in is lethal only with the counters, so without them the bot read it 4 short and sent Olivia alone at another seat as a two-turn race.

**Decisions.**

1. **`AttackerCounters`** (`attacker_counters`) on a `combat_damage_to_player` row: the +1/+1 counters one firing puts on each attacking creature its controller controls. Drana, Liberator of Malakir declares `{fires: combat_damage_to_player, attacker_counters: 1}`. Refused below 0, without `Fires` and on any other frequency (`checkFires`). `Priced` ignores it, so the card's cast is priced as before.
2. **The heuristic** (`Config.FirstStrikeHitCounters`, `aiseat/heuristic/first_strike_counters.go`; arena `heuristic-nofirststrikecounters`) adds, in every check that asks what its own swing deals (`lethalCombatWith`), the declared counters of each first or double striker in the swing that no blocker can block, times its counter doublers, to each attacker without first strike or double strike, while that swing is still to be declared. A first striker has dealt its damage by then and a double striker's first hit has not had them, so neither is counted bigger.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-22: a draw punisher that hits any target

**Context.** Orcish Bowmasters deals 1 damage to any target whenever an opponent draws a card, except the first in that player's draw step. `drawer_loses_life` would say something untrue: the drawer loses life only if the controller aims there (#6920).

**Decisions** (owner, 2026-12-22).

1. **The row keeps its own shape**: `{fires: opponent_draw, targets: [{slot: 0, damage: 1}]}`. It also fires when Bowmasters enters, which nothing here says.
2. **The heuristic** (`Config.PriceDrawPunishers`) charges the drawing bot that damage as life for each card, the worst of the targets the controller can pick.
3. **It adds no engine yield.** Decision 6 expects one draw a turn from each opponent, which is the draw Bowmasters exempts.
4. As decision 7: nothing here is game state.

## Amendment 2026-12-23: whose deaths a static stops

**Context.** A drain kill sacrifices the bot's board for its death triggers (#6610). Under Rest in Peace nothing dies, and under Hushbringer a death triggers nothing. Both rules are closures in the engine, so the bot read them off the rows' labels with a regular expression, which #7519 forbids and which missed every "exile instead of dying" (Kalitas, Stone of Erech).

**Decisions.**

1. **`game.DeathStop`** (`{Whose, NontokenOnly}`) is metadata on `ReplacementEffect` and `TriggerSuppressor`, as `SelfEntersTapped` is. The engine decides nothing by it. `Whose` is `all`, `opponents` or `yours`, seen from the permanent's controller. It is an upper bound: a narrower filter is not described.
2. **The shared builders set it**: `effects.GraveyardBecomesExile` from its own clauses, `effects.SuppressesDying`, and `OfOpponentsPermanents` narrows it. A card that builds its own replacement declares it beside `AppliesTo`. `TestReplacementsThatStopADeathDeclareIt` runs every catalogued move replacement on a creature's death and fails on one that stops it undeclared. "A creature dealt damage by this permanent this turn" (Kumano, Master Yamabushi) is left undeclared: it would name every creature on the board for the sake of the few it hit.
3. **On the wire** it is `ability_rows[i].stops_deaths`, so it goes when the permanent loses its abilities.
4. A player's hexproof, shroud and protection needed nothing new: `PlayerView.keywords` has them.
5. As decision 7: nothing here is game state.

## Amendment 2026-12-23: the other Class levels

**Context.** #7080: after `becomes_level` and `you_cast`, most Class levels still said nothing. Alchemist's Talent's level 3 fires on a spell paid with Treasure mana, Wizard Class's on a draw, and others return a card, copy a token or are statics, which have no purpose at all.

**Decisions.**

1. **Two frequencies**: `you_draw` (`game.FiresYouDraw`, each card its controller draws) and `opponent_artifact_dies` (`game.FiresOpponentArtifactDies`). A `you_cast` row's `cast_spells` may be `treasure_paid` (`game.CastSpellsTreasurePaid`).
2. **What one firing does**: `DamageEachOpponentCastMV` (a `you_cast` row only), `TargetCounters`, and on a `becomes_level` row `GraveyardReturn` and `CopiesToken`. `checkFires` refuses each elsewhere, and `Priced` ignores them.
3. **A level's statics.** The view reads a gated anthem from its own declaration (ADR 0242) into `level_anthems`, and a land play counted from a level into `level_adds`. A static the catalog cannot read declares its purpose on the level-up row (`effects.LevelUpWithStatic`): Alchemist's Talent's level 2, `TreasureExtraMana`, refused on any other purpose.
4. **Existing payoffs.** Cleric Class's level 2 is a `life_gain_payoff` and Cool but Rude's level 2 a `discard_payoff`, so once the level is reached the readers of those payoffs see them too.
5. **The heuristic** (`Config.PriceClassLevelBoard`, `aiseat/heuristic/class_level_board.go`; arena `heuristic-without:PriceClassLevelBoard`) prices them, each frequency at its low end ([bot.md](../bot.md)).
6. As decision 7: nothing here is game state.

## Amendment 2026-12-23: an opponent's creature dying

**Context.** Yahenni, Undying Partisan's "whenever a creature an opponent controls dies, put a +1/+1 counter on Yahenni" declared nothing. In the bot27 audit (seed 7550107, round 10, seat 3, #7477) a Saproling chumped Edgar Markov, whose first strike killed it. The counter made Yahenni 7/7 before regular damage (CR 510.4, 510.3a), so it survived the 6 damage of a double block and killed both blockers. `death_payoff` would be untrue: it says that the controller's own creatures fire the row, and `death_payoff_any_creature` only widens it.

**Decisions.**

1. **A new frequency, `opponent_creature_dies`** (`game.FiresOpponentCreatureDies`): once for each creature an opponent of its controller controls that dies. **`SourceCounters`** is allowed on such a row, as on a `death_payoff` trigger (#7141). Yahenni, Malakir Cullblade, Slaughter Specialist, Legolas, Counter of Kills and Sephiroth, Planet's Heir declare `{fires: opponent_creature_dies, source_counters: 1}`, Istvan, Butcher of Eln `source_counters: 2`, and Grandmother Ravi Sengir also `life_gain: 1`. The Underworld Fantasy Queen's row, which fires in summer only, declares none.
2. **The heuristic** (`Config.BlockEarlyGrowth`, `aiseat/heuristic/block_early_growth.go`; arena `heuristic-without:BlockEarlyGrowth`) prices a block against an attacker with the counters that the first-strike step's deaths put on it. The frequency adds no engine yield.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-23: an opponent's search, and more kinds of spell

**Context.** Two judged windows of #6696. `judged-2474832b-1063-s2`: Archivist of Oghma ("Whenever an opponent searches their library, you gain 1 life and draw a card") held in hand while an opponent's Harrow was on the stack. `judged-8aa5d3bb-658-s2`: Mulldrifter cast before Vedalken Archmage, whose draw for each artifact spell no row said.

**Decisions.**

1. **A new frequency, `opponent_search`** (`game.FiresOpponentSearch`): once each time an opponent of its controller searches their own library. Archivist of Oghma and Wan Shi Tong, Librarian declare it.
2. **`SearchesLibrary`** (`searches_library`) on an instant's or sorcery's own purpose: its printed instruction is "Search your library …". `Lands` and `Tutors` do not say so. A search only a mode, a condition or an activated ability makes declares nothing. `CheckPurpose` refuses it off the card.
3. **`CastSpells`** also takes `artifact`, `creature`, `enchantment` and `historic` (CR 700.6), and every permanent card whose whole trigger is "Whenever you cast a <kind> spell, draw a card" or "…, create a P/T creature token" declares its `you_cast` row. The coverage tests in `cards/coverage/search_cast_purpose_test.go` hold each declaration to the oracle text.
4. **The heuristic** reads them in `Config.FlashBeforeSearch` (`flash_before_search.go`) and `Config.PriceCastEngines` (`cast_engines.go`).
5. As decision 7: nothing here is game state.

## Amendment 2026-12-23: a punisher on every draw, and reflected damage

**Context.** Two judged windows of #6610 turned on a row that said nothing. Spiteful Visions deals 1 damage to any player who draws, its controller too, so Blood Pact kills a Visions player on 4 life. Wrathful Raptors has each Dinosaur deal the damage it is dealt to any non-Dinosaur target, so a blocker as big as the Dinosaur it blocks saves its controller nothing.

**Decisions.**

1. **`DrawerAnyPlayer`** (`drawer_any_player`) on an `opponent_draw` row with `DrawerLosesLife`: it fires on its controller's draws as well. Spiteful Visions declares `{fires: opponent_draw, drawer_loses_life: 1, drawer_any_player: true}`. Refused without `DrawerLosesLife`. It adds no engine yield, since its controller pays it too; `Config.PriceDrawPunishers` charges it on the bot's own draws whoever controls it.
2. **`ReflectsDamageOf`** (`reflects_damage_of`) on any triggered row, in lowercase: the subtype whose damage the row deals on. Wrathful Raptors declares `dinosaur` and Wrathful Red Dragon `dragon`. It is no frequency, so it needs no `Fires`, and `Priced` ignores it.
3. **The heuristic** reads them in `forced_draw_kill.go` (`Config.ForcedDrawKills`) and `reflected_damage.go` (`Config.ReflectedDamageKills`).
4. As decision 7: nothing here is game state.

## Amendment 2026-12-23: +1/+1 counters put on its source

**Context.** Exemplar of Light draws a card the first time each turn its controller puts +1/+1 counters on it. The row declared nothing, so with that draw unused the bot put Ms. Bumbleflower's free counter on a 7/7 instead (`judged-5faebc87-1510-s3`, #7618).

**Decisions.**

1. **A new frequency, `counters_on_self`** (`game.FiresCountersOnSelf`): once each time one or more +1/+1 counters are put on its source. The row's amounts are what one firing does, and `once_per_turn` caps it as it does any row. Exemplar of Light and Dusk Legion Duelist are `{fires: counters_on_self, draws: 1, once_per_turn: true}`, Pensive Professor the same without the cap. Herd Baloth, Scurry Oak and Basking Broodscale declare their one creature token and its size.
2. **`TokensCounted` on a `your_upkeep` row.** Mycoloth's "create a Saproling for each +1/+1 counter on it" is `{fires: your_upkeep, tokens_counted: source_plus_one_counters}` with its 1/1 body.
3. **The heuristic** (`Config.PriceCounterHosts`, `aiseat/heuristic/counter_hosts.go`) adds one firing to the price of putting a counter there, and a counted upkeep token for each of the bot's next two turns. The card's own cast is priced as before.
4. As decision 7: nothing here is game state.

## Amendment 2026-12-24: a trigger at the beginning of the first main phase

**Context.** Black Market Connections' trigger declared nothing, so the bot cast Garruk's Uprising, which drew nothing, over it (#7654, `judged-56b7c265-707-s3`). It fires at the beginning of its controller's first main phase, which no frequency covered: `your_upkeep` would be untrue of a turn whose upkeep has passed.

Two more windows of #7654 turned on a card that said nothing: Parallel Lives (`judged-7ddcad76-1364-s3`) and Thieving Skydiver kicked for X=4 (`judged-6bcbd4d5-803-s1`). No field could say either. `DoublesPlusOneCounters` and `DoublesTeamCounters` are about counters, `CopiesToken` is one token on a `becomes_level` row, and `LandfallExtraTriggers` is an extra trigger. `Steals` is for instants, sorceries, Auras and a `self_dies` row, `Threatens` lasts a turn, and `EntersDestroys` and `EntersRemovesCreature` leave the permanent with nobody.

**Decisions.**

1. **A new frequency, `your_first_main`** (`game.FiresYourFirstMain`): once at the beginning of each of its controller's first main phases. Such a row may also declare `ControllerLosesLife`, what one firing costs, which is otherwise an any-player activated row's. Black Market Connections declares all three of its bullets and the 6 life they cost, and Four Knocks `draws: 1`, moved from its card. A row that makes mana, or whose amount the board decides, declares none.
2. **The heuristic** (`Config.PriceFirstMainRows`, `aiseat/heuristic/first_main_rows.go`; arena `heuristic-without:PriceFirstMainRows`) prices two firings less their life, and never below nothing.
3. **Two card statements.** `DoublesTokens`, on a card with a Replacement, as decision 4's doubler is, for one that doubles only its controller's tokens. `EntersSteals`, the types an enters trigger takes for good or while its controller controls it, on the card or in `Kicked`, with `EntersStealsUpToX` when X bounds the mana value. `CheckPurpose` refuses them elsewhere and `Priced` ignores them. `Config.PriceTokenDoublers` (`token_doubling.go`) and `Config.PriceEnterSteals` (`enter_steal.go`) read them.
4. As decision 7: nothing here is game state.

## Amendment 2026-12-24: a mill of each opponent, and a sweep's damage to each

**Context.** Two judged windows of #7655 turned on an effect that no field could say. Folio of Fancies' "each opponent mills cards equal to the number of cards in their hand" decked an opponent with 21 cards in hand and 18 in library. Chandra's Ignition deals its counted damage to each opponent as well as each other creature. `target_mills` is one target player's mill, `self_mills` its controller's and `mill_plan` says only that a card wants opponents milled; `damage_each_opponent` is a printed number, and `damages_untargeted_player` has no amount and is not on the wire.

**Decisions.**

1. **`EachOpponentMills`** (`each_opponent_mills`, a printed number) and **`EachOpponentMillsCounted`** (`each_opponent_mills_counted`: `cards_in_their_hand` or `cards_in_your_hand`), on the card or an activated row. Refused elsewhere, together, below zero, or with any other count. `Priced` ignores both.
2. **`Sweep.DamagesOpponents`** (`damages_opponents`): the sweep deals its amount to each opponent too. Refused unless the sweep deals damage, and refused beside a printed amount, which `DamageEachOpponent` already says.
3. **The heuristic** reads them in `decking_mill.go` (`Config.PriceDeckingMills`, `Config.DeckingMillBeforeMain`) and `sweep_opponent_damage.go` (`Config.PriceSweepOpponentDamage`).
4. As decision 7: nothing here is game state.

## Amendment 2026-12-24: another player's upkeep, and what a permanent needs to stay

**Context.** Three judged windows of #7617 turned on a row that said nothing. Ms. Bumbleflower's card went to the opponent with Psychosis Crawler, whose "whenever you draw a card, each opponent loses 1 life" hit the bot (`judged-5f1c08d8-1349-s3`). Scion of Calamity was cast alone into Sheoldred, Whispering One's upkeep edict (`judged-4b9dcb16-1764-s2`). Covetous Dragon was cast with no artifact out, and its own state trigger took it at once (`judged-2c89f2a3-927-s3`).

**Decisions.**

1. **`you_draw` rows.** Psychosis Crawler declares `{fires: you_draw, lose_life_each_opponent: 1}`, Horizon Chimera `life_gain: 1`, The Locust God its Insect with its body, and Niv-Mizzet, the Firemind and Niv-Mizzet, Parun their 1 damage to any target. A "whenever you draw" that puts counters on its source declares none, and neither does Sheoldred, the Apocalypse's "you gain 2 life" yet: the smart pass agreement fixture holds her view.
2. **Two frequencies, `opponent_upkeep` and `each_upkeep`** (`game.FiresOpponentUpkeep`, `game.FiresEachUpkeep`), and **`PlayerSacrifices`** (`player_sacrifices`): one firing has the player whose upkeep it is sacrifice one permanent of that kind. Only `creature` is known. Sheoldred, Whispering One is `opponent_upkeep`; Woebringer Demon and Kuon's Essence are `each_upkeep` (`effects.TriggerUpkeepEdict`). An edict on a narrower class (Call to the Grave's "non-Zombie creature") declares none, since "a creature" would not be true. Refused without one of the two frequencies.
3. **`SacrificedWithout`** (`sacrificed_without`) on a state trigger: the type-line words another permanent of its controller's must hold, or its source is sacrificed. It is no frequency and needs no `Fires`. `effects.SacrificeWhenYouControlNo` and its "no other" form set it from the query the trigger itself reads, so the 22 cards with that clause all declare it.
4. **The heuristic** reads them in `gift_draw_payoffs.go` (`Config.GiftDrawPayoffs`) and `doomed_creatures.go` (`Config.PriceUpkeepEdicts`, `Config.UnsupportedCasts`). None adds an engine yield, and `Priced` ignores the two new fields.
5. As decision 7: nothing here is game state.

## Amendment 2026-12-24: combat counters equal to the source's power

**Context.** Ouroboroid's "at the beginning of combat on your turn, put X +1/+1 counters on each creature you control, where X is this creature's power" declared nothing, so the crack-back read its controller's team at the size it had before combat (#7692, `judged-1023ce24-1342-s0`).

**Decisions.**

1. **`TeamCountersSourcePower`** (`team_counters_source_power`) on a `your_combat` row: the counters it puts on each creature its controller controls are its source's power. `TeamCounters` is then zero, since no printed number would be true, and the two are refused together. Ouroboroid declares it. Hollowhenge Huntmaster declares `{fires: your_combat, team_counters: 2}`. A row that waits for a condition or a payment (Loyal Guardian, Nalia de'Arnise, Sentry Bot, Guiding Hydra, Overseer of Vault 76) declares neither.
2. **The heuristic reads both in an opponent's next swing** (`Config.CrackBackCombatCounters`, `crack_back_combat.go`), through the counter doublers its controller declares. Point 3 of the 2026-12-21 amendment on `your_combat` still holds for the bot's own casts and copies: `team_counters_source_power` is not priced there.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-24: life for an opponent's creature dying

**Context.** Sangromancer's "whenever a creature an opponent controls dies, you may gain 3 life" declared nothing, so `Config.BlockDeathTriggers` did not count the life-gain event a chump hands the attacker (#7692). The Meathook Massacre's "whenever a creature an opponent controls dies, you gain 1 life" declared a `DeathPayoff`, which its controller's own creatures fire.

**Decisions.**

1. **`opponent_creature_dies` rows declare their `LifeGain`**: Sangromancer 3, Kamber, the Plunderer 1 (with `Tokens` 1 for its Blood), The Meathook Massacre 1 in place of its `DeathPayoff`. No new field.
2. **`Config.BlockDeathTriggers` reads such a row** (`block_death_triggers.go`) on the death of any creature its controller doesn't control. Every other reader of death triggers asks for `DeathPayoff` or for its own frequency, and none reads these rows.

## Amendment 2026-12-24: a hit's drain counted from the graveyard

**Context.** Black Widow, Daring Operative's hit makes each opponent lose life equal to the creature cards in her controller's graveyard. The row declared nothing, so the bot cast Morbid Bloom on one of those cards before an attack nobody could block, and drained 2 where it could drain 3 (`judged-83f374c6-1536-s0`, #7631). No field said it: `LoseLifeEachOpponent` is a printed number, `LoseLifeEachOpponentX` the announced X, `DevotionDrain` an enters effect counted in devotion, `LifeLossPerControlled` a target player's loss counted in permanents, and `SizeCounts` a creature's size.

**Decisions.**

1. **`LoseLifeEachOpponentCounted`** (`lose_life_each_opponent_counted`) on a `combat_damage_to_player` row names what is counted, as `DrawsCounted` does for a draw. Its one value is `creature_cards_in_your_graveyard`. Black Widow declares `{fires: combat_damage_to_player, lose_life_each_opponent_counted: creature_cards_in_your_graveyard}`. Refused on any other row, for an unknown count, and beside a printed `LoseLifeEachOpponent`. `Priced` ignores it, and it adds no engine yield.
2. **The heuristic** (`Config.GraveyardDrainFirst`, `aiseat/heuristic/graveyard_drain_first.go`; arena `heuristic-without:GraveyardDrainFirst`) makes a cast that takes a creature card out of the bot's graveyard wait for the second main phase while an attacker that counts those cards, by this row or by `SizeCounts`, is about to connect.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-24: a permanent that untaps what enters tapped

**Context.** With five mana, Amulet of Vigor, Cultivate and Merrow Reejerey, the bot passed: Cultivate's land enters tapped, and the turn plan did not know the Amulet untaps it (`judged-854d4654-624-s1`, #7631). The Amulet's row reached the bot as the label "Untap it". No field said it: `LandsUntapped` is what a spell's own text does with the lands it finds, `LandEntry` a land's own entry, and `RefundsLands` a spell's untap of lands already there.

**Decisions.**

1. **`UntapsTappedEntries`** (`untaps_tapped_entries`) names what its controller has enter tapped that is untapped at once. `permanents` goes on a triggered row, and Amulet of Vigor declares it. `lands` goes on the card of a permanent with a Replacement that has them enter untapped: Horizon Explorer, The Wandering Minstrel, Vigorous Farming and Warp Speed. Any other place or value is refused. `Priced` ignores it.
2. **Three cards say nothing**, because it is not always so. Tiller Engine's untap is one of two modes. Archelos, Lagoon Mystic does it only while untapped. Spelunking does it for a tapland only if its controller applies it after the land's own replacement (CR 616.1), and the bot takes the listed order, which applies Spelunking first and leaves the land tapped.
3. **The heuristic** (`Config.CountUntappedEntries`, `aiseat/heuristic/tapped_entries.go`; arena `heuristic-without:CountUntappedEntries`) counts one mana this turn for each land that a cast puts onto the battlefield tapped, reads a tapland as a land drop that enters untapped, and searches for the land that casts a card now. Several such permanents still make one mana of a land. The land's mana is coloured only when every basic the bot shows makes that colour.
4. As decision 7: nothing here is game state.

## Amendment 2026-12-24: an attack trigger per player, a power floor and counted damage

**Context.** Two judged windows of #7638 turned on attack rows that declared nothing. Bitter Work draws once for each player its controller attacks with a creature of power 4 or greater: `you_attack` would pay once and for a 1/1, `creature_attacks` for every creature. Giggling Skitterspike deals its power to each opponent, and `DamageEachOpponent` holds only a printed number.

**Decisions.**

1. **A new frequency, `you_attack_player`** (`game.FiresYouAttackPlayer`): once each combat for each player its controller attacks. An attack at a planeswalker fires nothing. Horizon Explorer declares `{fires: you_attack_player, tokens: 1}` and Soaring Lightbringer its 1/1 Glimmer.
2. **`AttackerMinPower`** (`attacker_min_power`): the power an attacker needs to fire the row, refused on any row but `you_attack` and `you_attack_player`. Bitter Work declares 4 with `you_attack_player`, and Jolene, Plundering Pugilist 4 with `you_attack`. It is not `DrawsAtPower`, which splits what a `creature_enters` row does and covers draws only. Not an amount, so `Priced` ignores it.
3. **Counted damage to each opponent**, on a `self_attacks` row only and never beside `DamageEachOpponent`: `DamageEachOpponentPower` (Giggling Skitterspike) and `DamageEachOpponentPerType`, a lowercase subtype its controller's permanents are counted by, as `TokensPerControlled` counts tokens (Dáin of the Ancient Halls `dwarf`, Eivor, Battle-Ready `equipment`). `Priced` ignores both.
4. **The heuristic** reads them with `Config.AttackRowConditions` (`attack_row_conditions.go`) and `Config.AttackCountedDamage` (`attack_counted_damage.go`).
5. As decision 7: nothing here is game state.

## Amendment 2026-12-24: a manifest for each colorless creature spell

**Context.** Ugin's Mastery's "whenever you cast a colorless creature spell, manifest the top card of your library" declared nothing, so the bot priced the card as any castable four-mana permanent. In `judged-45586775-1547-s1` it kept it on top of its library with a surveil, in a deck where one of the twelve nonland cards it had seen was a colorless creature (#7331). The owner approved one new field for it on 2026-12-24.

**Decisions.**

1. **`Manifests`** (`manifests`) on a row with `Fires`: the cards one firing manifests from the top of its controller's library (CR 701.40a). `Tokens` would be untrue, because a manifested card is no token. `CheckPurpose` refuses it without `Fires` and below zero.
2. **`CastSpells`** also takes `colorless_creature`. Ugin's Mastery declares `{fires: you_cast, cast_spells: colorless_creature, manifests: 1}`; `cards/coverage/search_cast_purpose_test.go` holds it to the oracle text. Its attack trigger declares nothing. Other cards that manifest declare nothing yet.
3. **The heuristic** counts a manifest as a vanilla 2/2 wherever it prices a cast engine's firing (`castFiring`), and reads how rare the kind is in `Config.RareCastEngines` (`rare_cast_engine.go`).
4. As decision 7: nothing here is game state.

## Amendment 2026-12-24: a surveil, and what it grows

**Context.** With {U}{U} open after combat and no other use for it, the bot held Mission Briefing beside Mirko, Obsessive Theorist and Dimir Spybug (`judged-5581fc41-1075-s0`, #7150). Nothing on the wire said that the spell surveils, or that a surveil grows either creature.

**Decisions.**

1. **A new frequency, `you_surveil`** (`game.FiresYouSurveil`): once each time its controller surveils, however many cards. Mirko, Dimir Spybug and Thoughtbound Phantasm are `{fires: you_surveil, source_counters: 1}` (`effects.GrowsWheneverYouSurveil`). The other "whenever you surveil" cards do something else, or ask for a payment, and declare nothing.
2. **`Surveil`** (`surveil`) on an instant's own purpose: the cards it surveils as it resolves. The untargeted instants that always surveil a printed number declare it. A sorcery declares none: the bot has no later window to hold it for. `CheckPurpose` refuses it off the card, and `Priced` ignores it.
3. **The heuristic** reads both in `Config.SurveilGrowsBoard` (`aiseat/heuristic/surveil_growth.go`), in the bot's own main phase and only with mana nothing else can use. Neither adds an engine yield.
4. As decision 7: nothing here is game state.

## Amendment 2026-12-24: an opponent losing life, and the loop it closes

**Context.** Exquisite Blood's "whenever an opponent loses life, you gain that much life" declared nothing. Beside Sanguine Bond, which declares `{fires: life_gain, lose_life_that_much}`, it is a loop that drains every opponent of its controller as soon as one loses life. In the bot76 audit (#8011, seed 7610607) the bot cast Day of Judgment into Syr Konrad beside both halves, and the loop that Konrad's 1 damage started killed it from 14 life.

**Decisions.**

1. **A new frequency, `opponent_loses_life`** (`game.FiresOpponentLosesLife`): once for each life-loss event of an opponent of its controller, damage included. Also **`GainLifeThatMuch`** (`gain_life_that_much`): its controller gains as much life as that opponent lost. It is refused unless `Fires` is `opponent_loses_life`, and on its own it is enough for the row to declare something. Exquisite Blood and Bloodthirsty Conqueror declare `{fires: opponent_loses_life, gain_life_that_much}`.
2. **The heuristic reads both halves together** (`Config.DrainLoopLethal`, `drain_loop.go`). It refuses a sweep whose deaths make any player except the loop seat lose life. It prices removal at a half, and a counter at the half that completes the loop, at no less than `LethalClockFloor`. No engine yield reads the new row, and `Priced` ignores both fields.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-25: the life an upkeep row costs

**Context.** Phyrexian Arena's "at the beginning of your upkeep, you draw a card and lose 1 life" declared nothing, so the bot priced it as a bare enchantment (+0.90). In bot110's precon games (#8168, seed 11000402) it lost round 4 to Zulaport Cutthroat → Theater of Horrors (+4.48), and in 19 windows it was cast 4 times. `your_upkeep` already says how often it fires. Nothing could say the life a firing costs: `ControllerLosesLife` was allowed on a trigger only for `your_first_main`.

**Decisions.**

1. **`ControllerLosesLife` on a `your_upkeep` row** is what one firing costs its controller, as on a `your_first_main` row. Phyrexian Arena declares `{fires: your_upkeep, draws: 1, controller_loses_life: 1}`. The Indomitable and Bident of Thassa declare `{fires: combat_damage_to_player, draws: 1}`. That is a floor, since each draws for every creature that connects.
2. **The heuristic** (`Config.PriceUpkeepLifeRows`, `aiseat/heuristic/upkeep_row_life.go`; arena `heuristic-without:PriceUpkeepLifeRows`) prices such a row over the engine window, less its life on `LifeCostValue`'s curve, and never below nothing. Off, such a row yields nothing, as before it was declared. An upkeep row that costs no life is priced as before.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-25: an opponent's nontoken creature dying

**Context.** Overseer of the Damned's "whenever a nontoken creature an opponent controls dies, create a tapped 2/2 black Zombie" declared nothing, and `opponent_creature_dies` would count a token's death too. In data96's games (#8305, seed 9696403, round 12) the bot cast Toxic Deluge for 6 at 9 life into it. Heuristic2 got four Zombies from the deaths of its opponents' nontoken creatures, and they killed the bot on 3 the next round.

**Decisions.**

1. **A new frequency, `opponent_nontoken_creature_dies`** (`game.FiresOpponentNontokenCreatureDies`): once for each nontoken creature an opponent of its controller controls that dies. It is `opponent_creature_dies` without the tokens, as `your_nontoken_creature_dies` is for its controller's side. Overseer of the Damned declares `{fires: opponent_nontoken_creature_dies, tokens: 1, creature_tokens: 1, creature_token_power: 2, creature_token_toughness: 2}`.
2. **The heuristic** (`Config.PriceSweepOpposingDeathTokens`, `aiseat/heuristic/sweep_opposing_tokens.go`; arena `heuristic-without:PriceSweepOpposingDeathTokens`) gives each seat a sweep's price the creature tokens its `opponent_creature_dies` and `opponent_nontoken_creature_dies` rows make from the sweep's deaths, times its `death_extra_triggers`. It refuses a sweep that leaves the bot no creature when one live opponent's new tokens, with that seat's survivors, have the power to deal the bot the life it has left. The combat readers of `opponent_creature_dies` don't read the new frequency.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-26: any player's nontoken creature dying, at a cost

**Context.** Life Insurance's "Whenever a nontoken creature dies, you lose 1 life and create a Treasure token" declared nothing, and no frequency fired on any player's nontoken creature. In judged89's games (#8441, seed 8909301, round 14) the bot was on 8 life with a lethal 12/12 flier on board. It cast Toxic Deluge for 6, and its own Life Insurance took 1 life for each of the seven nontoken creatures that died. The bot died on its own turn. `sweepDrainCost` (#6712) reads only the opponents' drains.

**Decisions.**

1. **A new frequency, `nontoken_creature_dies`** (`game.FiresNontokenCreatureDies`): once for each nontoken creature that dies, whoever controls it. Such a row may declare `ControllerLosesLife`, what one firing costs its controller, as a `your_upkeep` or `your_first_main` row may. `effects.Register` still refuses it on any other triggered row. Life Insurance declares `{fires: nontoken_creature_dies, controller_loses_life: 1}` and leaves its Treasure undeclared.
2. **The heuristic** (`Config.PriceSweepOwnDeathLoss`, `aiseat/heuristic/sweep_own_death_loss.go`; arena `heuristic-without:PriceSweepOwnDeathLoss`) charges a sweep the life the bot's own such rows take for each nontoken creature it kills, times the bot's `death_extra_triggers`, at `LifeCostValue`. It refuses a sweep when that loss, with the X paid in life and the opponents' drains, would take the bot below `LifeFloor`.
3. As decision 7: nothing here is game state.

## Amendment 2026-12-28: what an opponent's entering creature costs it

**Context.** Blood Seeker's "Whenever a creature an opponent controls enters, you may have that player lose 1 life" declared nothing, and neither did Suture Priest's second ability. In a bot-only game (#9415, seed 9400001, turn 10) the bot was on 1 life under a Blood Seeker, cast Gonti, Canny Acquisitor and died.

**Decisions.**

1. **A new frequency, `opponent_creature_enters`** (`game.FiresOpponentCreatureEnters`): once for each creature that enters under the control of an opponent of its controller. Its row declares **`EntererLosesLife`** (`enterer_loses_life`), what that opponent loses, damage included. A "you may" is declared too: its controller takes it when it kills. Blood Seeker, Suture Priest and Gideon the Oathless declare 1.
2. **`EntererAnyPlayer`** (`enterer_any_player`) widens the row to every other creature, its controller's too: Rampaging Ferocidon and Poisonbelly Ogre. Refused without `EntererLosesLife`.
3. **No yield.** `Priced` ignores both fields and no engine yield reads them, so the cards themselves are priced as before.
4. **The heuristic** (`Config.RefuseFatalEntries`, `aiseat/heuristic/entry_punisher.go`; arena `heuristic-without:RefuseFatalEntries`) refuses a move whose creatures set off enough of these rows to take the bot's last life. A loss the bot survives costs the move nothing.
5. As decision 7: nothing here is game state.
