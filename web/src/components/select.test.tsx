import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vite-plus/test";
import { Select } from "./select";

afterEach(cleanup);

const options = [
  { value: "", label: "Todas" },
  { value: "yes", label: "Aprovada" },
  { value: "no", label: "Alterações solicitadas" },
  { value: "other", label: "Última" },
];
function active(trigger: HTMLElement) {
  const id = trigger.getAttribute("aria-activedescendant");
  return id ? document.getElementById(id)?.textContent : null;
}

it("separates the active option from the saved value and only commits a change once", () => {
  const change = vi.fn();
  render(<Select id="status" label="Status" options={options} value="yes" onChange={change} />);
  const trigger = screen.getByRole("combobox", { name: "Status" });
  trigger.focus();
  const press = (key: string) => fireEvent.keyDown(trigger, { key });
  press("ArrowDown");
  expect(trigger.getAttribute("aria-controls")).toBe(screen.getByRole("listbox").id);
  press("ArrowDown");
  expect(active(trigger)).toBe("Alterações solicitadas");
  expect(screen.getByRole("option", { selected: true }).textContent).toBe("Aprovada");
  press("Escape");
  expect(screen.queryByRole("listbox")).toBeNull();
  expect(trigger.getAttribute("aria-expanded")).toBe("false");
  press(" ");
  press("Home");
  expect(active(trigger)).toBe("Todas");
  press("End");
  press("Tab");
  expect(active(trigger)).toBeNull();
  fireEvent.click(trigger);
  fireEvent.click(screen.getByRole("option", { name: "Aprovada" }));
  expect(change).not.toHaveBeenCalled();
  press("Enter");
  press("ArrowUp");
  press("Enter");
  expect(change.mock.calls).toEqual([[""]]);
  expect(document.activeElement).toBe(trigger);
});

it("matches accents, cycles through initials and tracks values when new options arrive", () => {
  const change = vi.fn();
  const props = { id: "status", label: "Status", value: "", onChange: change };
  const { rerender } = render(<Select {...props} options={options} />);
  const trigger = screen.getByRole("combobox");
  fireEvent.keyDown(trigger, { key: "u" });
  expect(active(trigger)).toBe("Última");
  fireEvent.keyDown(trigger, { key: "Escape" });
  fireEvent.keyDown(trigger, { key: "a" });
  expect(active(trigger)).toBe("Aprovada");
  fireEvent.keyDown(trigger, { key: "a" });
  expect(active(trigger)).toBe("Alterações solicitadas");
  rerender(<Select {...props} options={options.toReversed()} />);
  expect(active(trigger)).toBe("Alterações solicitadas");
  fireEvent.keyDown(trigger, { key: " " });
  expect(change).toHaveBeenCalledWith("no");
});

it("finds a two-digit page by number even when both digits are the same", () => {
  const change = vi.fn();
  const pages = Array.from({ length: 50 }, (_, i) => ({ value: i + 1, label: `Page ${i + 1}` }));
  render(<Select id="page" label="Page" value={9} options={pages} onChange={change} />);
  const trigger = screen.getByRole("combobox");
  fireEvent.click(trigger);
  fireEvent.keyDown(trigger, { key: "2" });
  fireEvent.keyDown(trigger, { key: "2" });
  expect(active(trigger)).toBe("Page 22");
  fireEvent.keyDown(trigger, { key: "Enter" });
  expect(change).toHaveBeenCalledWith(22);
});

it("never opens an empty or disabled menu", () => {
  const props = { id: "month", label: "Month", value: 1, onChange: vi.fn() };
  const { rerender } = render(<Select {...props} options={[]} />);
  const trigger = screen.getByRole("combobox");
  expect(trigger.hasAttribute("disabled")).toBe(true);
  rerender(<Select {...props} options={[{ value: 1, label: "January" }]} disabled />);
  fireEvent.click(trigger);
  expect(screen.queryByRole("listbox")).toBeNull();
});
