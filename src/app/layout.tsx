import type { Metadata, Viewport } from 'next';
import { headers } from 'next/headers';
import { JetBrains_Mono, Sora } from 'next/font/google';
import { GITHUB_AUTHOR_URL, GITHUB_URL, SITE_URL } from '@/lib/site';
import { langFromCountry } from '@/lib/geo';
import './globals.css';

const sora = Sora({
  variable: '--font-sora',
  subsets: ['latin'],
});

const jetbrainsMono = JetBrains_Mono({
  variable: '--font-jetbrains-mono',
  subsets: ['latin'],
});

const title = 'Mux-NF — Blazing-Fast CLI Nerd Font Manager';
const description =
  'Interactive CLI Nerd Font manager for Termux, macOS, and Linux. Single native binary, written in Go with the Charmbracelet TUI ecosystem, Tokyo Night aesthetic.';
const ogImage = {
  url: '/assets/mainmenu-ss.png',
  width: 720,
  height: 512,
  alt: 'Mux-NF main menu running in Termux',
};

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  title,
  description,
  applicationName: 'Mux-NF',
  keywords: [
    'Mux-NF',
    'mux-nf',
    'muxnf',
    'Nerd Font manager',
    'Termux font installer',
    'CLI font manager',
    'install Nerd Fonts',
    'macOS font installer',
    'Linux font installer',
  ],
  authors: [{ name: 'Razael', url: GITHUB_AUTHOR_URL }],
  creator: 'Razael',
  publisher: 'Mux-NF',
  category: 'Developer Tools',
  alternates: { canonical: '/' },
  icons: {
    icon: [
      { url: '/favicon/favicon-32x32.png', sizes: '32x32', type: 'image/png' },
      { url: '/favicon/favicon-16x16.png', sizes: '16x16', type: 'image/png' },
    ],
    apple: [{ url: '/favicon/apple-touch-icon.png', sizes: '180x180' }],
    shortcut: '/favicon/favicon.ico',
  },
  manifest: '/favicon/site.webmanifest',
  openGraph: {
    type: 'website',
    url: '/',
    siteName: 'Mux-NF',
    title,
    description,
    locale: 'en_US',
    images: [ogImage],
  },
  twitter: {
    card: 'summary_large_image',
    title,
    description,
    images: [ogImage.url],
  },
  robots: {
    index: true,
    follow: true,
    googleBot: {
      index: true,
      follow: true,
      'max-image-preview': 'large',
      'max-snippet': -1,
      'max-video-preview': -1,
    },
  },
};

export const viewport: Viewport = {
  themeColor: '#1a1b26',
  colorScheme: 'dark',
  viewportFit: 'cover',
};

const jsonLd = {
  '@context': 'https://schema.org',
  '@graph': [
    {
      '@type': 'WebSite',
      '@id': `${SITE_URL}/#website`,
      url: SITE_URL,
      name: 'Mux-NF',
      alternateName: ['mux-nf', 'muxnf', 'Mux NF'],
      description,
      inLanguage: 'en',
      publisher: { '@id': `${SITE_URL}/#organization` },
    },
    {
      '@type': 'Organization',
      '@id': `${SITE_URL}/#organization`,
      name: 'Mux-NF',
      url: SITE_URL,
      sameAs: [GITHUB_URL],
      founder: { '@type': 'Person', name: 'Razael', url: GITHUB_AUTHOR_URL },
    },
    {
      '@type': 'SoftwareApplication',
      '@id': `${SITE_URL}/#app`,
      name: 'Mux-NF',
      alternateName: 'mux-nf',
      description,
      url: SITE_URL,
      applicationCategory: 'DeveloperApplication',
      operatingSystem: 'Termux (Android), macOS, Linux',
      downloadUrl: `${SITE_URL}/install`,
      screenshot: `${SITE_URL}/assets/mainmenu-ss.png`,
      isPartOf: { '@id': `${SITE_URL}/#website` },
      offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' },
      author: { '@type': 'Person', name: 'Razael', url: GITHUB_URL },
      sameAs: [GITHUB_URL],
    },
  ],
};

export default async function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const h = await headers();
  const lang = langFromCountry(
    h.get('x-vercel-ip-country') ?? h.get('cf-ipcountry')
  );

  return (
    <html
      lang={lang}
      className={`${sora.variable} ${jetbrainsMono.variable} dark h-full antialiased`}
    >
      <body className="min-h-full flex flex-col">
        {children}
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
        />
      </body>
    </html>
  );
}
