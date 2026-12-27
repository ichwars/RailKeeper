type TableRowMenuPlacementInput = {
  anchorTop: number;
  anchorBottom: number;
  menuHeight: number;
  viewportHeight: number;
};

type TableRowMenuFloatingPositionInput = TableRowMenuPlacementInput & {
  anchorRight: number;
  menuWidth: number;
  viewportWidth: number;
};

type TableRowMenuFloatingPosition = {
  top: number;
  left: number;
  maxHeight: number;
  openAbove: boolean;
};

export function tableRowMenuShouldOpenAbove({
  anchorTop,
  anchorBottom,
  menuHeight,
  viewportHeight
}: TableRowMenuPlacementInput) {
  const viewportGap = 8;
  const menuGap = 6;
  const spaceBelow = viewportHeight - anchorBottom - viewportGap - menuGap;
  const spaceAbove = anchorTop - viewportGap - menuGap;
  return spaceBelow < menuHeight && spaceAbove > spaceBelow;
}

export function tableRowMenuFloatingPosition({
  anchorTop,
  anchorBottom,
  anchorRight,
  menuWidth,
  menuHeight,
  viewportWidth,
  viewportHeight
}: TableRowMenuFloatingPositionInput): TableRowMenuFloatingPosition {
  const viewportGap = 8;
  const menuGap = 6;
  const spaceBelow = Math.max(0, viewportHeight - anchorBottom - viewportGap - menuGap);
  const spaceAbove = Math.max(0, anchorTop - viewportGap - menuGap);
  const openAbove = tableRowMenuShouldOpenAbove({
    anchorTop,
    anchorBottom,
    menuHeight,
    viewportHeight
  });
  const availableHeight = openAbove ? spaceAbove : spaceBelow;
  const maxHeight = Math.min(menuHeight, availableHeight);
  const maximumLeft = Math.max(viewportGap, viewportWidth - menuWidth - viewportGap);

  return {
    top: openAbove ? anchorTop - menuGap - maxHeight : anchorBottom + menuGap,
    left: Math.min(Math.max(viewportGap, anchorRight - menuWidth), maximumLeft),
    maxHeight,
    openAbove
  };
}
