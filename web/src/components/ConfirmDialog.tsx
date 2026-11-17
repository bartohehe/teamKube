import { useId, useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode } from 'react';

interface ConfirmDialogProps {
  title: string;
  text: string;
  confirmLabel: string;
  confirmSub?: string;
  cancelLabel: string;
  /**
   * When set, the user must type exactly this (e.g. the namespace) before
   * the confirm command becomes active.
   */
  requireText?: string;
  /** Label before and after the required text: "Wpisz", ", żeby potwierdzić". */
  requireLabel?: [string, string];
  /** Disables the confirm command while the action is being sent. */
  busy?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

const FOCUSABLE = 'button:not([disabled]), input:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])';

/**
 * Okno potwierdzenia (DESIGN.md): a 540 px window over a dimmed page,
 * role="alertdialog". Keyboard: focus starts inside (on the text field if
 * there is one), Tab cycles within the dialog, Esc cancels, and on close
 * focus returns to the element that opened it.
 */
export function ConfirmDialog(props: ConfirmDialogProps) {
  const { title, text, confirmLabel, confirmSub, cancelLabel, requireText, requireLabel, busy, onConfirm, onCancel } = props;
  const [typed, setTyped] = useState('');
  const box = useRef<HTMLDivElement>(null);
  const titleId = useId();
  const textId = useId();

  // Runs before paint: remember the opener, move focus in; on unmount give
  // focus back to the opener so keyboard users continue where they were.
  useLayoutEffect(() => {
    const opener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    box.current?.querySelector<HTMLElement>(FOCUSABLE)?.focus();
    return () => opener?.focus();
  }, []);

  const blocked = busy || (requireText !== undefined && typed.trim() !== requireText);

  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === 'Escape') {
      e.preventDefault();
      onCancel();
      return;
    }
    if (e.key !== 'Tab' || !box.current) return;
    // Focus trap: wrap from the last element to the first and back.
    const items = [...box.current.querySelectorAll<HTMLElement>(FOCUSABLE)];
    const first = items[0];
    const last = items[items.length - 1];
    if (!first || !last) return;
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
  };

  let field: ReactNode = null;
  if (requireText !== undefined) {
    const [before, after] = requireLabel ?? ['', ''];
    field = (
      <label className="dialog__field">
        <span>
          {before} <span className="mono dialog__required">{requireText}</span>
          {after}
        </span>
        <input
          className="field mono"
          type="text"
          value={typed}
          onChange={(e) => setTyped(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && !blocked) onConfirm();
          }}
          autoComplete="off"
          spellCheck={false}
        />
      </label>
    );
  }

  return (
    <div className="backdrop">
      <div
        ref={box}
        className="window dialog"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={textId}
        onKeyDown={onKeyDown}
      >
        <h2 id={titleId} className="dialog__title">
          {title}
        </h2>
        <p id={textId} className="dialog__text">
          {text}
        </p>
        {field}
        <div className="dialog__commands">
          <button type="button" className="cmd cmd--danger" onClick={onConfirm} disabled={blocked}>
            <span className="cmd__title">{confirmLabel}</span>
            {confirmSub && <span className="cmd__sub">{confirmSub}</span>}
          </button>
          <button type="button" className="cmd" onClick={onCancel}>
            <span className="cmd__title">{cancelLabel}</span>
          </button>
        </div>
      </div>
    </div>
  );
}
