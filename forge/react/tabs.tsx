import { useLayoutEffect, useRef } from 'react';
import type { ComponentPropsWithRef, ReactNode } from 'react';
export interface TabsProps {
  label: string; value: string; onValueChange: (value: string) => void;
  items: readonly { value: string; label: string; panel: string; icon?: ReactNode; disabled?: boolean }[];
  variant?: 'primary' | 'secondary'; className?: string;
}
/** React state owns selection; the shared tabs controller owns focus and motion. */
export function Tabs({ label, value, onValueChange, items, variant = 'secondary', className = '' }: TabsProps) {
  const ref = useRef<HTMLDivElement>(null), changed = useRef(onValueChange);
  useLayoutEffect(() => { changed.current = onValueChange; }, [onValueChange]);
  useLayoutEffect(() => {
    const list = ref.current; if (!list) return undefined;
    const change = (event: Event) => {
      if (!(event instanceof CustomEvent) || event.target !== list) return;
      const detail: unknown = event.detail;
      if (!detail || typeof detail !== 'object' || !('panel' in detail)) return;
      const item = items.find(option => option.panel === detail.panel);
      if (item) changed.current(item.value);
    };
    list.addEventListener('md-tab-change', change);
    return () => list.removeEventListener('md-tab-change', change);
  }, [items]);
  return <div ref={ref} role="tablist" aria-label={label} className={`md-tabs ${className}`.trim()} data-variant={variant} data-control="icon-label" data-layout="fixed">
    <div className="md-tab-items" role="presentation">{items.map(item => <button type="button" role="tab" className="md-tab" key={item.value} id={item.panel + '-tab'}
      aria-controls={item.panel} aria-selected={value === item.value} tabIndex={value === item.value ? 0 : -1} disabled={item.disabled}>
      <span className="md-tab-content">{item.icon && <span className="md-tab-icon" aria-hidden="true">{item.icon}</span>}<span>{item.label}</span></span>
      <span className="md-tab-active-indicator" aria-hidden="true" />
    </button>)}</div>
  </div>;
}
export function TabPanel({ id, selected, children, ...props }: Omit<ComponentPropsWithRef<'section'>, 'id'> & { id: string; selected: boolean }) {
  return <section {...props} id={id} role="tabpanel" aria-labelledby={id + '-tab'} hidden={!selected}>{children}</section>;
}
