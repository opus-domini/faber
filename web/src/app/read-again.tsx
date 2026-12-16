import { focusManager, useIsFetching, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";
import { useEffect } from "react";
import { Icon } from "../components/icons";

// ReadAgain is the one control that reads the page again. A page that has its
// facts reads its queries again, as the window does when it gets the attention
// back: the view, the selection and the address stay, and a view the new facts
// lock says so in place. A page whose first reading failed has no query to
// read again, so it runs the readings of its routes, on the control and when
// the window gets the attention back. When the page draws again in place of
// the one pressed, the focus goes to the control of the new page.
export function ReadAgain({ label, failed = false }: { label: string; failed?: boolean }) {
  const router = useRouter();
  const client = useQueryClient();
  const fetching = useIsFetching() > 0;
  useEffect(
    () =>
      failed
        ? focusManager.subscribe((focused) => {
            if (focused) {
              void router.invalidate();
            }
          })
        : undefined,
    [failed, router],
  );
  const readAgain = async () => {
    await (failed ? router.invalidate() : client.invalidateQueries());
    requestAnimationFrame(() => {
      if (document.activeElement === document.body) {
        document.getElementById("read-again")?.focus({ preventScroll: true });
      }
    });
  };
  return (
    <button
      type="button"
      onClick={() => void readAgain()}
      aria-label={label}
      title={label}
      aria-busy={fetching}
      className="flex size-target shrink-0 items-center justify-center rounded-control text-ink hover:bg-hover aria-busy:opacity-60"
      id="read-again"
    >
      <Icon name="refresh-cw" />
    </button>
  );
}
