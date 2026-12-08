// Copy buttons for code blocks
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

// Highlight active TOC entry on scroll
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
