/* Faber Docsify native search plugin (clean Markdown indexing, page badges, Ctrl/Cmd+K & keyboard navigation) */
(function () {
  const INDEX_VERSION = 1;
  const MAX_RESULTS = 12;

  function escapeHTML(str) {
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function escapeRegExp(str) {
    return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  function cleanInlineMarkdown(text) {
    return String(text || '')
      .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
      .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
      .replace(/<[^>]+>/g, ' ')
      .replace(/`([^`]*)`/g, '$1')
      .replace(/(\*\*|__)(.*?)\1/g, '$2')
      .replace(/(\*|_)(.*?)\1/g, '$2')
      .replace(/~~(.*?)~~/g, '$1')
      .replace(/\s+/g, ' ')
      .trim();
  }

  function cleanBodyMarkdown(raw) {
    // Strip fenced mermaid blocks completely so diagram DSL never pollutes search snippets.
    let text = String(raw || '').replace(/```[ \t]*mermaid[^\n]*\n[\s\S]*?```/gi, ' ');
    // Strip code fence delimiters while preserving searchable commands/flags inside code blocks.
    text = text.replace(/```[^\n]*\n([\s\S]*?)```/g, ' $1 ');
    // Strip Markdown table divider lines.
    text = text.replace(/^\s*\|?(?:\s*:?-+:?\s*\|)+\s*:?-+:?\s*\|?\s*$/gm, ' ');
    // Replace remaining table pipes and blockquote markers with spaces.
    text = text.replace(/^\s*>+\s?/gm, ' ');
    text = text.replace(/\|/g, ' ');
    // Strip horizontal rules.
    text = text.replace(/^\s*([-*_]){3,}\s*$/gm, ' ');
    return cleanInlineMarkdown(text);
  }

  function makeSlugger() {
    if (window.Docsify && typeof window.Docsify.slugify === 'function') {
      if (typeof window.Docsify.slugify.clear === 'function') {
        window.Docsify.slugify.clear();
      }
      return (heading) => window.Docsify.slugify(heading);
    }
    const counts = Object.create(null);
    return (heading) => {
      let slug = cleanInlineMarkdown(heading)
        .toLowerCase()
        .replace(/[^a-z0-9\u00c0-\u024f\s-]/g, '')
        .trim()
        .replace(/\s+/g, '-');
      if (/^\d/.test(slug)) slug = '_' + slug;
      if (counts[slug]) {
        counts[slug] += 1;
        return slug + '-' + counts[slug];
      }
      counts[slug] = 1;
      return slug;
    };
  }

  function routeToFile(route) {
    let clean = String(route || '/').split('#')[0].split('?')[0].trim();
    if (!clean || clean === '/') return 'README.md';
    clean = clean.replace(/^\/+/, '');
    if (clean.endsWith('/')) return clean + 'README.md';
    if (!clean.endsWith('.md')) return clean + '.md';
    return clean;
  }

  function fileToRoute(file) {
    if (file === 'README.md') return '/';
    if (file.endsWith('/README.md')) return '/' + file.slice(0, -'README.md'.length);
    return '/' + file.replace(/\.md$/, '');
  }

  function parseSidebarPages(markdown) {
    const pages = [];
    const seen = new Set();
    const add = (route, label) => {
      const file = routeToFile(route);
      if (seen.has(file)) return;
      seen.add(file);
      pages.push({ file, route: fileToRoute(file), label: cleanInlineMarkdown(label) });
    };

    const re = /\[([^\]]+)\]\(([^)]+)\)/g;
    let m;
    while ((m = re.exec(markdown)) !== null) {
      const label = m[1];
      const href = m[2].trim();
      if (!href || href.startsWith('#') || href.includes('://') || href.startsWith('mailto:')) {
        continue;
      }
      add(href, label);
    }
    if (!seen.has('README.md')) {
      pages.unshift({ file: 'README.md', route: '/', label: 'Overview' });
    }
    return pages;
  }

  function indexMarkdownPage(page, markdown, maxDepth) {
    const lines = String(markdown || '').split('\n');
    const slugify = makeSlugger();
    const entries = [];

    let pageTitle = page.label || 'Overview';
    let currentTitle = pageTitle;
    let currentSlug = '';
    let buf = [];
    let inFence = false;

    function flush() {
      const body = cleanBodyMarkdown(buf.join('\n'));
      if (body || currentSlug) {
        entries.push({
          page: pageTitle,
          title: currentTitle,
          route: page.route,
          slug: currentSlug,
          body
        });
      }
      buf = [];
    }

    for (let i = 0; i < lines.length; i++) {
      const line = lines[i];
      if (/^\s*```/.test(line)) {
        inFence = !inFence;
        buf.push(line);
        continue;
      }
      if (!inFence) {
        const hm = line.match(/^(#{1,6})\s+(.+?)\s*#*\s*$/);
        if (hm) {
          const level = hm[1].length;
          const rawHeading = hm[2];
          const cleanHeading = cleanInlineMarkdown(rawHeading);
          if (level <= maxDepth) {
            flush();
            if (level === 1 && !page.label) {
              pageTitle = cleanHeading;
            }
            currentTitle = cleanHeading;
            currentSlug = slugify(cleanHeading);
            continue;
          }
        }
      }
      buf.push(line);
    }
    flush();
    return entries;
  }

  function buildSnippet(body, terms) {
    if (!body) return '';
    const lower = body.toLowerCase();
    let bestPos = -1;
    for (let i = 0; i < terms.length; i++) {
      const idx = lower.indexOf(terms[i]);
      if (idx !== -1 && (bestPos === -1 || idx < bestPos)) {
        bestPos = idx;
      }
    }
    const radius = 64;
    let start = bestPos > radius ? bestPos - radius : 0;
    let end = Math.min(body.length, start + 150);
    if (start > 0) {
      const nextSpace = body.indexOf(' ', start);
      if (nextSpace !== -1 && nextSpace < start + 20) start = nextSpace + 1;
    }
    if (end < body.length) {
      const prevSpace = body.lastIndexOf(' ', end);
      if (prevSpace > start + 60) end = prevSpace;
    }
    let slice = body.slice(start, end).trim();
    if (start > 0) slice = '...' + slice;
    if (end < body.length) slice = slice + '...';
    return slice;
  }

  function highlightTerms(text, terms) {
    const safe = escapeHTML(text);
    if (!terms.length) return safe;
    const sorted = [...terms].sort((a, b) => b.length - a.length);
    const re = new RegExp('(' + sorted.map(escapeRegExp).join('|') + ')', 'gi');
    return safe.replace(re, '<mark class="search-keyword">$1</mark>');
  }

  function searchEntries(entries, query) {
    const q = query.trim().toLowerCase();
    if (!q) return [];
    const terms = q.split(/\s+/).filter(Boolean);
    if (!terms.length) return [];

    const scored = [];
    for (let i = 0; i < entries.length; i++) {
      const item = entries[i];
      const titleLow = item.title.toLowerCase();
      const pageLow = item.page.toLowerCase();
      const bodyLow = item.body.toLowerCase();
      const combined = pageLow + ' ' + titleLow + ' ' + bodyLow;

      let matchedAll = true;
      for (let t = 0; t < terms.length; t++) {
        if (!combined.includes(terms[t])) {
          matchedAll = false;
          break;
        }
      }
      if (!matchedAll) continue;

      let score = 0;
      if (titleLow.includes(q)) score += 60;
      if (pageLow.includes(q)) score += 30;
      if (bodyLow.includes(q)) score += 16;
      for (let t = 0; t < terms.length; t++) {
        if (titleLow.includes(terms[t])) score += 22;
        if (pageLow.includes(terms[t])) score += 10;
        if (bodyLow.includes(terms[t])) score += 4;
      }
      scored.push({ item, score });
    }

    scored.sort((a, b) => b.score - a.score);
    return scored.slice(0, MAX_RESULTS).map((s) => ({
      item: s.item,
      terms
    }));
  }

  function searchPlugin(hook) {
    const cfg = (window.$docsify && window.$docsify.search) || {};
    const namespace = cfg.namespace || (window.$docsify && window.$docsify.name) || 'docs';
    const maxAge = typeof cfg.maxAge === 'number' ? cfg.maxAge : 86400000;
    const maxDepth = typeof cfg.depth === 'number' ? cfg.depth : 3;
    const placeholder = cfg.placeholder || 'Search documentation';
    const noData = cfg.noData || 'No results found';

    const indexKey = 'faber.search.index:' + namespace;
    const expiresKey = 'faber.search.expires:' + namespace;

    let indexEntries = null;
    let indexPromise = null;
    let mounted = false;
    let selectedIdx = -1;
    let currentLinks = [];
    let inputEl = null;
    let clearBtn = null;
    let shortcutEl = null;
    let panelEl = null;

    function readCache() {
      try {
        const exp = Number(window.localStorage.getItem(expiresKey) || '0');
        if (!exp || Date.now() > exp) return null;
        const raw = window.localStorage.getItem(indexKey);
        if (!raw) return null;
        const parsed = JSON.parse(raw);
        if (!parsed || parsed.v !== INDEX_VERSION || !Array.isArray(parsed.entries)) return null;
        return parsed.entries;
      } catch (_) {
        return null;
      }
    }

    function writeCache(entries) {
      try {
        window.localStorage.setItem(indexKey, JSON.stringify({ v: INDEX_VERSION, entries }));
        window.localStorage.setItem(expiresKey, String(Date.now() + maxAge));
      } catch (_) {}
    }

    function loadIndex() {
      if (indexEntries) return Promise.resolve(indexEntries);
      if (indexPromise) return indexPromise;

      const cached = readCache();
      if (cached) {
        indexEntries = cached;
        return Promise.resolve(indexEntries);
      }

      indexPromise = fetch('_sidebar.md')
        .then((res) => (res.ok ? res.text() : ''))
        .then((sidebarMd) => {
          const pages = parseSidebarPages(sidebarMd);
          return Promise.all(
            pages.map((page) =>
              fetch(page.file)
                .then((res) => (res.ok ? res.text() : ''))
                .then((md) => indexMarkdownPage(page, md, maxDepth))
                .catch(() => [])
            )
          );
        })
        .then((nested) => {
          indexEntries = nested.flat();
          writeCache(indexEntries);
          return indexEntries;
        })
        .catch(() => {
          indexEntries = [];
          return indexEntries;
        });

      return indexPromise;
    }

    function updateSelection(nextIdx) {
      if (!currentLinks.length) {
        selectedIdx = -1;
        return;
      }
      const len = currentLinks.length;
      selectedIdx = ((nextIdx % len) + len) % len;
      currentLinks.forEach((card, idx) => {
        const active = idx === selectedIdx;
        card.classList.toggle('is-selected', active);
        card.setAttribute('aria-selected', active ? 'true' : 'false');
        if (active) {
          card.scrollIntoView({ block: 'nearest' });
        }
      });
    }

    function clearSearch(keepFocus) {
      if (!inputEl) return;
      inputEl.value = '';
      clearBtn.classList.remove('show');
      if (shortcutEl) shortcutEl.classList.remove('is-hidden');
      panelEl.classList.remove('show');
      panelEl.innerHTML = '';
      currentLinks = [];
      selectedIdx = -1;
      if (keepFocus) inputEl.focus();
    }

    function navigateToResult(href) {
      if (!href) return;
      window.location.hash = href;
      if (window.innerWidth <= 768 && document.body.classList.contains('close')) {
        document.body.classList.remove('close');
      }
    }

    function renderResults(query) {
      const trimmed = query.trim();
      clearBtn.classList.toggle('show', trimmed.length > 0);
      if (shortcutEl) shortcutEl.classList.toggle('is-hidden', trimmed.length > 0);

      if (!trimmed) {
        panelEl.classList.remove('show');
        panelEl.innerHTML = '';
        currentLinks = [];
        selectedIdx = -1;
        return;
      }

      loadIndex().then((entries) => {
        if (!inputEl || inputEl.value.trim() !== trimmed) return;
        const matches = searchEntries(entries, trimmed);
        if (!matches.length) {
          panelEl.innerHTML = '<p class="empty">' + escapeHTML(noData) + '</p>';
          panelEl.classList.add('show');
          currentLinks = [];
          selectedIdx = -1;
          return;
        }

        const html = matches
          .map(({ item, terms }) => {
            const href =
              '#' +
              item.route +
              (item.slug ? '?id=' + encodeURIComponent(item.slug) : '');
            const snippet = buildSnippet(item.body, terms);
            const showPageBadge = item.page && item.page.toLowerCase() !== item.title.toLowerCase();
            return (
              '<div class="matching-post" role="option" aria-selected="false">' +
              '<a href="' +
              escapeHTML(href) +
              '">' +
              (showPageBadge
                ? '<span class="matching-post-page">' + highlightTerms(item.page, terms) + '</span>'
                : '') +
              '<h2>' +
              highlightTerms(item.title, terms) +
              '</h2>' +
              (snippet ? '<p>' + highlightTerms(snippet, terms) + '</p>' : '') +
              '</a>' +
              '</div>'
            );
          })
          .join('');

        panelEl.innerHTML = html;
        panelEl.classList.add('show');
        currentLinks = Array.from(panelEl.querySelectorAll('.matching-post'));
        selectedIdx = -1;
      });
    }

    function mountSearch() {
      if (mounted) return;
      const sidebar = document.querySelector('.sidebar');
      if (!sidebar) return;
      mounted = true;

      const wrap = document.createElement('div');
      wrap.className = 'search';

      const inputWrap = document.createElement('div');
      inputWrap.className = 'input-wrap';

      inputEl = document.createElement('input');
      inputEl.type = 'search';
      inputEl.autocomplete = 'off';
      inputEl.spellcheck = false;
      inputEl.placeholder = placeholder;
      inputEl.setAttribute('aria-label', placeholder);

      const isMac = /Mac|iPhone|iPad|iPod/i.test(navigator.platform || navigator.userAgent || '');
      shortcutEl = document.createElement('kbd');
      shortcutEl.className = 'search-shortcut';
      shortcutEl.setAttribute('aria-hidden', 'true');
      shortcutEl.textContent = isMac ? '⌘K' : 'Ctrl K';

      clearBtn = document.createElement('button');
      clearBtn.type = 'button';
      clearBtn.className = 'clear-button';
      clearBtn.setAttribute('aria-label', 'Clear search');
      clearBtn.innerHTML = '&times;';

      panelEl = document.createElement('div');
      panelEl.className = 'results-panel';
      panelEl.setAttribute('role', 'listbox');

      inputWrap.append(inputEl, shortcutEl, clearBtn);
      wrap.append(inputWrap, panelEl);

      const nav = sidebar.querySelector('.sidebar-nav');
      if (nav) sidebar.insertBefore(wrap, nav);
      else sidebar.appendChild(wrap);

      let debounceTimer = null;
      inputEl.addEventListener('input', () => {
        if (debounceTimer !== null) window.clearTimeout(debounceTimer);
        debounceTimer = window.setTimeout(() => {
          debounceTimer = null;
          renderResults(inputEl.value);
        }, 70);
      });

      inputEl.addEventListener('focus', () => {
        loadIndex();
      });

      inputEl.addEventListener('keydown', (e) => {
        if (e.key === 'ArrowDown') {
          if (!currentLinks.length) return;
          e.preventDefault();
          updateSelection(selectedIdx + 1);
        } else if (e.key === 'ArrowUp') {
          if (!currentLinks.length) return;
          e.preventDefault();
          updateSelection(selectedIdx <= 0 ? currentLinks.length - 1 : selectedIdx - 1);
        } else if (e.key === 'Enter') {
          if (!currentLinks.length) return;
          e.preventDefault();
          const targetCard = currentLinks[selectedIdx >= 0 ? selectedIdx : 0];
          const link = targetCard && targetCard.querySelector('a');
          if (link) navigateToResult(link.getAttribute('href'));
        } else if (e.key === 'Escape') {
          e.preventDefault();
          if (inputEl.value) clearSearch(true);
          else inputEl.blur();
        }
      });

      clearBtn.addEventListener('click', () => clearSearch(true));

      panelEl.addEventListener('click', (e) => {
        const a = e.target && e.target.closest && e.target.closest('a');
        if (!a) return;
        if (window.innerWidth <= 768 && document.body.classList.contains('close')) {
          document.body.classList.remove('close');
        }
      });

      window.addEventListener('keydown', (e) => {
        const tag = (e.target && e.target.tagName) || '';
        const isEditable =
          tag === 'INPUT' ||
          tag === 'TEXTAREA' ||
          (e.target && e.target.isContentEditable);

        const isCmdK = (e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k';
        const isSlash = !isEditable && !e.metaKey && !e.ctrlKey && !e.altKey && e.key === '/';

        if (!isCmdK && !isSlash) return;
        e.preventDefault();

        // Ensure sidebar is visible on desktop or mobile before focusing search.
        if (window.innerWidth <= 768) {
          if (!document.body.classList.contains('close')) {
            document.body.classList.add('close');
          }
        } else if (document.body.classList.contains('close')) {
          document.body.classList.remove('close');
        }
        inputEl.focus();
        inputEl.select();
        loadIndex();
      });

      // Warm index quietly after initial paint.
      if (typeof window.requestIdleCallback === 'function') {
        window.requestIdleCallback(() => loadIndex(), { timeout: 2500 });
      } else {
        window.setTimeout(() => loadIndex(), 800);
      }
    }

    hook.mounted(mountSearch);
    hook.ready(mountSearch);
  }

  window.$docsify = window.$docsify || {};
  window.$docsify.plugins = (window.$docsify.plugins || []).concat(searchPlugin);
})();
