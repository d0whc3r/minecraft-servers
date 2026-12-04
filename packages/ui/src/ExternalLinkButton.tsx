import type { ComponentProps } from "react";
import { buttonClass } from "./button";
import { externalLinkProps } from "./external-link";

export function ExternalLinkButton({
  className,
  size,
  ...props
}: ComponentProps<"a"> & { size?: Parameters<typeof buttonClass>[1] }) {
  return (
    <a {...props} {...externalLinkProps} className={buttonClass("default", size, className)} />
  );
}
