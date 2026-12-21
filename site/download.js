// Use the repository's latest published release. Never construct an installer URL
// from a version number or use GitHub's automatic source archives.
const repository = document.querySelector('#download').dataset.repository;
const releases = 'https://github.com/' + repository + '/releases';
const primary = document.querySelector('#primary-download');
const hint = document.querySelector('#download-hint');
const statusLine = document.querySelector('#release-status');
const platforms = { windows: 'Windows', macos: 'macOS', linux: 'Linux' };

function detectOS() {
  const platform = navigator.userAgentData?.platform || navigator.platform || '';
  const agent = navigator.userAgent;
  if (navigator.userAgentData?.mobile || /Android|iPhone|iPad|iPod|CrOS/i.test(agent) ||
      (/Mac/i.test(platform) && navigator.maxTouchPoints > 1)) return null;
  if (/^Win/i.test(platform)) return 'windows';
  if (/^Mac/i.test(platform)) return 'macos';
  if (/^Linux/i.test(platform)) return 'linux';
  return null;
}

function packageInfo(asset) {
  const { name, browser_download_url: url, size, state } = asset;
  if (state !== 'uploaded' || !(size > 0) || !url?.startsWith(releases + '/download/')) return null;
  const file = name.toLowerCase();
  const ext = file.split('.').pop();
  let os;
  if (['exe', 'msi', 'msix'].includes(ext)) os = 'windows';
  else if (['dmg', 'pkg'].includes(ext)) os = 'macos';
  else if (['deb', 'rpm', 'appimage'].includes(ext) || file === 'godownloadsetup') os = 'linux';
  else if (/\.(zip|tar\.gz|tar\.xz)$/.test(file)) {
    if (/macos|darwin|osx|\.app\.zip$/.test(file)) os = 'macos';
    else if (/windows|win32|win64/.test(file)) os = 'windows';
    else if (file.includes('linux')) os = 'linux';
  }
  if (!os) return null;
  const arch = /arm64|aarch64/.test(file) ? 'ARM64' :
    /x86_64|amd64|x64/.test(file) ? 'x64' : file.includes('universal') ? 'Universal' : '';
  const format = file === 'godownloadsetup' ? 'Setup' :
    ext === 'appimage' ? 'AppImage' : file.endsWith('.tar.' + ext) ? 'tar.' + ext : ext.toUpperCase();
  return { os, format, arch, url, name, mb: (size / 1000000).toFixed(1) + ' MB' };
}

function showRelease(release, os) {
  const packages = release.assets.map(packageInfo).filter(Boolean);
  const version = release.tag_name;
  statusLine.textContent = packages.length ? 'Latest release · ' + version :
    version + ' has no desktop installers yet.';
  for (const [key, label] of Object.entries(platforms)) {
    const panel = document.querySelector('[data-os="' + key + '"]');
    const matches = packages.filter(pkg => pkg.os === key);
    if (!matches.length) {
      panel.querySelector('.files').textContent = 'No installer in this release';
      continue;
    }
    if (key === os) panel.classList.add('detected');
    for (const pkg of matches) {
      const link = document.createElement('a');
      link.className = 'btn' + (key === os ? ' primary' : '');
      link.href = pkg.url;
      link.textContent = [pkg.format, pkg.arch, pkg.mb].filter(Boolean).join(' · ');
      link.setAttribute('aria-label', 'Download for ' + label + ', ' + link.textContent);
      link.title = pkg.name;
      panel.querySelector('.files').append(link);
    }
  }
  const choices = packages.filter(pkg => pkg.os === os);
  // Linux user agents rarely identify the package manager.
  if (os === 'linux' && choices.length === 2 &&
      choices.some(pkg => pkg.format === 'DEB') && choices.some(pkg => pkg.format === 'RPM')) {
    const rpm = primary.cloneNode(true);
    rpm.removeAttribute('id');
    primary.after(rpm);
    for (const [button, format] of [[primary, 'DEB'], [rpm, 'RPM']]) {
      const pkg = choices.find(item => item.format === format);
      button.href = pkg.url;
      button.querySelector('span').textContent = format;
      button.setAttribute('aria-label', 'Download for Linux, ' + format + ' ' + pkg.arch);
      button.title = pkg.name;
    }
    hint.replaceChildren('Linux · ' + version + ' · ');
    hint.append(allPlatforms());
    return;
  }
  if (!choices.length) {
    primary.querySelector('span').textContent = 'Desktop downloads';
    hint.textContent = os ? 'No ' + platforms[os] + ' installer in ' + version : 'Windows · macOS · Linux';
    return;
  }
  const direct = choices.length === 1;
  primary.querySelector('span').textContent = 'Download for ' + platforms[os];
  if (direct) primary.href = choices[0].url;
  else primary.href = '#' + os;
  const summary = direct ? [choices[0].format, choices[0].arch, choices[0].mb].filter(Boolean).join(' · ') :
    choices.map(pkg => pkg.format).join(' / ');
  hint.replaceChildren(version + ' · ' + summary + ' · ');
  hint.append(allPlatforms());
}

function allPlatforms() {
  const all = document.createElement('a');
  all.href = '#download';
  all.textContent = 'All platforms';
  return all;
}

async function loadDownloads() {
  const os = detectOS();
  if (os) hint.textContent = platforms[os] + ' · Checking GitHub…';
  try {
    const response = await fetch('https://api.github.com/repos/' + repository + '/releases/latest', {
      credentials: 'omit', referrerPolicy: 'no-referrer', signal: AbortSignal.timeout(8000)
    });
    if (response.status === 404) {
      statusLine.textContent = 'No published release yet. Installers will appear here when available.';
      hint.textContent = (os ? platforms[os] + ' · ' : '') + 'No release yet';
      primary.querySelector('span').textContent = 'Check GitHub releases';
      primary.href = releases;
      return;
    }
    if (!response.ok) throw new Error('Release lookup failed');
    showRelease(await response.json(), os);
  } catch {
    statusLine.textContent = 'Could not check the latest version. See GitHub for available installers.';
    hint.textContent = os ? 'Look for ' + platforms[os] + ' under Assets on GitHub.' : 'Windows · macOS · Linux';
    primary.querySelector('span').textContent = 'Downloads on GitHub';
    primary.href = releases;
  }
}

loadDownloads();
