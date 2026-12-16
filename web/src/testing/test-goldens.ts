import type { Spec } from "../api.gen";
import expire from "../../../internal/ui/testdata/api/spec-expire.json";
import legacy from "../../../internal/ui/testdata/api/spec-legacy.json";
import rotate from "../../../internal/ui/testdata/api/spec-rotate.json";

// The answers of the API for the fixture project of internal/ui, which the Go
// tests keep equal to what the server answers.
export const goldens = {
  expire: expire as Spec,
  rotate: rotate as Spec,
  legacy: legacy as Spec,
};

// copy gives a spec that a test may change without changing the golden.
export function copy(spec: Spec): Spec {
  return structuredClone(spec);
}
