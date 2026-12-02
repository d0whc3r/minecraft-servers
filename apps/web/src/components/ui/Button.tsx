// Buttons: variants, sizes and the class helper for link-styled buttons.
import type { ButtonHTMLAttributes } from "react";
import { cn } from "@/components/ui/cn.js";

export type ButtonVariant = "default" | "primary" | "danger" | "ghost";
export type ButtonSize = "md" | "sm" | "icon";

const VARIANT_CLASSES: Record<ButtonVariant, string> = {
  default:
    "border-edge bg-raise text-ink hover:border-edge-hover hover:bg-raise-hover",
  primary:
    "border-transparent bg-ok font-semibold text-ink-on-ok hover:bg-ok-hover",
  danger:
    "border-transparent bg-bad font-semibold text-ink-on-bad hover:bg-bad-hover",
  ghost:
    "border-edge bg-transparent text-ink hover:border-edge-hover hover:bg-raise",
};

const SIZE_CLASSES: Record<ButtonSize, string> = {
  md: "px-3.5 py-2 text-sm",
  sm: "px-2.5 py-1.5 text-[0.82rem]",
  icon: "p-1.5 text-sm",
};

const BUTTON_BASE =
  "inline-flex min-h-9 cursor-pointer items-center justify-center gap-1.5 rounded-lg border font-sans font-semibold transition-[background-color,border-color,color] duration-150 active:translate-y-px disabled:cursor-not-allowed disabled:opacity-45 disabled:active:translate-y-0";

export function buttonClass(
  variant: ButtonVariant = "default",
  size: ButtonSize = "md",
  extra?: string,
): string {
  return cn(BUTTON_BASE, VARIANT_CLASSES[variant], SIZE_CLASSES[size], extra);
}

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
}

export function Button({
  variant = "default",
  size = "md",
  className,
  type = "button",
  ...rest
}: ButtonProps) {
  return (
    <button
      type={type}
      className={buttonClass(variant, size, className)}
      {...rest}
    />
  );
}
