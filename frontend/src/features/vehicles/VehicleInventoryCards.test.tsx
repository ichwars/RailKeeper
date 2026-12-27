import { render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { vehicleFixture } from "../../test/fixtures/vehicles";
import { VehicleInventoryCards } from "./VehicleInventoryCards";
import type { VehicleInventorySetGroup } from "./vehicleSetGroups";

const callbacks = {
  onOpenDetail: vi.fn(),
  onOpenEdit: vi.fn(),
  onDelete: vi.fn(),
  onOpenSet: vi.fn(),
  renderQuickMenu: () => null,
};

function setGroup(mainImage?: VehicleInventorySetGroup["set"]["mainImage"]): VehicleInventorySetGroup {
  return {
    kind: "set", id: "set", members: [], visibleMemberCount: 0, totalMemberCount: 2,
    set: {
      id: "set", name: "Rheingold", inventoryNumber: "RK-SET-000001", manufacturer: "Roco",
      gauge: "H0", memberCount: 2, position: 0, mainImage,
    },
  };
}

describe("vehicle inventory cards", () => {
  it("uses the resolved set thumbnail and falls back to the full image when needed", () => {
    const mainImage = {
      source: "automatic" as const, vehicleId: "member", imageId: "image",
      url: "/member-image", thumbnailUrl: "/member-thumbnail",
    };
    const { container, rerender } = render(<VehicleInventoryCards {...callbacks} groups={[setGroup(mainImage)]} />);
    const image = () => container.querySelector("img");
    expect(image()).toHaveAttribute("src", "/member-thumbnail");
    expect(image()).toHaveAttribute("loading", "lazy");
    rerender(<VehicleInventoryCards {...callbacks} groups={[setGroup({ ...mainImage, thumbnailUrl: undefined })]} />);
    expect(image()).toHaveAttribute("src", "/member-image");
  });

  it("shows a placeholder for both kinds of card when no image is available", () => {
    const vehicle = vehicleFixture({ name: "Lok ohne Bild", images: [] });
    render(<VehicleInventoryCards {...callbacks} groups={[setGroup(), { kind: "single", vehicle }]} />);

    for (const name of ["Rheingold", vehicle.name]) {
      const card = screen.getByRole("heading", { name }).closest("article")!;
      expect(within(card).getByText("Keine Vorschau")).toBeVisible();
      expect(card.querySelector("img")).toBeNull();
    }
  });
});
