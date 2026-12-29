const test = require('node:test');
const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { runInNewContext } = require('node:vm');

function makeChip({ label, removable = false, radio = false, selected = false, disabled = false }) {
  const attrs = { 'data-family': 'chip', ...(disabled ? { 'aria-disabled': 'true' } : {}) };
  const primaryAttrs = radio
    ? { 'data-chip-select': '', role: 'radio', 'aria-checked': String(selected) }
    : { 'data-chip-select': '', 'aria-pressed': String(selected) };
  let focused = null;
  const chip = {
    hidden: false,
    dataset: { selected: String(selected) },
    attrs,
    offsetWidth: 88,
    parentElement: null,
    dispatched: [],
    hasAttribute(k) { return k in this.attrs; },
    setAttribute(k, v) { this.attrs[k] = String(v); },
    getAttribute(k) { return this.attrs[k] ?? null; },
    matches() { return false; },
    closest(sel) {
      if (sel === '[data-family="chip"]') return this;
      if (sel === '[data-chip-set]') return this.parentElement;
      return null;
    },
    dispatchEvent(e) { this.dispatched.push(e); },
    querySelector(sel) {
      if (sel === '[data-chip-select]' || sel === '[data-chip-select][role="radio"]') {
        if (sel.includes('radio') && !radio) return null;
        return primary;
      }
      if (sel === '[data-chip-remove]') return remove;
      return null;
    },
  };
  const primary = {
    disabled,
    tabIndex: 0,
    textContent: label,
    parentElement: chip,
    attrs: primaryAttrs,
    focus() { focused = primary; },
    getAttribute(k) { return this.attrs[k] ?? null; },
    setAttribute(k, v) { this.attrs[k] = String(v); },
    closest(sel) {
      if (sel === '[data-chip-select]') return this;
      return chip.closest(sel);
    },
  };
  const remove = removable ? {
    disabled,
    tabIndex: -1,
    parentElement: chip,
    clicks: 0,
    focus() { focused = remove; },
    click() { this.clicks++; chip.hidden = true; },
    closest(sel) {
      if (sel === '[data-chip-remove]') return this;
      return chip.closest(sel);
    },
  } : null;
  return { chip, primary, remove, getFocused: () => focused, clearFocus: () => { focused = null; } };
}

function loadChips() {
  const listeners = {};
  runInNewContext(readFileSync(`${__dirname}/../../generated/runtime/chips.js`, 'utf8'), {
    document: { addEventListener: (name, fn) => { listeners[name] = fn; } },
    getComputedStyle: () => ({ direction: 'ltr' }),
    CustomEvent: class { constructor(type, init = {}) { this.type = type; this.detail = init.detail; } },
  });
  return listeners;
}

test('chips support arrow navigation across chip sets, skipping disabled chips, and Delete removal', () => {
  const listeners = loadChips();
  const a = makeChip({ label: 'One', removable: true });
  const b = makeChip({ label: 'Two', disabled: true });
  const c = makeChip({ label: 'Three', removable: false });
  const set = {
    querySelectorAll(sel) {
      return sel === '[data-family="chip"]' ? [a.chip, b.chip, c.chip] : [];
    },
  };
  for (const x of [a, b, c]) x.chip.parentElement = set;

  let prevented = 0;
  listeners.keydown({ target: a.primary, key: 'ArrowRight', preventDefault() { prevented++; } });
  assert.equal(a.getFocused(), a.remove);
  assert.equal(prevented, 1);

  listeners.keydown({ target: a.remove, key: 'ArrowRight', preventDefault() { prevented++; } });
  assert.equal(c.getFocused(), c.primary);

  listeners.keydown({ target: c.primary, key: 'ArrowLeft', preventDefault() { prevented++; } });
  assert.equal(a.getFocused(), a.remove);

  listeners.keydown({ target: a.primary, key: 'Delete', preventDefault() { prevented++; } });
  assert.equal(a.remove.clicks, 1);
  assert.equal(a.chip.hidden, true);
});

test('single-select radio chips enforce mutual exclusion inside a chip set', () => {
  const listeners = loadChips();
  const a = makeChip({ label: 'Small', radio: true, selected: true });
  const b = makeChip({ label: 'Large', radio: true, selected: false });
  const set = {
    getAttribute() { return null; },
    querySelectorAll(sel) {
      return sel === '[data-family="chip"]' ? [a.chip, b.chip] : [];
    },
  };
  a.chip.parentElement = set;
  b.chip.parentElement = set;

  listeners.click({ target: b.primary });
  assert.equal(b.primary.getAttribute('aria-checked'), 'true');
  assert.equal(b.chip.dataset.selected, 'true');
  assert.equal(a.primary.getAttribute('aria-checked'), 'false');
  assert.equal(a.chip.dataset.selected, 'false');
});

test('radiogroup chip set enforces mutual exclusion even on default toggle-button children', () => {
  const listeners = loadChips();
  const a = makeChip({ label: 'Small', radio: false, selected: true });
  const b = makeChip({ label: 'Large', radio: false, selected: false });
  const set = {
    getAttribute(k) { return k === 'role' ? 'radiogroup' : null; },
    querySelectorAll(sel) {
      return sel === '[data-family="chip"]' ? [a.chip, b.chip] : [];
    },
  };
  a.chip.parentElement = set;
  b.chip.parentElement = set;

  listeners.click({ target: b.primary });
  assert.equal(b.primary.getAttribute('aria-pressed'), 'true');
  assert.equal(b.chip.dataset.selected, 'true');
  assert.equal(a.primary.getAttribute('aria-pressed'), 'false');
  assert.equal(a.chip.dataset.selected, 'false');
});

test('standalone single-select chips never deselect or arrow-traverse into a separate chip set', () => {
  const listeners = loadChips();
  const s1 = makeChip({ label: 'Alpha', radio: true, selected: true });
  const s2 = makeChip({ label: 'Beta', radio: true, selected: false });
  const g1 = makeChip({ label: 'One', radio: true, selected: true });
  const g2 = makeChip({ label: 'Two', radio: true, selected: false });
  const innerSet = {
    getAttribute(k) { return k === 'role' ? 'radiogroup' : null; },
    querySelectorAll(sel) { return sel === '[data-family="chip"]' ? [g1.chip, g2.chip] : []; },
  };
  const sharedParent = {
    getAttribute() { return null; },
    querySelectorAll(sel) { return sel === '[data-family="chip"]' ? [s1.chip, s2.chip, g1.chip, g2.chip] : []; },
  };
  for (const x of [s1, s2]) {
    x.chip.parentElement = sharedParent;
    x.chip.closest = (sel) => (sel === '[data-family="chip"]' ? x.chip : null);
  }
  for (const x of [g1, g2]) {
    x.chip.parentElement = innerSet;
    x.chip.closest = (sel) => (sel === '[data-family="chip"]' ? x.chip : sel === '[data-chip-set]' ? innerSet : null);
  }

  listeners.click({ target: s2.primary });
  assert.equal(s2.primary.getAttribute('aria-checked'), 'true');
  assert.equal(s1.primary.getAttribute('aria-checked'), 'false');
  assert.equal(g1.primary.getAttribute('aria-checked'), 'true');
  assert.equal(g1.chip.dataset.selected, 'true');

  listeners.keydown({ target: s2.primary, key: 'ArrowRight', preventDefault() {} });
  assert.equal(s1.getFocused(), s1.primary);
  assert.equal(g1.getFocused(), null);
});
