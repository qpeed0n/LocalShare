const picker = document.querySelector('#file');
const upload = document.querySelector('#upload');
const retry = document.querySelector('#retry');
const connection = document.querySelector('#connection');
const failure = document.querySelector('#failure');
const transfer = document.querySelector('#transfer');
const progress = document.querySelector('progress');
const issues = document.querySelector('#issues');
const choose = document.querySelector('#choose');
const search = document.querySelector('[type=search]');
const tools = document.querySelector('#tools');
const noMatch = document.querySelector('#noMatch');
const overlay = document.querySelector('#overlay');
const sortButtons = document.querySelectorAll('[data-sort]');
const collator = new Intl.Collator('ru', { numeric: true, sensitivity: 'base' });
let sortKey = 'uploaded_at';
let direction = -1;
let online = false;
let busy = false;
let polling = false;
let revision = 0;
let noticeTimer;
const table = document.querySelector('table');
const body = table.querySelector('tbody');
const empty = document.querySelector('#empty');
const template = document.querySelector('#row');
const auth = document.querySelector('#auth');
const app = document.querySelector('#app');
const authError = document.querySelector('#authError');
const loginForm = document.querySelector('#loginForm');
const registerForm = document.querySelector('#registerForm');
const account = document.querySelector('#account');
const adminPanel = document.querySelector('#adminPanel');
const period = document.querySelector('#period');
const usersButton = document.querySelector('#usersButton');
const usersPanel = document.querySelector('#usersPanel');
const usersBody = document.querySelector('#usersBody');
const userInfo = document.querySelector('#userInfo');
const authorHead = document.querySelector('#authorHead');
let currentUser = null;

const theme = document.querySelector('#theme');
const filters = document.querySelector('nav');
const count = document.querySelector('#count');
let allFiles = [];
let category = 'all';

function labelTheme() {
  const light = document.documentElement.dataset.theme === 'light';
  theme.title = light ? 'Включить тёмную тему' : 'Включить светлую тему';
  theme.setAttribute('aria-label', theme.title);
}

labelTheme();
theme.onclick = () => {
  const root = document.documentElement;
  root.dataset.theme = root.dataset.theme === 'light' ? 'dark' : 'light';
  labelTheme();
  try {
    localStorage.setItem('theme', root.dataset.theme);
  } catch {
    // При запрете хранилища тема действует до перезагрузки.
  }
};

function fileType(name) {
  if (/\.(png|jpe?g|gif|webp|svg|bmp|heic|avif|tiff?)$/i.test(name)) return 'image';
  if (/\.(pdf|docx?|xlsx?|pptx?|odt|ods|odp|txt|rtf|md|csv)$/i.test(name)) return 'doc';
  if (/\.(zip|rar|7z|tar|gz|bz2|xz)$/i.test(name)) return 'archive';
  if (/\.(mp4|webm|mov|avi|mkv|m4v)$/i.test(name)) return 'video';
  return 'other';
}

function compare(a, b) {
  if (sortKey === 'name') return collator.compare(a.name, b.name);
  if (sortKey === 'size') return a.size - b.size;
  return Date.parse(a.uploaded_at) - Date.parse(b.uploaded_at) || a.id - b.id;
}

function renderFiles() {
  const query = search.value.trim().toLowerCase();
  const visible = allFiles.filter(file =>
    (category === 'all' || fileType(file.name) === category) &&
    file.name.toLowerCase().includes(query)
  );
  visible.sort((a, b) => direction * compare(a, b));
  count.textContent = !online ? '' : visible.length === allFiles.length
    ? allFiles.length : visible.length + ' из ' + allFiles.length;
  tools.hidden = !online || !allFiles.length;
  table.hidden = !online || !visible.length;
  empty.hidden = !online || !!allFiles.length || busy;
  noMatch.hidden = tools.hidden || !!visible.length;
  body.replaceChildren(...visible.map(makeRow));
  for (const button of sortButtons) {
    const th = button.parentElement;
    if (button.dataset.sort === sortKey) {
      th.setAttribute('aria-sort', direction === 1 ? 'ascending' : 'descending');
    } else th.removeAttribute('aria-sort');
  }
}

function resetFilters() {
  selectCategory('all');
  search.value = '';
}

document.querySelector('#reset').onclick = () => {
  resetFilters();
  renderFiles();
  search.focus();
};
search.oninput = renderFiles;
for (const button of sortButtons) {
  button.onclick = () => {
    const key = button.dataset.sort;
    direction = sortKey === key ? -direction : key === 'name' ? 1 : -1;
    sortKey = key;
    renderFiles();
  };
}

function selectCategory(type) {
  category = type;
  for (const button of filters.children) {
    button.setAttribute('aria-pressed', button.dataset.type === category);
  }
}

selectCategory('all');
for (const button of filters.children) {
  button.onclick = () => {
    selectCategory(button.dataset.type);
    renderFiles();
  };
}

const dateFormat = new Intl.DateTimeFormat('ru-RU', {
  dateStyle: 'short', timeStyle: 'short'
});
const numberFormat = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 1 });
const userNames = new Map();
function authorName(id) { return userNames.get(id) || ('Пользователь #' + id); }

function formatSize(bytes) {
  const units = ['Б', 'КиБ', 'МиБ', 'ГиБ'];
  let index = 0;
  while (bytes >= 1024 && index < units.length - 1) {
    bytes /= 1024;
    index++;
  }
  return numberFormat.format(bytes) + ' ' + units[index];
}

const icons = {
  image: 'M1 3h18v16H1ZM1 16l5-6 4 4 3-3 6 6M13 7h1v1h-1Z',
  archive: 'M1 3h18v5H1ZM3 8v12h14V8M8 12h4',
  video: 'M1 4h18v14H1ZM8 8l5 3-5 3Z',
  other: 'M3 1h9l5 5v15H3ZM12 1v6h5'
};

function makeRow(file) {
  const row = template.content.firstElementChild.cloneNode(true);
  const icon = icons[fileType(file.name)];
  if (icon) row.querySelector('path').setAttribute('d', icon);
  row.querySelector('.name span').textContent = file.name;
  row.querySelector('.size').textContent = formatSize(file.size);
  const time = row.querySelector('time');
  time.dateTime = file.uploaded_at;
  time.textContent = dateFormat.format(new Date(file.uploaded_at));
  const author = row.querySelector('.author');
  author.hidden = currentUser.role !== 'admin';
  author.textContent = authorName(file.user_id);

  const path = '/api/files/' + file.id;
  const link = row.querySelector('a');
  link.href = path + '/download';
  link.setAttribute('aria-label', 'Скачать ' + file.name);
  const remove = row.querySelector('button');
  remove.setAttribute('aria-label', 'Удалить ' + file.name);
  remove.disabled = busy;
  remove.onclick = async () => {
    if (!confirm('Удалить «' + file.name + '» с сервера для всех?')) return;
    setBusy(true);
    issues.replaceChildren();
    transfer.textContent = 'Удаляем файл…';
    try {
      await request(path, { method: 'DELETE' });
      allFiles = allFiles.filter(item => item.id !== file.id);
      if (!allFiles.length) resetFilters();
      renderFiles();
    } catch (error) {
      issues.textContent = error.message;
    } finally {
      transfer.textContent = '';
      setBusy(false);
      refresh();
    }
  };
  return row;
}

async function request(path, options) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 12000);
  try {
    const response = await fetch(path, { ...options, signal: controller.signal, cache: 'no-store' });
    const contentType = response.headers.get('content-type') || '';
    if (!contentType.toLowerCase().includes('application/json')) {
      if (location.port === '5500') {
        throw new Error('Откройте LocalShare через http://127.0.0.1:8080/. Сейчас открыта страница Live Server на порту 5500.');
      }
      throw new Error('Сервер вернул неожиданный ответ.');
    }
    const data = await response.json();
    if (!response.ok) throw new Error(data.error || 'Ошибка сервера');
    return data;
  } catch (error) {
    if (error instanceof SyntaxError) throw new Error('Сервер вернул неожиданный ответ.');
    if (error instanceof TypeError || controller.signal.aborted) {
      throw new Error('Сервер не отвечает. Проверьте подключение.');
    }
    throw error;
  } finally {
    clearTimeout(timer);
  }
}

function setBusy(value) {
  busy = value;
  revision++;
  upload.disabled = busy || !online;
  for (const button of body.querySelectorAll('button')) button.disabled = busy;
  if (busy) {
    clearTimeout(noticeTimer);
    transfer.classList.remove('done');
    empty.hidden = true;
  } else {
    empty.hidden = !online || !!allFiles.length;
  }
}

async function refresh() {
  if (busy || polling) return;
  if (!currentUser) return;
  polling = true;
  const current = revision;
  try {
    const files = await request('/api/files?period=' + encodeURIComponent(period.value));
    // Запрос мог начаться до загрузки или удаления файла.
    if (current !== revision) return;
    if (!Array.isArray(files)) throw new Error('Сервер не вернул список файлов.');
    if (online && JSON.stringify(files) === JSON.stringify(allFiles)) {
      if (!files.length) empty.hidden = false;
      return;
    }
    online = true;
    allFiles = files;
    if (!files.length) resetFilters();
    connection.textContent = 'Подключено';
    connection.className = 'online';
    failure.textContent = '';
    retry.hidden = true;
    upload.disabled = false;
    renderFiles();
  } catch (error) {
    if (current !== revision) return;
    online = false;
    connection.textContent = 'Нет связи';
    connection.className = 'offline';
    failure.textContent = error.message;
    retry.hidden = false;
    upload.disabled = true;
    overlay.hidden = true;
    renderFiles();
  } finally {
    polling = false;
    if (!busy && current !== revision) refresh();
  }
}

async function loadSession() {
  try {
    currentUser = await request('/api/auth/me');
    auth.hidden = true;
    app.hidden = false;
    account.textContent = currentUser.first_name + ' ' + currentUser.last_name + ' (' + currentUser.login + (currentUser.role === 'admin' ? ', админ' : '') + ')';
    const isAdmin = currentUser.role === 'admin';
    usersButton.hidden = !isAdmin;
    authorHead.hidden = !isAdmin;
    if (isAdmin) await loadUsers();
    refresh();
  } catch { auth.hidden = false; app.hidden = true; }
}

app.hidden = true;
auth.hidden = false;

async function loadUsers() {
  try {
    const users = await request('/api/admin/users');
    userNames.clear();
    for (const user of users) userNames.set(user.id, user.first_name + ' ' + user.last_name);
    usersBody.replaceChildren(...users.map(user => {
      const row = document.createElement('tr');
      for (const value of [user.first_name, user.last_name, user.login, user.role === 'admin' ? 'Администратор' : 'Пользователь']) {
        const cell = document.createElement('td');
        cell.textContent = value;
        row.append(cell);
      }
      row.onclick = () => { userInfo.textContent = 'Выбран: ' + user.first_name + ' ' + user.last_name + ' (' + user.login + ')'; };
      return row;
    }));
  } catch (error) { userInfo.textContent = error.message; }
}

usersButton.onclick = () => { app.hidden = true; usersPanel.hidden = false; loadUsers(); };
document.querySelector('#backFiles').onclick = () => { usersPanel.hidden = true; app.hidden = false; refresh(); };

async function submitAuth(form, path) {
  authError.textContent = '';
  const data = Object.fromEntries(new FormData(form));
  try { await request(path, { method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(data) }); loadSession(); }
  catch (error) { authError.textContent = error.message; }
}

loginForm.onsubmit = event => { event.preventDefault(); submitAuth(loginForm, '/api/auth/login'); };
registerForm.onsubmit = event => { event.preventDefault(); submitAuth(registerForm, '/api/auth/register'); };
document.querySelector('#showRegister').onclick = () => { loginForm.hidden = true; registerForm.hidden = false; };
document.querySelector('#showLogin').onclick = () => { loginForm.hidden = false; registerForm.hidden = true; };
document.querySelector('#logout').onclick = async () => { await request('/api/auth/logout', {method: 'POST'}); location.reload(); };
period.onchange = refresh;

function sendFile(file, label) {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open('POST', '/api/files/upload');
    xhr.responseType = 'json';
    xhr.upload.onprogress = event => {
      if (!event.lengthComputable) return;
      progress.value = Math.floor(100 * event.loaded / event.total);
      transfer.textContent = label + ' · ' + (progress.value === 100 ? 'Сохраняем…' : progress.value + '%');
    };
    xhr.onload = () => {
      if (xhr.status === 201 && xhr.response?.id) resolve();
      else reject(new Error(xhr.response?.error || 'Не удалось сохранить файл'));
    };
    xhr.onerror = () => reject(new Error('Связь прервалась. Проверьте список перед повтором.'));
    xhr.timeout = 15 * 60 * 1000;
    xhr.ontimeout = () => reject(new Error('Время ожидания истекло. Проверьте список.'));
    const form = new FormData();
    form.append('file', file);
    xhr.send(form);
  });
}

async function uploadFiles(files) {
  if (!online || busy || !files.length) return;
  setBusy(true);
  issues.replaceChildren();
  progress.hidden = false;
  let saved = 0;
  try {
    for (const [index, file] of files.entries()) {
      progress.value = 0;
      const label = (index + 1) + ' из ' + files.length + ' · ' + file.name;
      transfer.textContent = label;
      try {
        if (file.size > 500 * 1024 * 1024) throw new Error('Выберите файл размером не более 500 МиБ.');
        await sendFile(file, label);
        saved++;
      } catch (error) {
        const line = document.createElement('div');
        line.textContent = file.name + ' — ' + error.message;
        issues.append(line);
      }
    }
    transfer.textContent = saved === 1 && files.length === 1
      ? 'Файл загружен' : 'Загружено ' + saved + ' из ' + files.length;
    if (saved === files.length) {
      transfer.classList.add('done');
      noticeTimer = setTimeout(() => {
        transfer.classList.remove('done');
        transfer.textContent = '';
      }, 3000);
    }
    if (saved) {
      resetFilters();
      sortKey = 'uploaded_at';
      direction = -1;
    }
  } finally {
    progress.hidden = true;
    setBusy(false);
    refresh();
  }
}

upload.onclick = choose.onclick = () => picker.click();
picker.onchange = () => {
  const files = Array.from(picker.files);
  picker.value = '';
  uploadFiles(files);
};

document.ondragover = event => {
  if (!event.dataTransfer.types.includes('Files')) return;
  event.preventDefault();
  overlay.hidden = !online || busy;
  event.dataTransfer.dropEffect = overlay.hidden ? 'none' : 'copy';
};
document.ondragleave = event => {
  if (!event.relatedTarget) overlay.hidden = true;
};
document.ondrop = event => {
  event.preventDefault();
  overlay.hidden = true;
  uploadFiles(Array.from(event.dataTransfer.files));
};

if (location.protocol === 'file:') {
  connection.textContent = 'Локальный файл';
  failure.textContent = 'Чтобы передавать файлы, откройте LocalShare через сервер.';
  document.querySelector('#local').hidden = false;
} else {
  retry.onclick = refresh;
  loadSession();
  setInterval(() => { if (!document.hidden) refresh(); }, 5000);
  document.onvisibilitychange = () => { if (!document.hidden) refresh(); };
}
