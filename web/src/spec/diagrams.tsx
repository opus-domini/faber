import { render } from "mermaid";
import { useEffect, useState, type RefObject } from "react";
import { createPortal } from "react-dom";
import { Icon } from "../components/icons";
import { useLabels } from "../i18n/labels";

type Drawing = { src: string; width: number; height: number };

// Use the same light-dark pairs as the page. An SVG loaded as an image sees
// the embedding element's color scheme, including an explicit theme choice.
async function draw(source: string): Promise<Drawing> {
  const palette = getComputedStyle(document.documentElement);
  const color = (name: string) => palette.getPropertyValue(`--color-${name}`).trim();
  const { svg, width, height } = await render("diagram", source, {
    // Give wide flowcharts a chance to lay out vertically before scaling.
    availableWidth: 600,
    config: {
      securityLevel: "strict",
      linkSchemes: [],
      theme: "base",
      themeVariables: {
        fontFamily: "system-ui",
        fontSize: "15px",
        background: color("sunk"),
        primaryColor: color("blue-ground"),
        primaryBorderColor: color("blue-ink"),
        nodeTextColor: color("ink"),
        lineColor: color("grey-ink"),
        textColor: color("ink"),
        edgeLabelBackground: color("sunk"),
        flowchartEdgeLabelColor: color("ink"),
      },
      flowchart: { minNodeWidth: 0, padding: 10, rankSpacing: 36, nodeSpacing: 24 },
    },
  });
  // Never insert a diagram into the page as markup or bind its actions.
  const image = svg.replace("</svg>", "<style>:root{color-scheme:light dark}</style></svg>");
  return { src: `data:image/svg+xml,${encodeURIComponent(image)}`, width, height };
}

type Fence = { block: HTMLElement; drawing: Drawing | null };

// Keep the original pre as the target of line links. The code stays readable
// until its diagram is ready and on any failure, independent of other fences.
export function Diagrams({ body, html }: { body: RefObject<HTMLDivElement | null>; html: string }) {
  const [fences, setFences] = useState<Fence[]>([]);
  useEffect(() => {
    const blocks = body.current?.querySelectorAll<HTMLElement>(
      'pre:has(> code[class~="language-mermaid" i])',
    );
    if (!blocks) return;
    let active = true;
    const drawings = Array.from(blocks, async (block) => ({
      block,
      drawing: await draw(block.querySelector("code")!.textContent).catch(() => null),
    }));
    void Promise.all(drawings).then((result) => {
      if (active) {
        setFences(result);
      }
    });
    return () => {
      active = false;
    };
  }, [body, html]);
  return fences.map(({ block, drawing }) =>
    createPortal(<Diagram drawing={drawing} />, block, block.dataset.line),
  );
}

function Diagram({ drawing }: { drawing: Drawing | null }) {
  const l = useLabels();
  const [expanded, setExpanded] = useState(false);
  const [failed, setFailed] = useState(false);
  if (!drawing || failed) {
    return <span className="block font-sans text-sm text-warning">{l.diagramFailed}</span>;
  }
  return (
    <span className="block bg-sunk font-sans text-sm text-ink" data-diagram="">
      <Viewer
        drawing={drawing}
        onError={() => setFailed(true)}
        onExpand={() => setExpanded(true)}
      />
      {expanded &&
        createPortal(
          <dialog
            ref={(dialog) => dialog?.showModal()}
            onClose={() => setExpanded(false)}
            aria-label={l.diagram}
            closedby="any"
            className="m-auto w-[96vw] max-w-none rounded-panel border border-line bg-sunk text-sm text-ink backdrop:bg-page/80"
          >
            <Viewer drawing={drawing} onError={() => setFailed(true)} />
          </dialog>,
          document.body,
        )}
    </span>
  );
}

const button =
  "flex size-target items-center justify-center rounded-control text-muted hover:bg-hover hover:text-ink disabled:opacity-40 desk:size-9";

function Viewer({
  drawing,
  onError,
  onExpand,
}: {
  drawing: Drawing;
  onError: () => void;
  onExpand?: () => void;
}) {
  const l = useLabels();
  const [zoom, setZoom] = useState(100);
  const scale = zoom / 100;
  const width = drawing.width * (onExpand ? 1 : 1.8);
  const height = onExpand ? 68 : 78;
  const fit = (height * drawing.width) / drawing.height;
  return (
    <>
      <span className="flex items-center gap-1 border-b border-line bg-panel px-1.5">
        <span
          className="mr-auto flex min-w-0 items-center gap-2 overflow-hidden pl-2 font-medium text-muted"
          translate="no"
        >
          <Icon name="waypoints" /> <span className="truncate">Mermaid</span>
        </span>
        <button
          type="button"
          className={button}
          aria-label={l.zoomOut}
          title={l.zoomOut}
          disabled={zoom === 50}
          onClick={() => setZoom(zoom - 25)}
        >
          <Icon name="minus" />
        </button>
        <button
          type="button"
          aria-label={l.resetZoom}
          title={l.resetZoom}
          className="h-target w-12 rounded-control font-medium tabular-nums hover:bg-hover desk:h-9"
          onClick={() => setZoom(100)}
        >
          {zoom}%
        </button>
        <button
          type="button"
          className={button}
          aria-label={l.zoomIn}
          title={l.zoomIn}
          disabled={zoom === 300}
          onClick={() => setZoom(zoom + 25)}
        >
          <Icon name="plus" />
        </button>
        {onExpand ? (
          <button
            type="button"
            className={button}
            aria-label={l.expandDiagram}
            title={l.expandDiagram}
            onClick={onExpand}
          >
            <Icon name="maximize" />
          </button>
        ) : (
          <button
            type="button"
            className={button}
            aria-label={l.close}
            title={l.close}
            onClick={(event) => event.currentTarget.closest("dialog")?.close()}
          >
            <Icon name="x" />
          </button>
        )}
      </span>
      <span
        className={`flex flex-col overflow-auto p-3 ${onExpand ? "max-h-[calc(68dvh+1.5rem)]" : "h-[calc(78dvh+1.5rem)]"} ${zoom > 100 ? "cursor-grab active:cursor-grabbing" : ""}`}
        onPointerDown={(event) => {
          if (zoom > 100 && event.pointerType === "mouse" && event.button === 0) {
            event.currentTarget.setPointerCapture(event.pointerId);
          }
        }}
        onPointerMove={(event) => {
          const box = event.currentTarget;
          if (box.hasPointerCapture(event.pointerId) && event.pointerType === "mouse") {
            box.scrollBy(-event.movementX, -event.movementY);
          }
        }}
      >
        <img
          src={drawing.src}
          alt={l.diagram}
          width={drawing.width}
          height={drawing.height}
          draggable={false}
          className="m-auto h-auto max-w-none shrink-0"
          style={{ width: `min(${width * scale}px, ${zoom}%, ${fit * scale}dvh)` }}
          onError={onError}
        />
      </span>
    </>
  );
}
