import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { selectPlan } from "./selection";

describe("plan selection", () => {
  const spec = goldens.expire;

  it("opens the first unchecked item, or the first marked item in a complete milestone", () => {
    expect(selectPlan(spec, { m: "M02" }).opened?.id).toBe("M02.VAL01");
    expect(selectPlan(spec, { m: "M01" }).opened?.id).toBe("M01.TASK01");
  });

  it("opens where work is left when the address names no milestone", () => {
    const opened = (marked: (id: string) => boolean) => {
      const plan = copy(spec);
      for (const item of plan.records.plan.items.concat(plan.records.plan.final)) {
        item.checked = marked(item.id);
      }
      return selectPlan(plan, {}).opened?.id;
    };
    expect(selectPlan(spec, {}).opened?.id).toBe("M02.VAL01");
    expect(opened((id) => !id.startsWith("FINAL"))).toBe("FINAL01");
    expect(opened(() => true)).toBe("M01.TASK01");
    expect(opened(() => false)).toBe("M01.TASK01");
  });

  it("keeps a linked item outside the filter and prefers its milestone to the one in the URL", () => {
    const choice = selectPlan(spec, { m: "M99", item: "M01.TASK01", filter: "reopened" });
    expect(choice.selected.milestone).toBe("M01");
    expect(choice.missingMilestone).toBeUndefined();
    expect(choice.selected.visible.map((item) => item.id)).toEqual(["M01.VAL01"]);
    expect(choice.implicit).toBe(false);
    expect(choice.opened?.id).toBe("M01.TASK01");
  });

  it("leaves no detail when the filter matches nothing and opens final checks by ID", () => {
    expect(selectPlan(spec, { m: "M01", filter: "open" }).opened).toBeUndefined();
    const checks = selectPlan(spec, { m: "final" });
    expect(checks.selected.rows).toEqual(spec.records.plan.final);
    expect(checks.opened?.id).toBe("FINAL01");
  });

  it("reports both missing IDs and opens where work is left", () => {
    const choice = selectPlan(spec, { m: "M99", item: "M99.TASK02" });
    expect(choice.missingItem).toBe("M99.TASK02");
    expect(choice.missingMilestone).toBe("M99");
    expect(choice.selected.milestone).toBe("M02");
    expect(choice.implicit).toBe(true);
  });
});
