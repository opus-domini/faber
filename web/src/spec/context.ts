import { createContext, useContext } from "react";
import type { Spec } from "../api.gen";

export interface SpecParams {
  month: string;
  day: string;
}

export function idOf(params: SpecParams): string {
  return `${params.month}/${params.day}`;
}

interface Reading {
  params: SpecParams;
  data: Spec;
  dataUpdatedAt: number;
}

// Only the frame observes the query and reports a failed refresh. Every view
// reads the same successful result, including when a later reading fails.
export const SpecContext = createContext<Reading | null>(null);

export function useSpec(): Reading {
  const reading = useContext(SpecContext);
  if (!reading) throw new Error("A spec is required here");
  return reading;
}
