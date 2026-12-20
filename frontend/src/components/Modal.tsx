import { useEffect, useRef, type ReactNode } from 'react';
import { X } from 'lucide-react';

interface Props {
  title: string;
  children: ReactNode;
  onClose: () => void;
  busy?: boolean;
  variant?: 'details' | 'form' | 'confirm';
}

export function Modal({ title, children, onClose, busy = false, variant = 'confirm' }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const element = dialog.current;
    element?.showModal();
    element?.querySelector<HTMLElement>('[data-initial-focus="true"]')?.focus();
    return () => element?.close();
  }, []);

  return <dialog ref={dialog} className={variant} aria-label={title} onCancel={event => {
    event.preventDefault();
    if (!busy) onClose();
  }} onClick={event => {
    if (variant === 'details' && event.target === dialog.current) onClose();
  }}>
    <div className="modal-body">
      <button className="icon close" type="button" aria-label="Закрыть" disabled={busy} onClick={onClose}><X /></button>
      {variant !== 'details' && <h2>{title}</h2>}
      {children}
    </div>
  </dialog>;
}
