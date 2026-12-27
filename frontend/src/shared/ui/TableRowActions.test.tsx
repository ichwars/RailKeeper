import { Eye } from "lucide-react";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";

import { TableRowActions, TableRowMenuItem } from "./TableRowActions";

it("moves keyboard focus between available row actions and restores the trigger on close", async () => {
  const user = userEvent.setup();
  const edit = vi.fn();
  render(<TableRowActions label="Kurzmenü" menu>
    <div className="table-actions" role="presentation">
      <TableRowMenuItem icon={Eye} onClick={vi.fn()}>Ansehen</TableRowMenuItem>
      <TableRowMenuItem icon={Eye} onClick={vi.fn()} disabled>Gesperrt</TableRowMenuItem>
      <TableRowMenuItem icon={Eye} onClick={edit}>Bearbeiten</TableRowMenuItem>
    </div>
  </TableRowActions>);

  const trigger = screen.getByRole("button", { name: "Kurzmenü" });
  trigger.focus();
  await user.keyboard("{ArrowDown}");
  const menu = within(screen.getByRole("menu", { name: "Kurzmenü" }));
  expect(menu.getByRole("menuitem", { name: "Ansehen" })).toHaveFocus();
  await user.keyboard("{ArrowDown}");
  expect(menu.getByRole("menuitem", { name: "Bearbeiten" })).toHaveFocus();
  await user.keyboard("{Home}{ArrowUp}");
  expect(menu.getByRole("menuitem", { name: "Bearbeiten" })).toHaveFocus();
  await user.keyboard("{Escape}");
  expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  expect(trigger).toHaveFocus();

  await user.keyboard("{ArrowUp}{Enter}");
  expect(edit).toHaveBeenCalledOnce();
  expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  expect(trigger).toHaveFocus();
});

it("dismisses a row menu when a different row opens one", async () => {
  const user = userEvent.setup();
  render(<>
    <TableRowActions label="Aktionen Set" menu>
      <TableRowMenuItem icon={Eye} onClick={vi.fn()}>Set ansehen</TableRowMenuItem>
    </TableRowActions>
    <TableRowActions label="Aktionen Fahrzeug" menu>
      <TableRowMenuItem icon={Eye} onClick={vi.fn()}>Fahrzeug ansehen</TableRowMenuItem>
    </TableRowActions>
  </>);
  await user.click(screen.getByRole("button", { name: "Aktionen Set" }));
  expect(screen.getByRole("menu", { name: "Aktionen Set" })).toBeVisible();
  await user.click(screen.getByRole("button", { name: "Aktionen Fahrzeug" }));
  expect(screen.getAllByRole("menu")).toHaveLength(1);
  expect(screen.getByRole("menuitem", { name: "Fahrzeug ansehen" })).toHaveFocus();
});
