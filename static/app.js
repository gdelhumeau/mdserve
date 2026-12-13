(() => {
  'use strict';

  const body = document.body;
  const scrollKey = 'mdserve-scroll:' + location.pathname;

  /* ---------------------------------------------------------- menu mobile */

  const menuBtn = document.querySelector('.menu-btn');
  const setNav = (open) => {
    body.classList.toggle('nav-open', open);
    menuBtn?.setAttribute('aria-expanded', String(open));
  };
  menuBtn?.addEventListener('click', () => setNav(!body.classList.contains('nav-open')));
  document.querySelector('.scrim')?.addEventListener('click', () => setNav(false));
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') setNav(false);
  });

  /* ---------------------------------------------------------- filtre */

  const filter = document.getElementById('filter');
  const noMatch = document.querySelector('.no-match');
  const norm = (s) => s.normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase();

  filter?.addEventListener('input', () => {
    const q = norm(filter.value.trim());
    let any = false;
    document.querySelectorAll('.file-list li').forEach((li) => {
      const show = !q || norm(li.textContent).includes(q);
      li.hidden = !show;
      any ||= show;
    });
    document.querySelectorAll('.file-list .group').forEach((g) => {
      g.hidden = !g.querySelector('li:not([hidden])');
    });
    if (noMatch) noMatch.hidden = any;
  });

  filter?.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') {
      const first = document.querySelector('.file-list li:not([hidden]) a');
      if (first) location.href = first.href;
    }
  });

  // Raccourci « / » pour filtrer
  document.addEventListener('keydown', (e) => {
    if (e.key === '/' && document.activeElement !== filter && !e.metaKey && !e.ctrlKey) {
      e.preventDefault();
      setNav(true);
      filter?.focus();
    }
  });

  document.querySelector('.file-list a.active')?.scrollIntoView({ block: 'nearest' });

  /* ---------------------------------------------------------- sommaire + ancres */

  const article = document.querySelector('article.markdown');
  const toc = document.getElementById('toc');

  if (article && toc) {
    const heads = [...article.querySelectorAll('h2[id], h3[id]')];

    if (heads.length >= 3) {
      const list = toc.querySelector('ul');
      const links = heads.map((h) => {
        const li = document.createElement('li');
        if (h.tagName === 'H3') li.className = 'sub';
        const a = document.createElement('a');
        a.href = '#' + h.id;
        a.textContent = h.textContent.trim();
        li.append(a);
        list.append(li);
        return a;
      });
      toc.hidden = false;
      body.classList.add('has-toc');

      let ticking = false;
      const spy = () => {
        ticking = false;
        let current = 0;
        heads.forEach((h, i) => {
          if (h.getBoundingClientRect().top < 140) current = i;
        });
        links.forEach((a, i) => a.classList.toggle('active', i === current));
      };
      addEventListener('scroll', () => {
        if (!ticking) {
          ticking = true;
          requestAnimationFrame(spy);
        }
      }, { passive: true });
      spy();
    }

    heads.forEach((h) => {
      const a = document.createElement('a');
      a.className = 'anchor';
      a.href = '#' + h.id;
      a.textContent = '#';
      a.setAttribute('aria-label', 'Lien vers cette section');
      h.prepend(a);
    });
  }

  /* ---------------------------------------------------------- position de lecture */

  let savedY = null;
  try {
    savedY = sessionStorage.getItem(scrollKey);
    sessionStorage.removeItem(scrollKey);
  } catch {}
  const restoreScroll = () => {
    if (savedY !== null) scrollTo(0, Number(savedY));
  };
  restoreScroll();

  /* ---------------------------------------------------------- diagrammes Mermaid */

  if (window.mermaid) {
    const dark = matchMedia('(prefers-color-scheme: dark)').matches;
    mermaid.initialize({
      startOnLoad: false,
      theme: dark ? 'dark' : 'neutral',
      fontFamily: getComputedStyle(body).fontFamily,
      securityLevel: 'strict',
    });
    mermaid
      .run({ querySelector: 'pre.mermaid' })
      .catch((err) => console.error('Mermaid :', err))
      .finally(restoreScroll);
  }

  /* ---------------------------------------------------------- rechargement automatique */

  let stamp = body.dataset.stamp;
  const poll = async () => {
    try {
      const res = await fetch('/api/stamp', { cache: 'no-store' });
      if (res.ok) {
        const data = await res.json();
        if (data.stamp !== stamp) {
          try { sessionStorage.setItem(scrollKey, String(scrollY)); } catch {}
          location.reload();
          return;
        }
      }
    } catch {}
    setTimeout(poll, 1500);
  };
  setTimeout(poll, 1500);
})();
