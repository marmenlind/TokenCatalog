(() => {
  if (typeof document === "undefined") return;
  const chipControls = (chip: HTMLElement): HTMLElement[] => {
    if (chip.hidden || chip.getAttribute("aria-disabled") === "true") return [];
    if (chip.matches?.("[data-chip-action]")) {
      return (chip as HTMLButtonElement).disabled ? [] : [chip];
    }
    const primary = chip.querySelector<HTMLButtonElement>("[data-chip-select]");
    if (!primary || primary.disabled) return [];
    const remove = chip.querySelector<HTMLButtonElement>("[data-chip-remove]");
    return remove && !remove.disabled ? [primary, remove] : [primary];
  };
  const groupChips = (chip: HTMLElement): HTMLElement[] => {
    const ownerSet = chip.closest?.<HTMLElement>("[data-chip-set]") ?? null;
    const scope = ownerSet ?? chip.parentElement;
    if (!scope) return [chip];
    return Array.from(scope.querySelectorAll<HTMLElement>('[data-family="chip"]')).filter(
      (item) =>
        (item.closest?.<HTMLElement>("[data-chip-set]") ?? null) === ownerSet &&
        chipControls(item).length > 0,
    );
  };
  document.addEventListener("click", (event) => {
    const select = (event.target as Element | null)?.closest?.<HTMLElement>("[data-chip-select]"),
      remove = (event.target as Element | null)?.closest?.<HTMLElement>("[data-chip-remove]"),
      action = (event.target as Element | null)?.closest?.<HTMLElement>("[data-chip-action]");
    const chip = (select || remove || action)?.closest<HTMLElement>('[data-family="chip"]');
    if (!chip || chip.getAttribute("aria-disabled") === "true") return;
    if (select) {
      if (!chip.hasAttribute("data-chip-motion")) {
        chip.setAttribute("data-chip-motion", "");
        void chip.offsetWidth;
      }
      const chipSet = chip.closest?.<HTMLElement>("[data-chip-set]");
      const isRadio =
        select.getAttribute("role") === "radio" ||
        chipSet?.getAttribute("role") === "radiogroup";
      const selected = isRadio
        ? true
        : select.getAttribute("aria-pressed") !== "true";
      if (isRadio) {
        const ownerSet = chipSet ?? null;
        const scope = ownerSet ?? chip.parentElement;
        if (scope) {
          for (const sibling of Array.from(
            scope.querySelectorAll<HTMLElement>('[data-family="chip"]'),
          )) {
            if (sibling === chip) continue;
            if ((sibling.closest?.<HTMLElement>("[data-chip-set]") ?? null) !== ownerSet) {
              continue;
            }
            const btn = sibling.querySelector<HTMLElement>("[data-chip-select]");
            if (btn) {
              if (btn.getAttribute("role") === "radio") {
                btn.setAttribute("aria-checked", "false");
              } else {
                btn.setAttribute("aria-pressed", "false");
              }
              sibling.dataset.selected = "false";
            }
          }
        }
        if (select.getAttribute("role") === "radio") {
          select.setAttribute("aria-checked", "true");
        } else {
          select.setAttribute("aria-pressed", "true");
        }
      } else {
        select.setAttribute("aria-pressed", String(selected));
      }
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
    if ((event.key === "Delete" || event.key === "Backspace") && primary && remove) {
      event.preventDefault();
      remove.click();
      return;
    }
    const rtl = getComputedStyle(chip).direction === "rtl",
      forward = event.key === (rtl ? "ArrowLeft" : "ArrowRight"),
      backward = event.key === (rtl ? "ArrowRight" : "ArrowLeft");
    if (!forward && !backward) return;
    if (forward && primary && remove && event.target === primary) {
      event.preventDefault();
      remove.focus({ preventScroll: true });
      return;
    }
    if (backward && primary && remove && event.target === remove) {
      event.preventDefault();
      primary.focus({ preventScroll: true });
      return;
    }
    const siblings = groupChips(chip);
    if (siblings.length < 2) return;
    const idx = siblings.indexOf(chip);
    if (idx < 0) return;
    const nextChip = siblings[(idx + (forward ? 1 : -1) + siblings.length) % siblings.length];
    const controls = chipControls(nextChip);
    if (!controls.length) return;
    event.preventDefault();
    const target = forward ? controls[0] : controls[controls.length - 1];
    target.focus({ preventScroll: true });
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
