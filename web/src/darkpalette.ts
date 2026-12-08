// The colours DarkStyle draws in place of DefaultStyle's (agni issue 2179). The server renders every
// sheet in DefaultStyle, and a dark page draws it as DarkStyle would, with no new fetch. This is
// core/render/testdata/darkpalette.json as a module, and darkpalette.test.ts holds the two equal.
// Text maps through text first, since DefaultStyle's annotation text and free graphics share
// #333333 and DarkStyle parts them.
export const DARK_PALETTE: { geometry: Readonly<Record<string, string>>; text: Readonly<Record<string, string>> } = {
  geometry: {
    "#00a2a2": "#00c2c2",
    "#00c7de": "#26e9ff",
    "#02c2bb": "#02ffee",
    "#0a7d2c": "#4ade80",
    "#1a4de0": "#60a5fa",
    "#222222": "#e5e5e5",
    "#2f7d3b": "#3f9a4c",
    "#333333": "#bbbbbb",
    "#4a4f57": "#5b616b",
    "#8a6d3b": "#b0895a",
    "#8a8a8a": "#9aa0a6",
    "#9aa0a6": "#c0c6cc",
    "#a7adb5": "#8b919a",
    "#b59a5b": "#c9ae6e",
    "#c1b61b": "#f2eda1",
    "#d42020": "#f87171",
    "#dd1111": "#f87171",
    "#fdf6d0": "#1a1a1a",
    "#fdfdfb": "#111111",
    "#fffef8": "#1a1a1a",
  },
  text: {
    "#1560bd": "#7aa2f7",
    "#2a7d5a": "#5eead4",
    "#333333": "#dddddd",
    "#555555": "#aaaaaa",
    "#8a6d3b": "#b0895a",
  },
};
