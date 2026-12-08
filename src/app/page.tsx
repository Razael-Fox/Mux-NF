import { headers } from 'next/headers';
import { HomeClient } from '@/components/home-client';
import { langFromCountry } from '@/lib/geo';

export default async function Home() {
  const h = await headers();
  const initialLang = langFromCountry(
    h.get('x-vercel-ip-country') ?? h.get('cf-ipcountry')
  );

  return <HomeClient initialLang={initialLang} />;
}
