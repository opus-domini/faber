import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { linkedBy, waitingIn } from "./attention";

describe("what a spec leaves open", () => {
  it("counts the open items of each milestone and the final checks apart", () => {
    const waiting = waitingIn(goldens.expire);
    expect(waiting.milestones).toEqual([{ id: "M02", open: 2 }]);
    expect(waiting.final).toBe(2);
  });

  it("waits for the points of a research that no item answers", () => {
    expect(waitingIn(goldens.expire).points).toEqual([]);
    expect(waitingIn(goldens.rotate).points.map(({ id }) => id)).toEqual(["REC-02", "REC-04"]);
  });

  it("waits for a question without an answer, and never for a decision or an old draft", () => {
    expect(waitingIn(goldens.expire).choices).toEqual([]);
    const spec = copy(goldens.expire);
    const [question, decision] = spec.records.requirements.choices;
    decision!.state = "historical";
    for (const state of ["open", "delegated", "deferred", "pending"]) {
      question!.state = state;
      expect(waitingIn(spec).choices.map(({ choice }) => choice.id)).toEqual(["Q-01"]);
    }
  });
});

it("counts once a rule that names a declaration twice", () => {
  const spec = copy(goldens.expire);
  const link = (relation: string, id: string) => ({ relation, id, line: 1 });
  spec.records.requirements.scope_links = {
    "RISK-01": [link("Checks", "FR-01"), link("Mitigates", "FR-01"), link("Checks", "FR-01")],
  };
  expect(linkedBy(spec, "RISK-01", "Checks")).toEqual(["FR-01"]);
  expect(linkedBy(spec, "RISK-02", "Checks")).toEqual([]);
});
