import { useState } from 'react';

interface AnnouncementBannerProps {
  text: string;
  enabled: boolean;
}

export function AnnouncementBanner({ text, enabled }: AnnouncementBannerProps) {
  const [dismissed, setDismissed] = useState(false);

  if (!enabled || !text || dismissed) return null;

  return (
    <div className="glass rounded-xl px-4 py-3 mb-5 border-accent/30 animate-fade-in">
      <div className="flex items-center gap-2.5 text-sm">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="var(--accent)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="flex-shrink-0">
          <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z" />
          <line x1="12" y1="9" x2="12" y2="13" />
          <line x1="12" y1="17" x2="12.01" y2="17" />
        </svg>
        <span className="flex-1 text-text-primary">{text}</span>
        <button
          onClick={() => setDismissed(true)}
          className="text-text-tertiary hover:text-text-primary transition-colors text-lg leading-none px-1"
        >
          &times;
        </button>
      </div>
    </div>
  );
}