import { useLayoutEffect, useRef, type PointerEvent, type ReactNode } from "react";

type Axis = "vertical" | "horizontal";

export function OperationalTableScroll({ label, description, className = "", pinActions = false, compactActions = false, scrollKey, children }: {
  label: string;
  description?: string;
  className?: string;
  pinActions?: boolean;
  compactActions?: boolean;
  scrollKey?: string;
  children: ReactNode;
}) {
  const frame = useRef<HTMLDivElement>(null);
  const scroller = useRef<HTMLDivElement>(null);
  const vertical = useRef<HTMLDivElement>(null);
  const horizontal = useRef<HTMLDivElement>(null);
  const drag = useRef<{ start: number; offset: number; scale: number } | null>(null);

  useLayoutEffect(() => {
    const viewport = scroller.current;
    const table = viewport?.firstElementChild;
    const header = table?.querySelector("thead");
    const verticalTrack = vertical.current;
    const horizontalTrack = horizontal.current;
    if (!viewport || !table || !verticalTrack || !horizontalTrack) return;

    const update = () => {
      frame.current?.style.setProperty("--operational-table-heading-height",
        `${header?.getBoundingClientRect().height ?? 0}px`);
      const overflow = {
        vertical: viewport.scrollHeight > viewport.clientHeight,
        horizontal: viewport.scrollWidth > viewport.clientWidth,
      };
      verticalTrack.hidden = !overflow.vertical;
      horizontalTrack.hidden = !overflow.horizontal;
      const paint = (track: HTMLDivElement, length: number, view: number, total: number, offset: number) => {
        if (track.hidden) return;
        const size = Math.min(length, Math.max(26, length * view / total));
        track.style.setProperty("--scroll-thumb-length", `${size}px`);
        track.style.setProperty("--scroll-thumb-offset", `${offset * (length - size) / (total - view)}px`);
      };
      paint(verticalTrack, verticalTrack.clientHeight, viewport.clientHeight, viewport.scrollHeight, viewport.scrollTop);
      paint(horizontalTrack, horizontalTrack.clientWidth, viewport.clientWidth, viewport.scrollWidth, viewport.scrollLeft);
    };
    const observer = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(update);
    observer?.observe(viewport);
    observer?.observe(table);
    if (header) observer?.observe(header);
    viewport.addEventListener("scroll", update, { passive: true });
    update();
    return () => {
      observer?.disconnect();
      viewport.removeEventListener("scroll", update);
    };
  }, []);

  useLayoutEffect(() => {
    if (scroller.current) scroller.current.scrollTop = 0;
  }, [scrollKey]);

  const onPointerDown = (axis: Axis, event: PointerEvent<HTMLDivElement>) => {
    const viewport = scroller.current;
    if (!viewport || event.button !== 0) return;
    const track = event.currentTarget;
    const thumb = track.firstElementChild?.getBoundingClientRect();
    if (!thumb) return;
    const box = track.getBoundingClientRect();
    const y = axis === "vertical";
    const length = y ? box.height - thumb.height : box.width - thumb.width;
    if (length <= 0) return;
    const scale = (y ? viewport.scrollHeight - viewport.clientHeight : viewport.scrollWidth - viewport.clientWidth) / length;
    const coordinate = y ? event.clientY : event.clientX;
    const property = y ? "scrollTop" : "scrollLeft";
    if (event.target === track) {
      viewport[property] = (coordinate - (y ? box.top + thumb.height / 2 : box.left + thumb.width / 2)) * scale;
    }
    viewport.focus({ preventScroll: true });
    drag.current = { start: coordinate, offset: viewport[property], scale };
    track.setPointerCapture(event.pointerId);
  };

  const onPointerMove = (axis: Axis, event: PointerEvent<HTMLDivElement>) => {
    const viewport = scroller.current;
    if (!viewport || !drag.current || !event.currentTarget.hasPointerCapture(event.pointerId)) return;
    const coordinate = axis === "vertical" ? event.clientY : event.clientX;
    viewport[axis === "vertical" ? "scrollTop" : "scrollLeft"] =
      drag.current.offset + (coordinate - drag.current.start) * drag.current.scale;
  };

  return (
    <div ref={frame} className="operational-table-frame">
      <div ref={scroller} className={`table-wrap operational-table-scroll ${className}${pinActions || compactActions ? " pinned-table-actions" : ""}${compactActions ? " compact-table-actions" : ""}`} role="region" tabIndex={0}
        aria-label={label} aria-describedby={description}>
        {children}
      </div>
      {(["vertical", "horizontal"] as const).map(axis => (
        <div key={axis} ref={axis === "vertical" ? vertical : horizontal}
          className={`table-scroll-track ${axis}`} aria-hidden="true" hidden
          onPointerDown={event => onPointerDown(axis, event)}
          onPointerMove={event => onPointerMove(axis, event)}
          onLostPointerCapture={() => { drag.current = null; }}>
          <div className="table-scroll-thumb" />
        </div>
      ))}
    </div>
  );
}
