// @vitest-environment jsdom
// Toasts: errors stay until closed and can be copied; a busy toast shows an
// operation in progress and becomes its result.
import { afterEach, describe, expect, it, vi } from "vitest";
import { createElement, type ReactNode } from "react";
import { act, cleanup, render, renderHook, screen } from "@testing-library/react";
import { trackOperation, useToasts } from "@/components/ui/Toasts";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

function renderToasts() {
  const hook = renderHook(() => useToasts());
  const view = render(createElement("div", null, hook.result.current.list as ReactNode));
  const rerender = () =>
    view.rerender(createElement("div", null, hook.result.current.list as ReactNode));
  return { hook, rerender };
}

describe("useToasts", () => {
  it("keeps error toasts with a Copy button and dismisses success toasts", () => {
    vi.useFakeTimers();
    const { hook, rerender } = renderToasts();
    act(() => {
      hook.result.current.push("err", "start x: failed", "address already in use");
      hook.result.current.push("ok", "backup x: done");
    });
    rerender();
    expect(screen.getByRole("button", { name: "Copy error: start x: failed" })).toBeTruthy();

    act(() => vi.advanceTimersByTime(60_000));
    rerender();
    expect(screen.queryByText("backup x: done")).toBeNull();
    expect(screen.getByText("start x: failed")).toBeTruthy();
    expect(screen.getByText("address already in use")).toBeTruthy();
  });

  it("turns the busy toast of an operation into its result", async () => {
    const { hook, rerender } = renderToasts();
    let finish: (value: { ok: boolean }) => void = () => {};
    let pending: Promise<unknown> = Promise.resolve();
    act(() => {
      pending = trackOperation(
        hook.result.current.toasts,
        "Starting x…",
        () => new Promise<{ ok: boolean }>((resolve) => (finish = resolve)),
        (res) => [res.ok ? "ok" : "err", "start x: done"],
        "start x: failed",
      );
    });
    rerender();
    expect(screen.getByText("Starting x…").closest("[aria-busy]")).toBeTruthy();

    await act(async () => {
      finish({ ok: true });
      await pending;
    });
    rerender();
    expect(screen.queryByText("Starting x…")).toBeNull();
    expect(screen.getByText("start x: done")).toBeTruthy();
  });

  it("shows a failed operation as a persistent error", async () => {
    const { hook, rerender } = renderToasts();
    await act(async () => {
      await trackOperation(
        hook.result.current.toasts,
        "Stopping x…",
        () => Promise.reject(new Error("exit status 1")),
        () => ["ok", "never"],
        "stop x: failed",
      );
    });
    rerender();
    expect(screen.getByText("stop x: failed")).toBeTruthy();
    expect(screen.getByText("exit status 1")).toBeTruthy();
  });
});
