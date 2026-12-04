import { describe, expect, it } from "vitest";
import { MIN_COLUMN_WIDTH, resizeWithNeighbour } from "@/components/data-table/features";

describe("resizeWithNeighbour", () => {
  it("moves width to the right neighbour and keeps the total", () => {
    expect(resizeWithNeighbour([200, 100, 300], 0, 40)).toEqual([240, 60, 300]);
  });

  it("stops at the minimum width on either side", () => {
    expect(resizeWithNeighbour([200, 100, 300], 0, 500)).toEqual([
      300 - MIN_COLUMN_WIDTH,
      MIN_COLUMN_WIDTH,
      300,
    ]);
    expect(resizeWithNeighbour([200, 100, 300], 1, -500)).toEqual([
      200,
      MIN_COLUMN_WIDTH,
      400 - MIN_COLUMN_WIDTH,
    ]);
  });

  it("leaves the last column unchanged", () => {
    const widths = [200, 100];
    expect(resizeWithNeighbour(widths, 1, 50)).toBe(widths);
  });
});
