import type { NextConfig } from 'next';

// Must stay in sync with BASE_PATH in src/lib/site.ts.
const BASE_PATH = '/t/mux-nf';

const nextConfig: NextConfig = {
  // Assets live under /t/mux-nf/_next so the site works both at the root
  // domain and behind the portfolio router at /t/mux-nf.
  assetPrefix: BASE_PATH,
  async rewrites() {
    return {
      beforeFiles: [
        {
          source: `${BASE_PATH}/_next/:path*`,
          destination: '/_next/:path*',
        },
        {
          source: `${BASE_PATH}/assets/:path*`,
          destination: '/assets/:path*',
        },
        {
          source: `${BASE_PATH}/favicon/:path*`,
          destination: '/favicon/:path*',
        },
        {
          source: `${BASE_PATH}/fonts/:path*`,
          destination: '/fonts/:path*',
        },
        {
          source: `${BASE_PATH}/install`,
          destination: '/install',
        },
        {
          source: `${BASE_PATH}/llms.txt`,
          destination: '/llms.txt',
        },
        {
          source: `${BASE_PATH}/robots.txt`,
          destination: '/robots.txt',
        },
        {
          source: `${BASE_PATH}/sitemap.xml`,
          destination: '/sitemap.xml',
        },
        {
          source: `${BASE_PATH}/favicon.ico`,
          destination: '/favicon/favicon.ico',
        },
        {
          source: '/favicon.ico',
          destination: '/favicon/favicon.ico',
        },
      ],
    };
  },
};

export default nextConfig;
