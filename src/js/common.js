// ナビゲーションの開閉と、スクロール位置に応じた表示の切り替え。
(() => {
  'use strict';

  const nav = document.getElementById('nav');
  const toggle = document.getElementById('nav-toggle');
  const menu = document.getElementById('nav-menu');
  const links = [...menu.querySelectorAll('.nav-link')];

  const setOpen = (open) => {
    menu.classList.toggle('open', open);
    toggle.setAttribute('aria-expanded', String(open));
  };
  toggle.addEventListener('click', () => setOpen(!menu.classList.contains('open')));
  links.forEach((link) => link.addEventListener('click', () => setOpen(false)));

  const update = () => {
    nav.classList.toggle('shrink', window.scrollY > 100);
    // 上端が画面の上から 100px 以内に来た最後のセクションを、現在地とする。
    let current = null;
    links.forEach((link) => {
      const section = document.querySelector(link.getAttribute('href'));
      if (section.getBoundingClientRect().top <= 100) current = link;
    });
    links.forEach((link) => link.classList.toggle('active', link === current));
  };
  window.addEventListener('scroll', update, { passive: true });
  update();
})();
