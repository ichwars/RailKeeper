import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

const css = readFileSync(resolve(process.cwd(), "src/styles/vehicle-inventory.css"), "utf8");
const operationalCss = readFileSync(resolve(process.cwd(), "src/styles/operational-ui.css"), "utf8");
const cardsCss = readFileSync(resolve(process.cwd(), "src/styles/forms-controls.css"), "utf8");
const appCss = readFileSync(resolve(process.cwd(), "src/app/styles.css"), "utf8");
const responsiveCss = readFileSync(resolve(process.cwd(), "src/styles/overrides-responsive.css"), "utf8");
const inventoryResponsiveCss = readFileSync(
  resolve(process.cwd(), "src/styles/vehicle-inventory-responsive.css"),
  "utf8",
);
const inventoryPanelSource = readFileSync(
  resolve(process.cwd(), "src/features/vehicles/VehicleInventoryPanel.tsx"),
  "utf8",
);

describe("vehicle inventory column layout", () => {
  it("imports a focused vehicle inventory stylesheet", () => {
    expect(appCss).toContain('@import "../styles/vehicle-inventory.css";');
    expect(appCss).toContain('@import "../styles/vehicle-inventory-responsive.css";');
    expect(appCss.indexOf('@import "../styles/overrides-responsive.css";')).toBeLessThan(
      appCss.indexOf('@import "../styles/vehicle-inventory-responsive.css";'),
    );
  });

  it("bounds the long column picker", () => {
    expect(css).toMatch(/\.vehicle-column-picker-popover\s*\{[^}]*width:\s*min\(680px,\s*calc\(100vw\s*-\s*32px\)\)/s);
  });

  it("uses an expandable compact mobile card with a narrow fallback", () => {
    expect(css).toMatch(/\.vehicle-mobile-toggle\s*\{[^}]*grid-template-columns:\s*64px\s+minmax\(0,\s*1fr\)\s+24px/s);
    expect(css).toMatch(/\.vehicle-mobile-fields\s*\{[^}]*grid-template-columns:\s*repeat\(2,\s*minmax\(0,\s*1fr\)\)/s);
    expect(css).toMatch(/@media\s*\(max-width:\s*420px\)[\s\S]*\.vehicle-mobile-fields\s*\{[^}]*grid-template-columns:\s*1fr/s);
  });

	it("uses a one-column set hierarchy with accessible action targets", () => {
		expect(css).toMatch(/\.vehicle-mobile-set-card\s*\{[^}]*grid-template-columns:\s*1fr/s);
		expect(css).toMatch(/\.vehicle-mobile-set-actions button\s*\{[^}]*min-height:\s*44px/s);
		expect(css).toMatch(/\.vehicle-mobile-set-actions button\s*\{[^}]*min-width:\s*44px/s);
	});

  it("keeps mobile quick menus inside the viewport", () => {
    expect(operationalCss).toMatch(/\.table-row-popover\s*\{[^}]*position:\s*fixed/s);
    expect(operationalCss).toMatch(/\.table-row-popover\s*\{[^}]*max-width:\s*min\(320px, calc\(100vw - 16px\)\)/s);
    expect(operationalCss).toMatch(/\.table-row-popover\s*\{[^}]*overflow:\s*auto/s);
  });

  it("keeps the card tracks in the grid and clips centered, full-bleed images at the rounded frame", () => {
    expect(cardsCss).toMatch(/\.inventory-card-grid\s*\{[^}]*minmax\(min\(100%,\s*260px\),\s*1fr\)/s);
    expect(cardsCss).toMatch(/\.inventory-card\s*\{[^}]*overflow:\s*hidden[^}]*border-radius:\s*var\(--radius-md\)/s);
    expect(cardsCss).toMatch(/\.inventory-card-media\s*\{[^}]*position:\s*relative[^}]*padding:\s*0/s);
    expect(cardsCss).toMatch(/\.inventory-card-media img\s*\{[^}]*inset:\s*0[^}]*object-fit:\s*cover[^}]*object-position:\s*center center/s);
  });

  it("clips long data cells without clipping the desktop action menu", () => {
    expect(css).toMatch(/\.vehicle-inventory-table td:not\(\.actions-cell\)\s*\{[^}]*overflow:\s*hidden/s);
    expect(css).toMatch(/\.vehicle-inventory-table td\.actions-cell\s*\{[^}]*overflow:\s*visible/s);
  });

  it("fills the desktop wrapper but preserves configured overflow widths", () => {
    expect(css).toMatch(/\.vehicle-inventory-table\s*\{[^}]*width:\s*max\(100%,\s*var\(--vehicle-table-min-width\)\)[^}]*min-width:\s*var\(--vehicle-table-min-width\)[^}]*table-layout:\s*fixed/s);
    expect(operationalCss).toMatch(/\.operational-table-scroll table thead th\s*\{[^}]*position:\s*sticky/s);
    expect(css).toMatch(/\.vehicle-inventory-table \.table-fill-cell\s*\{[^}]*padding:\s*0[^}]*pointer-events:\s*none/s);
    expect(css).not.toMatch(/--vehicle-data-column-count,\s*8/);
  });

  it("keeps the next appointment card wide until the status row stacks", () => {
    expect(inventoryResponsiveCss).toMatch(
      /@media\s*\(max-width:\s*640px\)[\s\S]*?\.inventory-status-row\s*\{[^}]*grid-template-columns:\s*repeat\(2,\s*minmax\(0,\s*1fr\)\)[\s\S]*?\.inventory-status-card\.wide\s*\{[^}]*grid-column:\s*1\s*\/\s*-1/s,
    );
    expect(inventoryResponsiveCss).toMatch(
      /@media\s*\(max-width:\s*420px\)[\s\S]*?\.inventory-status-row\s*\{[^}]*grid-template-columns:\s*minmax\(0,\s*1fr\)/s,
    );
  });

  it("places four compact status cards before the wide next appointment card", () => {
    expect(inventoryPanelSource.indexOf('t("vehicles.imageCare")')).toBeLessThan(
      inventoryPanelSource.indexOf('t("vehicles.nextAppointment")'),
    );
  });

  it("keeps inventory breakpoints out of the shared responsive layer", () => {
    [
      ".inventory-head",
      ".inventory-status-row",
      ".inventory-toolbar",
      ".inventory-filter-row",
      ".inventory-mobile-list",
      ".inventory-desktop-content",
      ".inventory-card {",
      ".inventory-card-media",
    ].forEach((selector) => expect(responsiveCss).not.toContain(selector));
  });
});
