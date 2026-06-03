interface RegionFlagProps {
  country?: string;
  region?: string;
  className?: string;
}

const isoMap: Record<string, string> = {
  us: '\u{1F1FA}\u{1F1F8}', gb: '\u{1F1EC}\u{1F1E7}', uk: '\u{1F1EC}\u{1F1E7}',
  de: '\u{1F1E9}\u{1F1EA}', fr: '\u{1F1EB}\u{1F1F7}',
  jp: '\u{1F1EF}\u{1F1F5}', cn: '\u{1F1E8}\u{1F1F3}', hk: '\u{1F1ED}\u{1F1F0}',
  tw: '\u{1F1F9}\u{1F1FC}', sg: '\u{1F1F8}\u{1F1EC}',
  kr: '\u{1F1F0}\u{1F1F7}', nl: '\u{1F1F3}\u{1F1F1}', ca: '\u{1F1E8}\u{1F1E6}',
  au: '\u{1F1E6}\u{1F1FA}', ru: '\u{1F1F7}\u{1F1FA}',
  br: '\u{1F1E7}\u{1F1F7}', in: '\u{1F1EE}\u{1F1F3}', se: '\u{1F1F8}\u{1F1EA}',
  fi: '\u{1F1EB}\u{1F1EE}', no: '\u{1F1F3}\u{1F1F4}',
  dk: '\u{1F1E9}\u{1F1F0}', pl: '\u{1F1F5}\u{1F1F1}', it: '\u{1F1EE}\u{1F1F9}',
  es: '\u{1F1EA}\u{1F1F8}', ch: '\u{1F1E8}\u{1F1ED}',
  at: '\u{1F1E6}\u{1F1F9}', be: '\u{1F1E7}\u{1F1EA}', ie: '\u{1F1EE}\u{1F1EA}',
  il: '\u{1F1EE}\u{1F1F1}', tr: '\u{1F1F9}\u{1F1F7}',
  ae: '\u{1F1E6}\u{1F1EA}', za: '\u{1F1FF}\u{1F1E6}', mx: '\u{1F1F2}\u{1F1FD}',
  ar: '\u{1F1E6}\u{1F1F7}', th: '\u{1F1F9}\u{1F1ED}',
  vn: '\u{1F1FB}\u{1F1F3}', id: '\u{1F1EE}\u{1F1E9}', my: '\u{1F1F2}\u{1F1FE}',
  ph: '\u{1F1F5}\u{1F1ED}', nz: '\u{1F1F3}\u{1F1FF}',
  pt: '\u{1F1F5}\u{1F1F9}', gr: '\u{1F1EC}\u{1F1F7}', cz: '\u{1F1E8}\u{1F1FF}',
  hu: '\u{1F1ED}\u{1F1FA}', ro: '\u{1F1F7}\u{1F1F4}',
  ua: '\u{1F1FA}\u{1F1E6}', sa: '\u{1F1F8}\u{1F1E6}', eg: '\u{1F1EA}\u{1F1EC}',
  ng: '\u{1F1F3}\u{1F1EC}', ke: '\u{1F1F0}\u{1F1EA}',
  co: '\u{1F1E8}\u{1F1F4}', cl: '\u{1F1E8}\u{1F1F1}', pe: '\u{1F1F5}\u{1F1EA}',
  ir: '\u{1F1EE}\u{1F1F7}', pk: '\u{1F1F5}\u{1F1F0}',
  bd: '\u{1F1E7}\u{1F1E9}', mn: '\u{1F1F2}\u{1F1F3}', kz: '\u{1F1F0}\u{1F1FF}',
  uz: '\u{1F1FA}\u{1F1FF}',
};

const nameToCode: Record<string, string> = {
  us: 'us', usa: 'us', u_s: 'us', america: 'us', american: 'us', 'united states': 'us', 'united states of america': 'us',
  cn: 'cn', china: 'cn', chinese: 'cn', mainland: 'cn', '中国': 'cn', '中國': 'cn', '大陆': 'cn', '大陸': 'cn',
  hk: 'hk', hongkong: 'hk', 'hong kong': 'hk', '香港': 'hk',
  tw: 'tw', taiwan: 'tw', taiwanese: 'tw', '台湾': 'tw', '台灣': 'tw',
  jp: 'jp', japan: 'jp', japanese: 'jp', '日本': 'jp',
  kr: 'kr', korea: 'kr', korean: 'kr', 'south korea': 'kr', '韩国': 'kr', '韓國': 'kr',
  sg: 'sg', singapore: 'sg', '新加坡': 'sg',
  uk: 'gb', gb: 'gb', britain: 'gb', england: 'gb', british: 'gb', 'united kingdom': 'gb',
  de: 'de', germany: 'de', german: 'de', '德国': 'de', '德國': 'de',
  fr: 'fr', france: 'fr', french: 'fr', '法国': 'fr', '法國': 'fr',
  nl: 'nl', netherlands: 'nl', holland: 'nl', ca: 'ca', canada: 'ca', au: 'au', australia: 'au',
  ru: 'ru', russia: 'ru', br: 'br', brazil: 'br', in: 'in', india: 'in', se: 'se', sweden: 'se',
  fi: 'fi', finland: 'fi', no: 'no', norway: 'no', dk: 'dk', denmark: 'dk', pl: 'pl', poland: 'pl',
  it: 'it', italy: 'it', es: 'es', spain: 'es', ch: 'ch', switzerland: 'ch', at: 'at', austria: 'at',
  be: 'be', belgium: 'be', ie: 'ie', ireland: 'ie', il: 'il', israel: 'il', tr: 'tr', turkey: 'tr',
  ae: 'ae', uae: 'ae', dubai: 'ae', 'united arab emirates': 'ae', za: 'za', 'south africa': 'za',
  mx: 'mx', mexico: 'mx', ar: 'ar', argentina: 'ar', th: 'th', thailand: 'th', vn: 'vn', vietnam: 'vn',
  id: 'id', indonesia: 'id', my: 'my', malaysia: 'my', ph: 'ph', philippines: 'ph', nz: 'nz', 'new zealand': 'nz',
  pt: 'pt', portugal: 'pt', gr: 'gr', greece: 'gr', cz: 'cz', 'czech republic': 'cz', hu: 'hu', hungary: 'hu',
  ro: 'ro', romania: 'ro', ua: 'ua', ukraine: 'ua', sa: 'sa', 'saudi arabia': 'sa', eg: 'eg', egypt: 'eg',
  ng: 'ng', nigeria: 'ng', ke: 'ke', kenya: 'ke', co: 'co', colombia: 'co', cl: 'cl', chile: 'cl',
  pe: 'pe', peru: 'pe', ir: 'ir', iran: 'ir', pk: 'pk', pakistan: 'pk', bd: 'bd', bangladesh: 'bd',
  mn: 'mn', mongolia: 'mn', kz: 'kz', kazakhstan: 'kz', uz: 'uz', uzbekistan: 'uz',
};

function normalize(input: string): string {
  return input
    .toLowerCase()
    .trim()
    .replace(/[._-]+/g, ' ')
    .replace(/\s+/g, ' ');
}

function resolveCode(...values: (string | undefined)[]): string | undefined {
  for (const value of values) {
    if (!value) continue;
    const raw = normalize(value);
    const compact = raw.replace(/\s+/g, '');
    if (isoMap[raw]) return raw;
    if (isoMap[compact]) return compact;
    if (nameToCode[raw]) return nameToCode[raw];
    if (nameToCode[compact]) return nameToCode[compact];
    const tokens = raw.split(' ');
    for (const token of tokens) {
      if (nameToCode[token]) return nameToCode[token];
    }
  }
  return undefined;
}

export function RegionFlag({ country, region, className = '' }: RegionFlagProps) {
  const code = resolveCode(country, region);
  if (!code) return null;
  return (
    <span
      className={`inline-flex h-6 min-w-8 items-center justify-center rounded-sm border border-[var(--chip-border)] bg-[var(--chip-bg)] px-1 text-base leading-none opacity-80 shadow-sm ${className}`}
      title={[country, region].filter(Boolean).join(' / ')}
    >
      {isoMap[code]}
    </span>
  );
}
