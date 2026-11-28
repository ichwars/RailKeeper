import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { expect, it } from "vitest";

const watchEdits = readFileSync(resolve(
  import.meta.dirname, "../../../backend/cmd/railkeeper-launcher/watch_edits.js"
), "utf8");

it("keeps a vehicle draft dirty when its previous tab's controls unmount", async () => {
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
});
