import type { QueryClient } from "@tanstack/react-query";
import { redirect } from "@tanstack/react-router";
import type { Spec } from "../api.gen";
import { specQuery } from "../api/queries";
import { entryOf, locks, recordKinds, type RecordKind, type View } from "../domain/facts";
import { idOf, type SpecParams } from "./context";

// readable is the record Read opens on: the requirements, which every spec
// starts from, or the first record that exists without them.
export function readable(spec: Spec): RecordKind {
  const exists = (kind: RecordKind) => spec.records[kind].state !== "absent";
  return exists("requirements") ? "requirements" : (recordKinds.find(exists) ?? "requirements");
}

// guard sends an address that names a locked view to the entry of the spec,
// where the notice of the locks stands, with the address that named no view
// when one led there. The spec route read the spec before.
export function guard(client: QueryClient, params: SpecParams, view: View, nowhere?: string) {
  const spec = client.getQueryData(specQuery(idOf(params)).queryKey);
  if (!spec || !locks(spec)[view]) {
    return;
  }
  const { month, day } = params;
  const state = nowhere ? { nowhere } : {};
  if (entryOf(spec) === "read") {
    throw redirect({
      to: "/specs/$month/$day/read/$record",
      params: { month, day, record: readable(spec) },
      state,
      replace: true,
    });
  }
  throw redirect({ to: "/specs/$month/$day", params: { month, day }, state, replace: true });
}
