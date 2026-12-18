import { describe, expect, it, vi } from "vitest";

import { buildQrSvg, downloadQrPngFile, downloadQrSvgFile, printQrSvgLabel } from "./vehicleQr";
import { emptyVehicle } from "./vehicleViewModel";

const svg = '<svg xmlns="http://www.w3.org/2000/svg"><title>Größe &amp; Maß</title></svg>';

function openTestPrintWindow(decode: () => Promise<void>) {
  const printDocument = document.implementation.createHTMLDocument();
  const createElement = printDocument.createElement.bind(printDocument);
  vi.spyOn(printDocument, "createElement").mockImplementation((name: string) => {
    const element = createElement(name);
    if (element instanceof HTMLImageElement) element.decode = decode;
    return element;
  });
  const popup = { document: printDocument, focus: vi.fn(), print: vi.fn(), closed: false };
  vi.spyOn(window, "open").mockReturnValue(popup as unknown as Window);
  return popup;
}

describe("QR label printing", () => {
  it("embeds an image, renders details as text and waits for image decoding before printing", async () => {
    let finishDecoding = () => {};
    const decoding = new Promise<void>(resolve => { finishDecoding = resolve; });
    const popup = openTestPrintWindow(() => decoding);
    const printing = printQrSvgLabel(svg, {
      ...emptyVehicle,
      inventoryNumber: "LOK <7>",
      name: "<em>BR 86 & Tender</em>",
      digitalDecoderNumber: '"12"'
    });

    expect(popup.document.body.querySelectorAll("img")).toHaveLength(1);
    expect(popup.document.body.querySelector("img")?.getAttribute("src")).toBe(
      `data:image/svg+xml,${encodeURIComponent(svg)}`
    );
    expect(popup.document.querySelector("svg, em")).toBeNull();
    expect(popup.document.querySelector("strong")?.textContent).toBe("LOK <7>");
    expect(popup.document.querySelectorAll("span")[0]?.textContent).toBe("<em>BR 86 & Tender</em>");
    expect(popup.document.querySelectorAll("span")[1]?.textContent).toBe('"12"');
    expect(popup.print).not.toHaveBeenCalled();

    finishDecoding();
    await printing;
    expect(popup.focus).toHaveBeenCalledOnce();
    expect(popup.print).toHaveBeenCalledOnce();
  });

  it("reports an image decoding error without opening the print dialog", async () => {
    const error = new Error("could not decode QR image");
    const popup = openTestPrintWindow(() => Promise.reject(error));

    await expect(printQrSvgLabel(svg, emptyVehicle)).rejects.toBe(error);
    expect(popup.print).not.toHaveBeenCalled();
  });
});

describe("QR downloads", () => {
  it("downloads the generated SVG bytes with the original MIME type and filename", async () => {
    const createObjectURL = vi.fn<(blob: Blob) => string>(() => "blob:qr");
    const revokeObjectURL = vi.fn();
    vi.stubGlobal("URL", class extends URL {
      static createObjectURL = createObjectURL;
      static revokeObjectURL = revokeObjectURL;
    });
    const click = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
      expect(this.download).toBe("LOK-7-qr.svg");
      expect(this.href).toBe("blob:qr");
    });
    const generated = await buildQrSvg(null, { ...emptyVehicle, inventoryNumber: "LOK-7" });

    downloadQrSvgFile(generated, "LOK-7");

    expect(createObjectURL).toHaveBeenCalledOnce();
    const [[blob]] = createObjectURL.mock.calls;
    expect(blob.type).toBe("image/svg+xml");
    expect(await blob.text()).toBe(generated);
    expect(click).toHaveBeenCalledOnce();
    expect(revokeObjectURL).toHaveBeenCalledExactlyOnceWith("blob:qr");
  });

  it("downloads a PNG with the existing filename", async () => {
    const click = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
      expect(this.download).toBe("LOK-7-qr.png");
      expect(this.href).toMatch(/^data:image\/png;base64,iVBORw0KGgo/);
    });

    await downloadQrPngFile("Inventar-Nr.: LOK-7", "LOK-7");

    expect(click).toHaveBeenCalledOnce();
  });
});
