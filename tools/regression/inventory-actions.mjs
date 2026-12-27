export async function editInventoryRow(page, row, de) {
  const name = de ? "Kurzmenü" : "Quick menu";
  await row.getByRole("button", { name, exact: true }).click();
  await page.getByRole("menu", { name, exact: true })
    .getByRole("menuitem", { name: de ? "Bearbeiten" : "Edit", exact: true }).click();
}
