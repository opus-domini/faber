import { useState } from "react";
import { Icon, type IconName } from "../components/icons";
import { useLabels } from "../i18n/labels";

type Choice = "system" | "light" | "dark";

const key = "faber.theme";
const icons: Record<Choice, IconName> = { system: "monitor", light: "sun", dark: "moon" };

// theme.js applies the saved choice before the first paint. A choice also
// survives a new header on this page when storage refuses the write.
function chosenTheme(): Choice {
  const choice = document.documentElement.dataset.theme;
  return choice === "light" || choice === "dark" ? choice : "system";
}

// applyTheme sets a theme on the page and keeps it for the next visit.
function applyTheme(choice: Choice) {
  const root = document.documentElement;
  if (choice === "system") {
    delete root.dataset.theme;
  } else {
    root.dataset.theme = choice;
  }
  try {
    window.localStorage.setItem(key, choice);
  } catch {
    // The choice then lasts as long as the page.
  }
}

// Theme is a button with a menu of three choices. It changes the colors and
// nothing else on the screen.
export function Theme() {
  const l = useLabels();
  const [choice, setChoice] = useState<Choice>(chosenTheme);
  const choose = (next: Choice) => {
    applyTheme(next);
    setChoice(next);
  };
  return (
    <>
      <button
        type="button"
        popoverTarget="theme-menu"
        className="theme-anchor flex size-target items-center justify-center rounded-control hover:bg-hover"
        aria-label={l.theme}
        title={l.theme}
      >
        <Icon name={icons[choice]} />
      </button>
      <div
        id="theme-menu"
        popover="auto"
        className="rounded-control border border-line bg-panel p-1 text-ink shadow-lg"
      >
        <fieldset>
          <legend className="sr-only">{l.theme}</legend>
          {(["system", "light", "dark"] as const).map((option) => (
            <label
              key={option}
              className="flex min-h-target cursor-pointer items-center gap-2 rounded-chip px-3 has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-focus"
              data-chosen={choice === option ? "" : undefined}
            >
              <input
                type="radio"
                name="theme"
                value={option}
                checked={choice === option}
                onChange={() => choose(option)}
                className="sr-only"
              />
              <Icon name={icons[option]} />
              <span>{l[option]}</span>
            </label>
          ))}
        </fieldset>
      </div>
    </>
  );
}
