import type { ComponentProps } from "react";
import { cn } from "./cn";

type ButtonVariant = "default" | "primary" | "danger" | "ghost";
type ButtonSize = "md" | "sm" | "icon" | "icon-lg";

export function buttonClass(
  variant: ButtonVariant = "default",
  size: ButtonSize = "md",
  className?: string,
) {
  return cn("mc-button", `mc-button--${variant}`, `mc-button--${size}`, className);
}

export function Button({
  variant,
  size,
  className,
  type = "button",
  ...props
}: ComponentProps<"button"> & { variant?: ButtonVariant; size?: ButtonSize }) {
  return <button {...props} type={type} className={buttonClass(variant, size, className)} />;
}
