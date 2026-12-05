// ポートフォリオのタイルの拡大表示と、スター数の表示。
(() => {
  'use strict';

  const viewer = document.getElementById('viewer');
  if (!viewer) return;
  const tiles = [...document.querySelectorAll('.tile')];
  const $ = (selector) => viewer.querySelector(selector);
  let index = 0;

  const show = (i) => {
    index = (i + tiles.length) % tiles.length;
    const tile = tiles[index];
    const cover = $('.viewer-cover');
    cover.innerHTML = tile.querySelector('.tile-cover').innerHTML;
    cover.dataset.lang = tile.dataset.lang;
    $('h3').textContent = tile.dataset.fullName;
    $('.viewer-desc').textContent = tile.querySelector('.tile-desc').textContent;
    $('.viewer-lang').textContent = tile.dataset.lang;
    $('.viewer-stars').textContent = tile.parentElement.querySelector('.tile-stars').textContent;
    $('.viewer-repo').href = tile.parentElement.querySelector('.tile-github').href;
    $('.viewer-site').hidden = !tile.dataset.site;
    $('.viewer-site').href = tile.dataset.site;
    $('.viewer-count').textContent = `${index + 1} / ${tiles.length}`;
  };

  tiles.forEach((tile, i) => tile.addEventListener('click', () => {
    show(i);
    viewer.showModal();
  }));
  $('.viewer-prev').addEventListener('click', () => show(index - 1));
  $('.viewer-next').addEventListener('click', () => show(index + 1));
  $('.viewer-close').addEventListener('click', () => viewer.close());
  // 背景のクリックは、dialog 自身が対象になる。
  viewer.addEventListener('click', (e) => {
    if (e.target === viewer) viewer.close();
  });
  viewer.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowLeft') show(index - 1);
    if (e.key === 'ArrowRight') show(index + 1);
  });

  // 左右のスワイプでも、前後に移動する。
  let startX = 0;
  viewer.addEventListener('touchstart', (e) => {
    startX = e.touches[0].clientX;
  }, { passive: true });
  viewer.addEventListener('touchend', (e) => {
    const dx = e.changedTouches[0].clientX - startX;
    if (Math.abs(dx) > 50) show(index + (dx < 0 ? 1 : -1));
  });

  // スター数を取得する。取得できないときと、0 のときは、表示しない。
  // 検索 API を使うと、1回の要求で足りる(未認証の上限は、IP ごとに毎分 10 回)。
  const owners = new Set(tiles.map((tile) => tile.dataset.fullName.split('/')[0]));
  const query = [...[...owners].map((owner) => `user:${owner}`), 'fork:true', 'stars:>0'].join(' ');
  fetch(`https://api.github.com/search/repositories?per_page=100&sort=stars&q=${encodeURIComponent(query)}`)
    .then((res) => (res.ok ? res.json() : Promise.reject(new Error(`HTTP ${res.status}`))))
    .then(({ items }) => {
      const stars = new Map(items.map((repo) => [repo.full_name, repo.stargazers_count]));
      tiles.forEach((tile) => {
        const count = stars.get(tile.dataset.fullName);
        if (!count) return;
        const el = tile.parentElement.querySelector('.tile-stars');
        el.textContent = `★ ${count}`;
        el.hidden = false;
      });
    })
    .catch((err) => console.warn('スター数を取得できない:', err));
})();
