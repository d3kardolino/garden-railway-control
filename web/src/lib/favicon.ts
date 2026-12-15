/** Points the page's own favicon at the current symbol again. Browsers keep
 *  the old one otherwise until the next full reload. */
export function refreshFavicon() {
  const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
  if (link) link.href = `/icon.svg?v=${Date.now()}`;
}
