// aria-description (WAI-ARIA 1.3) is not in Svelte's own attribute types yet.
import "svelte/elements";

declare module "svelte/elements" {
  interface AriaAttributes {
    "aria-description"?: string | undefined | null;
  }
}
