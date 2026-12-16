import { createFileRoute } from "@tanstack/react-router";
import { labels } from "../labels";

export const Route = createFileRoute("/")({
  component: Specs,
});

function Specs() {
  return (
    <main className="mx-auto max-w-5xl p-4">
      <h1 className="text-xl font-semibold">{labels.specs}</h1>
    </main>
  );
}
