import { useParams, useSearch } from "@tanstack/react-router";
import { Notice } from "../../components/notice";
import { locks, recordKinds, type RecordKind } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { LockNotice } from "../../spec/locks";
import { RecordBody } from "./record-body";
import { RecordNavigation } from "./record-navigation";

function isRecordKind(name: string): name is RecordKind {
  return (recordKinds as readonly string[]).includes(name);
}

// Read shows each record in full, with an outline of its headings and its
// source on request. A diagnostic and every reference to a line lead to it.
export function Read() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { record } = useParams({ from: "/specs/$month/$day/read/$record" });
  const search = useSearch({ from: "/specs/$month/$day/read/$record" });
  const kind = isRecordKind(record) ? record : "requirements";
  const document = spec.records[kind];
  useTitle(`${kind}.md`, l.read, spec.title);
  const missingLine =
    search.line !== undefined && search.line > document.lines ? search.line : undefined;
  // A line past the end of the record leaves every block unselected.
  const line = missingLine === undefined ? search.line : undefined;
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.read}
      </h2>
      {locks(spec).overview && <LockNotice spec={spec} />}
      {kind !== record && (
        <Notice data="missing">
          <Phrase label={l.noRecord} values={{ name: <code>{record}</code> }} />
        </Notice>
      )}
      {missingLine !== undefined && document.state !== "absent" && (
        <Notice data="missing">
          <Phrase label={l.noLine} values={{ record: <code>{kind}.md</code>, line: missingLine }} />
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[15rem_minmax(0,1fr)] trio:grid-cols-[17rem_minmax(0,1fr)]">
        <RecordNavigation records={spec.records} params={params} kind={kind} line={line} />
        <RecordBody document={document} kind={kind} line={line} source={search.source === true} />
      </div>
    </main>
  );
}
