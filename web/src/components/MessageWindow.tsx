interface MessageWindowProps {
  text: string;
  /** True while the text is an action result: the ▼ cursor blinks. */
  isResult: boolean;
}

/**
 * Message window pinned to the bottom of the page. `role="status"` makes
 * screen readers announce every new text politely.
 */
export function MessageWindow({ text, isResult }: MessageWindowProps) {
  return (
    <section className="window messages" role="status">
      <p className="messages__text">{text}</p>
      <span className={isResult ? 'messages__cursor blink' : 'messages__cursor'} aria-hidden="true">
        ▼
      </span>
    </section>
  );
}
