// @vitest-environment jsdom
import { describe, it, expect } from "vitest";
import { projectBarIsland } from "./projectbar.jsx";
import { type ProjectState, emptyProject, NO_PROJECT_LABEL } from "./project.js";

function mount(over: Partial<ProjectState> = {}) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  const bar = projectBarIsland(el, null);
  bar.island.activate();
  bar.view.setState({ ...emptyProject(), ...over });
  return { el, setState: bar.view.setState };
}

const inProject: Partial<ProjectState> = {
  project: "projects/gateway",
  title: "Sample Board",
  design: "projects/gateway/designs/gateway",
  entry: "mount://m/d/gateway.edn",
};

describe("projectBar", () => {
  // The bar names no project, offers no built-in-catalog toggle and says nothing about a companion
  // file (agni issue 2573). It shows only a resolution failure.
  it("shows nothing for a resolved design, in a project or in none, or opened as a companion", () => {
    for (const over of [inProject, {}, { ...inProject, plain: true }, { ...inProject, namedIsEntry: false }]) {
      const { el } = mount(over);
      expect((el.querySelector(".projbar") as HTMLElement).hidden, JSON.stringify(over)).toBe(true);
      expect(el.textContent, JSON.stringify(over)).toBe("");
      expect(el.textContent).not.toContain(NO_PROJECT_LABEL);
      document.body.replaceChildren();
    }
  });

  it("shows a resolution failure inline", () => {
    const { el } = mount({ error: "mount m is not configured" });
    expect(el.querySelector(".projbar-error")?.textContent).toBe("mount m is not configured");
    expect((el.querySelector(".projbar") as HTMLElement).hidden).toBe(false);
  });
});
