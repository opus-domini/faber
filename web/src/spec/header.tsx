import type { Spec } from "../api.gen";
import { Bar } from "../app/bar";
import { Icon } from "../components/icons";
import { useLabels } from "../i18n/labels";
import { openSources } from "./sources";

export function SpecBar({ spec, readAt }: { spec: Spec; readAt: number }) {
  const l = useLabels();
  return (
    <Bar spec={spec} readAt={readAt}>
      <button
        type="button"
        onClick={openSources}
        aria-label={l.sources}
        title={l.sources}
        aria-haspopup="dialog"
        className="bar-action gap-2 desk:px-3"
        id="sources-button"
      >
        <Icon name="file-text" />
        <span className="hidden trio:inline">{l.sources}</span>
      </button>
    </Bar>
  );
}
