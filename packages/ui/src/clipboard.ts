const feedbackDuration = 1500;
const pending = new WeakMap<HTMLButtonElement, { timeout?: number }>();

export async function copyWithFeedback(button: HTMLButtonElement, readText: () => string) {
  const status = button.parentElement?.querySelector("[role=status]");
  window.clearTimeout(pending.get(button)?.timeout);
  const attempt: { timeout?: number } = {};
  pending.set(button, attempt);
  if (status) status.textContent = "";
  delete button.dataset.copyState;

  let result: "copied" | "failed";
  try {
    if (!navigator.clipboard) throw new Error("Clipboard is unavailable in this browser context.");
    await navigator.clipboard.writeText(readText());
    result = "copied";
  } catch (error) {
    console.error("Could not copy the displayed value", error);
    result = "failed";
  }

  if (pending.get(button) !== attempt || !button.isConnected) return;
  button.dataset.copyState = result;
  if (status) {
    status.textContent =
      result === "copied" ? "Copied" : "Copy failed. Select and copy the value manually.";
  }
  attempt.timeout = window.setTimeout(() => {
    delete button.dataset.copyState;
    if (status) status.textContent = "";
    pending.delete(button);
  }, feedbackDuration);
}
