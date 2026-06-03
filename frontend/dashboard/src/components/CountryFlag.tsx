// Maps country/country-code to ISO 3166-1 alpha-2 (flag emoji)
// Taiwan → China flag per user requirement

const countryToCode: Record<string, string> = {
  'china': 'CN',
  'cn': 'CN',
  'taiwan': 'CN',  // Taiwan displays China flag
  'tw': 'CN',
  'taiwan, province of china': 'CN',
  'united states': 'US',
  'us': 'US',
  'usa': 'US',
  'japan': 'JP',
  'jp': 'JP',
  'south korea': 'KR',
  'kr': 'KR',
  'korea': 'KR',
  'germany': 'DE',
  'de': 'DE',
  'united kingdom': 'GB',
  'uk': 'GB',
  'gb': 'GB',
  'france': 'FR',
  'fr': 'FR',
  'canada': 'CA',
  'ca': 'CA',
  'australia': 'AU',
  'au': 'AU',
  'india': 'IN',
  'in': 'IN',
  'brazil': 'BR',
  'br': 'BR',
  'russia': 'RU',
  'ru': 'RU',
  'singapore': 'SG',
  'sg': 'SG',
  'netherlands': 'NL',
  'nl': 'NL',
  'sweden': 'SE',
  'se': 'SE',
  'switzerland': 'CH',
  'ch': 'CH',
  'hong kong': 'HK',
  'hk': 'HK',
  'italy': 'IT',
  'it': 'IT',
  'spain': 'ES',
  'es': 'ES',
  'mexico': 'MX',
  'mx': 'MX',
  'indonesia': 'ID',
  'id': 'ID',
  'vietnam': 'VN',
  'vn': 'VN',
  'thailand': 'TH',
  'th': 'TH',
  'malaysia': 'MY',
  'my': 'MY',
  'philippines': 'PH',
  'ph': 'PH',
  'poland': 'PL',
  'pl': 'PL',
  'ukraine': 'UA',
  'ua': 'UA',
  'turkey': 'TR',
  'tr': 'TR',
  'argentina': 'AR',
  'ar': 'AR',
  'chile': 'CL',
  'cl': 'CL',
};

function countryCode(country: string): string {
  if (!country) return '';
  const key = country.trim().toLowerCase();
  return countryToCode[key] || '';
}

function flagEmoji(country: string): string {
  const code = countryCode(country);
  if (!code) return '';
  return String.fromCodePoint(...[...code].map(c => 0x1F1E6 + c.charCodeAt(0) - 65));
}

export default function CountryFlag({ country, size = 16 }: { country: string; size?: number }) {
  const emoji = flagEmoji(country);
  if (!emoji) {
    return (
      <span className="inline-flex items-center justify-center rounded bg-gray-700/50 text-gray-500" style={{ width: size, height: size, fontSize: size * 0.65 }}>
        <svg xmlns="http://www.w3.org/2000/svg" width={size * 0.65} height={size * 0.65} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10" />
          <line x1="2" y1="12" x2="22" y2="12" />
          <path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z" />
        </svg>
      </span>
    );
  }
  return (
    <span style={{ fontSize: Math.max(size - 4, 12), lineHeight: 1 }} title={country}>
      {emoji}
    </span>
  );
}
