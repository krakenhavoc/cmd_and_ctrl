// A player's coolness (Rainbow Dash, S82 #5458): PlayerView.coolness, a
// percentage, absent at 0%. Not a counter. The seat chip's hover says what
// it does in plain words.

/** The coolness at which Sonic Rainboom does something. */
export const FULLY_COOL = 100;

/** The hover text for a seat's coolness chip. Empty at 0%. */
export function coolnessTitle(coolness: number): string {
  if (coolness <= 0) return "";
  if (coolness >= FULLY_COOL) {
    return `${coolness}% cool. At least 100% cool: Sonic Rainboom adds five mana and draws a card.`;
  }
  return `${coolness}% cool. 20% cooler whenever a creature with flying or haste attacks.`;
}
