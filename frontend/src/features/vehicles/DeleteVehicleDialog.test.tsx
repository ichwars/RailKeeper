import { render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { vehicleFixture } from "../../test/fixtures/vehicles";
import { DeleteVehicleDialog } from "./VehicleDialogs";

it("warns before deleting the last set vehicle, using the full set size", () => {
  const set = { id: "set-1", inventoryNumber: "RK-SET-1", name: "Rheingold", manufacturer: "Roco",
    gauge: "H0", memberCount: 2, position: 0 };
  const handlers = { onClose: vi.fn(), onConfirm: vi.fn() };
  const { rerender } = render(<DeleteVehicleDialog vehicle={vehicleFixture({ vehicleSet: set })} {...handlers} />);
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();

  rerender(<DeleteVehicleDialog vehicle={vehicleFixture({ vehicleSet: { ...set, memberCount: 1 } })} {...handlers} />);
  expect(screen.getByRole("alert")).toHaveTextContent(
    "Dies ist das letzte Fahrzeug im Set „Rheingold“. Mit diesem Fahrzeug werden auch das Set und alle seine Beilagen gelöscht."
  );
  expect(handlers.onConfirm).not.toHaveBeenCalled();
});
