import type { Choice, Spec } from "../api.gen";

const waiting = new Set(["open", "delegated", "deferred", "pending"]);

// needsAnswer tells whether a choice still waits for a person: a question
// with no answer, or a decision with no confirmation.
export function needsAnswer(choice: Choice): boolean {
  return waiting.has(choice.state);
}

export interface Waiting {
  choices: { record: "requirements" | "plan"; choice: Choice }[];
  // questions counts every question and every decision that needed a person.
  questions: number;
  milestones: { id: string; open: number }[];
  final: number;
}

// waitingIn is what the records still leave to do, outside the review.
export function waitingIn(spec: Spec): Waiting {
  const choices = (["requirements", "plan"] as const).flatMap((record) =>
    spec.records[record].choices.map((choice) => ({ record, choice })),
  );
  const { milestones, final } = spec.summary;
  return {
    choices: choices.filter(({ choice }) => needsAnswer(choice)),
    questions: choices.filter(({ choice }) => choice.id.startsWith("Q-") || needsAnswer(choice))
      .length,
    milestones: milestones
      .map((m) => ({ id: m.id, open: m.total - m.marked }))
      .filter((m) => m.open > 0),
    final: final.total - final.marked,
  };
}

// linkedBy are the IDs that a relation links to a declaration, each once: a
// risk can be named by the check and by the mitigation of one rule.
export function linkedBy(spec: Spec, id: string, relation: string): string[] {
  const links = spec.records.requirements.scope_links[id] ?? [];
  return [...new Set(links.filter((link) => link.relation === relation).map((link) => link.id))];
}
