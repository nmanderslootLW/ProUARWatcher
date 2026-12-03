// Apply the saved (or OS) light/dark choice before anything paints. Same key and selector as ThemeService.
// A file, not an inline script: the viewer's Content-Security-Policy is default-src 'self'.
(function () {
  try {
    var s = localStorage.getItem('arwatcher.theme');
    var dark = s === 'dark' || (s !== 'light' && window.matchMedia('(prefers-color-scheme: dark)').matches);
    if (dark) document.documentElement.setAttribute('data-theme', 'dark');
  } catch (e) {}
})();
