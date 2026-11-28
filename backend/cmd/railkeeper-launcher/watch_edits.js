(() => {
  if (window.top !== window) return;

  // The controls of an editor can be replaced while its draft is still open.
  // Keep the whole form or dialog dirty until it is reset or closed.
  const edited = new Set();
  const remember = (field) => edited.add(field.closest("form, [role=dialog]") ?? field);
  const mark = (event) => {
    const field = event.target;
    if (field instanceof Element &&
        field.matches('input:not([type=search]), textarea, select, [contenteditable]')) {
      remember(field);
    }
  };

  document.addEventListener("input", mark, true);
  document.addEventListener("change", mark, true);
  document.addEventListener("railkeeper:draft-input", (event) => {
    if (event.target instanceof Element) remember(event.target);
  }, true);
  document.addEventListener("reset", (event) => edited.delete(event.target), true);
  new MutationObserver(() => {
    for (const owner of edited) {
      if (!owner.isConnected) edited.delete(owner);
    }
  }).observe(document, { childList: true, subtree: true });
  // Some editor controls update their draft directly without DOM input events.
  Object.defineProperty(window, "__railKeeperHasEdits", {
    value: () => edited.size > 0 || document.querySelector("[data-railkeeper-editing]") !== null
  });
})();
