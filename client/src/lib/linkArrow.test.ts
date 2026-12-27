// .link-arrow draws its own arrow (app.css, ::after). A link that also has
// one in its text shows two: "Start a draft \u2192 \u2192".

import { describe, expect, it } from "vitest";

const sources = import.meta.glob("../**/*.svelte", {
  query: "?raw",
  import: "default",
  eager: true,
}) as Record<string, string>;

describe(".link-arrow", () => {
  it("has no second arrow in the link's text", () => {
    const links = Object.entries(sources).flatMap(([file, source]) =>
      [...source.matchAll(/<a\s[^>]*class="link-arrow[^>]*>[\s\S]*?<\/a/g)].map((m) => [
        file,
        m[0],
      ]),
    );
    expect(links.length).toBeGreaterThan(5);
    expect(links.filter(([, link]) => link!.replaceAll("=>", "").includes("\u2192"))).toEqual([]);
  });
});
