// Pure helper functions used by the React islands.
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  addressSpaceFor,
  api,
  ApiError,
  errorDetail,
  formatBytes,
  formatUptime,
  getApiBase,
  getApiToken,
  normalizeApiBase,
  resolveApiUrl,
  setApiBase,
  setApiToken,
  startPolling,
  subscribeApiBase,
  timeAgo,
} from "@/lib/client";

describe("formatBytes", () => {
  it("returns a dash for zero/negative/invalid values", () => {
    expect(formatBytes(0)).toBe("—");
    expect(formatBytes(-5)).toBe("—");
    expect(formatBytes(Number.NaN)).toBe("—");
  });

  it("formats bytes without decimals", () => {
    expect(formatBytes(1)).toBe("1 B");
    expect(formatBytes(500)).toBe("500 B");
  });

  it("formats KB/MB/GB with one decimal under 100", () => {
    expect(formatBytes(1024)).toBe("1.0 KB");
    expect(formatBytes(1536)).toBe("1.5 KB");
    expect(formatBytes(1024 * 1024)).toBe("1.0 MB");
    expect(formatBytes(1024 ** 3)).toBe("1.0 GB");
  });

  it("drops decimals once the value is 100+ units", () => {
    expect(formatBytes(100 * 1024)).toBe("100 KB");
  });

  it("caps at the largest unit", () => {
    expect(formatBytes(1024 ** 5)).toBe("1024 TB");
  });
});

describe("formatUptime", () => {
  it("returns a dash for null/invalid", () => {
    expect(formatUptime(null)).toBe("—");
    expect(formatUptime(Number.NaN)).toBe("—");
  });

  it("renders days, hours, minutes and seconds", () => {
    expect(formatUptime(59)).toBe("59s");
    expect(formatUptime(60)).toBe("1m");
    expect(formatUptime(3661)).toBe("1h 1m");
    expect(formatUptime(2 * 86400 + 3600)).toBe("2d 1h");
  });
});

describe("timeAgo", () => {
  it("labels very recent timestamps", () => {
    expect(timeAgo(new Date().toISOString())).toBe("just now");
  });

  it("renders minutes, hours and days", () => {
    const now = Date.now();
    expect(timeAgo(new Date(now - 5 * 60_000).toISOString())).toBe("5 min ago");
    expect(timeAgo(new Date(now - 3 * 3_600_000).toISOString())).toBe("3 h ago");
    expect(timeAgo(new Date(now - 2 * 86_400_000).toISOString())).toBe("2 days ago");
  });
});

const fetchMock = vi.hoisted(() => vi.fn());

describe("api", () => {
  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("marks mutating requests with the CSRF header and same-origin credentials", async () => {
    fetchMock.mockResolvedValue(new Response(JSON.stringify({ ok: 1 })));
    await api("/api/servers/x/action", { method: "POST", json: {} });
    const [, init] = fetchMock.mock.calls[0];
    expect(init.credentials).toBe("same-origin");
    expect(init.headers).toBeInstanceOf(Headers);
    expect(init.headers.get("x-mcpanel")).toBe("1");
    expect(init.method).toBe("POST");
  });

  it("serializes the json option into a request body", async () => {
    fetchMock.mockResolvedValue(new Response("{}", { status: 200 }));
    await api("/api/servers", { method: "POST", json: { name: "vanilla" } });
    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers.get("content-type")).toBe("application/json");
    expect(init.body).toBe(JSON.stringify({ name: "vanilla" }));
  });

  it("keeps custom headers when json is not used", async () => {
    fetchMock.mockResolvedValue(new Response("{}"));
    await api("/api/x", { headers: { authorization: "Bearer t" } });
    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers.get("authorization")).toBe("Bearer t");
    expect(init.headers.get("content-type")).toBeNull();
    expect(init.body).toBeUndefined();
  });

  it("throws the server's error message on failure", async () => {
    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ error: "server busy" }), { status: 409 }),
    );
    await expect(api("/api/x")).rejects.toThrow("server busy");
  });

  it("falls back to output when an error response omits the error field", async () => {
    fetchMock.mockResolvedValue(
      new Response(
        JSON.stringify({ ok: false, output: "add the server pack for CF_MODPACK_ZIP" }),
        {
          status: 500,
        },
      ),
    );
    await expect(api("/api/action/superheroes-rpg/start", { method: "POST" })).rejects.toThrow(
      "add the server pack for CF_MODPACK_ZIP",
    );
  });

  it("falls back to the HTTP status when an error body is not JSON", async () => {
    fetchMock.mockResolvedValue(new Response("<html>502</html>", { status: 502 }));
    await expect(api("/api/x")).rejects.toThrow("Error 502");
  });

  it("resolves with an empty object for a non-JSON success body", async () => {
    fetchMock.mockResolvedValue(new Response("Accepted", { status: 202 }));
    await expect(api("/api/x")).resolves.toEqual({});
  });
});

describe("startPolling", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.stubGlobal("document", {
      visibilityState: "visible",
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    });
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it("fetches immediately and then on every interval tick", () => {
    const fn = vi.fn();
    const stop = startPolling(fn, 5_000);
    expect(fn).toHaveBeenCalledTimes(1);

    vi.advanceTimersByTime(5_000);
    expect(fn).toHaveBeenCalledTimes(2);
    vi.advanceTimersByTime(5_000);
    expect(fn).toHaveBeenCalledTimes(3);
    stop();
  });

  it("skips ticks while the tab is hidden", () => {
    const fn = vi.fn();
    const document = globalThis.document as { visibilityState: string };
    const stop = startPolling(fn, 5_000);

    document.visibilityState = "hidden";
    vi.advanceTimersByTime(15_000);
    expect(fn).toHaveBeenCalledTimes(1); // only the initial call

    document.visibilityState = "visible";
    vi.advanceTimersByTime(5_000);
    expect(fn).toHaveBeenCalledTimes(2);
    stop();
  });

  it("stop() cancels the interval and the visibility listener", () => {
    const fn = vi.fn();
    const doc = globalThis.document as unknown as {
      visibilityState: string;
      addEventListener: ReturnType<typeof vi.fn>;
      removeEventListener: ReturnType<typeof vi.fn>;
    };
    const stop = startPolling(fn, 5_000);

    stop();
    expect(doc.removeEventListener).toHaveBeenCalledWith(
      "visibilitychange",
      doc.addEventListener.mock.calls[0][1],
    );
    vi.advanceTimersByTime(20_000);
    expect(fn).toHaveBeenCalledTimes(1);
  });
});

function createMemoryStorage(): Storage {
  const store = new Map<string, string>();
  return {
    get length() {
      return store.size;
    },
    clear: () => store.clear(),
    getItem: (key) => store.get(key) ?? null,
    key: (index) => [...store.keys()][index] ?? null,
    removeItem: (key) => {
      store.delete(key);
    },
    setItem: (key, value) => {
      store.set(key, value);
    },
  };
}

describe("API base configuration", () => {
  beforeEach(() => {
    vi.stubGlobal("window", { localStorage: createMemoryStorage() });
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("normalizes valid http/https URLs and trims trailing slashes", () => {
    expect(normalizeApiBase("  http://192.168.1.50:8080///  ")).toBe("http://192.168.1.50:8080");
    expect(normalizeApiBase("https://mc.example.com/api/")).toBe("https://mc.example.com/api");
    expect(normalizeApiBase("   ")).toBe("");
  });

  it("rejects malformed URLs, non-http schemes, and query/hash fragments", () => {
    expect(() => normalizeApiBase("not a url")).toThrow(/valid http:\/\/ or https:\/\//i);
    expect(() => normalizeApiBase("ftp://example.com")).toThrow(/http:\/\/ or https:\/\//i);
    expect(() => normalizeApiBase("javascript:alert(1)")).toThrow(/http:\/\/ or https:\/\//i);
    expect(() => normalizeApiBase("https://mc.example.com?foo=1")).toThrow(/query|fragment/i);
    expect(() => normalizeApiBase("https://mc.example.com#section")).toThrow(/query|fragment/i);
  });

  it("persists the URL, notifies subscribers, and clears the cached token on change", () => {
    const listener = vi.fn();
    const unsubscribe = subscribeApiBase(listener);

    setApiToken("secret-token");
    expect(getApiToken()).toBe("secret-token");

    expect(setApiBase("https://panel.example.com/")).toBe("https://panel.example.com");
    expect(getApiBase()).toBe("https://panel.example.com");
    expect(resolveApiUrl("/api/status")).toBe("https://panel.example.com/api/status");
    expect(getApiToken()).toBe("");
    expect(listener).toHaveBeenCalledTimes(1);

    // Setting the exact same normalized URL is a no-op and preserves the token.
    setApiToken("new-token");
    setApiBase("https://panel.example.com///");
    expect(getApiToken()).toBe("new-token");
    expect(listener).toHaveBeenCalledTimes(1);

    // Clearing resets to same-origin (empty string in SSR mode) and notifies.
    expect(setApiBase("")).toBe("");
    expect(getApiBase()).toBe("");
    expect(getApiToken()).toBe("");
    expect(listener).toHaveBeenCalledTimes(2);

    unsubscribe();
    setApiBase("http://127.0.0.1:8080");
    expect(listener).toHaveBeenCalledTimes(2);
  });
});

describe("API errors", () => {
  beforeEach(() => {
    vi.stubGlobal("window", { localStorage: createMemoryStorage() });
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("names the API URL when the API cannot be reached", async () => {
    setApiBase("https://gone-tunnel.trycloudflare.com");
    fetchMock.mockRejectedValue(new TypeError("NetworkError when attempting to fetch resource."));
    await expect(api("/api/status")).rejects.toThrow(
      /Cannot reach the API at https:\/\/gone-tunnel\.trycloudflare\.com.*mcservers serve/,
    );
  });

  it("keeps the cause and the command output of a failed action apart", async () => {
    fetchMock.mockResolvedValue(
      new Response(
        JSON.stringify({ ok: false, error: "router address in use", output: "Container Starting" }),
        { status: 409 },
      ),
    );
    const err = (await api("/api/action/x/start", { method: "POST", json: {} }).catch(
      (e: unknown) => e,
    )) as ApiError;
    expect(err).toBeInstanceOf(ApiError);
    expect(err.message).toBe("router address in use");
    expect(err.status).toBe(409);
    expect(errorDetail(err)).toBe("router address in use\n\nContainer Starting");
  });
});

describe("addressSpaceFor", () => {
  it("names the private address space of an http nip.io API", () => {
    expect(addressSpaceFor("http://192.168.1.10.nip.io:8080")).toBe("local");
    expect(addressSpaceFor("http://panel.10-0-0-5.nip.io")).toBe("local");
    expect(addressSpaceFor("http://172.20.1.1.nip.io")).toBe("local");
    expect(addressSpaceFor("http://127.0.0.1.nip.io:8080")).toBe("loopback");
  });

  it("leaves HTTPS, IP literals, public nip.io and other hosts alone", () => {
    expect(addressSpaceFor("https://192.168.1.10.nip.io")).toBeUndefined();
    expect(addressSpaceFor("http://192.168.1.10:8080")).toBeUndefined();
    expect(addressSpaceFor("http://8.8.8.8.nip.io")).toBeUndefined();
    expect(addressSpaceFor("http://172.32.0.1.nip.io")).toBeUndefined();
    expect(addressSpaceFor("https://mc.example.com")).toBeUndefined();
    expect(addressSpaceFor("")).toBeUndefined();
  });
});

describe("remote API requests", () => {
  beforeEach(() => {
    vi.stubGlobal("window", { localStorage: createMemoryStorage() });
    vi.stubGlobal("fetch", fetchMock);
    fetchMock.mockReset();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("send targetAddressSpace to an http nip.io API on the local network", async () => {
    setApiBase("http://192.168.1.10.nip.io:8080");
    fetchMock.mockResolvedValue(new Response("{}"));
    await api("/api/status");
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("http://192.168.1.10.nip.io:8080/api/status");
    expect(init.targetAddressSpace).toBe("local");
  });

  it("name the local network permission and the HTTPS tunnel when the API is unreachable", async () => {
    setApiBase("http://192.168.1.10:8080");
    fetchMock.mockRejectedValue(new TypeError("Failed to fetch"));
    await expect(api("/api/status")).rejects.toThrow(/local network.*HTTPS tunnel/s);
  });
});
