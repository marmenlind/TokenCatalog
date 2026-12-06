(() => {
  if (typeof document === "undefined") return;
  document.addEventListener("click", (event) => {
    const select = (event.target as Element | null)?.closest?.("[data-chip-select]"),
      remove = (event.target as Element | null)?.closest?.("[data-chip-remove]"),
      action = (event.target as Element | null)?.closest?.("[data-chip-action]");
    const chip = (select || remove || action)?.closest<HTMLElement>('[data-family="chip"]');
    if (!chip || chip.getAttribute("aria-disabled") === "true") return;
    if (select) {
      if (!chip.hasAttribute("data-chip-motion")) {
        chip.setAttribute("data-chip-motion", "");
        void chip.offsetWidth;
      }
      const selected = select.getAttribute("aria-pressed") !== "true";
      select.setAttribute("aria-pressed", String(selected));
      chip.dataset.selected = String(selected);
      chip.dispatchEvent(
        new CustomEvent("md-chip-select", {
          bubbles: true,
          detail: { selected },
        }),
      );
    }
    if (action)
      chip.dispatchEvent(
        new CustomEvent("md-chip-action", {
          bubbles: true,
          detail: { label: action.textContent?.trim() ?? "" },
        }),
      );
    if (remove) {
      chip.hidden = true;
      chip.dispatchEvent(new CustomEvent("md-chip-remove", { bubbles: true }));
    }
  });
  document.addEventListener("keydown", (event) => {
    const chip = (event.target as Element | null)?.closest?.<HTMLElement>('[data-family="chip"]');
    if (!chip || chip.getAttribute("aria-disabled") === "true") return;
    const primary = chip.querySelector<HTMLElement>("[data-chip-select]"),
      remove = chip.querySelector<HTMLElement>("[data-chip-remove]");
    if (!primary || !remove) return;
    if (event.key === "Delete" || event.key === "Backspace") {
      event.preventDefault();
      remove.click();
      return;
    }
    const rtl = getComputedStyle(chip).direction === "rtl",
      forward = event.key === (rtl ? "ArrowLeft" : "ArrowRight"),
      backward = event.key === (rtl ? "ArrowRight" : "ArrowLeft");
    if (
      (forward && event.target === primary) ||
      (backward && event.target === remove)
    ) {
      event.preventDefault();
      (forward ? remove : primary).focus({ preventScroll: true });
    }
  });
  document.addEventListener("focusin", (event) => {
    const remove = (event.target as Element | null)?.closest?.("[data-chip-remove]");
    const primary = remove?.parentElement?.querySelector<HTMLElement>("[data-chip-select]");
    if (primary) primary.tabIndex = -1;
  });
  document.addEventListener("focusout", (event) => {
    const remove = (event.target as Element | null)?.closest?.("[data-chip-remove]");
    const primary = remove?.parentElement?.querySelector<HTMLElement>("[data-chip-select]");
    if (primary) primary.tabIndex = 0;
  });
})();
