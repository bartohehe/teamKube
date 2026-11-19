export interface QuickAction {
  label: string;
  onClick: () => void;
  disabled?: boolean;
}

interface MessageWindowProps {
  text: string;
  /** True while the text is an action result: the ▼ cursor blinks. */
  isResult: boolean;
  /**
   * On a phone the window can offer the next step right under the
   * message, e.g. "Wskrześ" and "Dziennik" for a pod that crashed.
   */
  actions?: QuickAction[];
}

/**
 * Message window pinned to the bottom of the page. `role="status"` makes
 * screen readers announce every new text politely.
 */
export function MessageWindow({ text, isResult, actions }: MessageWindowProps) {
  return (
    <section className="window messages" role="status">
      <div className="messages__row">
        <p className="messages__text">{text}</p>
        <span className={isResult ? 'messages__cursor blink' : 'messages__cursor'} aria-hidden="true">
          ▼
        </span>
      </div>
      {actions && actions.length > 0 && (
        <div className="messages__actions">
          {actions.map((a) => (
            <button key={a.label} type="button" className="pbtn" onClick={a.onClick} disabled={a.disabled}>
              {a.label}
            </button>
          ))}
        </div>
      )}
    </section>
  );
}
