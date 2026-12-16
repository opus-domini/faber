import { vi } from "vite-plus/test";

// serve answers each path of the API with its value, and any other path with
// a 404 written as the server writes it. It returns the paths asked, in order.
export function serve(answers: Record<string, unknown>) {
  const asked: string[] = [];
  vi.stubGlobal("fetch", async (path: string) => {
    asked.push(path);
    if (path in answers) {
      return new Response(JSON.stringify(answers[path]), { status: 200 });
    }
    return new Response(JSON.stringify({ error: `no answer at ${path}` }), { status: 404 });
  });
  return asked;
}
