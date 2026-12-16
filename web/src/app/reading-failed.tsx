import { Failed, serveCommand } from "../api/queries";
import { page } from "../components/layout";
import { Notice } from "../components/notice";
import { useLabels } from "../i18n/labels";
import { Phrase } from "../i18n/phrase";
import { Bar } from "./bar";
import { ReadAgain } from "./read-again";

// FailureNotice says why a reading failed: the server does not answer, and
// the command that starts it again, or the message of the inspection.
export function FailureNotice({
  error,
  label = "failed",
}: {
  error: Error;
  label?: "failed" | "specFailed";
}) {
  const l = useLabels();
  return (
    <Notice tone="red" icon="circle-x" data="failure">
      {error instanceof Failed && error.unreachable ? (
        <Phrase
          label={l.unreachable}
          values={{
            command: (
              <code translate="no" data-command="">
                {serveCommand(location.port)}
              </code>
            ),
          }}
        />
      ) : (
        <Phrase
          label={l[label]}
          values={{
            message: (
              <span translate="no" lang="en">
                {error.message}
              </span>
            ),
          }}
        />
      )}
    </Notice>
  );
}

// ReadingFailed is a page whose first reading failed: its bar, why, and the
// control to read again.
export function ReadingFailed({ error }: { error: unknown }) {
  const l = useLabels();
  return (
    <>
      <Bar controls={<ReadAgain label={l.readAgain} failed />} />
      <main className={`${page} p-3 desk:py-4`}>
        <FailureNotice error={error instanceof Error ? error : new Error(String(error))} />
      </main>
    </>
  );
}
