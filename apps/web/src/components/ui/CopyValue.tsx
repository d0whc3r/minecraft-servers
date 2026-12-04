import { CopyButton } from "@minecraft-servers/ui/copy-button";

export const MONO = "font-mono text-[0.92em] tabular";

export function CopyValue({ value }: { value: string }) {
  return (
    <CopyButton
      variant="ghost"
      size="sm"
      className="max-w-full"
      title="Copy to clipboard"
      aria-label={`Copy ${value}`}
      readText={() => value}
    >
      <span className="block max-w-64 truncate font-mono">{value}</span>
    </CopyButton>
  );
}
