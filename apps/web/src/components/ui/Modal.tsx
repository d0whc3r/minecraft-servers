import { useEffect, useRef, type ReactNode } from "react";
import { cn } from "@minecraft-servers/ui/cn";
import { DialogFrame } from "@minecraft-servers/ui/dialog";

export function Modal({
  title,
  onClose,
  children,
  wide,
  dismissible = true,
}: {
  title: ReactNode;
  onClose: () => void;
  children: ReactNode;
  wide?: boolean;
  dismissible?: boolean;
}) {
  const dialogRef = useRef<HTMLDivElement>(null);
  const previousFocus = useRef<HTMLElement | null>(null);

  // Keep focus on the dialog container when all inner controls are disabled (e.g. pending submit).
  useEffect(() => {
    if (dismissible) return;
    const dialog = dialogRef.current;
    if (!dialog) return;
    if (!dialog.contains(document.activeElement)) {
      dialog.focus({ preventScroll: true });
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Tab") return;
      if (!dialog.contains(document.activeElement) || document.activeElement === dialog) {
        event.preventDefault();
        dialog.focus({ preventScroll: true });
      }
    };
    document.addEventListener("keydown", onKeyDown, true);
    return () => document.removeEventListener("keydown", onKeyDown, true);
  }, [dismissible]);

  return (
    <DialogFrame
      ref={dialogRef}
      open
      onOpenChange={(open) => {
        if (!open && dismissible) onClose();
      }}
      title={title}
      className={cn(wide && "panel-dialog--wide")}
      closeDisabled={!dismissible}
      onOpenAutoFocus={() => {
        const active = document.activeElement;
        previousFocus.current = active instanceof HTMLElement ? active : null;
      }}
      onCloseAutoFocus={(event) => {
        event.preventDefault();
        previousFocus.current?.focus({ preventScroll: true });
      }}
      onEscapeKeyDown={(event) => {
        if (!dismissible) event.preventDefault();
      }}
      onPointerDownOutside={(event) => {
        if (!dismissible) event.preventDefault();
      }}
    >
      {children}
    </DialogFrame>
  );
}
