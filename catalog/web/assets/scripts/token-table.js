(() => {
const initialized = new WeakSet();
const tokenSetRequests = new WeakSet();
const tokenSearchFolders = new WeakMap();
let tableDisplay;
function folderKey(group) {
  const path=[];
  for(let node=group;node;node=node.parentElement.closest('details.tokens-token-folder')) path.unshift(node.querySelector('summary').textContent);
  return JSON.stringify(path);
}
document.addEventListener('htmx:before:swap', event => {
  if (event.detail.ctx.target?.id !== 'tokens-token-browser') return;
  const browser = event.detail.ctx.target;
  const beforeSearch = tokenSearchFolders.get(browser);
  tableDisplay = {grid:browser.classList.contains('tokens-grid-view'),hidden:browser.classList.contains('tokens-no-previews'),groups:new Map([...browser.querySelectorAll('details.tokens-token-folder')].map(group=>[folderKey(group),beforeSearch?.get(group) ?? group.open]))};
});

// The table and playground can update the URL without replacing each other.
document.addEventListener('htmx:config:request', event => {
  const {ctx} = event.detail;
  const {sourceElement, request} = ctx;
  if (sourceElement.matches('[data-token-set-link]')) {
    tokenSetRequests.add(ctx);
    const destination = new URL(request.action, location.href);
    const query = sourceElement.closest('#tokens-token-browser')?.querySelector('[data-token-search] input[name="q"]')?.value.trim();
    if (query !== undefined) setSearchQuery(destination, query);
    for (const name of [...destination.searchParams.keys()]) {
      if (name.startsWith('preview.')) destination.searchParams.delete(name);
    }
    for (const [name, value] of new URLSearchParams(location.search)) {
      if (name.startsWith('preview.')) destination.searchParams.append(name, value);
    }
    request.action = destination.pathname + destination.search;
  } else if (sourceElement.matches('.tokens-gallery-filters')) {
    const destination = new URL(location.href);
    for (const name of [...destination.searchParams.keys()]) {
      if (name.startsWith('preview.')) destination.searchParams.delete(name);
    }
    for (const name of [...request.body.keys()]) {
      if (!name.startsWith('preview.')) request.body.delete(name);
    }
    request.action = destination.pathname + destination.search;
  } else if (sourceElement.matches('.tokens-token-filters') && location.pathname.includes('/sets/')) {
    request.action = location.pathname;
    request.body.delete('set');
  }
});
document.addEventListener('htmx:after:swap', event => {
  const {ctx} = event.detail;
  if (tokenSetRequests.has(ctx) && ctx.response.status === 200) {
    document.querySelector('#tokens-token-browser .tokens-token-set')?.focus({preventScroll:true});
  }
});

function unbound(selector) {
  return [...document.querySelectorAll(selector)].filter(element => {
    if (initialized.has(element)) return false;
    initialized.add(element);
    return true;
  });
}

function setSearchQuery(url, query) {
  if (query) url.searchParams.set('q', query);
  else url.searchParams.delete('q');
}

function tokenSearchScope(path) {
  const url = new URL(path, location.href);
  url.searchParams.delete('q');
  url.searchParams.sort();
  return url.pathname + url.search;
}

function bindTokenSearch(browser, form, lifecycle, syncControls, previousGroups) {
  const signal = lifecycle.signal;
  const input = form.elements.q;
  const empty = browser.querySelector('[data-token-search-empty]');
  if (!input || !empty) return;

  const folders = [...browser.querySelectorAll('.tokens-token-folder')];
  const tables = [...browser.querySelectorAll('.tokens-token-table-wrap')];
  let rows;
  const links = [...browser.querySelectorAll('[data-token-set-link], .tokens-table-only-link')];
  const set = form.elements.set;
  const selectedSet = set?.value;
  const mountedPath = location.pathname;
  let scope = tokenSearchScope(location.href);

  function filter(query) {
    rows ??= [...browser.querySelectorAll('[data-token-search-fields]')].map(row => {
      const ancestors = [];
      for (let folder = row.closest('.tokens-token-folder'); folder; folder = folder.parentElement.closest('.tokens-token-folder')) {
        ancestors.push(folder);
      }
      return { row, fields: JSON.parse(row.dataset.tokenSearchFields), ancestors, table: row.closest('.tokens-token-table-wrap') };
    });
    let beforeSearch = tokenSearchFolders.get(browser);
    if (query && !beforeSearch) {
      beforeSearch = new Map(folders.map(folder => [folder, folder.open]));
      tokenSearchFolders.set(browser, beforeSearch);
    }
    const matchingFolders = new Set();
    const matchingTables = new Set();
    const term = query.toLowerCase();
    for (const { row, fields, ancestors, table } of rows) {
      row.hidden = !!term && !fields.some(field => field.includes(term));
      if (!row.hidden) {
        matchingTables.add(table);
        for (const folder of ancestors) matchingFolders.add(folder);
      }
    }
    for (const table of tables) table.hidden = !matchingTables.has(table);
    for (const folder of folders) {
      folder.hidden = !matchingFolders.has(folder);
      if (query) folder.open = !folder.hidden;
      else if (beforeSearch) folder.open = beforeSearch.get(folder);
    }
    if (!query) tokenSearchFolders.delete(browser);
    empty.hidden = matchingTables.size > 0;
    for (const link of links) {
      const url = new URL(link.href);
      setSearchQuery(url, query);
      link.href = url.pathname + url.search + url.hash;
    }
    syncControls();
  }

  function update() {
    const query = input.value.trim();
    filter(query);
    const url = new URL(location.href);
    setSearchQuery(url, query);
    if (url.href === location.href) return;
    scope = tokenSearchScope(url);
    const state = { ...history.state, htmx: true };
    if (state.tokenSearch) {
      history.replaceState(state, '', url);
    } else {
      history.replaceState(state, '', location.href);
      history.pushState({ ...state, tokenSearch: true }, '', url);
    }
  }

  if (input.value.trim()) {
    const defaultOpen = form.elements.view?.value === 'table';
    tokenSearchFolders.set(browser, new Map(folders.map(folder => [folder, previousGroups?.get(folderKey(folder)) ?? defaultOpen])));
    filter(input.value.trim());
  }
  input.addEventListener('input', update, {signal});
  form.addEventListener('submit', event => {
    if (event.submitter?.closest('dialog[open]') || set?.value !== selectedSet) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    update();
  }, {capture:true, signal});
  const updateScope = () => {
    if (!browser.isConnected) {
      lifecycle.abort();
      return;
    }
    if (location.pathname !== mountedPath) return;
    scope = tokenSearchScope(location.href);
  };
  document.addEventListener('htmx:after:history:push', updateScope, {signal});
  document.addEventListener('htmx:after:history:replace', updateScope, {signal});
  document.addEventListener('htmx:before:history:restore', event => {
    if (!browser.isConnected) {
      lifecycle.abort();
      return;
    }
    const url = new URL(event.detail.path, location.href);
    if (url.pathname !== mountedPath || tokenSearchScope(url) !== scope) return;
    input.value = url.searchParams.get('q') ?? '';
    const clear = form.querySelector('[data-search-clear-target]');
    if (clear) clear.hidden = !input.value;
    filter(input.value.trim());
    event.preventDefault();
  }, {signal});
}

function bindTokenReferences(browser, signal) {
  // Native popovers provide Escape, outside-click dismissal and invoker focus.
  // Position beside the active value where space allows, then clamp to the viewport.
  let invoker, copyStatus, copyStatusTimer;
  const prepareReference = popup => {
    if (popup.querySelector('header')) return;
    const row = popup.closest('tr');
    const chrome = browser.querySelector('.tokens-reference-chrome').content.cloneNode(true);
    const title = chrome.querySelector('h3');
    title.id = `${popup.id}-title`;
    title.textContent = row.querySelector('.tokens-token-description').textContent;
    title.title = title.textContent;
    popup.setAttribute('aria-labelledby', title.id);
    popup.removeAttribute('aria-label');
    chrome.querySelector('.tokens-popover-close').setAttribute('popovertarget', popup.id);
    const copyButton = chrome.querySelector('[data-copy-reference]');
    for (const node of popup.querySelectorAll('.tokens-reference-node')) {
      const button = copyButton.cloneNode(true);
      const name = node.querySelector('code').textContent;
      button.dataset.copyReference = name;
      button.setAttribute('aria-label', `Copy ${name}`);
      node.append(button);
    }
    popup.prepend(chrome.querySelector('header'));
    popup.append(chrome.querySelector('[role="status"]'));
  };
  const placeReference = popup => {
    if (!invoker || !popup.matches(':popover-open')) return;
    const bounds = invoker.getBoundingClientRect();
    const gap = parseFloat(getComputedStyle(browser).getPropertyValue('--md-sys-measurement-space200'));
    const { width, height } = popup.getBoundingClientRect();
    let left = bounds.left - width - gap;
    if (left < gap) left = bounds.right + gap;
    if (left + width > innerWidth - gap) left = Math.max(gap, (innerWidth - width) / 2);
    popup.style.left = `${left}px`;
    popup.style.top = `${Math.max(gap, Math.min(bounds.top, innerHeight - height - gap))}px`;
  };
  const popupSize = new ResizeObserver(entries => {
    for (const {target} of entries) placeReference(target);
  });
  signal.addEventListener('abort', () => popupSize.disconnect(), {once:true});
  browser.querySelectorAll('.tokens-reference-popover').forEach(popup => {
    popup.addEventListener('beforetoggle', event => {
      if (event.newState === 'open') prepareReference(popup);
    });
    popup.addEventListener('toggle', event => {
      if (event.newState === 'open') {
        placeReference(popup);
        popupSize.observe(popup);
      } else {
        popupSize.unobserve(popup);
      }
    });
  });
  const reposition = () => browser.querySelectorAll('.tokens-reference-popover:popover-open').forEach(placeReference);
  addEventListener('resize', reposition, {signal});
  addEventListener('scroll', reposition, {capture: true, signal});
  browser.addEventListener('click', async event => {
    const popupButton = event.target.closest('button[popovertarget]');
    if (popupButton?.popoverTargetElement?.classList.contains('tokens-reference-popover') &&
        popupButton.getAttribute('popovertargetaction') !== 'hide') invoker = popupButton;
    const copy = event.target.closest('[data-copy-reference]');
    if (copy) {
      const status = copy.closest('.tokens-reference-popover').querySelector('[role="status"]');
      if (copyStatus) copyStatus.textContent = '';
      clearTimeout(copyStatusTimer);
      copyStatus = status;
      try {
        let copied = false;
        if (navigator.clipboard?.writeText) {
          try { await navigator.clipboard.writeText(copy.dataset.copyReference); copied = true; } catch {}
        }
        // Local HTTP previews lack the Clipboard API. Copy inside the active
        // popover so native focus handling does not interfere with the fallback.
        if (!copied) {
          const field = document.createElement('textarea');
          field.value = copy.dataset.copyReference;
          field.readOnly = true;
          field.style.cssText = 'position:fixed;opacity:0;pointer-events:none;inset:0 auto auto 0;';
          copy.closest('.tokens-reference-popover').append(field);
          try {
            field.focus({preventScroll:true});
            field.select();
            if (!document.execCommand('copy')) throw new Error('Copy failed');
          } finally {
            field.remove();
            copy.focus({preventScroll:true});
          }
        }
        status.textContent = 'Copied.';
      } catch {
        status.textContent = 'Could not copy.';
      }
      copyStatusTimer = setTimeout(() => { status.textContent = ''; }, 1500);
    }
  });
}
function initialize() {
// Cached pages can still contain the old inline no-script fallback rules.
document.querySelectorAll('noscript style').forEach(style => style.remove());
// The backdrop targets the dialog too; its bounds distinguish it from padding.
// Sheets own backdrop gestures and wait for their exit animation.
unbound('dialog:not(.md-sheet)').forEach(dialog => {
  dialog.addEventListener('click', event => {
    if (event.target !== dialog) return;
    const bounds = dialog.getBoundingClientRect();
    if (event.clientX >= bounds.left && event.clientX <= bounds.right &&
        event.clientY >= bounds.top && event.clientY <= bounds.bottom) return;
    if (dialog.dispatchEvent(new Event('cancel', {cancelable: true}))) dialog.close();
  });
});

unbound('.tokens-token-download').forEach(download => {
  const dialog = download.querySelector('dialog');
  if (!dialog) return;
  download.querySelector('[data-download-open]').addEventListener('click', () => dialog.showModal());
  download.querySelector('[data-download-cancel]').addEventListener('click', () => dialog.close());
  dialog.querySelector('form').addEventListener('submit', () => dialog.close());
});

unbound('[data-site-download-open]').forEach(button => {
  button.addEventListener('click', () => {
    const dialog = document.querySelector('#tokens-site-download');
    dialog.querySelector(`input[value="${button.dataset.siteDownloadOpen}"]`).checked = true;
    dialog.showModal();
  });
});

unbound('.tokens-token-browser').forEach(browser => {
  const previousGroups = tableDisplay?.groups;
  if (tableDisplay) {
    browser.classList.toggle('tokens-grid-view',tableDisplay.grid);
    browser.classList.toggle('tokens-no-previews',tableDisplay.hidden);
    for(const group of browser.querySelectorAll('details.tokens-token-folder')){const open=tableDisplay.groups.get(folderKey(group));if(open!==undefined)group.open=open;}
    tableDisplay = null;
  }
  const lifecycle = new AbortController();
  const signal = lifecycle.signal;
  const dialog = browser.querySelector('.tokens-context-dialog');
  const cleanup = () => {
    if (dialog && globalThis.htmx) htmx.trigger(dialog, 'htmx:abort');
    lifecycle.abort();
  };
  document.addEventListener('htmx:beforeCleanupElement', event => {
    const node = event.detail?.elt || event.target;
    if (node === browser || node?.contains?.(browser)) cleanup();
  }, {signal});
  document.addEventListener('htmx:after:swap', () => {
    if (browser.isConnected === false) cleanup();
  }, {signal});
  bindTokenReferences(browser, signal);
  const form = browser.querySelector('form');
  if (!form) return;
  const localSearch = form.hasAttribute('data-token-search');
  if (!localSearch && form.hasAttribute('hx-get')) {
    form.addEventListener('md-search-clear', () => form.requestSubmit());
  }
  // Playground swaps update the URL independently of the table. Capture its
  // current settings before htmx (or a native GET) serializes this form.
  form.addEventListener('submit', () => {
    form.querySelectorAll('input[name^="preview."]').forEach(input => input.remove());
    for (const [name, value] of new URLSearchParams(location.search)) {
      if (!name.startsWith('preview.')) continue;
      const input = document.createElement('input');
      input.type = 'hidden'; input.name = name; input.value = value; form.append(input);
    }
  }, {capture:true});
  const saveButton = dialog?.querySelector('[data-context-save]');
  const contextOptions = dialog?.querySelector('#tokens-context-fields');
  const contextStatus = dialog?.querySelector('[role="status"]');
  const groups = [...browser.querySelectorAll('.tokens-token-folder')];
  let contextFields = '';
  let contextRequest, saveRequest, changedField;
  const setContextBusy = (busy, disabled = busy) => {
    saveButton.disabled = disabled;
    saveButton.setAttribute('aria-busy', String(busy));
    if (busy) dialog.setAttribute('aria-busy', 'true');
    else dialog.removeAttribute('aria-busy');
  };
  // htmx owns validation requests and replacement; these hooks own dialog feedback.
  dialog?.addEventListener('change', event => { changedField = event.target.name; });
  dialog?.addEventListener('htmx:before:request', event => {
    if (event.detail.ctx.sourceElement !== dialog) return;
    contextRequest = event.detail.ctx;
    contextStatus.textContent = '';
    setContextBusy(true);
  });
  dialog?.addEventListener('htmx:before:swap', event => {
    if (event.detail.ctx !== contextRequest) return;
    const current = dialog.querySelector('.tokens-context-advanced');
    const open = current?.open && current.dataset.expanding !== 'false';
    for (const task of event.detail.tasks) {
      if (task.target?.id !== 'tokens-context-fields') continue;
      const advanced = task.fragment.querySelector('.tokens-context-advanced');
      if (advanced) advanced.open = open;
    }
  });
  dialog?.addEventListener('htmx:after:swap', event => {
    if (event.detail.ctx !== contextRequest || event.detail.ctx.response.status !== 200) return;
    dialog.querySelector(`input[name="${CSS.escape(changedField)}"]:checked`)?.focus({preventScroll:true});
    setContextBusy(false);
  });
  dialog?.addEventListener('htmx:finally:request', event => {
    if (event.detail.ctx !== contextRequest) return;
    contextRequest = null;
    if (saveButton.disabled) {
      setContextBusy(false, true);
      contextStatus.textContent = 'Could not check contexts. Change a selection to retry, or cancel.';
    }
  });
  if (dialog) {
    form.addEventListener('htmx:before:request', event => {
      const {ctx} = event.detail;
      if (ctx.sourceElement !== form || ctx.request.submitter !== saveButton) return;
      saveRequest = ctx;
      contextStatus.textContent = '';
      contextOptions.inert = true;
      setContextBusy(true);
    });
    form.addEventListener('htmx:finally:request', event => {
      if (event.detail.ctx !== saveRequest) return;
      saveRequest = null;
      if (!dialog.isConnected || !dialog.open) return;
      contextOptions.inert = false;
      setContextBusy(false);
      contextStatus.textContent = 'Could not save the context. Try again.';
    });
  }
  const cancelContext = () => {
    contextRequest = null;
    htmx.trigger(dialog, 'htmx:abort');
    if (saveRequest) {
      saveRequest = null;
      htmx.trigger(form, 'htmx:abort');
    }
    contextOptions.inert = false;
    contextOptions.innerHTML = contextFields;
    htmx.process(contextOptions);
    contextStatus.textContent = '';
    setContextBusy(false);
  };

  const contextButton = browser.querySelector('[data-action="context"]');
  if (dialog) {
    dialog.addEventListener('close', () => {
      contextButton.setAttribute('aria-expanded', 'false');
      cancelContext();
      contextButton.focus({preventScroll:true});
    });
  }

  const menu = browser.querySelector('.tokens-token-set-menu');
  menu.addEventListener('toggle', event => {
    if (event.newState === 'open') menu.querySelector('[aria-current="page"]')?.focus();
  });
  const previewToggle = browser.querySelector('[data-action="previews"]');
  const viewToggle = browser.querySelector('[data-action="view"]');
  const expandToggle = browser.querySelector('[data-action="expand"]');
  const showIcon = (button, alternate) => {
    button.querySelector('[data-icon="on"]').hidden = alternate;
    button.querySelector('[data-icon="off"]').hidden = !alternate;
  };
  const syncControls = () => {
    const grid = browser.classList.contains('tokens-grid-view');
    const hidden = browser.classList.contains('tokens-no-previews');
    previewToggle.hidden = grid;
    previewToggle.setAttribute('aria-pressed', String(!hidden));
    previewToggle.setAttribute('aria-label', hidden ? 'Show previews' : 'Hide previews');
    viewToggle.setAttribute('aria-pressed', String(grid));
    viewToggle.setAttribute('aria-label', grid ? 'Show table view' : 'Show grid view');
    showIcon(previewToggle, hidden);
    showIcon(viewToggle, grid);
    const visibleGroups = groups.filter(group => !group.hidden);
    const expanded = visibleGroups.length > 0 && visibleGroups.every(group => group.open);
    expandToggle.disabled = visibleGroups.length === 0;
    expandToggle.setAttribute('aria-expanded', String(expanded));
    expandToggle.setAttribute('aria-label', expanded ? 'Collapse all groups' : 'Expand all groups');
    showIcon(expandToggle, expanded);
    for (const button of [previewToggle, viewToggle, expandToggle]) {
      const tooltip = button.closest('.tokens-table-tooltip');
      if (tooltip) { tooltip.hidden = button.hidden; tooltip.querySelector('[role="tooltip"] p').textContent = button.getAttribute('aria-label'); }
    }
  };
  let controlsFrame = 0;
  browser.addEventListener('toggle', event => {
    if (controlsFrame || !event.target.classList.contains('tokens-token-folder')) return;
    controlsFrame = requestAnimationFrame(() => {
      controlsFrame = 0;
      if (!signal.aborted) syncControls();
    });
  }, {capture:true, signal});

  browser.addEventListener('click', event => {
    const button = event.target.closest('button[data-action]');
    if (!button) return;
    browser.querySelectorAll('.tokens-reference-popover:popover-open').forEach(popup => popup.hidePopover());
    switch (button.dataset.action) {
      case 'context':
        contextFields = dialog.querySelector('.tokens-context-fields').innerHTML;
        dialog.showModal();
        contextButton.setAttribute('aria-expanded', 'true');
        dialog.querySelector('input:checked')?.focus({preventScroll:true});
        break;
      case 'cancel':
        dialog.close();
        contextButton.focus({preventScroll:true});
        break;
      case 'previews':
        browser.classList.toggle('tokens-no-previews');
        break;
      case 'view':
        browser.classList.toggle('tokens-grid-view');
        break;
      case 'expand': {
        const open = button.getAttribute('aria-expanded') !== 'true';
        groups.filter(group => !group.hidden).forEach(group => { group.open = open; });
        break;
      }
    }
    syncControls();
  });
  syncControls();
  if (localSearch) bindTokenSearch(browser, form, lifecycle, syncControls, previousGroups);

});
}
document.addEventListener('htmx:afterSwap', initialize);
document.addEventListener('htmx:historyRestore', initialize);
initialize();
})();
