interface ScreenHeadProps {
  title: string;
  summary?: string;
}

/** Screen title with an optional one-line summary on the right. */
export function ScreenHead({ title, summary }: ScreenHeadProps) {
  return (
    <div className="screen__head">
      <h1 className="screen__title">{title}</h1>
      {summary && <span className="screen__summary">{summary}</span>}
    </div>
  );
}
