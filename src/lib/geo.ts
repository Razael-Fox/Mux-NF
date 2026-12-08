import type { Lang } from './i18n';

/** Map a country code from a geo header to the site's initial language. */
export function langFromCountry(country: string | null | undefined): Lang {
  return country?.toUpperCase() === 'ID' ? 'id' : 'en';
}
