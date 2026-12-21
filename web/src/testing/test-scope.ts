import type { Spec } from "../api.gen";
import { copy, goldens } from "./test-goldens";

// scoped is the fixture spec with two goals and two risks: the first of each
// is linked, and the second is not.
export function scoped(): Spec {
  const spec = copy(goldens.expire);
  const { requirements } = spec.records;
  requirements.scope = [
    { id: "G-01", kind: "G", line: 9, text: "Free the seats nobody paid for.", responses: [] },
    { id: "G-02", kind: "G", line: 10, text: "Tell the guest first.", responses: [] },
    {
      id: "RISK-01",
      kind: "RISK",
      line: 42,
      text: "A slow sweep frees a paid seat.",
      responses: [
        { kind: "Mitigation", line: 43, text: "Lock the seat first.", targets: ["FR-02"] },
        { kind: "Check", line: 44, text: "Pay during a sweep.", targets: ["AC-02"] },
      ],
    },
    { id: "RISK-02", kind: "RISK", line: 45, text: "The clock moves.", responses: [] },
  ];
  requirements.scope_links = {
    ...requirements.scope_links,
    "G-01": [
      { relation: "Supported by", id: "FR-01", line: 19 },
      { relation: "Supported by", id: "NFR-01", line: 22 },
    ],
    "AC-02": [{ relation: "Checks", id: "RISK-01", line: 44 }],
    "RISK-01": [
      { relation: "Mitigated by", id: "FR-02", line: 43 },
      { relation: "Checked by", id: "AC-02", line: 44 },
    ],
  };
  return spec;
}
