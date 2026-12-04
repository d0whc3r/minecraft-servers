// @vitest-environment jsdom
// Shared API endpoint control across Overview (Dashboard) and Admin (Login + AdminTabs).
import { createElement } from "react";
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from "vitest";
import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { getApiBase, setApiBase } from "@/lib/client";
import { ApiEndpointControl } from "@/components/ApiEndpointControl";
import Dashboard from "@/components/dashboard/Dashboard";
import { Login } from "@/components/admin/Login";
import { AdminTabs } from "@/components/admin/AdminTabs";
import AdminApp from "@/components/admin/AdminApp";

const emptyStatus = {
  now: Date.now(),
  cached: false,
  router: { domain: "mc.test", port: 25565 },
  servers: [],
  summary: {
    total: 0,
    running: 0,
    stopped: 0,
    unhealthy: 0,
    playersOnline: 0,
    playersMax: 0,
  },
};

describe("ApiEndpointControl shared between Overview and Admin", () => {
  let fetchMock: Mock<typeof fetch>;

  beforeEach(() => {
    window.localStorage.clear();
    fetchMock = vi.fn<typeof fetch>(async (input) => {
      const url = String(input);
      if (url.endsWith("/api/auth/me")) {
        return new Response(JSON.stringify({ authed: false, user: null, publicView: true }), {
          status: 200,
        });
      }
      if (url.endsWith("/api/status")) {
        return new Response(JSON.stringify(emptyStatus), { status: 200 });
      }
      return new Response(JSON.stringify({ ok: true }), { status: 200 });
    });
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    cleanup();
    window.localStorage.clear();
    vi.unstubAllGlobals();
    vi.unstubAllEnvs();
  });

  it("validates invalid URLs, saves valid URLs, and resets to default", () => {
    render(createElement(ApiEndpointControl));

    fireEvent.click(screen.getByRole("button", { name: /Configure API URL/ }));
    const input = screen.getByLabelText("API URL") as HTMLInputElement;

    fireEvent.change(input, { target: { value: "ftp://invalid.host" } });
    fireEvent.click(screen.getByRole("button", { name: "Save URL" }));
    expect(screen.getByRole("alert").textContent).toMatch(/http:\/\/ or https:\/\//i);
    expect(getApiBase()).toBe("");

    fireEvent.change(input, { target: { value: "https://mc-api.example.com/" } });
    fireEvent.click(screen.getByRole("button", { name: "Save URL" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(getApiBase()).toBe("https://mc-api.example.com");

    fireEvent.click(
      screen.getByRole("button", { name: /Configure API URL \(https:\/\/mc-api\.example\.com\)/ }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Reset to default" }));
    expect(getApiBase()).toBe("");
  });

  it("lets Overview configure the API URL and immediately reconnects using it", async () => {
    render(createElement(Dashboard));

    await waitFor(() => expect(fetchMock).toHaveBeenCalledWith("/api/status", expect.any(Object)));

    fireEvent.click(screen.getByRole("button", { name: /Configure API URL \(Same origin\)/ }));
    fireEvent.change(screen.getByLabelText("API URL"), {
      target: { value: "http://192.168.1.40:8080" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Save URL" }));

    expect(getApiBase()).toBe("http://192.168.1.40:8080");
    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "http://192.168.1.40:8080/api/status",
        expect.any(Object),
      ),
    );
  });

  it("shares the configured URL with Admin Login and AdminTabs", () => {
    setApiBase("http://192.168.1.40:8080");

    const { unmount } = render(createElement(Login, { onDone: vi.fn() }));
    expect(
      screen.getByRole("button", { name: /Configure API URL \(http:\/\/192\.168\.1\.40:8080\)/ }),
    ).toBeTruthy();
    expect(screen.getByLabelText("API Token")).toBeTruthy();
    unmount();

    render(
      createElement(AdminTabs, { onLogout: vi.fn(), toasts: { push: vi.fn(), update: vi.fn() } }),
    );
    fireEvent.click(
      screen.getByRole("button", { name: /Configure API URL \(http:\/\/192\.168\.1\.40:8080\)/ }),
    );
    fireEvent.change(screen.getByLabelText("API URL"), {
      target: { value: "https://remote.example.com" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Save URL" }));

    expect(getApiBase()).toBe("https://remote.example.com");
  });

  it("keeps the admin signed in when an earlier session check finishes after login", async () => {
    vi.stubEnv("PUBLIC_PANEL_STATIC", "1");
    const newBase = "https://mc-api.example.test";
    const sessionCheck = Promise.withResolvers<Response>();
    const defaultFetch = fetchMock.getMockImplementation()!;
    fetchMock.mockImplementation((input: RequestInfo | URL) => {
      if (String(input) === `${newBase}/api/auth/me`) return sessionCheck.promise;
      if (String(input) === `${newBase}/api/auth/login`) {
        return Promise.resolve(Response.json({ ok: true, token: "test-token" }));
      }
      return defaultFetch(input);
    });

    render(createElement(AdminApp));
    fireEvent.change(await screen.findByLabelText("Management API URL"), {
      target: { value: newBase },
    });
    fireEvent.change(screen.getByLabelText("API Token"), { target: { value: "test-token" } });
    fireEvent.click(screen.getByRole("button", { name: "Connect" }));

    await screen.findByRole("heading", { name: "Control room" });
    expect(fetchMock).toHaveBeenCalledWith(`${newBase}/api/auth/me`, expect.any(Object));

    await act(async () => {
      sessionCheck.resolve(Response.json({ authed: false, user: null, publicView: true }));
    });
    expect(screen.getByRole("heading", { name: "Control room" })).toBeTruthy();
  });
});
