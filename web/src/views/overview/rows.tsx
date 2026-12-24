export const overviewRow =
  "flex min-h-target items-center gap-x-3 gap-y-1 py-2 text-sm text-ink hover:bg-hover";

// The frame of a panel that shares one frame with the parts beside it, which
// draws the lines between them.
export const part = "min-w-0 bg-panel";

// A strip gives its parts equal columns where they fit, and is a list under
// that. A cell holds the lines of one part.
export const strip =
  "grid divide-line @max-7xl:divide-y @7xl:auto-cols-fr @7xl:grid-flow-col @7xl:divide-x";

export const stripCell =
  "flex h-full min-h-target flex-wrap content-start items-baseline gap-x-3 gap-y-1 px-4 py-3 text-sm text-ink hover:bg-hover";
