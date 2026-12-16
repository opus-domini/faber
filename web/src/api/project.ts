import { createContext, useContext } from "react";
import type { Project } from "../api.gen";

// The root route observes the query once, even on pages with hundreds of labels.
export const ProjectContext = createContext<Project | null>(null);

export function useProject(): Project {
  const project = useContext(ProjectContext);
  if (!project) throw new Error("A project is required here");
  return project;
}
