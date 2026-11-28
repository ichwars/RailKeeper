// Native desktop close protection listens on the document. Dispatch from the
// field, since the custom menu or calendar may live in a portal.
export function reportDraftInput(field: Element | null) {
  field?.dispatchEvent(new Event("railkeeper:draft-input", { bubbles: true }));
}
