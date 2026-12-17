import { useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { Icon, type IconName } from "./icons";

interface Option<T> {
  value: T;
  label: string;
  // For values written by the project or formatted by the browser.
  written?: boolean;
}

interface SelectProps<T> {
  id: string;
  label: string;
  value: T;
  options: readonly Option<T>[];
  onChange: (value: T) => void;
  disabled?: boolean;
  variant?: "field" | "compact" | "inline";
  icon?: IconName;
  highlighted?: boolean;
  hint?: string;
  className?: string;
  // A short form of the value for a compact trigger.
  children?: ReactNode;
}

function normalized(text: string) {
  return text.toLowerCase().normalize("NFD").replace(/\p{M}/gu, "");
}

// The trigger keeps focus. Moving through options only previews a choice.
// Keep the active value across a refresh that adds or removes options.
export function Select<T extends string | number>({
  id,
  label,
  value,
  options,
  onChange,
  disabled,
  variant = "field",
  icon,
  highlighted,
  hint,
  className = "",
  children,
}: SelectProps<T>) {
  const button = useRef<HTMLButtonElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const typed = useRef({ text: "", at: 0 });
  const [active, setActive] = useState<T>();
  const selected = options.find((option) => option.value === value);
  const cursor = options.findIndex((option) => option.value === active);
  const open = cursor >= 0 && !disabled;
  const menu = id + "-options";

  useLayoutEffect(() => {
    if (open) list.current!.showPopover({ source: button.current! });
  }, [open]);
  useLayoutEffect(() => {
    if (open) document.getElementById(`${menu}-${cursor}`)?.scrollIntoView({ block: "nearest" });
  }, [open, menu, cursor]);

  function close() {
    typed.current.text = "";
    setActive(undefined);
  }
  function choose(next: T) {
    close();
    button.current?.focus({ preventScroll: true });
    if (next !== value) onChange(next);
  }
  function keyDown(event: KeyboardEvent<HTMLButtonElement>) {
    if (event.metaKey || event.ctrlKey || event.nativeEvent.isComposing) return;
    const { key } = event;
    if (key === "Tab") {
      close();
      return;
    }
    if (key === "Escape" && open) {
      event.preventDefault();
      close();
      return;
    }
    if (key === "Enter" || key === " ") {
      event.preventDefault();
      if (open) choose(options[cursor]!.value);
      else setActive(value);
      return;
    }
    if (key === "ArrowDown" || key === "ArrowUp") {
      event.preventDefault();
      const next = Math.min(
        options.length - 1,
        Math.max(0, cursor + (key === "ArrowDown" ? 1 : -1)),
      );
      setActive(open ? options[next]!.value : value);
      return;
    }
    if (key === "Home" || key === "End") {
      event.preventDefault();
      setActive(options[key === "Home" ? 0 : options.length - 1]?.value);
      return;
    }
    if (key.length !== 1 || event.altKey) return;
    event.preventDefault();
    const letter = normalized(key);
    const previous = event.timeStamp - typed.current.at < 700 ? typed.current.text : "";
    // Repeating a letter cycles through matches. Repeating a digit can
    // name a page, so "22" must always find 22, even with a different cursor.
    const numeric = /^\d$/.test(letter);
    const text = !numeric && previous === letter ? letter : previous + letter;
    typed.current = { text, at: event.timeStamp };
    const start = open && !numeric ? cursor + (text.length === 1 ? 1 : 0) : 0;
    for (let i = 0; i < options.length; i++) {
      const option = options[(start + i) % options.length]!;
      if (
        normalized(option.label).startsWith(text) ||
        (typeof option.value === "number" && String(option.value).startsWith(text))
      ) {
        setActive(option.value);
        return;
      }
    }
  }

  return (
    <>
      <button
        type="button"
        role="combobox"
        ref={button}
        id={id}
        value={value}
        aria-label={label}
        aria-expanded={open}
        aria-haspopup="listbox"
        aria-controls={open ? `${menu}-list` : undefined}
        aria-describedby={open && hint ? `${menu}-hint` : undefined}
        popoverTarget={open ? menu : undefined}
        aria-activedescendant={open ? `${menu}-${cursor}` : undefined}
        disabled={disabled || !options.length}
        className={`select-trigger select-${variant} ${className}`}
        data-highlighted={highlighted || undefined}
        onClick={(event) => {
          event.preventDefault();
          if (open) close();
          else setActive(value);
        }}
        onKeyDown={keyDown}
        onBlur={close}
      >
        {icon && (
          <span className="hidden text-muted trio:flex">
            <Icon name={icon} />
          </span>
        )}
        <span className="truncate" data-written={selected?.written || undefined}>
          {children ?? selected?.label}
        </span>
        <Icon name="chevron-down" />
      </button>
      {open && (
        <div
          ref={list}
          id={menu}
          popover="auto"
          className="select-menu"
          onBeforeToggle={(event) => {
            if (event.newState === "closed") close();
          }}
          onMouseDown={(event) => event.preventDefault()}
        >
          <div role="listbox" aria-label={label} id={`${menu}-list`}>
            {options.map((option, i) => (
              <div
                key={option.value}
                id={`${menu}-${i}`}
                role="option"
                aria-selected={option.value === value}
                data-active={i === cursor || undefined}
                data-value={option.value}
                data-written={option.written || undefined}
                onClick={() => choose(option.value)}
              >
                {option.label}
                {option.value === value && <Icon name="check" />}
              </div>
            ))}
          </div>
          {hint && (
            <p id={`${menu}-hint`} className="select-hint">
              {hint}
            </p>
          )}
        </div>
      )}
    </>
  );
}
