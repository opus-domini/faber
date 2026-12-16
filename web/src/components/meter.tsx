// A numeric label beside each meter announces the counts. An empty group
// still needs a positive HTML maximum to draw an empty, determinate bar.
export function Meter({
  marked,
  total,
  className,
}: {
  marked: number;
  total: number;
  className: string;
}) {
  return (
    <progress className={`meter ${className}`} value={marked} max={total || 1} aria-hidden="true" />
  );
}
