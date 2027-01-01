// 首页 · 今日
import { get } from '../api.js';
import { icon, ornament, heroArt, oliveBranch } from '../icons.js';
import * as UI from '../ui.js';

function journeyRing(percent) {
  const pct = Math.max(0, Math.min(100, Number(percent) || 0));
  const r = 46, c = 2 * Math.PI * r;
  const off = c * (1 - pct / 100);
  return `<svg class="ring" viewBox="0 0 120 120" role="img" aria-label="已读 ${pct}%">
    <circle cx="60" cy="60" r="${r}" class="ring-track"/>
    <circle cx="60" cy="60" r="${r}" class="ring-fill" stroke-dasharray="${c.toFixed(2)}" stroke-dashoffset="${off.toFixed(2)}"/>
    <text x="60" y="57" class="ring-num">${Math.round(pct)}<tspan class="ring-pct">%</tspan></text>
    <text x="60" y="76" class="ring-label">全经进度</text>
  </svg>`;
}

export async function renderHome(app, { signal }) {
  app.setPageMeta('今日 · TODAY', '愿今天的光照进你心里');
  const view = document.getElementById('view');
  view.innerHTML = `<section class="page page-home"><div class="home-skeleton">${ornament()}<p>正在预备今日的经文…</p></div></section>`;

  let daily = app.state.daily, plans = [];
  let user = app.state.user;
  try {
    const [d, p, u] = await Promise.all([
      get('/daily', { signal }), get('/plans', { signal }), get('/user/summary', { signal }),
    ]);
    daily = d || daily; plans = p?.plans || []; user = u || user;
    app.state.daily = daily; app.state.user = user; app.state.plans = plans;
  } catch (e) {
    if (e.name === 'AbortError') throw e;
    try { const p = await get('/plans', { signal }); plans = p.plans || []; } catch (e2) { if (e2.name === 'AbortError') throw e2; }
  }
  if (!daily) { view.innerHTML = `<section class="page"><div class="empty-page"><h1>暂无每日经文</h1></div></section>`; return; }

  const last = user?.last_read;
  const primaryHref = last ? `#/read/${last.surah_id}` : '#/read/1';
  const primaryLabel = last ? '继续诵读' : '开始诵读';
  const primarySub = last ? `· ${last.label}` : '· 开端章';
  const dailyVerseText = UI.stripOuterQuote(daily.text);
  const dailyHref = `#/read/${daily.surah_id}?v=${daily.ayah_start}`;
  const activePlan = plans.find((p) => p.started && !p.finished) || null;
  const featured = plans.find((p) => p.id === 'year365') || plans[0] || null;
  const s = app.state.stats;

  const particles = Array.from({ length: 16 }).map((_, i) => `<i style="--x:${(i * 37 + 11) % 96}%;--y:${(i * 53 + 17) % 92}%;--d:${(i % 7) * 1.1 + 0.6}s;--s:${2 + (i % 4)}px;--o:${0.18 + (i % 5) * 0.08}"></i>`).join('');

  const planCard = activePlan ? `
    <div class="card plan-widget has-plan">
      <div class="pw-top"><span class="eyebrow">正在进行的计划</span>${icon('calendar', 19)}</div>
      <h3 class="pw-title">${UI.esc(activePlan.title)}</h3>
      <div class="pw-sub">${UI.esc(activePlan.subtitle)}</div>
      <div class="pw-today">
        <span class="pw-day">第 ${activePlan.today_day} 天 / 共 ${activePlan.days} 天</span>
        <b>${UI.esc(activePlan.today_title || '今日诵读')}</b>
      </div>
      <div class="bar"><i style="width:${Math.min(100, activePlan.percent)}%"></i></div>
      <div class="pw-meta"><span>已完成 ${activePlan.completed_days} 天 · ${Math.round(activePlan.percent)}%</span>${activePlan.today_done ? `<span class="done-tag">${icon('checkCircle', 15)} 今日已完成</span>` : `<span class="todo-tag">今日待读</span>`}</div>
      <div class="pw-actions">
        <a class="btn btn-primary btn-sm" href="#/plans/${activePlan.id}">${activePlan.today_done ? '查看计划' : '继续今日诵读'} ${icon('arrowRight', 16)}</a>
        <a class="link-btn" href="#/plans">全部计划</a>
      </div>
    </div>` : featured ? `
    <div class="card plan-widget">
      <div class="pw-top"><span class="eyebrow">推荐诵读计划</span>${icon('calendar', 19)}</div>
      <h3 class="pw-title">${UI.esc(featured.title)}</h3>
      <div class="pw-sub">${UI.esc(featured.subtitle)}</div>
      <p class="pw-desc">${UI.esc(featured.description)}</p>
      <div class="pw-actions">
        <a class="btn btn-primary btn-sm" href="#/plans/${featured.id}">查看计划 ${icon('arrowRight', 16)}</a>
        <a class="link-btn" href="#/plans">探索 ${s.plans} 个计划</a>
      </div>
    </div>` : '';

  view.innerHTML = `
  <section class="page page-home">
    <div class="hero">
      <div class="hero-bg" aria-hidden="true">
        <div class="hero-beam beam-a"></div><div class="hero-beam beam-b"></div>
        <div class="hero-stars">${Array.from({ length: 34 }).map((_, i) => `<i style="--x:${(i * 29 + 7) % 100}%;--y:${(i * 17 + 5) % 70}%;--d:${(i % 5) * 0.8}s"></i>`).join('')}</div>
      </div>
      <div class="hero-copy">
        <p class="hero-basmala" dir="rtl" lang="ar">بِسْمِ ٱللَّهِ ٱلرَّحْمَٰنِ ٱلرَّحِيمِ</p>
        <div class="hero-eyebrow"><span class="hero-eyebrow-line"></span>DAILY LIGHT · 每日经文</div>
        <div class="hero-date">${UI.esc(daily.date_label || '')}</div>
        <blockquote class="hero-verse">
          <span class="hero-quote-mark" aria-hidden="true">“</span>
          <span class="hero-verse-text">${UI.renderText(dailyVerseText)}</span>
        </blockquote>
        <div class="hero-ref-row">
          <span class="hero-ref">— ${UI.esc(daily.ref)}</span>
          <button class="hero-mini" type="button" id="heroCopyDaily" title="复制经文" aria-label="复制每日经文">${icon('copy', 15)}</button>
          <button class="hero-mini" type="button" id="heroPosterDaily" title="生成经文卡片" aria-label="生成每日经文卡片">${icon('image', 15)}</button>
        </div>
        <p class="hero-note">${UI.esc(daily.note || '')}</p>
        <div class="hero-actions">
          <a class="btn btn-gold btn-lg" href="${primaryHref}">${icon(last ? 'book' : 'play', 18)}<span>${primaryLabel} <em>${UI.esc(primarySub)}</em></span></a>
          <a class="btn btn-ghost-light btn-lg" href="${dailyHref}">${icon('arrowUpRight', 17)} 打开今日经文</a>
        </div>
      </div>
      <div class="hero-art" aria-hidden="true">
        <div class="hero-halo"></div>
        ${heroArt()}
      </div>
      <div class="hero-particles" aria-hidden="true">${particles}</div>
      <div class="hero-stats">
        <div><b>${s.surahs}</b><span>章</span></div><i></i>
        <div><b>${UI.formatNumber(s.ayahs)}</b><span>节经文</span></div><i></i>
        <div><b>${s.translations}</b><span>个译本</span></div><i></i>
        <div><b>${s.juz}</b><span>卷（Juz）</span></div><i></i>
        <div><b>${s.plans}</b><span>套诵读计划</span></div>
      </div>
    </div>

    <div class="home-grid">
      <div class="card journey-card">
        <div class="jc-head"><div><span class="eyebrow">YOUR JOURNEY</span><h2>你的诵读旅程</h2></div><a class="link-btn" href="#/library">我的书房 ${icon('arrowRight', 14)}</a></div>
        <div class="jc-body">
          <div class="jc-ring">${journeyRing(user?.percent || 0)}</div>
          <div class="jc-stats">
            <div class="jc-main"><b>${UI.formatNumber(user?.surahs_read || 0)}</b><span>/ ${UI.formatNumber(user?.surahs_total || 114)} 章已读</span></div>
            <div class="jc-mini">
              <div><b>${user?.streak || 0}</b><span>连续诵读天数</span></div>
              <div><b>${UI.formatNumber(user?.today_ayahs || 0)}</b><span>今日已读节数</span></div>
              <div><b>${user?.bookmarks || 0}</b><span>书签</span></div>
              <div><b>${user?.notes || 0}</b><span>笔记</span></div>
            </div>
          </div>
        </div>
        <div class="jc-foot">
          ${last ? `<span>${icon('bookmark', 15)} 上次读到 <b>${UI.esc(last.label)}</b></span><a class="link-btn" href="#/read/${last.surah_id}">继续诵读 ${icon('arrowRight', 14)}</a>` : `<span>${icon('sprout', 15)} 旅程尚未开始，今天就是最好的日子。</span><a class="link-btn" href="#/read/1">从开端章开始 ${icon('arrowRight', 14)}</a>`}
        </div>
      </div>
      ${planCard}
    </div>

    <section class="home-section">
      <div class="section-head">
        <div><span class="eyebrow">EXPLORE</span><h2>在经文里更深一处</h2></div>
        <p class="section-sub">从主题、术语到多译本对照，为每一次查考预备路径。</p>
      </div>
      <div class="feature-grid">
        <a class="feature-card fc-topics" href="#/topics">
          <div class="fc-art" aria-hidden="true">${icon('sparkles', 22)}<span>${oliveBranch('fc-branch')}</span></div>
          <div class="fc-kicker">按需取用</div>
          <h3>主题经文</h3>
          <p>在坚忍、宽恕、公义与慈悯中，找到此刻需要的那一句话。</p>
          <div class="fc-chips">${['坚忍', '宽恕', '公义', '认主', '慈悯', '知识'].map((t) => `<span>${t}</span>`).join('')}</div>
          <div class="fc-more"><b>${app.state.stats.topics}</b> 个主题 · <b>${app.state.stats.topics * 10}</b> 节经文 ${icon('arrowUpRight', 17)}</div>
        </a>
        <a class="feature-card fc-wiki" href="#/encyclopedia">
          <div class="fc-icon">${icon('landmark', 24)}</div>
          <div class="fc-kicker">术语 · 概念 · 地点 · 人物</div>
          <h3>术语与百科</h3>
          <p>从苏拉到太斯米，${app.state.stats.encyclopedia} 个词条帮你读懂经典。</p>
          <div class="fc-more"><b>${app.state.stats.encyclopedia}</b> 个词条 ${icon('arrowUpRight', 17)}</div>
        </a>
        <a class="feature-card fc-parallel" href="#/read/2?versions=zh-majian,zh-mazhonggang,zh-wangjingzhai,ar-uthmani">
          <div class="fc-icon">${icon('columns', 24)}</div>
          <div class="fc-kicker">五译本 · 逐节对齐</div>
          <h3>平行对照</h3>
          <p>马坚、马仲刚、王静斋、仝道章、马金鹏五个译本与阿拉伯原文同屏阅读。</p>
          <div class="fc-langs"><span>马坚</span><span>马仲刚</span><span>王静斋</span><span>仝道章</span><span>马金鹏</span><span>العربية</span></div>
          <div class="fc-more">打开黄牛章对照 ${icon('arrowUpRight', 17)}</div>
        </a>
      </div>
    </section>

    <section class="home-section books-section">
      <div class="section-head">
        <div><span class="eyebrow">THE 114 SURAHS</span><h2>一百一十四章 · 从开端到人类</h2></div>
        <p class="section-sub">点击任意章，展开章首导读与著名经节。</p>
      </div>
      <div class="book-filters" id="bookFilters" role="tablist" aria-label="按启示时期筛选章节"></div>
      <div class="book-grid" id="homeBookGrid"></div>
    </section>

    <section class="home-banner">
      <div class="hb-glow" aria-hidden="true"></div>
      <div class="hb-art" aria-hidden="true">${oliveBranch('hb-branch')}</div>
      <div class="hb-copy">
        <span class="eyebrow light">A WORD FOR THE ROAD</span>
        <h2>“我降示这部经典，<br>以便你把众人从黑暗中引入光明。”</h2>
        <p>不知道从哪里读起？让一节经文成为今天的开始。</p>
      </div>
      <div class="hb-actions">
        <button class="btn btn-gold" type="button" id="homeRandomBtn">${icon('shuffle', 17)} 领受一节经文</button>
        <button class="btn btn-ghost-light" type="button" id="homeHelpBtn">${icon('keyboard', 17)} 快捷键</button>
      </div>
    </section>

    <footer class="app-footer">
      <span>明灯 · 中文古兰经研读 <em>v${UI.esc(app.state.app?.version || '1.0.0')}</em></span>
      <span>这部《古兰经》必引你于至正之道 · 夜行章 17:9</span>
    </footer>
  </section>`;

  // Hero 小按钮
  view.querySelector('#heroCopyDaily')?.addEventListener('click', async () => {
    const ok = await UI.copyText(`“${dailyVerseText}”\n——${daily.ref}`);
    app.toast(ok ? '每日经文已复制' : '复制失败', ok ? 'success' : 'error');
  });
  view.querySelector('#heroPosterDaily')?.addEventListener('click', () => app.openPoster({ reference: daily.ref, text: daily.text }));
  view.querySelector('#homeRandomBtn')?.addEventListener('click', () => app.openRandomVerse());
  view.querySelector('#homeHelpBtn')?.addEventListener('click', () => app.openShortcuts());

  // 章筛选与网格
  const filtersEl = view.querySelector('#bookFilters');
  const gridEl = view.querySelector('#homeBookGrid');
  const surahs = app.state.surahs || [];
  const categories = ['全部', '麦加章', '麦地那章'];
  let activeCat = '全部';
  const renderFilters = () => {
    filtersEl.innerHTML = categories.map((c) => {
      const n = c === '全部' ? surahs.length : surahs.filter((b) => (c === '麦加章') === (b.revelation === 'meccan')).length;
      return `<button type="button" class="filter-chip ${c === activeCat ? 'is-active' : ''}" role="tab" aria-selected="${c === activeCat}" data-cat="${UI.esc(c)}">${UI.esc(c)}<small>${n}</small></button>`;
    }).join('');
  };
  const renderSurahs = () => {
    const list = activeCat === '全部' ? surahs : surahs.filter((b) => (activeCat === '麦加章') === (b.revelation === 'meccan'));
    gridEl.innerHTML = list.map((b, i) => `
      <button type="button" class="book-card" data-surah-id="${b.id}" style="--i:${Math.min(i, 14)}" aria-label="查看${UI.esc(b.name)}导读">
        <span class="bc-num">${String(b.id).padStart(3, '0')}</span>
        <span class="bc-body"><span class="bc-name">${UI.esc(b.name)}</span><span class="bc-en">${UI.esc(b.roman)}</span></span>
        <span class="bc-meta"><span>${b.revelation === 'meccan' ? '麦加' : '麦地那'}</span><span>${b.ayahs} 节</span></span>
        <span class="bc-arrow">${icon('arrowUpRight', 15)}</span>
      </button>`).join('');
  };
  renderFilters(); renderSurahs();
  filtersEl.addEventListener('click', (e) => {
    const btn = e.target.closest('[data-cat]');
    if (!btn) return;
    activeCat = btn.dataset.cat; renderFilters(); renderSurahs();
  });
  gridEl.addEventListener('click', (e) => {
    const card = e.target.closest('[data-surah-id]');
    if (card) app.openSurahIntro(Number(card.dataset.surahId));
  });
}
