// Hamburger nav toggle (mobile)
const hamburger = document.getElementById('hamburger');
const siteNav = document.getElementById('site-nav');
if (hamburger && siteNav) {
  hamburger.addEventListener('click', () => {
    const open = siteNav.classList.toggle('open');
    hamburger.setAttribute('aria-expanded', String(open));
  });
}
document.querySelectorAll('pre').forEach(pre => {
  const btn = document.createElement('button');
  btn.className = 'copy-btn';
  btn.textContent = 'copy';
  btn.addEventListener('click', () => {
    navigator.clipboard.writeText(pre.innerText).then(() => {
      btn.textContent = 'copied';
      setTimeout(() => btn.textContent = 'copy', 1500);
    });
  });
  pre.appendChild(btn);
});

// Blog list client-side filtering (static site has no server-side query handling)
const filterLinks = document.querySelectorAll('#blog-filters a');
const postCards = document.querySelectorAll('#post-list .card');
if (filterLinks.length && postCards.length) {
  const applyFilter = (type) => {
    postCards.forEach(card => {
      card.style.display = (type === 'all' || card.dataset.type === type) ? '' : 'none';
    });
    filterLinks.forEach(a => a.classList.toggle('active', a.dataset.filter === type));
  };
  const params = new URLSearchParams(window.location.search);
  const initial = params.get('type') || 'all';
  applyFilter(initial);
  filterLinks.forEach(a => {
    a.addEventListener('click', (e) => {
      // allow normal navigation for shareable URLs, but filter in place when same page
      const t = a.dataset.filter;
      if (window.location.pathname.endsWith('/blog/') || window.location.pathname.endsWith('/blog')) {
        e.preventDefault();
        const url = new URL(window.location.href);
        if (t === 'all') url.searchParams.delete('type'); else url.searchParams.set('type', t);
        history.replaceState(null, '', url);
        applyFilter(t);
      }
    });
  });
}
const tocLinks = document.querySelectorAll('.toc a');
if (tocLinks.length) {
  const headings = [...document.querySelectorAll('.prose h2, .prose h3')];
  const onScroll = () => {
    let current = headings[0];
    for (const h of headings) {
      if (h.getBoundingClientRect().top <= 120) current = h;
    }
    tocLinks.forEach(a => a.classList.toggle('active', a.getAttribute('href') === '#' + current?.id));
  };
  window.addEventListener('scroll', onScroll, { passive: true });
  onScroll();
}
