import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { expect, it } from "vitest";

const watchEdits = readFileSync(resolve(
  import.meta.dirname, "../../../backend/cmd/railkeeper-launcher/watch_edits.js"
), "utf8");

it("protects edits across editor tabs and covers custom controls in an editing session", async () => {
  window.eval(watchEdits);
  const hasEdits = Reflect.get(window, "__railKeeperHasEdits") as () => boolean;
  const dialog = document.createElement("div");
  dialog.setAttribute("role", "dialog");
  const editor = document.createElement("form");
  dialog.append(editor);
  document.body.append(dialog);

  const modelTab = document.createElement("div");
  const name = document.createElement("input");
  modelTab.append(name);
  editor.append(modelTab);
  expect(hasEdits()).toBe(false);

  name.value = "New vehicle name";
  name.dispatchEvent(new Event("input", { bubbles: true }));
  expect(hasEdits()).toBe(true);

  modelTab.replaceWith(document.createElement("div"));
  await Promise.resolve(); // Deliver the mutation observer callback.
  expect(hasEdits()).toBe(true);

  editor.reset();
  expect(hasEdits()).toBe(false);

  const currentTabName = document.createElement("input");
  editor.append(currentTabName);
  currentTabName.dispatchEvent(new Event("change", { bubbles: true }));
  expect(hasEdits()).toBe(true);

  dialog.remove();
  await Promise.resolve();
  expect(hasEdits()).toBe(false);

  // The vehicle editor exposes edit mode even when a custom control changes
  // React state with a click and never dispatches input or change.
  const vehicleEditor = document.createElement("section");
  const option = document.createElement("button");
  vehicleEditor.append(option);
  document.body.append(vehicleEditor);
  expect(hasEdits()).toBe(false);

  let manufacturer = "";
  option.onclick = () => { manufacturer = "Example manufacturer"; };
  vehicleEditor.setAttribute("data-railkeeper-editing", "");
  option.click();
  expect(manufacturer).toBe("Example manufacturer");
  expect(hasEdits()).toBe(true);

  vehicleEditor.removeAttribute("data-railkeeper-editing");
  expect(hasEdits()).toBe(false);
  vehicleEditor.remove();

  const articleEditor = document.createElement("form");
  const selector = document.createElement("div");
  articleEditor.append(selector);
  document.body.append(articleEditor);
  selector.dispatchEvent(new Event("railkeeper:draft-input", { bubbles: true }));
  expect(hasEdits()).toBe(true);
  selector.remove();
  await Promise.resolve();
  expect(hasEdits()).toBe(true);
  articleEditor.remove();
  await Promise.resolve();
  expect(hasEdits()).toBe(false);
});
