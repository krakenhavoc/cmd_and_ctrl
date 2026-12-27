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

**Not covered.** Loyalty and other counters are not charged. Neither is a flicker
whose pick declares nothing: Brago, King Eternal's trigger, Venser, the Sojourner's
+2 and Restoration Angel's trigger still price their picks flat. Those are most of
#8223's evidence, and #8029's open remainder.

The measurement, and why the issue's own window is not a suite position:
[8223-a-flicker-costs-the-counters-and-auras-it-drops.md](../bot-measurements/8223-a-flicker-costs-the-counters-and-auras-it-drops.md).
