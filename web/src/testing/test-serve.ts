import { vi } from "vite-plus/test";

// down stands for a server that does not answer.
export const down = Symbol("down");

// failing is an answer of the server with a status other than 200, written as
// the server writes it.
export function failing(status: number, error: string): Response {
  return new Response(JSON.stringify({ error }), { status });
}

// serve answers each path of the API with its value, a Response as it is, and
// any other path with a 404 written as the server writes it. A path that
// answers down gets no answer. It returns the paths asked, in order.
export function serve(answers: Record<string, unknown>) {
  const asked: string[] = [];
  vi.stubGlobal("fetch", async (path: string) => {
    asked.push(path);
    const answer = answers[path];
    if (answer === down) {
      throw new TypeError("Failed to fetch");
    }
    if (answer instanceof Response) {
      return answer.clone();
    }
    if (path in answers) {
      return new Response(JSON.stringify(answer), { status: 200 });
    }
    return failing(404, `no answer at ${path}`);
  });
  return asked;
}
