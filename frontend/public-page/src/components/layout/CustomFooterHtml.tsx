interface CustomFooterHtmlProps {
  html: string;
}

export function CustomFooterHtml({ html }: CustomFooterHtmlProps) {
  if (!html) return null;
  return (
    <div
      className="glass rounded-xl px-4 py-3 mt-5 text-sm text-text-secondary text-center"
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}