import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { QrDialog } from "./VehicleDialogs";
import { emptyVehicle } from "./vehicleViewModel";

it("renders the QR preview as an image and keeps the print and download actions", () => {
  const svg = '<svg xmlns="http://www.w3.org/2000/svg"><title>QR &amp; Maß</title></svg>';
  const onPrint = vi.fn();
  const onDownloadPng = vi.fn();
  const onDownloadSvg = vi.fn();
  const props = { form: emptyVehicle, error: "", onClose: vi.fn(), onPrint, onDownloadPng, onDownloadSvg };
  const { rerender } = render(<QrDialog {...props} qrSvg="" />);

  const preview = screen.getByTitle("Druckansicht öffnen");
  const png = screen.getByRole("button", { name: "PNG" });
  const svgDownload = screen.getByRole("button", { name: "SVG" });
  expect(preview).toBeDisabled();
  expect(png).toBeDisabled();
  expect(svgDownload).toBeDisabled();

  rerender(<QrDialog {...props} qrSvg={svg} />);

  expect(preview.querySelector("img")).toHaveAttribute("src", `data:image/svg+xml,${encodeURIComponent(svg)}`);
  expect(preview.querySelector("svg")).toBeNull();
  fireEvent.click(preview);
  fireEvent.click(png);
  fireEvent.click(svgDownload);
  expect(onPrint).toHaveBeenCalledOnce();
  expect(onDownloadPng).toHaveBeenCalledOnce();
  expect(onDownloadSvg).toHaveBeenCalledOnce();
});
