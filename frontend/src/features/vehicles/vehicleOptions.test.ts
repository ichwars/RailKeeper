import { describe, expect, it } from "vitest";

import { adapterOptions } from "./vehicleOptions";

describe("vehicle adapter options", () => {
  it("includes E24 and keeps the PluX options in numeric order", () => {
    expect(adapterOptions).toEqual([
      "NEM 651",
      "NEM 652",
      "PluX12",
      "PluX16",
      "PluX22",
      "MTC21",
      "Next18",
      "E24",
      "8-polig",
      "21-polig"
    ]);
  });
});
