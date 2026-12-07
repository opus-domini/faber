/* Faber Docsify sidebar overflow popover tooltip (only shown when a single-line link truncates) */
(function () {
  let tooltip = null;
  let activeLink = null;

  function ensureTooltip() {
    if (tooltip) return tooltip;
    tooltip = document.createElement('div');
    tooltip.className = 'sidebar-tooltip';
    tooltip.setAttribute('role', 'tooltip');
    tooltip.setAttribute('aria-hidden', 'true');
    document.body.appendChild(tooltip);
    return tooltip;
  }

  function getLabel(link) {
    if (!link.dataset.fullTitle) {
      const nativeTitle = link.getAttribute('title');
      link.dataset.fullTitle = (nativeTitle || link.textContent || '').trim();
    }
    if (link.hasAttribute('title')) {
      link.removeAttribute('title');
    }
    return link.dataset.fullTitle;
  }

  function isTruncated(link) {
    return link.scrollWidth > link.clientWidth + 1;
  }

  function showFor(link) {
    const text = getLabel(link);
    if (!text || !isTruncated(link)) {
      hide();
      return;
    }

    const tip = ensureTooltip();
    activeLink = link;
    tip.textContent = text;
    tip.classList.remove('is-visible');
    tip.style.left = '-9999px';
    tip.style.top = '-9999px';
    tip.setAttribute('aria-hidden', 'false');

    const linkRect = link.getBoundingClientRect();
    const sidebar = link.closest('.sidebar');
    const sidebarRight = sidebar ? sidebar.getBoundingClientRect().right : linkRect.right;
    const tipRect = tip.getBoundingClientRect();

    let left = sidebarRight + 10;
    const maxLeft = window.innerWidth - tipRect.width - 12;
    let placedInside = false;
    if (left > maxLeft) {
      left = Math.max(12, linkRect.left);
      placedInside = true;
    }

    let top = linkRect.top + linkRect.height / 2;
    const halfH = tipRect.height / 2;
    top = Math.max(halfH + 8, Math.min(window.innerHeight - halfH - 8, top));

    tip.classList.toggle('no-caret', placedInside);
    tip.style.left = Math.round(left) + 'px';
    tip.style.top = Math.round(top) + 'px';
    tip.classList.add('is-visible');
  }

  function hide() {
    activeLink = null;
    if (!tooltip) return;
    tooltip.classList.remove('is-visible');
    tooltip.setAttribute('aria-hidden', 'true');
  }

  document.addEventListener('pointerover', (e) => {
    const link = e.target && e.target.closest && e.target.closest('.sidebar-nav a');
    if (!link) return;
    if (link === activeLink) return;
    showFor(link);
  });

  document.addEventListener('pointerout', (e) => {
    if (!activeLink) return;
    const related = e.relatedTarget;
    if (related && activeLink.contains(related)) return;
    if (e.target && e.target.closest && e.target.closest('.sidebar-nav a') === activeLink) {
      hide();
    }
  });

  document.addEventListener('focusin', (e) => {
    const link = e.target && e.target.closest && e.target.closest('.sidebar-nav a');
    if (!link) return;
    showFor(link);
  });

  document.addEventListener('focusout', () => hide());
  document.addEventListener('click', () => hide());
  window.addEventListener('scroll', hide, { capture: true, passive: true });
  window.addEventListener('resize', hide, { passive: true });
  window.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') hide();
  });
})();
