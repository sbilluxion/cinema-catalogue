import { useEffect, type RefObject } from 'react';

// Only listen while the panel is open. Leave keyboard focus on the trigger on Escape.
export function useDismiss(
  panel: RefObject<HTMLElement | null>, open: boolean, setOpen: (open: boolean) => void,
) {
  useEffect(() => {
    if (!open) return;
    function outside(event: Event) {
      if (!panel.current?.contains(event.target as Node)) setOpen(false);
    }
    function escape(event: KeyboardEvent) {
      if (event.key !== 'Escape') return;
      setOpen(false);
      panel.current?.querySelector('button')?.focus();
    }
    document.addEventListener('keydown', escape);
    document.addEventListener('pointerdown', outside);
    document.addEventListener('focusin', outside);
    return () => {
      document.removeEventListener('keydown', escape);
      document.removeEventListener('pointerdown', outside);
      document.removeEventListener('focusin', outside);
    };
  }, [open, panel, setOpen]);
}
