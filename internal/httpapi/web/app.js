const API = '';
const state = {
  token: localStorage.getItem('token') || '',
  user: JSON.parse(localStorage.getItem('user') || 'null'),
  route: 'home',
  params: {},
  history: [],
};

const CHAMP_TYPES = {
  national_teams: 'Сборные',
  national_clubs: 'Национальные клубные',
  international_clubs: 'Международные клубные',
};

async function api(path, options = {}) {
  const headers = { ...(options.headers || {}) };
  if (!(options.body instanceof FormData)) {
    headers['Content-Type'] = headers['Content-Type'] || 'application/json';
  }
  if (state.token) headers.Authorization = `Bearer ${state.token}`;
  const res = await fetch(API + path, { ...options, headers });
  const text = await res.text();
  let data = null;
  try { data = text ? JSON.parse(text) : null; } catch { data = { error: text }; }
  if (res.status === 401 && String(data?.error || '').toLowerCase().includes('token')) {
    setAuth('', null);
    throw new Error('Сессия истекла. Войдите заново.');
  }
  if (!res.ok) throw new Error(data?.error || res.statusText);
  return data;
}

async function runAction(control, fn) {
  const el = control?.currentTarget || control;
  try {
    if (el) el.disabled = true;
    await fn();
  } catch (err) {
    console.error(err);
    alert(err?.message || 'Действие не выполнено');
  } finally {
    if (el) el.disabled = false;
  }
}

function currentSeason() {
  return state.params.season || document.getElementById('season-select')?.value || '';
}

function setAuth(token, user) {
  state.token = token || '';
  state.user = user || null;
  if (token) {
    localStorage.setItem('token', token);
    localStorage.setItem('user', JSON.stringify(user));
  } else {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
  }
  updateAuthUI();
}

function updateAuthUI() {
  const box = document.getElementById('auth-box');
  const admin = document.getElementById('nav-admin');
  const subs = document.getElementById('nav-subs');
  if (state.user) {
    box.innerHTML = `<span class="muted">${state.user.email} (${state.user.role})</span> <button onclick="logout()">Выйти</button>`;
    subs.classList.remove('hidden');
    admin.classList.toggle('hidden', state.user.role !== 'admin');
  } else {
    box.innerHTML = `<button onclick="navigate('login')">Войти</button>`;
    subs.classList.add('hidden');
    admin.classList.add('hidden');
  }
}

function logout() {
  setAuth('', null);
  navigate('home');
}

function navigate(route, params = {}, opts = {}) {
  if (!opts.replace && state.route) {
    state.history.push({ route: state.route, params: { ...state.params } });
    if (state.history.length > 50) state.history.shift();
  }
  state.route = route;
  state.params = params;
  render();
}

function goBack(fallbackRoute = 'home', fallbackParams = {}) {
  const prev = state.history.pop();
  if (prev) {
    state.route = prev.route;
    state.params = prev.params || {};
    render();
    return;
  }
  navigate(fallbackRoute, fallbackParams, { replace: true });
}

function img(url, cls = 'logo', alt = '') {
  if (!url) {
    const isAvatar = cls.includes('avatar') || cls.includes('player');
    const text = isAvatar ? 'PL' : 'FC';
    return `<span class="${cls} placeholder-logo ${isAvatar ? 'placeholder-player' : 'placeholder-team'}" title="N/A">${text}</span>`;
  }
  return `<img class="${cls}" src="${url}" alt="${alt}">`;
}

function fmtMoney(v) {
  if (!v) return '—';
  if (v >= 1e6) return '€' + (v / 1e6).toFixed(1) + 'M';
  if (v >= 1e3) return '€' + (v / 1e3).toFixed(0) + 'K';
  return '€' + v;
}

function eventBadge(type) {
  const map = { goal: 'гол', yellow_card: 'ЖК', red_card: 'КК', substitution: 'замена' };
  const cls = { goal: 'badge-goal', yellow_card: 'badge-yellow', red_card: 'badge-red', substitution: 'badge-sub' };
  return `<span class="badge ${cls[type] || ''}">${map[type] || type}</span>`;
}

const PLAYOFF_LABELS = { R16: '1/8 финала', QF: '1/4 финала', SF: '1/2 финала', F: 'Финал', '3RD': '3-е место' };

function posClass(zone) {
  return { ucl: 'pos-ucl', uel: 'pos-uel', conference: 'pos-conference', relegation: 'pos-relegation' }[zone] || '';
}

function teamLabel(t) {
  return `${t.name}${t.country ? ` · ${t.country}` : ''}`;
}

function flagFor(value) {
  const map = {
    Argentina: '🇦🇷', Ukraine: '🇺🇦', France: '🇫🇷', England: '🇬🇧',
    Spain: '🇪🇸', Germany: '🇩🇪', Italy: '🇮🇹', Brazil: '🇧🇷',
    Portugal: '🇵🇹', Netherlands: '🇳🇱', USA: '🇺🇸',
  };
  return map[value] || '';
}

function ageFromBirth(value) {
  const d = parseDate(value);
  if (!d) return '';
  const now = new Date();
  let age = now.getFullYear() - d.getFullYear();
  const beforeBirthday = now.getMonth() < d.getMonth() || (now.getMonth() === d.getMonth() && now.getDate() < d.getDate());
  if (beforeBirthday) age--;
  return age > 0 ? `${age} лет` : '';
}

function matchWinner(m) {
  if (m.wentPenalties) {
    if (m.homePenaltyScore > m.awayPenaltyScore) return 'home';
    if (m.awayPenaltyScore > m.homePenaltyScore) return 'away';
  }
  if (m.homeScore > m.awayScore) return 'home';
  if (m.awayScore > m.homeScore) return 'away';
  return '';
}

function resultText(m) {
  if (m.status !== 'finished') return matchDateTime(m);
  const score = `${m.homeScore}:${m.awayScore}`;
  if (m.wentPenalties) return `завершен ${score}, пен. ${m.homePenaltyScore}:${m.awayPenaltyScore}`;
  if (m.wentExtraTime) return `завершен ${score}, д.в.`;
  return `завершен ${score}`;
}

function scoreText(m) {
  if (m.status === 'live') return `${m.homeScore}:${m.awayScore}`;
  if (m.status === 'finished') return scoreOnly(m);
  return matchDateTime(m);
}

function zonePositionsText(z) {
  if (z.positions) return z.positions;
  const start = Number(z.startPos || 0);
  const end = Number(z.endPos || start);
  if (!start || end < start) return '';
  const items = [];
  for (let i = start; i <= end; i++) items.push(i);
  return items.join(',');
}

function scoreOnly(m) {
  if (m.status !== 'finished') return '';
  if (m.wentPenalties) return `${m.homeScore}:${m.awayScore} (${m.homePenaltyScore}:${m.awayPenaltyScore})`;
  return `${m.homeScore}:${m.awayScore}`;
}

function matchTime(m) {
  if (m.kickoffTime) return m.kickoffTime.slice(0, 5);
  const d = parseDate(m.date);
  if (!d) return 'XX:XX';
  return d.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });
}

function matchDateTime(m) {
  const d = parseDate(m.date);
  if (!d) return 'Дата уточняется';
  return `${d.toLocaleDateString('ru-RU')} ${matchTime(m)}`;
}

function matchLogDate(value) {
  const d = parseDate(value);
  return d ? d.toLocaleDateString('ru-RU') : 'Дата уточняется';
}

function matchLogScore(row) {
  const live = row.status === 'live' ? ' score-live' : '';
  return `<span class="mini-score${live}">${row.homeScore}:${row.awayScore}</span>`;
}

function dateInputValue(m) {
  const d = parseDate(m.date);
  if (!d) return '';
  const pad = n => String(n).padStart(2, '0');
  const time = matchTime(m).split(':');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${time[0] || '20'}:${time[1] || '00'}`;
}

function parseDate(value) {
  if (!value) return null;
  const normalized = typeof value === 'string' && value.includes(' ') && !value.includes('T')
    ? value.replace(' ', 'T')
    : value;
  const d = new Date(normalized);
  return Number.isNaN(d.getTime()) ? null : d;
}

function playoffNote(m) {
  if (m.status !== 'finished') return matchDateTime(m);
  if (m.wentPenalties) return 'Завершен, победитель по пенальти';
  if (m.wentExtraTime) return 'Завершен после доп. времени';
  return 'Завершен';
}

function renderStandingsTable(rows, rules, isGroup) {
  const customLegend = rules?.zones?.length ? `
    <div class="legend">
      ${rules.zones.map(z => `<span class="legend-item"><span class="legend-dot" style="background:${z.color}"></span>${z.name} (${z.positions || (z.endPos !== z.startPos ? `${z.startPos}-${z.endPos}` : z.startPos)})</span>`).join('')}
    </div>` : '';
  const legend = customLegend || (isGroup ? `
    <div class="legend">
      <span class="legend-item"><span class="legend-dot pos-ucl"></span> Выход в плей-офф (1–2)</span>
      <span class="legend-item"><span class="legend-dot pos-uel"></span> Возможный выход (3-е)</span>
    </div>` : (rules && rules.uclSpots ? `
    <div class="legend">
      ${rules.uclSpots ? `<span class="legend-item"><span class="legend-dot pos-ucl"></span> Лига чемпионов (1–${rules.uclSpots})</span>` : ''}
      ${rules.uelSpots ? `<span class="legend-item"><span class="legend-dot pos-uel"></span> Лига Европы</span>` : ''}
      ${rules.conferenceSpots ? `<span class="legend-item"><span class="legend-dot pos-conference"></span> Лига конференций</span>` : ''}
      ${rules.relegationSpots ? `<span class="legend-item"><span class="legend-dot pos-relegation"></span> Вылет</span>` : ''}
    </div>` : ''));
  return `
    <table>
      <thead><tr><th>#</th><th>Команда</th><th>И</th><th>З:П</th><th>О</th></tr></thead>
      <tbody>${(rows || []).map(r => `
        <tr class="clickable" onclick="navigate('team',{id:${r.teamId}})">
          <td><span class="pos-cell ${posClass(r.zone)}" ${r.zoneColor ? `style="background:${r.zoneColor};color:white"` : ''}>${r.position}</span></td>
          <td>${img(r.logoUrl)} ${r.teamName}${r.teamCountry ? `<div class="muted">${r.teamCountry}</div>` : ''}</td>
          <td>${r.played}</td>
          <td>${r.goalsFor}:${r.goalsAgainst}</td>
          <td><strong>${r.points}</strong></td>
        </tr>`).join('')}
      </tbody>
    </table>${legend}`;
}

function renderBracket(bracket, opts = {}) {
  const order = bracket.order?.length ? bracket.order : Object.keys(bracket.rounds || {});
  if (!order.length) return '<p class="muted">Нет матчей плей-офф</p>';
  const finalRound = order.find(round => round === 'F') || order[order.length - 1];
  const finalMatch = (bracket.rounds[finalRound] || [])[0];
  const pathRounds = order.filter(round => round !== finalRound);
  const leftRounds = pathRounds.map(round => {
    const matches = bracket.rounds[round] || [];
    return [round, matches.slice(0, Math.ceil(matches.length / 2))];
  });
  const rightRounds = pathRounds.slice().reverse().map(round => {
    const matches = bracket.rounds[round] || [];
    return [round, matches.slice(Math.ceil(matches.length / 2))];
  });
  return `<div class="bracket-shell bracket-shell-split">
    <div class="bracket-split">
      <div class="bracket-path bracket-path-left">${renderBracketPath(leftRounds, 'left', opts)}</div>
      <div class="bracket-final">
        <div class="bracket-round-title">${PLAYOFF_LABELS[finalRound] || finalRound}</div>
        ${finalMatch ? renderBracketMatch(finalMatch, opts) : '<div class="bracket-match"><div class="muted">N/A</div></div>'}
      </div>
      <div class="bracket-path bracket-path-right">${renderBracketPath(rightRounds, 'right', opts)}</div>
    </div>
  </div>`;
}

function renderBracketPath(rounds, side, opts = {}) {
  return rounds.map(([round, matches]) => `
    <div class="bracket-round ${side === 'right' ? 'mirror' : ''}">
      <div class="bracket-round-title">${PLAYOFF_LABELS[round] || round}</div>
      ${matches.map(m => renderBracketMatch(m, opts)).join('') || '<div class="bracket-match"><div class="muted">N/A</div></div>'}
    </div>`).join('');
}

function renderBracketMatch(m, opts = {}) {
  const winner = matchWinner(m);
  const adminSlot = opts.admin ? renderSlotPicker(m, opts.teams || []) : '';
  const canOpen = m.homeTeamId > 0 && m.awayTeamId > 0;
  return `<div class="bracket-match ${winner ? 'resolved' : ''} ${canOpen ? 'clickable' : 'disabled-match'}" ${canOpen ? `onclick="navigate('live',{id:${m.id}})"` : ''}>
    <div class="bracket-slot">${m.bracketSlot || ''}</div>
    <div class="bracket-team ${winner === 'home' ? 'winner' : ''}">
      <span>${img(m.homeLogoUrl)} ${m.homeTeamName || 'N/A'}</span>
      <strong>${m.status === 'finished' ? m.homeScore : ''}</strong>
    </div>
    <div class="bracket-team ${winner === 'away' ? 'winner' : ''}">
      <span>${img(m.awayLogoUrl)} ${m.awayTeamName || 'N/A'}</span>
      <strong>${m.status === 'finished' ? m.awayScore : ''}</strong>
    </div>
    <div class="bracket-meta">
      <span>${playoffNote(m)}</span>
      ${m.status === 'finished' && m.wentPenalties ? `<b>${m.homePenaltyScore}:${m.awayPenaltyScore}</b>` : ''}
    </div>
    ${adminSlot}
  </div>`;
}

function renderSlotPicker(m, teams) {
  const options = `<option value="">N/A</option>${teams.map(t => `<option value="${t.id}">${teamLabel(t)}</option>`).join('')}`;
  return `<div class="slot-admin" onclick="event.stopPropagation()">
    <label>Хозяева<select class="slot-team" data-match-id="${m.id}" data-side="home">${options.replace(`value="${m.homeTeamId}"`, `value="${m.homeTeamId}" selected`)}</select></label>
    <label>Гости<select class="slot-team" data-match-id="${m.id}" data-side="away">${options.replace(`value="${m.awayTeamId}"`, `value="${m.awayTeamId}" selected`)}</select></label>
  </div>`;
}

function renderRounds(rounds) {
  if (!rounds?.length) return '<p class="muted">Нет данных по турам</p>';
  return rounds.map(r => `
    <div class="round-block">
      <h3>Тур ${r.roundNumber}</h3>
      ${r.matches.map(m => `
        <div class="fixture-row clickable" onclick="navigate('live',{id:${m.id}})">
          <div class="fixture-team">${img(m.homeLogoUrl)} ${m.homeTeamName}</div>
          <div class="fixture-score ${m.status === 'live' ? 'score-live' : ''}">${scoreText(m)}</div>
          <div class="fixture-team away">${m.awayTeamName} ${img(m.awayLogoUrl)}</div>
        </div>`).join('')}
    </div>`).join('');
}

async function render() {
  const app = document.getElementById('app');
  if (state.route !== 'live' && liveTimer) {
    clearInterval(liveTimer);
    liveTimer = null;
  }
  app.innerHTML = '<div class="muted">Загрузка...</div>';
  try {
    switch (state.route) {
      case 'home': app.innerHTML = await viewHome(); break;
      case 'login': app.innerHTML = viewLogin(); bindLogin(); break;
      case 'register': app.innerHTML = viewRegister(); bindRegister(); break;
      case 'championships': app.innerHTML = await viewChampionships(); break;
      case 'championship': app.innerHTML = await viewChampionship(state.params.id); bindChampionship(); break;
      case 'team': app.innerHTML = await viewTeam(state.params.id); bindTeam(); break;
      case 'player': app.innerHTML = await viewPlayer(state.params.id); bindPlayer(); break;
      case 'subscriptions':
        if (!state.user) { navigate('login'); return; }
        app.innerHTML = await viewSubscriptions(); break;
      case 'admin': app.innerHTML = await viewAdmin(); bindAdmin(); break;
      case 'live': app.innerHTML = await viewLive(state.params.id); bindLive(state.params.id); break;
      default: app.innerHTML = await viewHome();
    }
  } catch (e) {
    app.innerHTML = `<div class="card"><p class="badge badge-red">${e.message}</p></div>`;
  }
}

async function viewHome() {
  const champs = await api('/championships');
  const matches = await api('/matches');
  const live = matches.filter(m => m.status === 'live');
  const finished = matches
    .filter(m => m.status === 'finished')
    .sort((a, b) => parseDate(b.date) - parseDate(a.date) || b.id - a.id)
    .slice(0, 8);
  const champByID = Object.fromEntries(champs.map(c => [c.id, c]));
  const liveByChamp = {};
  live.forEach(m => {
    const champ = champByID[m.championshipId] || { name: 'Другие матчи', logoUrl: '' };
    const key = champ.name;
    liveByChamp[key] = liveByChamp[key] || { champ, matches: [] };
    liveByChamp[key].matches.push(m);
  });
  return `
    <section class="home-hero">
      <div>
        <h1>FootballScore</h1>
        <p>Live-матчи, таблицы, туры, плей-офф и карточки команд в одном месте.</p>
      </div>
      <button class="btn btn-primary" onclick="navigate('championships')">Все чемпионаты</button>
    </section>
    <section class="home-dashboard">
      <div class="home-main">
        <div class="section-row"><h2>Идущие матчи</h2><span class="live-pill">${live.length} live</span></div>
        ${Object.entries(liveByChamp).map(([name, group]) => `
          <div class="live-board card">
            <h3 class="live-board-title">${img(group.champ.logoUrl)} ${name}</h3>
            ${group.matches.map(m => `<div class="live-match-card clickable" onclick="navigate('live',{id:${m.id}})">
              <div class="live-side">${img(m.homeLogoUrl)}<span>${m.homeTeamName || 'N/A'}</span></div>
              <div class="live-score">${m.homeScore}:${m.awayScore}</div>
              <div class="live-side away"><span>${m.awayTeamName || 'N/A'}</span>${img(m.awayLogoUrl)}</div>
            </div>`).join('')}
          </div>
        `).join('') || '<div class="card muted">Сейчас live-матчей нет</div>'}
      </div>
      <aside class="digest card">
        <div class="section-row"><h2>Дайджест</h2><span class="muted">последние</span></div>
        ${finished.map(m => {
          const champ = champByID[m.championshipId] || {};
          return `<div class="digest-match clickable" onclick="navigate('live',{id:${m.id}})">
            <div class="digest-teams">
              <span>${img(m.homeLogoUrl)} ${m.homeTeamName || 'N/A'}</span>
              ${matchLogScore(m)}
              <span>${img(m.awayLogoUrl)} ${m.awayTeamName || 'N/A'}</span>
            </div>
            <div class="muted">${img(champ.logoUrl)} ${champ.name || 'Турнир'} · ${matchLogDate(m.date)}</div>
          </div>`;
        }).join('') || '<p class="muted">Завершенных матчей пока нет</p>'}
      </aside>
    </section>
    <div class="grid grid-4" style="margin-top:1.5rem">
      ${champs.slice(0, 8).map(c => `<div class="champ-card" onclick="navigate('championship',{id:${c.id}})">
        ${img(c.logoUrl, 'logo-lg', c.name)}
        <div><strong>${c.name}</strong><div class="muted">${CHAMP_TYPES[c.type] || ''}</div></div>
      </div>`).join('')}
    </div>
    <div class="card" style="margin-top:1rem">
      <h3>Демо-аккаунты</h3>
      <p class="muted">Админ: admin@footballscore.com / admin123<br>Юзер: user@footballscore.com / user123</p>
    </div>`;
}

function viewLogin() {
  return `<div class="login-page card"><h2>Вход</h2>
    <div class="form-grid">
      <input id="login-email" placeholder="Email" value="user@footballscore.com">
      <input id="login-pass" type="password" placeholder="Пароль" value="user123">
      <button class="btn btn-primary" id="login-btn">Войти</button>
      <button class="btn" onclick="navigate('register')">Регистрация</button>
    </div></div>`;
}

function bindLogin() {
  document.getElementById('login-btn').onclick = async () => {
    try {
      const data = await api('/api/auth/login', {
        method: 'POST',
        body: JSON.stringify({
          email: document.getElementById('login-email').value,
          password: document.getElementById('login-pass').value,
        }),
      });
      setAuth(data.token, data.user);
      navigate('home');
    } catch (e) { alert(e.message); }
  };
}

function viewRegister() {
  return `<div class="login-page card"><h2>Регистрация</h2>
    <div class="form-grid">
      <input id="reg-email" placeholder="Email">
      <input id="reg-pass" type="password" placeholder="Пароль">
      <button class="btn btn-primary" id="reg-btn">Создать аккаунт</button>
    </div></div>`;
}

function bindRegister() {
  document.getElementById('reg-btn').onclick = async () => {
    try {
      const data = await api('/api/auth/register', {
        method: 'POST',
        body: JSON.stringify({
          email: document.getElementById('reg-email').value,
          password: document.getElementById('reg-pass').value,
        }),
      });
      setAuth(data.token, data.user);
      navigate('home');
    } catch (e) { alert(e.message); }
  };
}

async function viewChampionships() {
  const champs = await api('/championships');
  const groups = {};
  champs.forEach(c => {
    groups[c.type] = groups[c.type] || [];
    groups[c.type].push(c);
  });
  return `<div class="section-row"><h1 class="section-title">Чемпионаты</h1><button class="btn" onclick="goBack('home')">← Назад</button></div>` +
    Object.entries(CHAMP_TYPES).map(([type, label]) => {
      const items = groups[type] || [];
      if (!items.length) return '';
      return `<section class="champ-list-section"><h2>${label}</h2><div class="grid grid-2">${items.map(c => `
        <div class="card champ-card champ-card-rich" onclick="navigate('championship',{id:${c.id}})">
          ${img(c.logoUrl, 'logo-lg', c.name)}
          <div>
            <strong>${type === 'national_clubs' ? `${flagFor(c.country)} ` : ''}${c.name}</strong>
            <div class="muted">${label}${c.country ? ` · ${c.country}` : ''}</div>
          </div>
        </div>`).join('')}</div></section>`;
    }).join('');
}

async function viewChampionship(id) {
  id = Number(id);
  const champs = await api('/championships');
  const champ = champs.find(c => c.id === id);
  const seasons = await api(`/championships/${id}/seasons`);
  const season = state.params.season || seasons[0] || '';
  const info = season ? await api(`/championships/${id}/info?season=${encodeURIComponent(season)}`) : null;
  const stage = state.params.stage || (info?.groups?.length ? 'group' : 'table');
  const hasGroups = info?.groups?.length > 0;
  const hasPlayoff = info?.hasPlayoff;
  const isAdmin = state.user?.role === 'admin';
  const allTeams = isAdmin ? await api('/teams') : [];
  const selectableTeams = champ?.type === 'national_teams'
    ? allTeams.filter(t => t.teamType === 'national')
    : allTeams.filter(t => t.teamType === 'club' && (!champ?.country || !t.country || t.country === champ.country || champ?.type === 'international_clubs'));

  let body = '';
  let activeRules = {};
  if (isAdmin && season) {
    try {
      const zoneData = await api(`/championships/${id}/standings?season=${encodeURIComponent(season)}`);
      activeRules = zoneData.rules || {};
    } catch { /* ignore */ }
  }
  if (hasGroups && stage === 'group') {
    const groups = await api(`/championships/${id}/groups?season=${encodeURIComponent(season)}`);
    body = `<div class="grid grid-2">${(groups || []).map(g => `
      <div class="card group-card">
        <div class="group-title"><h3>Группа ${g.groupName}</h3>${isAdmin ? `<button class="btn btn-danger group-delete" data-group="${g.groupName}">Удалить</button>` : ''}</div>
        ${renderStandingsTable(g.rows, null, true)}
        ${isAdmin ? `<div class="group-admin">
          <select class="group-add-team" data-group="${g.groupName}">
            <option value="">Добавить участника</option>
            ${selectableTeams.map(t => `<option value="${t.id}">${teamLabel(t)}</option>`).join('')}
          </select>
          ${(g.rows || []).map(r => `<button class="btn group-remove-team" data-group="${g.groupName}" data-team-id="${r.teamId}">− ${r.teamName}</button>`).join('')}
        </div>` : ''}
      </div>`).join('')}</div>`;
  } else if (hasPlayoff && stage === 'playoff') {
    const bracket = await api(`/championships/${id}/playoff?season=${encodeURIComponent(season)}`);
    body = `<div class="card">${renderBracket(bracket, { admin: isAdmin, teams: selectableTeams })}</div>`;
  } else if (stage === 'rounds') {
    const rounds = season ? await api(`/championships/${id}/rounds?season=${encodeURIComponent(season)}`) : [];
    body = `<div class="card"><h2>Туры</h2>${renderRounds(rounds)}</div>`;
  } else {
    const data = season ? await api(`/championships/${id}/standings?season=${encodeURIComponent(season)}`) : { rows: [], rules: {} };
    const rows = Array.isArray(data) ? data : (data.rows || []);
    const rules = data.rules || {};
    activeRules = rules;
    body = `<div class="card">${renderStandingsTable(rows, rules, false)}</div>`;
  }

  const stageTabs = [];
  if (hasGroups) stageTabs.push(['group', 'Групповой этап']);
  if (hasPlayoff) stageTabs.push(['playoff', 'Плей-офф']);
  if (!hasGroups || champ?.format === 'league') stageTabs.unshift(['table', 'Таблица']);
  stageTabs.push(['rounds', 'Туры']);
  const adminEdit = isAdmin && champ ? `
    <details class="card inline-admin">
      <summary>Редактировать чемпионат</summary>
      <div class="form-grid compact-form">
        <input id="ch-edit-name" value="${champ.name}" placeholder="Название">
        <select id="ch-edit-type">
          ${Object.entries(CHAMP_TYPES).map(([type, label]) => `<option value="${type}" ${champ.type === type ? 'selected' : ''}>${label}</option>`).join('')}
        </select>
        <div class="upload-row">
          <input id="ch-edit-logo" type="file" accept="image/*">
          <button class="btn" id="ch-logo-save">Логотип</button>
        </div>
        <button class="btn btn-primary" id="ch-edit-save">Сохранить</button>
      </div>
      <div class="admin-tools">
        <div class="admin-tool">
          <input id="season-create-value" placeholder="Новый сезон, например 2026/2027">
          <button class="btn" id="season-create">Добавить сезон</button>
        </div>
        <div class="admin-tool">
          <input id="group-create-name" placeholder="Группа, например A">
          <button class="btn" id="group-create">Добавить группу</button>
        </div>
        <div class="admin-tool">
          <select id="playoff-start"><option value="R16">1/8 финала</option><option value="QF">1/4 финала</option><option value="SF">1/2 финала</option></select>
          <button class="btn" id="playoff-create">Добавить плей-офф</button>
          <button class="btn btn-danger" id="playoff-delete">Удалить плей-офф</button>
        </div>
        <div class="admin-tool zone-tool">
          <input id="zone-name" placeholder="Категория зоны">
          <input id="zone-color" type="color" value="#3b82f6">
          <input id="zone-positions" placeholder="Места: 1,2,5">
          <button class="btn" id="zone-create">Добавить зону</button>
        </div>
        ${(activeRules.zones || []).map(z => `<div class="admin-tool zone-row" data-zone-id="${z.id}">
          <input class="zone-edit-name" value="${z.name}" placeholder="Категория">
          <input class="zone-edit-color" type="color" value="${z.color || '#3b82f6'}">
          <input class="zone-edit-positions" value="${zonePositionsText(z)}" placeholder="Места: 1,2,5">
          <button class="btn zone-save">Сохранить</button>
          <button class="btn btn-danger zone-delete" data-zone-id="${z.id}">Удалить</button>
        </div>`).join('')}
      </div>
    </details>` : '';

  return `
    <button class="btn" onclick="goBack('championships')">← Назад</button>
    <div class="champ-header">
      ${img(champ?.logoUrl, 'logo-lg', champ?.name)}
      <div><h1 class="section-title" style="margin:0">${champ?.name || 'Чемпионат'}</h1>
        <span class="muted">${CHAMP_TYPES[champ?.type] || ''}</span></div>
    </div>
    ${adminEdit}
    <div class="toolbar">
      <label>Сезон: <select id="season-select">${seasons.map(s => `
        <option value="${s}" ${s === season ? 'selected' : ''}>${s}</option>`).join('')}</select></label>
      ${stageTabs.length > 1 ? `<div class="tabs" id="stage-tabs">${stageTabs.map(([k, label]) => `
        <button class="tab ${stage === k ? 'active' : ''}" data-stage="${k}">${label}</button>`).join('')}</div>` : ''}
    </div>
    ${body}
    `;
}

function bindChampionship() {
  document.getElementById('season-select')?.addEventListener('change', e => {
    navigate('championship', { id: state.params.id, season: e.target.value, stage: state.params.stage });
  });
  document.querySelectorAll('#stage-tabs .tab').forEach(btn => {
    btn.onclick = () => navigate('championship', { id: state.params.id, season: state.params.season, stage: btn.dataset.stage });
  });
  document.getElementById('ch-edit-save')?.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/championships/${state.params.id}`, {
      method: 'PUT',
      body: JSON.stringify({
        name: document.getElementById('ch-edit-name').value,
        type: document.getElementById('ch-edit-type').value,
      }),
    });
    navigate('championship', state.params);
  }));
  document.getElementById('ch-logo-save')?.addEventListener('click', e => runAction(e, async () => {
    const file = document.getElementById('ch-edit-logo').files[0];
    if (!file) return alert('Выберите файл');
    const fd = new FormData();
    fd.append('file', file);
    await api(`/api/admin/upload/championships/${state.params.id}`, { method: 'POST', body: fd, headers: {} });
    navigate('championship', state.params);
  }));
  document.getElementById('season-create')?.addEventListener('click', e => runAction(e, async () => {
    const season = document.getElementById('season-create-value').value;
    await api(`/api/admin/championships/${state.params.id}/seasons`, { method: 'POST', body: JSON.stringify({ season }) });
    navigate('championship', { id: state.params.id, season, stage: 'table' });
  }));
  document.getElementById('group-create')?.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/championships/${state.params.id}/groups`, {
      method: 'POST',
      body: JSON.stringify({ season: currentSeason(), groupName: document.getElementById('group-create-name').value }),
    });
    navigate('championship', { ...state.params, stage: 'group' });
  }));
  document.getElementById('playoff-create')?.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/championships/${state.params.id}/playoff`, {
      method: 'POST',
      body: JSON.stringify({ season: currentSeason(), startRound: document.getElementById('playoff-start').value }),
    });
    navigate('championship', { ...state.params, stage: 'playoff' });
  }));
  document.getElementById('playoff-delete')?.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/championships/${state.params.id}/playoff?season=${encodeURIComponent(currentSeason())}`, { method: 'DELETE' });
    navigate('championship', { ...state.params, stage: 'table' });
  }));
  document.getElementById('zone-create')?.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/championships/${state.params.id}/zones`, {
      method: 'POST',
      body: JSON.stringify({
        season: currentSeason(),
        name: document.getElementById('zone-name').value,
        color: document.getElementById('zone-color').value,
        positions: document.getElementById('zone-positions').value,
      }),
    });
    navigate('championship', { ...state.params, stage: 'table' });
  }));
  document.querySelectorAll('.zone-save').forEach(btn => btn.addEventListener('click', e => runAction(e, async () => {
    const row = btn.closest('.zone-row');
    await api(`/api/admin/championships/${state.params.id}/zones/${row.dataset.zoneId}`, {
      method: 'PUT',
      body: JSON.stringify({
        name: row.querySelector('.zone-edit-name').value,
        color: row.querySelector('.zone-edit-color').value,
        positions: row.querySelector('.zone-edit-positions').value,
      }),
    });
    navigate('championship', { ...state.params, stage: 'table' });
  })));
  document.querySelectorAll('.zone-delete').forEach(btn => btn.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/championships/${state.params.id}/zones/${btn.dataset.zoneId}`, { method: 'DELETE' });
    navigate('championship', { ...state.params, stage: 'table' });
  })));
  document.querySelectorAll('.group-delete').forEach(btn => btn.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/championships/${state.params.id}/groups/${encodeURIComponent(btn.dataset.group)}?season=${encodeURIComponent(currentSeason())}`, { method: 'DELETE' });
    navigate('championship', state.params);
  })));
  document.querySelectorAll('.group-add-team').forEach(sel => sel.addEventListener('change', e => runAction(e, async () => {
    if (!sel.value) return;
    await api(`/api/admin/championships/${state.params.id}/groups/${encodeURIComponent(sel.dataset.group)}/teams`, {
      method: 'POST',
      body: JSON.stringify({ season: currentSeason(), teamId: Number(sel.value) }),
    });
    navigate('championship', state.params);
  })));
  document.querySelectorAll('.group-remove-team').forEach(btn => btn.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/championships/${state.params.id}/groups/${encodeURIComponent(btn.dataset.group)}/teams?season=${encodeURIComponent(currentSeason())}&teamId=${btn.dataset.teamId}`, { method: 'DELETE' });
    navigate('championship', state.params);
  })));
  document.querySelectorAll('.slot-team').forEach(sel => sel.addEventListener('change', e => runAction(e, async () => {
    const matchID = sel.dataset.matchId;
    const box = sel.closest('.slot-admin');
    const homeValue = box.querySelector('[data-side="home"]').value;
    const awayValue = box.querySelector('[data-side="away"]').value;
    await api(`/api/admin/matches/${matchID}/teams`, {
      method: 'PUT',
      body: JSON.stringify({
        homeTeamId: homeValue ? Number(homeValue) : null,
        awayTeamId: awayValue ? Number(awayValue) : null,
      }),
    });
    navigate('championship', state.params);
  })));
}

async function viewTeam(id) {
  id = Number(id);
  const team = await api(`/teams/${id}`);
  const seasons = await api(`/teams/${id}/seasons`);
  const season = state.params.season || seasons[0] || '2025/2026';
  const squad = await api(`/teams/${id}/squad`);
  const [transfers, teamStats, teamMatches] = await Promise.all([
    api(`/teams/${id}/transfers`),
    api(`/teams/${id}/stats`),
    api(`/teams/${id}/matches`),
  ]);
  const adminData = state.user?.role === 'admin' ? await Promise.all([api(`/teams/${id}/championships`), api('/teams')]) : [[], []];
  const adminChamps = adminData[0];
  const adminTeams = adminData[1].filter(t => t.id !== id && t.teamType === team.teamType);
  let subscribed = false;
  if (state.user) {
    try {
      const subs = await api('/api/subscriptions');
      subscribed = (subs?.teams || []).some(t => t.id === id);
    } catch { /* ignore */ }
  }
  const adminEdit = state.user?.role === 'admin' ? `
    <details class="card inline-admin">
      <summary>Редактировать команду</summary>
      <div class="form-grid compact-form">
        <input id="team-edit-name" value="${team.name}" placeholder="Название">
        <input id="team-edit-short" value="${team.shortName}" placeholder="Короткое название">
        <input id="team-edit-coach" value="${team.coachName || ''}" placeholder="Тренер">
        <select id="team-edit-type">
          <option value="club" ${team.teamType === 'club' ? 'selected' : ''}>Клуб</option>
          <option value="national" ${team.teamType === 'national' ? 'selected' : ''}>Сборная</option>
        </select>
        <div class="upload-row">
          <input id="team-edit-logo" type="file" accept="image/*">
          <button class="btn" id="team-logo-save">Логотип</button>
        </div>
        <button class="btn btn-primary" id="team-edit-save">Сохранить</button>
      </div>
    </details>` : '';
  return `
    <button class="btn" onclick="goBack('championships')">← Назад</button>
    <div class="champ-header">
      ${img(team.logoUrl, 'logo-lg', team.name)}
      <div>
        <h1 class="section-title" style="margin:0">${team.name}</h1>
        <p class="muted" style="margin:0">${team.shortName} · ${team.teamType === 'national' ? 'Сборная' : 'Клуб'}${team.coachName ? ` · тренер: ${team.coachName}` : ''}</p>
      </div>
    </div>
    ${adminEdit}
    ${state.user ? `<button class="btn ${subscribed ? 'btn-danger' : 'btn-primary'}" id="sub-team">${subscribed ? 'Отписаться' : 'Подписаться'}</button>` : ''}
    ${state.user?.role === 'admin' ? `<div class="card" style="margin-top:1rem">
      <h3>Добавить матч команды</h3>
      <div class="form-grid">
        <select id="team-match-champ">${adminChamps.map(c => `<option value="${c.id}">${c.name}</option>`).join('')}</select>
        <input id="team-match-season" value="${season}" placeholder="Сезон">
        <select id="team-match-opponent">${adminTeams.map(t => `<option value="${t.id}">${teamLabel(t)}</option>`).join('')}</select>
        <input id="team-match-round" type="number" min="0" placeholder="Тур: пусто = новый">
        <input id="team-match-date" type="datetime-local">
        <select id="team-match-status"><option value="scheduled">Запланирован</option><option value="finished">Завершен</option></select>
        <div class="match-edit-row"><input id="team-match-home-score" type="number" min="0" value="0"><span>:</span><input id="team-match-away-score" type="number" min="0" value="0"></div>
        <button class="btn btn-primary" id="team-match-create">Добавить матч</button>
      </div>
    </div>` : ''}
    <div class="card" style="margin-top:1rem">
      <h3>Текущий состав</h3>
      <table><thead><tr><th></th><th>#</th><th>Игрок</th><th>Поз.</th><th>Цена</th></tr></thead>
      <tbody>${(squad || []).map(p => `
        <tr class="clickable" onclick="navigate('player',{id:${p.id}})">
          <td>${img(p.photoUrl, 'avatar')}</td>
          <td>${p.shirtNumber || '—'}</td>
          <td>${flagFor(p.nationality)} ${p.fullName}</td><td>${p.position}</td><td>${fmtMoney(p.marketValue)}</td>
        </tr>`).join('') || '<tr><td colspan="5" class="muted">нет данных</td></tr>'}
      </tbody></table>
    </div>
    <div class="card" style="margin-top:1rem">
      <h3>Статистика по турнирам</h3>
      <table><thead><tr><th>Сезон</th><th>Турнир</th><th>И</th><th>В-Н-П</th><th>Голы</th><th>О</th></tr></thead>
      <tbody>${(teamStats || []).map(s => `
        <tr>
          <td>${s.season}</td><td>${s.championshipName}</td>
          <td>${s.played}</td><td>${s.wins}-${s.draws}-${s.losses}</td>
          <td>${s.goalsFor}:${s.goalsAgainst} (${s.goalDiff > 0 ? '+' : ''}${s.goalDiff})</td><td>${s.points}</td>
        </tr>`).join('') || '<tr><td colspan="6" class="muted">нет статистики</td></tr>'}
      </tbody></table>
    </div>
    <div class="card" style="margin-top:1rem">
      <h3>Последние матчи</h3>
      <table><thead><tr><th>Дата</th><th>Турнир</th><th>Соперник</th><th>Счёт</th></tr></thead>
      <tbody>${(teamMatches || []).map(m => `
        <tr class="clickable" onclick="navigate('live',{id:${m.matchId}})">
          <td>${matchLogDate(m.date)}</td>
          <td>${m.championshipName}</td>
          <td>${img(m.opponentLogoUrl)} ${m.opponentName}</td>
          <td>${matchLogScore(m)}</td>
        </tr>`).join('') || '<tr><td colspan="4" class="muted">нет матчей</td></tr>'}
      </tbody></table>
    </div>
    <div class="card" style="margin-top:1rem">
      <h3>Трансферы</h3>
      <table><thead><tr><th>Дата</th><th>Игрок</th><th>Из</th><th>В</th><th>Сумма</th></tr></thead>
      <tbody>${(transfers?.transfers || []).map(t => `
        <tr>
          <td>${t.transferDate?.slice(0,10)}</td>
          <td><span class="clickable" onclick="navigate('player',{id:${t.playerId}})">${t.playerName}</span></td>
          <td>${t.fromTeamName || '—'}</td><td>${t.toTeamName}</td><td>${fmtMoney(t.fee)}</td>
        </tr>`).join('') || '<tr><td colspan="5" class="muted">нет трансферов</td></tr>'}
      </tbody></table>
    </div>`;
}

function bindTeam() {
  const btn = document.getElementById('sub-team');
  if (btn) btn.onclick = e => runAction(e, async () => {
    const sub = btn.textContent === 'Подписаться';
    await api(`/api/subscriptions/teams/${state.params.id}`, { method: sub ? 'POST' : 'DELETE' });
    navigate('team', state.params);
  });
  document.getElementById('team-edit-save')?.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/teams/${state.params.id}`, {
      method: 'PUT',
      body: JSON.stringify({
        name: document.getElementById('team-edit-name').value,
        shortName: document.getElementById('team-edit-short').value,
        teamType: document.getElementById('team-edit-type').value,
        coachName: document.getElementById('team-edit-coach').value,
      }),
    });
    navigate('team', state.params);
  }));
  document.getElementById('team-logo-save')?.addEventListener('click', e => runAction(e, async () => {
    const file = document.getElementById('team-edit-logo').files[0];
    if (!file) return alert('Выберите файл');
    const fd = new FormData();
    fd.append('file', file);
    await api(`/api/admin/upload/teams/${state.params.id}`, { method: 'POST', body: fd, headers: {} });
    navigate('team', state.params);
  }));
  document.getElementById('team-match-create')?.addEventListener('click', e => runAction(e, async () => {
    await api('/api/admin/matches', {
      method: 'POST',
      body: JSON.stringify({
        championshipId: Number(document.getElementById('team-match-champ').value),
        season: document.getElementById('team-match-season').value,
        homeTeamId: Number(state.params.id),
        awayTeamId: Number(document.getElementById('team-match-opponent').value),
        roundNumber: Number(document.getElementById('team-match-round').value || 0),
        date: document.getElementById('team-match-date').value,
        status: document.getElementById('team-match-status').value,
        homeScore: Number(document.getElementById('team-match-home-score').value || 0),
        awayScore: Number(document.getElementById('team-match-away-score').value || 0),
      }),
    });
    navigate('team', state.params);
  }));
}

async function viewPlayer(id) {
  const player = await api(`/players/${id}`);
  const [statsRaw, playerMatches] = await Promise.all([
    api(`/players/${id}/seasons`),
    api(`/players/${id}/matches`),
  ]);
  const stats = statsRaw || [];
  const adminTeams = state.user?.role === 'admin' ? await api('/teams') : [];
  let subscribed = false;
  if (state.user) {
    try {
      const subs = await api('/api/subscriptions');
      subscribed = (subs?.players || []).some(p => p.id === id);
    } catch { /* ignore */ }
  }
  const bySeason = {};
  stats.forEach(s => {
    bySeason[s.season] = bySeason[s.season] || [];
    bySeason[s.season].push(s);
  });
  const adminEdit = state.user?.role === 'admin' ? `
    <details class="card inline-admin" style="margin-top:1rem">
      <summary>Редактировать игрока</summary>
      <div class="form-grid compact-form">
        <input id="player-edit-name" value="${player.fullName}" placeholder="Имя">
        <input id="player-edit-position" value="${player.position}" placeholder="Позиция">
        <input id="player-edit-nationality" value="${player.nationality}" placeholder="Национальность">
        <input id="player-edit-birth" type="date" value="${player.birthDate || ''}">
        <input id="player-edit-value" type="number" min="0" value="${player.marketValue || 0}" placeholder="Стоимость">
        <button class="btn btn-primary" id="player-edit-save">Сохранить</button>
      </div>
      <div class="form-grid compact-form" style="margin-top:1rem">
        <select id="transfer-from"><option value="">Из: без клуба</option>${adminTeams.map(t => `<option value="${t.id}" data-team-type="${t.teamType}">${teamLabel(t)}</option>`).join('')}</select>
        <select id="transfer-to">${adminTeams.map(t => `<option value="${t.id}" data-team-type="${t.teamType}">${teamLabel(t)}</option>`).join('')}</select>
        <input id="transfer-season" placeholder="Сезон" value="${Object.keys(bySeason)[0] || '2025/2026'}">
        <input id="transfer-date" type="date">
        <input id="transfer-fee" type="number" min="0" placeholder="Сумма">
        <button class="btn" id="transfer-create">Трансфер</button>
      </div>
    </details>` : '';
  return `
    <button class="btn" onclick="goBack('home')">← Назад</button>
    <div class="card" style="display:flex;gap:1rem;align-items:center;margin-top:1rem">
      ${img(player.photoUrl, 'logo-lg')}
      <div>
        <h1 class="section-title" style="margin:0">${player.fullName}</h1>
        <p>${player.position} · ${flagFor(player.nationality)} ${player.nationality}${ageFromBirth(player.birthDate) ? ` · ${ageFromBirth(player.birthDate)}` : ''} · ${fmtMoney(player.marketValue)}</p>
        ${state.user ? `<button class="btn ${subscribed ? 'btn-danger' : 'btn-primary'}" id="sub-player">${subscribed ? 'Отписаться' : 'Подписаться'}</button>` : ''}
      </div>
    </div>
    ${adminEdit}
    <h2 style="margin-top:1.5rem">Статистика по сезонам</h2>
    ${Object.entries(bySeason).map(([season, rows]) => `
      <div class="card" style="margin-bottom:1rem">
        <h3>${season}</h3>
        <table><thead><tr><th>Турнир</th><th>Клуб</th><th>М</th><th>Г</th><th>А</th><th>Рейт.</th></tr></thead>
        <tbody>${rows.map(r => `
          <tr>
            <td>${r.championship}</td>
            <td>${img(r.teamLogoUrl)} ${r.teamName}</td>
            <td>${r.matches}</td><td>${r.goals}</td><td>${r.assists}</td><td>${r.averageRating}</td>
          </tr>`).join('')}
        </tbody></table>
      </div>`).join('') || '<p class="muted">Нет статистики</p>'}
    <div class="card" style="margin-top:1rem">
      <h3>Последние матчи</h3>
      <table><thead><tr><th>Дата</th><th>Турнир</th><th>Команда</th><th>Соперник</th><th>Мин</th><th>Г+П</th></tr></thead>
      <tbody>${(playerMatches || []).map(m => `
        <tr class="clickable" onclick="navigate('live',{id:${m.matchId}})">
          <td>${matchLogDate(m.date)}</td>
          <td>${m.championshipName}</td>
          <td>${img(m.teamLogoUrl)} ${m.teamName}</td>
          <td>${img(m.opponentLogoUrl)} ${m.opponentName}</td>
          <td>${m.minutes}</td>
          <td>${m.goals}+${m.assists}</td>
        </tr>`).join('') || '<tr><td colspan="6" class="muted">нет матчей</td></tr>'}
      </tbody></table>
    </div>`;
}

function bindPlayer() {
  const btn = document.getElementById('sub-player');
  if (btn) btn.onclick = e => runAction(e, async () => {
    const sub = btn.textContent === 'Подписаться';
    await api(`/api/subscriptions/players/${state.params.id}`, { method: sub ? 'POST' : 'DELETE' });
    navigate('player', state.params);
  });
  document.getElementById('player-edit-save')?.addEventListener('click', e => runAction(e, async () => {
    await api(`/api/admin/players/${state.params.id}`, {
      method: 'PUT',
      body: JSON.stringify({
        fullName: document.getElementById('player-edit-name').value,
        position: document.getElementById('player-edit-position').value,
        nationality: document.getElementById('player-edit-nationality').value,
        birthDate: document.getElementById('player-edit-birth').value,
        marketValue: Number(document.getElementById('player-edit-value').value || 0),
      }),
    });
    navigate('player', state.params);
  }));
  const syncTransferTypes = () => {
    const from = document.getElementById('transfer-from');
    const to = document.getElementById('transfer-to');
    if (!from || !to) return;
    const type = from.selectedOptions[0]?.dataset.teamType || '';
    Array.from(to.options).forEach(option => {
      option.hidden = Boolean(type && option.dataset.teamType !== type);
    });
    if (to.selectedOptions[0]?.hidden) to.value = Array.from(to.options).find(o => !o.hidden)?.value || '';
  };
  document.getElementById('transfer-from')?.addEventListener('change', syncTransferTypes);
  syncTransferTypes();
  document.getElementById('transfer-create')?.addEventListener('click', e => runAction(e, async () => {
    const fromValue = document.getElementById('transfer-from').value;
    await api(`/api/admin/players/${state.params.id}/transfer`, {
      method: 'POST',
      body: JSON.stringify({
        fromTeamId: fromValue ? Number(fromValue) : null,
        toTeamId: Number(document.getElementById('transfer-to').value),
        season: document.getElementById('transfer-season').value,
        transferDate: document.getElementById('transfer-date').value,
        fee: Number(document.getElementById('transfer-fee').value || 0),
      }),
    });
    navigate('player', state.params);
  }));
}

async function viewSubscriptions() {
  const data = await api('/api/subscriptions');
  const teams = data?.teams || [];
  const players = data?.players || [];
  return `<h1 class="section-title">Мои подписки</h1>
    <div class="grid grid-2">
      <div class="card"><h3>Команды</h3>
        ${teams.map(t => `<div class="champ-card" onclick="navigate('team',{id:${t.id}})">${img(t.logoUrl,'logo-lg')}${t.name}</div>`).join('') || '<p class="muted">пусто</p>'}
      </div>
      <div class="card"><h3>Игроки</h3>
        ${players.map(p => `<div class="champ-card" onclick="navigate('player',{id:${p.id}})">${img(p.photoUrl,'avatar')}${p.fullName}</div>`).join('') || '<p class="muted">пусто</p>'}
      </div>
    </div>`;
}

async function viewAdmin() {
  if (!state.user || state.user.role !== 'admin') return '<p>Доступ запрещён</p>';
  const [teams, players, champs, matches] = await Promise.all([
    api('/teams'), api('/players'), api('/championships'), api('/matches'),
  ]);
  const manageableMatches = matches.slice(-40).reverse();
  return `
    <h1 class="section-title">Панель администратора</h1>
    <div class="grid grid-2">
      <div class="card"><h3>Новая команда</h3>
        <div class="form-grid">
          <input id="a-team-name" placeholder="Название">
          <input id="a-team-short" placeholder="Краткое">
          <select id="a-team-type"><option value="club">Клуб</option><option value="national">Сборная</option></select>
          <button class="btn btn-primary" id="a-team-create">Создать</button>
        </div>
      </div>
      <div class="card"><h3>Новый игрок</h3>
        <div class="form-grid">
          <input id="a-pl-name" placeholder="ФИО">
          <input id="a-pl-pos" placeholder="Позиция">
          <input id="a-pl-nat" placeholder="Национальность">
          <input id="a-pl-val" type="number" placeholder="Цена">
          <button class="btn btn-primary" id="a-pl-create">Создать</button>
        </div>
      </div>
      <div class="card"><h3>Новый чемпионат</h3>
        <div class="form-grid">
          <input id="a-ch-name" placeholder="Название">
          <select id="a-ch-type">
            <option value="national_clubs">Национальный клубный</option>
            <option value="international_clubs">Международный клубный</option>
            <option value="national_teams">Сборные</option>
          </select>
          <button class="btn btn-primary" id="a-ch-create">Создать</button>
        </div>
      </div>
      <div class="card"><h3>Загрузка изображения</h3>
        <div class="form-grid">
          <select id="a-up-cat"><option value="teams">Команда</option><option value="players">Игрок</option><option value="championships">Чемпионат</option></select>
          <input id="a-up-id" type="number" placeholder="ID сущности">
          <input id="a-up-file" type="file" accept="image/*">
          <button class="btn btn-primary" id="a-up-btn">Загрузить</button>
        </div>
      </div>
      <div class="card"><h3>Матч тура</h3>
        <div class="form-grid">
          <select id="a-match-champ">${champs.map(c => `<option value="${c.id}">${c.name}</option>`).join('')}</select>
          <input id="a-match-season" placeholder="Сезон" value="2025/2026">
          <input id="a-match-round" type="number" min="0" placeholder="Тур: пусто = новый">
          <select id="a-match-home">${teams.map(t => `<option value="${t.id}">${t.name}</option>`).join('')}</select>
          <select id="a-match-away">${teams.map(t => `<option value="${t.id}">${t.name}</option>`).join('')}</select>
          <input id="a-match-date" type="datetime-local">
          <button class="btn btn-primary" id="a-match-create">Добавить матч</button>
        </div>
      </div>
    </div>
    <div class="card" style="margin-top:1rem"><h3>Управление матчами</h3>
      <table><thead><tr><th>ID</th><th>Дата</th><th>Статус</th><th>Счёт</th><th></th></tr></thead>
      <tbody>${manageableMatches.map(m => `
        <tr class="admin-match-row">
          <td>${m.id}</td><td>${m.date?.slice(0,10)}</td><td>${m.status}</td>
          <td><strong>${resultText(m)}</strong></td>
          <td>
            <div class="match-edit-row" data-match-id="${m.id}">
              <input class="match-home-score" type="number" min="0" value="${m.homeScore}">
              <span>:</span>
              <input class="match-away-score" type="number" min="0" value="${m.awayScore}">
              <label><input class="match-et" type="checkbox" ${m.wentExtraTime ? 'checked' : ''}> д.в.</label>
              <label><input class="match-pens" type="checkbox" ${m.wentPenalties ? 'checked' : ''}> пен.</label>
              <input class="match-home-pens" type="number" min="0" value="${m.homePenaltyScore || 0}" title="Пенальти хозяев">
              <span>:</span>
              <input class="match-away-pens" type="number" min="0" value="${m.awayPenaltyScore || 0}" title="Пенальти гостей">
              <button class="btn match-save">Счет</button>
              <input class="match-date" type="datetime-local" value="${dateInputValue(m)}">
              <button class="btn match-schedule-save">Время</button>
              <button class="btn" onclick="navigate('live',{id:${m.id}})">Live</button>
            </div>
          </td>
        </tr>`).join('') || '<tr><td colspan="5" class="muted">нет матчей</td></tr>'}
      </tbody></table>
    </div>
    <div class="card" style="margin-top:1rem"><h3>Справочник</h3>
      <p class="muted">Команд: ${teams.length}, игроков: ${players.length}, чемпионатов: ${champs.length}</p>
    </div>`;
}

function bindAdmin() {
  document.getElementById('a-team-create')?.addEventListener('click', e => runAction(e, async () => {
    await api('/api/admin/teams', { method: 'POST', body: JSON.stringify({
      name: document.getElementById('a-team-name').value,
      shortName: document.getElementById('a-team-short').value,
      teamType: document.getElementById('a-team-type').value,
    })});
    alert('Команда создана'); navigate('admin');
  }));
  document.getElementById('a-pl-create')?.addEventListener('click', e => runAction(e, async () => {
    await api('/api/admin/players', { method: 'POST', body: JSON.stringify({
      fullName: document.getElementById('a-pl-name').value,
      position: document.getElementById('a-pl-pos').value,
      nationality: document.getElementById('a-pl-nat').value,
      marketValue: Number(document.getElementById('a-pl-val').value || 0),
    })});
    alert('Игрок создан'); navigate('admin');
  }));
  document.getElementById('a-ch-create')?.addEventListener('click', e => runAction(e, async () => {
    await api('/api/admin/championships', { method: 'POST', body: JSON.stringify({
      name: document.getElementById('a-ch-name').value,
      type: document.getElementById('a-ch-type').value,
    })});
    alert('Чемпионат создан'); navigate('admin');
  }));
  document.getElementById('a-up-btn')?.addEventListener('click', e => runAction(e, async () => {
    const fd = new FormData();
    fd.append('file', document.getElementById('a-up-file').files[0]);
    const cat = document.getElementById('a-up-cat').value;
    const id = document.getElementById('a-up-id').value;
    const data = await api(`/api/admin/upload/${cat}/${id}`, { method: 'POST', body: fd, headers: {} });
    alert('Загружено: ' + data.url);
  }));
  document.getElementById('a-match-create')?.addEventListener('click', e => runAction(e, async () => {
    await api('/api/admin/matches', {
      method: 'POST',
      body: JSON.stringify({
        championshipId: Number(document.getElementById('a-match-champ').value),
        season: document.getElementById('a-match-season').value,
        roundNumber: Number(document.getElementById('a-match-round').value || 0),
        homeTeamId: Number(document.getElementById('a-match-home').value),
        awayTeamId: Number(document.getElementById('a-match-away').value),
        date: document.getElementById('a-match-date').value,
      }),
    });
    alert('Матч добавлен');
    navigate('admin');
  }));
  document.querySelectorAll('.match-save').forEach(btn => {
    btn.addEventListener('click', e => runAction(e, async () => {
      const row = btn.closest('.match-edit-row');
      await api(`/api/admin/matches/${row.dataset.matchId}`, {
        method: 'PUT',
        body: JSON.stringify({
          homeScore: Number(row.querySelector('.match-home-score').value || 0),
          awayScore: Number(row.querySelector('.match-away-score').value || 0),
          wentExtraTime: row.querySelector('.match-et').checked,
          wentPenalties: row.querySelector('.match-pens').checked,
          homePenaltyScore: Number(row.querySelector('.match-home-pens').value || 0),
          awayPenaltyScore: Number(row.querySelector('.match-away-pens').value || 0),
        }),
      });
      navigate('admin');
    }));
  });
  document.querySelectorAll('.match-schedule-save').forEach(btn => {
    btn.addEventListener('click', e => runAction(e, async () => {
      const row = btn.closest('.match-edit-row');
      await api(`/api/admin/matches/${row.dataset.matchId}/schedule`, {
        method: 'PUT',
        body: JSON.stringify({ date: row.querySelector('.match-date').value }),
      });
      navigate('admin');
    }));
  });
}

let liveTimer = null;

function substitutionMarks(events) {
  const marks = {};
  (events || []).filter(e => e.eventType === 'substitution').forEach(e => {
    if (e.playerId) marks[e.playerId] = '↓';
    if (e.relatedPlayerId) marks[e.relatedPlayerId] = '↑';
  });
  (events || []).filter(e => e.eventType === 'goal').forEach(e => {
    if (e.playerId) marks[e.playerId] = `${marks[e.playerId] || ''} ⚽`;
    if (e.relatedPlayerId) marks[e.relatedPlayerId] = `${marks[e.relatedPlayerId] || ''} 👟`;
  });
  return marks;
}

function renderLiveEvents(events) {
  return (events || []).map(e => `
    <div class="event-row">
      <strong>${e.timeLabel}</strong> ${eventBadge(e.eventType)}
      <span>${e.playerName || ''} ${e.relatedPlayerName ? (e.eventType === 'goal' ? ' ассист: ' : ' заменён на ') + e.relatedPlayerName : ''}</span>
    </div>`).join('') || '<p class="muted">пока пусто</p>';
}

function renderLineupList(title, squad, marks, coach = '') {
  const starters = (squad || []).slice(0, 11);
  const bench = (squad || []).slice(11);
  const row = p => `<div class="lineup-player clickable" onclick="navigate('player',{id:${p.id}})">
    ${img(p.photoUrl, 'avatar', p.fullName)}
    <span class="lineup-name">${p.shirtNumber ? `<b>${p.shirtNumber}</b> ` : ''}${p.fullName}</span>
    <span class="muted">${p.nationality || ''} ${marks[p.id] || ''}</span>
  </div>`;
  return `<div class="lineup-team"><h3>${title}</h3>${starters.map(row).join('') || '<p class="muted">состав не задан</p>'}
    <div class="lineup-bench"><div class="muted bench-title">Запасные</div>${bench.map(row).join('') || '<p class="muted">скамейка не задана</p>'}</div>
    ${coach ? `<div class="coach-row"><span class="muted">Тренер</span><strong>${coach}</strong></div>` : ''}</div>`;
}

function renderLineupEditor(teamID, title, squad) {
  const players = squad || [];
  return `<details class="lineup-editor" data-team-id="${teamID}">
    <summary>${title}</summary>
    <div class="lineup-picker">
      ${players.map((p, idx) => {
        const role = idx < 11 ? 'starter' : 'bench';
        return `<label class="lineup-pick-row">
          ${img(p.photoUrl, 'avatar', p.fullName)}
          <span>${p.shirtNumber ? `${p.shirtNumber}. ` : ''}${p.fullName}</span>
          <select class="lineup-role" data-player-id="${p.id}">
            <option value="">Вне заявки</option>
            <option value="starter" ${role === 'starter' ? 'selected' : ''}>Основа</option>
            <option value="bench" ${role === 'bench' ? 'selected' : ''}>Запас</option>
          </select>
        </label>`;
      }).join('') || '<p class="muted">Нет игроков в заявке команды</p>'}
    </div>
    <button class="btn btn-primary lineup-save">Сохранить состав</button>
  </details>`;
}

function playerOptions(players, selectedTeamID) {
  return `<option value="">Игрок</option>${players.map(p => `
    <option value="${p.id}" data-team-id="${p.teamId}" ${selectedTeamID && p.teamId !== selectedTeamID ? 'hidden' : ''}>
      ${p.shirtNumber ? `${p.shirtNumber}. ` : ''}${p.fullName}
    </option>`).join('')}`;
}

async function viewLive(id) {
  const live = await api(`/api/matches/${id}/live`);
  const isAdmin = state.user?.role === 'admin';
  const events = live.events || [];
  const marks = substitutionMarks(events);
  const eventPlayers = [
    ...(live.homeSquad || []).map(p => ({ ...p, teamId: live.homeTeamId })),
    ...(live.awaySquad || []).map(p => ({ ...p, teamId: live.awayTeamId })),
  ];
  const eventTeams = [
    live.homeTeamId ? `<option value="${live.homeTeamId}">${live.homeTeamName || 'N/A'}</option>` : '',
    live.awayTeamId ? `<option value="${live.awayTeamId}">${live.awayTeamName || 'N/A'}</option>` : '',
  ].join('');
  return `
    <button class="btn" onclick="goBack('admin')">← Назад</button>
    <div class="card live-box" style="margin-top:1rem">
      <div class="live-scoreboard">
        <div class="live-club clickable" onclick="navigate('team',{id:${live.homeTeamId}})">
          ${img(live.homeLogoUrl, 'logo-lg', live.homeTeamName)}
          <strong>${live.homeTeamName || 'N/A'}</strong>
        </div>
        <div>
          <div class="scoreline">${live.homeScore} : ${live.awayScore}</div>
          <div class="timer" id="live-timer">${live.displayTime}</div>
        </div>
        <div class="live-club clickable" onclick="navigate('team',{id:${live.awayTeamId}})">
          ${img(live.awayLogoUrl, 'logo-lg', live.awayTeamName)}
          <strong>${live.awayTeamName || 'N/A'}</strong>
        </div>
      </div>
      <div class="muted">${live.status}${live.isOnBreak ? ' · ПЕРЕРЫВ' : ''} · тайм ${live.currentHalf || '—'}</div>
      ${isAdmin && live.status === 'scheduled' ? `<div class="lineup-admin-grid">
        ${renderLineupEditor(live.homeTeamId, `${live.homeTeamName}: заявка`, live.homeSquad || [])}
        ${renderLineupEditor(live.awayTeamId, `${live.awayTeamName}: заявка`, live.awaySquad || [])}
      </div>` : ''}
      ${isAdmin && live.status !== 'finished' ? `<div style="margin-top:1rem;display:flex;gap:0.5rem;flex-wrap:wrap;justify-content:center">
        <button class="btn btn-primary" id="m-start">Старт</button>
        <button class="btn" id="m-break-start">Перерыв</button>
        <button class="btn" id="m-break-end">2-й тайм</button>
        <button class="btn btn-danger" id="m-finish">Финиш</button>
      </div>
      <div class="form-grid" style="margin:1rem auto 0;max-width:520px">
        <select id="ev-team">${eventTeams}</select>
        <select id="ev-type"><option value="goal">Гол</option><option value="yellow_card">Жёлтая</option><option value="red_card">Красная</option><option value="substitution">Замена</option></select>
        <select id="ev-player">${playerOptions(eventPlayers, live.homeTeamId)}</select>
        <label id="ev-related-wrap" class="field-wrap"><span id="ev-related-label">Голевая передача</span><select id="ev-related">${playerOptions(eventPlayers, live.homeTeamId)}</select></label>
        <input id="ev-minute" type="number" min="1" max="130" placeholder="Минута">
        <input id="ev-extra" type="number" min="0" max="30" placeholder="Добавл. мин">
        <input id="ev-second" type="number" min="0" max="59" placeholder="Сек">
        <button class="btn btn-primary" id="ev-add">Добавить событие</button>
      </div>` : ''}
    </div>
    <div class="tabs" style="margin-top:1rem">
      <button class="tab active" data-live-tab="events">Лог</button>
      <button class="tab" data-live-tab="lineups">Составы</button>
    </div>
    <div class="card" style="margin-top:1rem">
      <div id="live-events-panel">
        <h3>События</h3>
        <div id="live-events">${renderLiveEvents(events)}</div>
      </div>
      <div id="live-lineups-panel" class="hidden">
        <div class="lineups-grid">
          ${renderLineupList(live.homeTeamName, live.homeSquad || [], marks, live.homeCoach)}
          ${renderLineupList(live.awayTeamName, live.awaySquad || [], marks, live.awayCoach)}
        </div>
      </div>
    </div>`;
}

function bindLive(id) {
  if (liveTimer) clearInterval(liveTimer);
  liveTimer = setInterval(async () => {
    try {
      const live = await api(`/api/matches/${id}/live`);
      const events = live.events || [];
      const t = document.getElementById('live-timer');
      if (t) t.textContent = live.displayTime;
      const ev = document.getElementById('live-events');
      if (ev) ev.innerHTML = renderLiveEvents(events);
    } catch {}
  }, 1000);
  document.querySelectorAll('[data-live-tab]').forEach(btn => btn.addEventListener('click', () => {
    document.querySelectorAll('[data-live-tab]').forEach(item => item.classList.toggle('active', item === btn));
    document.getElementById('live-events-panel')?.classList.toggle('hidden', btn.dataset.liveTab !== 'events');
    document.getElementById('live-lineups-panel')?.classList.toggle('hidden', btn.dataset.liveTab !== 'lineups');
  }));

  const post = async (path) => { await api(path, { method: 'POST' }); navigate('live', { id }); };
  document.getElementById('m-start')?.addEventListener('click', e => runAction(e, () => post(`/api/admin/matches/${id}/start`)));
  document.getElementById('m-break-start')?.addEventListener('click', e => runAction(e, () => post(`/api/admin/matches/${id}/break/start`)));
  document.getElementById('m-break-end')?.addEventListener('click', e => runAction(e, () => post(`/api/admin/matches/${id}/break/end`)));
  document.getElementById('m-finish')?.addEventListener('click', e => runAction(e, () => post(`/api/admin/matches/${id}/finish`)));
  document.querySelectorAll('.lineup-save').forEach(btn => btn.addEventListener('click', e => runAction(e, async () => {
    const box = btn.closest('.lineup-editor');
    const starters = [];
    const bench = [];
    box.querySelectorAll('.lineup-role').forEach(sel => {
      const id = Number(sel.dataset.playerId);
      if (sel.value === 'starter') starters.push(id);
      if (sel.value === 'bench') bench.push(id);
    });
    if (starters.length > 11) throw new Error('В основе максимум 11 игроков');
    if (bench.length > 9) throw new Error('В запасе максимум 9 игроков');
    await api(`/api/admin/matches/${id}/lineup`, {
      method: 'PUT',
      body: JSON.stringify({ teamId: Number(box.dataset.teamId), starters, bench }),
    });
    navigate('live', { id });
  })));
  const filterEventPlayers = () => {
    const teamID = document.getElementById('ev-team')?.value;
    ['ev-player', 'ev-related'].forEach(selectID => {
      const select = document.getElementById(selectID);
      if (!select) return;
      Array.from(select.options).forEach(option => {
        if (!option.value) return;
        option.hidden = option.dataset.teamId !== teamID;
      });
      if (select.selectedOptions[0]?.hidden) select.value = '';
    });
  };
  const syncEventType = () => {
    const type = document.getElementById('ev-type')?.value;
    const wrap = document.getElementById('ev-related-wrap');
    const label = document.getElementById('ev-related-label');
    if (!wrap || !label) return;
    wrap.classList.toggle('hidden', type !== 'goal' && type !== 'substitution');
    if (type === 'goal') label.textContent = 'Голевая передача';
    if (type === 'substitution') label.textContent = 'Кто вышел на поле';
    if (type !== 'goal' && type !== 'substitution') document.getElementById('ev-related').value = '';
  };
  document.getElementById('ev-team')?.addEventListener('change', filterEventPlayers);
  document.getElementById('ev-type')?.addEventListener('change', syncEventType);
  filterEventPlayers();
  syncEventType();
  document.getElementById('ev-add')?.addEventListener('click', e => runAction(e, async () => {
    const playerId = Number(document.getElementById('ev-player').value) || null;
    const related = Number(document.getElementById('ev-related').value) || null;
    await api(`/api/admin/matches/${id}/events`, {
      method: 'POST',
      body: JSON.stringify({
        eventType: document.getElementById('ev-type').value,
        teamId: Number(document.getElementById('ev-team').value),
        playerId: playerId || undefined,
        relatedPlayerId: related || undefined,
        matchMinute: Number(document.getElementById('ev-minute').value) || undefined,
        extraMinute: document.getElementById('ev-extra').value === '' ? undefined : Number(document.getElementById('ev-extra').value),
        matchSecond: document.getElementById('ev-second').value === '' ? undefined : Number(document.getElementById('ev-second').value),
      }),
    });
    navigate('live', { id });
  }));
}

updateAuthUI();
render();
