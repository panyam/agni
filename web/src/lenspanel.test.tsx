// @vitest-environment jsdom
import { describe, expect, it, vi } from "vitest";
import { emptyLens } from "./lens.js";
import { lensControlIsland } from "./lenspanel.jsx";

describe("the lens control", () => {
  it("offers the keys, shows the legend, and hands a choice on", () => {
    const onChoose = vi.fn();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const lens = lensControlIsland(el, null, { onChoose });
    lens.island.activate();
    lens.view.setState({
      ...emptyLens(),
      keys: [{ key: "domain", values: 2 }, { key: "role", values: 3 }],
      key: "domain",
      legend: [{ label: "io", color: "#e69f00", nets: 1 }, { label: "claims disagree", color: "#222222", nets: 1 }],
    });
    const options = [...el.querySelectorAll("option")].map((o) => o.textContent);
    expect(options).toEqual(["nothing", "domain (2)", "role (3)"]);
    expect([...el.querySelectorAll(".lens-row")].map((r) => r.getAttribute("data-value"))).toEqual(["io", "claims disagree"]);
    expect(el.querySelector(".lens-swatch-hatch")).not.toBeNull();
    const select = el.querySelector("select")!;
    select.value = "role";
    select.dispatchEvent(new Event("change", { bubbles: true }));
    expect(onChoose).toHaveBeenCalledWith("role");
  });
});
