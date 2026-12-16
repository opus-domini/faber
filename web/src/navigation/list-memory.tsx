import { createContext, useContext, useState, type ReactNode } from "react";

interface ListState {
  filter: string | undefined;
  rememberFilter: (filter: string | undefined) => void;
  opened: string | undefined;
  rememberSpec: (id: string) => void;
}

const ListContext = createContext<ListState | null>(null);

// The URL owns the current selection. Keep only what a different page needs
// to link back to the list and highlight the last spec in this session.
export function ListMemory({ children }: { children: ReactNode }) {
  const [filter, rememberFilter] = useState<string>();
  const [opened, rememberSpec] = useState<string>();
  return (
    <ListContext value={{ filter, rememberFilter, opened, rememberSpec }}>{children}</ListContext>
  );
}

export function useListMemory(): ListState {
  const list = useContext(ListContext);
  if (!list) throw new Error("List memory is required here");
  return list;
}
