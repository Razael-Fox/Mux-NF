export const SITE_URL = 'https://mux-nf.razael-fox.my.id';
export const BASE_PATH = '/t/mux-nf';
export const INSTALL_CMD = `curl -fsSL ${SITE_URL}/install | bash`;
export const GITHUB_URL = 'https://github.com/Razael-Fox/Mux-NF';
export const GITHUB_AUTHOR_URL = 'https://github.com/Razael-Fox';

/** True when the pathname is served under the mounted /t/mux-nf base. */
export function isPrefixedPath(pathname: string): boolean {
  return pathname === BASE_PATH || pathname.startsWith(`${BASE_PATH}/`);
}

/** Prepend the mounted base to an internal path. */
export function withBase(href: string, base = ''): string {
  if (!href.startsWith('/')) return href;
  if (!base) return href;
  if (href === '/') return base;
  if (href.startsWith('/#')) return `${base}${href.slice(1)}`;
  return `${base}${href}`;
}

/** Prefix a public folder asset with the mounted base. */
export function assetPath(path: string): string {
  if (!path.startsWith('/')) return `${BASE_PATH}/${path}`;
  return `${BASE_PATH}${path}`;
}

/** Strip the mounted base from a pathname, for active-link matching. */
export function logicalPath(pathname: string): string {
  if (!isPrefixedPath(pathname)) return pathname || '/';
  const rest = pathname.slice(BASE_PATH.length);
  return rest || '/';
}
