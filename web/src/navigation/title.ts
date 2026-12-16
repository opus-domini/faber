import { useEffect } from "react";

// useTitle names the page: what it shows, then Faber.
export function useTitle(...parts: string[]) {
  const title = [...parts, "Faber"].join(" · ");
  useEffect(() => {
    document.title = title;
  }, [title]);
}
