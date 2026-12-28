async function chooseInventoryRowAction(page, row, de, action) {
  const name = de ? "Kurzmenü" : "Quick menu";
  await row.getByRole("button", { name, exact: true }).click();
  await page.getByRole("menu", { name, exact: true })
    .getByRole("menuitem", { name: action, exact: true }).click();
}

export function editInventoryRow(page, row, de) {
  return chooseInventoryRowAction(page, row, de, de ? "Bearbeiten" : "Edit");
}

export function viewInventoryRow(page, row, de) {
  return chooseInventoryRowAction(page, row, de, de ? "Anzeigen" : "View");
}
