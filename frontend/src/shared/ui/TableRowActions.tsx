import { MoreVertical, type LucideIcon } from "lucide-react";
import { useId, useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { createPortal } from "react-dom";

import { tableRowMenuFloatingPosition } from "./tableRowMenuPlacement";

const actionSelector = 'button:not(:disabled), a[href]:not([aria-disabled="true"])';

function availableActions(panel: HTMLElement) {
  return Array.from(panel.querySelectorAll<HTMLElement>(actionSelector));
}

export function TableRowActions({ label, disabled, menu, children }: {
  label: string;
  disabled?: boolean;
  menu?: boolean;
  children: ReactNode;
}) {
  const id = useId();
  const panel = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const initialAction = useRef<"first" | "last">("first");
  const [open, setOpen] = useState(false);

  useLayoutEffect(() => {
    const popup = panel.current;
    const anchor = trigger.current;
    if (!open || !popup || !anchor) return;

    const place = () => {
      const row = anchor.getBoundingClientRect();
      const bounds = popup.getBoundingClientRect();
      const placement = tableRowMenuFloatingPosition({
        anchorTop: row.top, anchorBottom: row.bottom, anchorRight: row.right,
        menuWidth: bounds.width, menuHeight: popup.scrollHeight + bounds.height - popup.clientHeight,
        viewportWidth: window.innerWidth, viewportHeight: window.innerHeight
      });
      popup.style.top = `${placement.top}px`;
      popup.style.left = `${placement.left}px`;
      popup.style.maxHeight = `${placement.maxHeight}px`;
    };
    place();
    const actions = availableActions(popup);
    const target = initialAction.current === "last" ? actions.at(-1) : actions[0];
    target?.focus({ preventScroll: true });
    target?.scrollIntoView?.({ block: "nearest" });

    const dismissOutside = (event: Event) => {
      if (event.target instanceof Node && !popup.contains(event.target) && !anchor.contains(event.target)) {
        setOpen(false);
      }
    };
    document.addEventListener("pointerdown", dismissOutside);
    document.addEventListener("focusin", dismissOutside);
    window.addEventListener("resize", place);
    window.addEventListener("scroll", place, true);
    return () => {
      document.removeEventListener("pointerdown", dismissOutside);
      document.removeEventListener("focusin", dismissOutside);
      window.removeEventListener("resize", place);
      window.removeEventListener("scroll", place, true);
    };
  }, [open]);

  const closeWithFocus = () => {
    trigger.current?.focus({ preventScroll: true });
    setOpen(false);
  };

  const onPanelKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === "Escape" || (menu && event.key === "Tab")) {
      if (event.key === "Escape") event.preventDefault();
      event.stopPropagation();
      closeWithFocus();
      return;
    }
    const actions = availableActions(event.currentTarget);
    if (!actions.length || !["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
    const index = actions.indexOf(event.target as HTMLElement);
    const next = event.key === "Home" ? 0
      : event.key === "End" ? actions.length - 1
      : (index + (event.key === "ArrowDown" ? 1 : actions.length - 1)) % actions.length;
    event.preventDefault();
    actions[next]?.focus();
  };

  return (
    <>
      <button ref={trigger} type="button" className="icon-button table-action-trigger" disabled={disabled}
        aria-label={label} title={label} aria-haspopup={menu ? "menu" : undefined}
        aria-expanded={open} aria-controls={open ? id : undefined}
        onClick={() => {
          initialAction.current = "first";
          setOpen(current => !current);
        }}
        onKeyDown={event => {
          if (event.key === "Escape" && open) {
            event.preventDefault();
            event.stopPropagation();
            closeWithFocus();
          }
          if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
          event.preventDefault();
          initialAction.current = event.key === "ArrowUp" ? "last" : "first";
          setOpen(true);
        }}>
        <MoreVertical size={17} aria-hidden="true" />
      </button>
      {open && createPortal(
        <div ref={panel} id={id} className="table-row-popover" role={menu ? "menu" : undefined}
          aria-label={menu ? label : undefined} onKeyDown={onPanelKeyDown}
          onClick={event => {
            if (!(event.target instanceof Element) || !event.target.closest(actionSelector)) return;
            if (event.currentTarget.contains(document.activeElement)) closeWithFocus();
            else setOpen(false);
          }}>
          {children}
        </div>,
        document.body
      )}
    </>
  );
}

export function TableRowMenuItem({ icon: Icon, children, onClick, danger, disabled }: {
  icon: LucideIcon;
  children: ReactNode;
  onClick: () => void;
  danger?: boolean;
  disabled?: boolean;
}) {
  return <button type="button" role="menuitem" tabIndex={-1} disabled={disabled}
    className={danger ? "icon-button table-menu-item danger" : "icon-button table-menu-item"} onClick={onClick}>
    <Icon size={16} aria-hidden="true" />
    {children}
  </button>;
}
