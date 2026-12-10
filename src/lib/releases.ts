import { GITHUB_URL } from '@/lib/site';

export type Release = {
  tag: string;
  name: string;
  publishedAt: string;
  prerelease: boolean;
  url: string;
  body: string;
};

type GithubRelease = {
  tag_name: string;
  name: string | null;
  published_at: string;
  prerelease: boolean;
  draft: boolean;
  html_url: string;
  body: string | null;
};

export async function fetchReleases(): Promise<Release[]> {
  try {
    const res = await fetch(
      'https://api.github.com/repos/Razael-Fox/Mux-NF/releases?per_page=100',
      {
        headers: { 'User-Agent': 'mux-nf-website' },
        next: { revalidate: 3600 },
      }
    );
    if (!res.ok) return [];
    const data: GithubRelease[] = await res.json();
    return data
      .filter((r) => !r.draft)
      .map((r) => ({
        tag: r.tag_name,
        name: r.name ?? r.tag_name,
        publishedAt: r.published_at,
        prerelease: r.prerelease,
        url: r.html_url,
        body: r.body ?? '',
      }));
  } catch {
    return [];
  }
}

export const GITHUB_RELEASES_URL = `${GITHUB_URL}/releases`;
