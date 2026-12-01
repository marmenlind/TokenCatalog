import { navigationIndex } from "../helpers/navigation.ts";

function groupButton(target: EventTarget | null): HTMLButtonElement | null {
  const el = target as Element | null;
  return (
    el?.closest?.<HTMLButtonElement>("[data-group-button]") ??
    el?.closest?.<HTMLButtonElement>(
      ".md-button-group > button, .md-button-group > .md-button, .md-button-group > .md-icon-button",
    ) ??
    null
  );
}

function groupOverflowItems(group: HTMLElement): HTMLButtonElement[] {
  return [
    ...group.querySelectorAll<HTMLButtonElement>(
      ":scope > .md-button:not([data-group-overflow-trigger]), :scope > .md-icon-button:not([data-group-overflow-trigger])",
    ),
  ];
}

function syncGroupOverflow(group: HTMLElement) {
  const trigger = group.querySelector<HTMLButtonElement>("[data-group-overflow-trigger]");
  if (!trigger) return;
  const items = groupOverflowItems(group);
  if (items.length === 0) return;
  items.forEach((item) => (item.hidden = false));
  trigger.hidden = true;
  const parent = group.parentElement;
  if (!parent) return;
  const groupStyle = getComputedStyle(group);
  const gap = parseFloat(groupStyle.columnGap || groupStyle.gap) || 0;
  const maxInline = parseFloat(groupStyle.maxInlineSize);
  const available = Number.isFinite(maxInline)
    ? Math.min(parent.clientWidth, maxInline)
    : parent.clientWidth;
  const itemWidth = (item: HTMLElement) => {
    const cs = getComputedStyle(item);
    return (
      item.offsetWidth +
      (parseFloat(cs.marginLeft) || 0) +
      (parseFloat(cs.marginRight) || 0)
    );
  };
  const totalWidth = (visible: HTMLElement[]) =>
    visible.reduce((sum, item) => sum + itemWidth(item), 0) +
    Math.max(0, visible.length - 1) * gap;
  const visibleItems = () => items.filter((item) => !item.hidden);
  if (totalWidth(visibleItems()) > available) {
    trigger.hidden = false;
    for (const item of items.slice(1).reverse()) {
      if (totalWidth([...visibleItems(), trigger]) <= available) break;
      item.hidden = true;
    }
  }
  const menuId =
    trigger.getAttribute("data-menu-open") ||
    trigger.getAttribute("aria-controls") ||
    "";
  const menu =
    (menuId ? document.getElementById(menuId) : null) ??
    parent.querySelector<HTMLElement>(".md-menu");
  if (menu) {
    for (const [index, item] of items.entries()) {
      const key = item.dataset.groupButton ?? String(index);
      const proxy = menu.querySelector<HTMLElement>(
        `[data-group-overflow-item="${key}"]`,
      );
      if (!proxy) continue;
      proxy.hidden = !item.hidden;
      const proxyBtn = proxy.matches("button")
        ? (proxy as HTMLButtonElement)
        : proxy.querySelector<HTMLButtonElement>("button");
      if (proxyBtn) {
        proxyBtn.disabled = item.disabled;
        if (item.hasAttribute("aria-pressed")) {
          proxyBtn.setAttribute(
            "aria-pressed",
            item.getAttribute("aria-pressed") || "false",
          );
        } else {
          proxyBtn.removeAttribute("aria-pressed");
        }
      }
    }
  }
  const navigable = [...items, trigger].filter(
    (item) =>
      !item.hidden &&
      !item.disabled &&
      item.getAttribute("aria-disabled") !== "true",
  );
  if (!navigable.some((item) => item.tabIndex === 0)) {
    const first = navigable[0];
    for (const item of [...items, trigger]) {
      item.tabIndex = item === first ? 0 : -1;
    }
  }
}

(() => {
  if (typeof document === "undefined") return;
  document.addEventListener("click", (event) => {
    const proxy = (event.target as Element | null)?.closest?.<HTMLElement>(
      "[data-group-overflow-proxy]",
    );
    if (proxy?.hasAttribute?.("data-group-overflow-proxy")) {
      const targetKey =
        proxy.closest?.<HTMLElement>("[data-group-overflow-item]")?.dataset
          ?.groupOverflowItem ?? proxy.dataset?.groupOverflowProxy;
      const menu = proxy.closest?.<HTMLElement>(".md-menu");
      const trigger = menu?.id
        ? document.querySelector<HTMLElement>(
            `[data-group-overflow-trigger][aria-controls="${menu.id}"], [data-group-overflow-trigger][data-menu-open="${menu.id}"]`,
          )
        : menu?.parentElement?.querySelector<HTMLElement>(
            "[data-group-overflow-trigger]",
          );
      const group = trigger?.closest<HTMLElement>(".md-button-group");
      const target =
        group && targetKey
          ? ([...group.querySelectorAll<HTMLButtonElement>("button")].find(
              (b, i) => (b.dataset.groupButton ?? String(i)) === targetKey,
            ) ?? null)
          : null;
      if (target && !target.disabled) {
        target.click();
        if (group) syncGroupOverflow(group);
      }
      return;
    }

    const button = groupButton(event.target);
    if (!button || button.disabled) return;
    const group = button.closest<HTMLElement>(".md-button-group");
    if (!group) return;
    if (
      (group.dataset.control === "connected" ||
        group.dataset.control === "standard") &&
      group.dataset.shape === "single" &&
      button.hasAttribute("aria-pressed") &&
      !group.hasAttribute("data-controlled")
    ) {
      if (group.dataset.selection === "optional") {
        if (button.getAttribute("aria-pressed") === "true") {
          for (const item of group.querySelectorAll("button[aria-pressed]"))
            if (item !== button) item.setAttribute("aria-pressed", "false");
        }
      } else {
        for (const item of group.querySelectorAll("button[aria-pressed]"))
          item.setAttribute("aria-pressed", String(item === button));
      }
    }
    button.dispatchEvent(
      new CustomEvent("md-button-group-action", { bubbles: true }),
    );
  });
  document.addEventListener("focusin", (event) => {
    const button = groupButton(event.target);
    if (button)
      for (const item of button
        .closest<HTMLElement>(".md-button-group")
        ?.querySelectorAll("button") || [])
        item.tabIndex = item === button ? 0 : -1;
  });
  document.addEventListener("keydown", (event) => {
    const button = groupButton(event.target);
    if (!button) return;
    const group = button.closest<HTMLElement>(".md-button-group");
    if (!group) return;
    const items = [
      ...group.querySelectorAll<HTMLButtonElement>(
        'button:not(:disabled):not([aria-disabled="true"]):not([hidden])',
      ),
    ].filter(
      (item) =>
        item.getClientRects().length &&
        !item.closest("[inert]") &&
        getComputedStyle(item).visibility === "visible",
    );
    if (!items.includes(button)) return;
    const next = navigationIndex(
      items.indexOf(button),
      items.length,
      event.key,
      true,
      getComputedStyle(group).direction === "rtl",
    );
    if (next !== null) {
      event.preventDefault();
      for (const item of group.querySelectorAll("button"))
        item.tabIndex = item === items[next] ? 0 : -1;
      items[next]?.focus();
    }
  });

  if (typeof ResizeObserver !== "undefined") {
    const groupResize = new ResizeObserver((records) => {
      for (const { target } of records) {
        const el = target as Element;
        const group = el.matches(".md-button-group")
          ? (el as HTMLElement)
          : (el.closest<HTMLElement>(".md-button-group") ??
            el.querySelector<HTMLElement>(".md-button-group"));
        if (group) syncGroupOverflow(group);
      }
    });
    const initializeOverflow = (root: ParentNode = document) => {
      for (const trigger of root.querySelectorAll<HTMLElement>(
        ".md-button-group [data-group-overflow-trigger]",
      )) {
        const group = trigger.closest<HTMLElement>(".md-button-group");
        if (!group || group.hasAttribute("data-group-overflow-ready")) continue;
        group.setAttribute("data-group-overflow-ready", "");
        syncGroupOverflow(group);
        groupResize.observe(group);
        if (group.parentElement) groupResize.observe(group.parentElement);
        for (const item of groupOverflowItems(group)) groupResize.observe(item);
      }
    };
    initializeOverflow();
    document.addEventListener("htmx:afterSwap", () => initializeOverflow());
    document.addEventListener("htmx:beforeCleanupElement", (event: Event) => {
      const root = ((event as CustomEvent).detail?.elt ||
        event.target) as Element | null;
      if (!root) return;
      if (root.matches?.(".md-button-group")) groupResize.unobserve(root);
      for (const node of root.querySelectorAll?.(
        ".md-button-group, .md-button-group > button",
      ) || [])
        groupResize.unobserve(node);
    });
    document.addEventListener("tokens:assets-ready", () =>
      initializeOverflow(),
    );
  }
})();
