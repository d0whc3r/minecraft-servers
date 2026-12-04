import type { ComponentProps } from "react";
import { CheckIcon, CircleAlertIcon, CopyIcon } from "lucide-react";
import { Button } from "./button";
import { copyWithFeedback } from "./clipboard";

export function CopyButton({
  children,
  readText,
  ...props
}: Omit<ComponentProps<typeof Button>, "onClick"> & { readText?: () => string }) {
  return (
    <span className="mc-copy">
      <Button
        {...props}
        onClick={
          readText ? (event) => void copyWithFeedback(event.currentTarget, readText) : undefined
        }
      >
        {children}
        <span className="mc-copy__icons" aria-hidden="true">
          <CopyIcon size={14} data-copy-icon="idle" />
          <CheckIcon size={14} data-copy-icon="copied" />
          <CircleAlertIcon size={14} data-copy-icon="failed" />
        </span>
      </Button>
      <span className="mc-copy__status" role="status" />
    </span>
  );
}
