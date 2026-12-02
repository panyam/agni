// A board's stack comes in two halves, as its layers do (agni issue 2051). GetBoardLayers' stack_data
// is the stack as the board file reads, cached by the geometry's key. GetBoardKeys' stack_keys is
// what the schematic adds, each body's class and colour and each drill's nets under the schematic's
// names. joinStack puts them back together, as render.JoinStack does on the server.

import type { BoardStackKeys, BoardStackView } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";

// joinStack is view with keys put back: each body takes its entry's part class and colour, and each
// drill span takes its entry's nets when the entry holds any. view itself is not changed. With no
// keys it answers view as it is.
export function joinStack(view: BoardStackView | undefined, keys: BoardStackKeys | undefined): BoardStackView | undefined {
  if (!view || !keys) return view;
  return {
    ...view,
    bodies: view.bodies.map((b, i) => {
      const k = keys.bodies[i];
      return k ? { ...b, partClass: k.partClass, color: k.color } : b;
    }),
    drills: view.drills.map((sp, i) => {
      const nets = keys.drills[i]?.net ?? [];
      return nets.length > 0 ? { ...sp, net: nets } : sp;
    }),
  };
}
