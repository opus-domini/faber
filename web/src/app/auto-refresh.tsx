import { createContext, useContext, useState, type ReactNode } from "react";
import { Select } from "../components/select";
import { fill, useLabels } from "../i18n/labels";

const key = "faber.refreshSeconds";
const choices = [0, 10, 30, 60];

function savedSeconds() {
  try {
    const saved = localStorage.getItem(key);
    return choices.find((seconds) => String(seconds) === saved) ?? 30;
  } catch {
    return 30;
  }
}

const Refresh = createContext<{ seconds: number; choose: (seconds: number) => void } | null>(null);

// One preference survives navigation even if the browser denies storage.
export function RefreshProvider({ children }: { children: ReactNode }) {
  const [seconds, setSeconds] = useState(savedSeconds);
  function choose(next: number) {
    setSeconds(next);
    try {
      localStorage.setItem(key, String(next));
    } catch {
      // This page keeps the choice until it closes.
    }
  }
  return <Refresh value={{ seconds, choose }}>{children}</Refresh>;
}

function useRefresh() {
  const refresh = useContext(Refresh);
  if (!refresh) throw new Error("A refresh preference is required here");
  return refresh;
}

// Query schedules each mounted reading, skips hidden tabs and shares an
// in-flight request with a focus event. Inactive specs have no timers.
export function useRefreshInterval() {
  const { seconds } = useRefresh();
  return seconds === 0 ? false : seconds * 1000;
}

export function AutoRefresh() {
  const { seconds, choose } = useRefresh();
  const l = useLabels();
  return (
    <Select
      id="auto-refresh"
      variant="inline"
      label={l.autoRefresh}
      hint={l.autoHint}
      value={seconds}
      onChange={choose}
      options={choices.map((n) => ({
        value: n,
        label: n ? fill(l.everySeconds, { seconds: n }) : l.refreshOff,
      }))}
    >
      <span className="hidden text-muted desk:inline">{l.auto} </span>
      {seconds ? fill(l.secondsShort, { seconds }) : l.refreshOff}
    </Select>
  );
}
