import { useRef, type ReactNode } from "react";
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
  const previousFocus = useRef<HTMLElement | null>(null);

  return (
    <DialogFrame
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
