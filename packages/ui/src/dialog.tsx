import type { ComponentProps } from "react";
import { Dialog as Primitive } from "radix-ui";
import { XIcon } from "lucide-react";
import { Button } from "./button";
import { cn } from "./cn";

export function DialogFrame({
  open,
  onOpenChange,
  title,
  children,
  className,
  overlayClassName,
  closeDisabled,
  ...props
}: Omit<ComponentProps<typeof Primitive.Content>, "title"> & {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: ComponentProps<typeof Primitive.Title>["children"];
  overlayClassName?: string;
  closeDisabled?: boolean;
}) {
  return (
    <Primitive.Root open={open} onOpenChange={onOpenChange}>
      <Primitive.Portal>
        <Primitive.Overlay className={cn("mc-dialog-overlay", overlayClassName)} />
        <Primitive.Content
          aria-describedby={undefined}
          className={cn("mc-dialog", className)}
          {...props}
        >
          <div className="mc-dialog__header">
            <Primitive.Title className="mc-dialog__title">{title}</Primitive.Title>
            <Primitive.Close asChild>
              <Button
                className="mc-dialog__close"
                variant="ghost"
                size="icon"
                disabled={closeDisabled}
                aria-label="Close"
              >
                <XIcon size={16} aria-hidden="true" />
              </Button>
            </Primitive.Close>
          </div>
          <div className="mc-dialog__body">{children}</div>
        </Primitive.Content>
      </Primitive.Portal>
    </Primitive.Root>
  );
}
