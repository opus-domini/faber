import type { ComponentPropsWithoutRef, ReactNode } from "react";
import { Icon, type IconName } from "./icons";
import { toneClass, type Tone } from "./states";

const sizes = {
  sm: "px-1.5 py-0.5 text-xs/4 [&>svg]:size-3.5",
  md: "px-2 py-0.75 text-pill [&>svg]:size-4",
};

type PillProps = Omit<ComponentPropsWithoutRef<"span">, "className" | "style"> & {
  children: ReactNode;
  icon?: IconName;
  tone?: Tone | "accent";
  size?: keyof typeof sizes;
};

// The label stays readable when a narrow cell needs a second line.
export function Pill({ children, icon, tone = "grey", size = "md", ...props }: PillProps) {
  const colors = tone === "accent" ? "bg-selected text-accent" : toneClass[tone];
  return (
    <span
      {...props}
      data-pill={size}
      className={`inline-flex max-w-full min-w-0 items-center gap-1 rounded-xl align-middle font-medium wrap-anywhere whitespace-normal ${sizes[size]} ${colors}`}
    >
      {icon && <Icon name={icon} />}
      {children}
    </span>
  );
}
