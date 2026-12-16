import { createContext, useContext, useState, type ReactNode } from "react";
import type { ListSearch } from "./search";

interface ListState {
  search: ListSearch;
  rememberSearch: (search: ListSearch) => void;
  opened: string | undefined;
  rememberSpec: (id: string) => void;
}

const ListContext = createContext<ListState | null>(null);

// The URL owns the current selection. Keep only what a different page needs
// to link back to the list and highlight the last spec in this session.
export function ListMemory({ children }: { children: ReactNode }) {
  const [search, rememberSearch] = useState<ListSearch>({});
  const [opened, rememberSpec] = useState<string>();
  return (
    <ListContext value={{ search, rememberSearch, opened, rememberSpec }}>{children}</ListContext>
  );
}

export function useListMemory(): ListState {
  const list = useContext(ListContext);
  if (!list) throw new Error("List memory is required here");
  return list;
}
