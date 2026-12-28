# A flicker costs the counters and Auras it drops (#8223)

**`Config.OwnFlickerChargesLoss`** (`aiseat/heuristic/flicker_loss.go`;
without it: `heuristic-without:OwnFlickerChargesLoss`).

**What was wrong.** A flickered permanent comes back as a new object (CR 400.7).
`ownFlickerValue` (`flicker_picks.go`) priced what a flicker gains, a save from
the stack or an enters trigger again, with the permanent as it stands, and charged
nothing for what does not come back.

**What it does now.** A declared flicker of the bot's own nontoken permanent is
charged:

- for a creature, `Power + Toughness` for each +1/+1 counter, less the same for
  each -1/-1 counter, which it sheds;
- the whole creature instead, when it has +1/+1 counters and its toughness without
  them and without its attachments is 0 or less (Hangarback Walker, Walking
  Ballista): it comes back and dies;
- each of the bot's own Auras on it, as the card it is.

The charge comes off a save, a repeated enters trigger and the flat own-permanent
price alike. A save is the chance of losing the permanent times its value, and the
counters are gone either way, so they come off in full.

**Equipment** is `Config.FlickerChargesEquipment`'s
([#8372](8372-a-flicker-costs-the-equipment-it-drops.md)), charged by its equip
cost and once: this switch reads an Equipment only for the toughness it grants. Both
find the attachments with `state.attachedTo`.

**Planeswalkers** come back with their printed loyalty (CR 306.5b). With
**`Config.OwnFlickerResetsLoyalty`** (same file) the loyalty above it is a cost and
the loyalty below it a gain, so a walker on 1 is the one to flicker.

**Which cards declare it.** A flicker is priced only when its target entry says so
(`effects.FlickersTarget`, or `effects.FlickersItsTarget` around a trigger). The
triggers (Restoration Angel, Felidar Guardian, Soulherder, Conjurer's Closet,
Thassa, Displacer Kitten and others), Brago's "any number of target nonland
permanents", the activated ones (Emiel, Aminatou's -1) and most spells now do.

**Tapped rocks and lands.** They come back untapped, so on the bot's own turn, before
the end step, a trigger's pick of one keeps the flat own-permanent price
(`flickerUntaps`, `own_flicker_gain.go`): Brago takes the tapped Sol Ring and leaves
Soulherder's counters. A spell gets nothing for it, or Ghostly Flicker would be cast
on two tapped lands.

**"You may".** Such a trigger takes its target as it goes on the stack, even when
every legal one loses something, and the "may" is asked as it resolves. That prompt
was a flat yes. With **`Config.DeclineOwnFlicker`** (`own_flicker_prompt.go`) the
flicker is priced again there and declined below zero. `state.asked` keeps the
trigger from counting as an answer already made, so a removal spell under it still
makes it a save.

**Not covered.** Other kinds of counters are not charged. The cards that return the
pick with something added still declare nothing: a +1/+1 counter (Daydream, Lilysplash
Mentor, Planar Incision, Spaceshift), a shield (Brokers' Safeguard), Gilraen's
counters, The Neutrinos' attack, and Gandalf, Shadow's Foe, whose lands set off his
own landfall. Neither are flickers that
return at a later step: Venser, the Sojourner's +2 is #8029's. Escape Protocol and
Quantum Entanglement flicker from a reflexive trigger, which has no row to declare
on. A flicker's worth to other triggers that watch creatures enter or leave
(Soulherder's own counter) is not counted.

The measurement, and why the issue's own window is not a suite position:
[8223-a-flicker-costs-the-counters-and-auras-it-drops.md](../bot-measurements/8223-a-flicker-costs-the-counters-and-auras-it-drops.md).
