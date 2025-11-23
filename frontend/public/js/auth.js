// Базовый URL для API: мы ходим на /api, а server.js проксит на :8080
const API_BASE_URL = "/api";

const USER_STORAGE_KEY = 'mealplannerUser';

// ===================== Работа с сессией =====================

function getCurrentUser() {
  const raw = localStorage.getItem(USER_STORAGE_KEY);
  if (!raw) return null;
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

/**
 * Сохраняем юзера и токены в localStorage.
 * Поддерживает разные форматы:
 * - { id, nickname, token }
 * - { user: { id, nickname }, token }
 * - { nickname, access_token, refresh_token }
 */
function saveUserSession(payload) {
  if (!payload) return;

  let stored = null;

  // Формат: { user: {...}, token / access_token / jwt / refresh_token }
  if (payload.user || payload.token || payload.access_token || payload.jwt) {
    stored = {
      // если id с бэка нет – используем nickname как стабильный уникальный ключ
      id:
        payload.user?.id ??
        payload.id ??
        payload.user?.nickname ??
        payload.nickname ??
        null,
      nickname: payload.user?.nickname ?? payload.nickname ?? null,
      token: payload.token ?? payload.access_token ?? payload.jwt ?? null,
      refreshToken: payload.refreshToken ?? payload.refresh_token ?? null,
    };
  } else {
    // На всякий случай — сохраняем как есть
    stored = payload;
  }

  localStorage.setItem(USER_STORAGE_KEY, JSON.stringify(stored));
}



function clearUserSession() {
  localStorage.removeItem(USER_STORAGE_KEY);
}

/**
 * Хедеры авторизации для запросов к защищённым эндпоинтам
 * пример: fetch('/api/v1/recipes', { headers: { ...getAuthHeaders() } })
 */
function getAuthHeaders() {
  const user = getCurrentUser();
  if (!user || !user.token) return {};
  return {
    Authorization: `Bearer ${user.token}`,
  };
}

function handleSessionExpired() {
  // Полностью очищаем локальную сессию
  clearUserSession();

  // Ставим флаг, чтобы на login.html показать нотификацию
  localStorage.setItem('sessionExpired', '1');

  // Переходим на страницу логина
  window.location.href = 'login.html';
}

/**
 * Плавающая нотификация "Время сессии истекло"
 * Вызывается на login.html при наличии флага sessionExpired
 */
function showSessionExpiredNotification() {
  // На всякий случай удалим предыдущую
  const old = document.getElementById('session-expired-toast');
  if (old) old.remove();

  const toast = document.createElement('div');
  toast.id = 'session-expired-toast';
  toast.className =
    'fixed top-4 right-4 z-50 max-w-xs px-4 py-3 rounded-lg shadow-lg ' +
    'bg-slate-900/90 text-white text-sm leading-snug';

  toast.textContent = 'Время сессии истекло. Войдите снова.';

  document.body.appendChild(toast);

  // Плавное скрытие через несколько секунд
  setTimeout(() => {
    toast.classList.add('opacity-0', 'transition-opacity', 'duration-300');
    setTimeout(() => {
      toast.remove();
    }, 300);
  }, 4000);
}


// ===================== UI: Личный кабинет / "Начать" =====================

function initAccountUI() {
  const user = getCurrentUser();

  const accountWrapper = document.getElementById('account-wrapper');
  const accountButton = document.getElementById('account-button');
  const accountDropdown = document.getElementById('account-dropdown');

  // Линки выхода: и по data-role, и по id
  const logoutLinks = [
    ...document.querySelectorAll('[data-role="logout-link"]'),
    ...document.querySelectorAll('#logout-link'),
  ];

  const nicknameEl = document.getElementById('account-nickname');
  const startButtons = document.querySelectorAll('[data-role="start-button"]');

  if (user && user.token) {
    // Есть юзер: показываем ЛК, скрываем "Начать"
    if (accountWrapper) accountWrapper.classList.remove('hidden');
    startButtons.forEach((btn) => btn.classList.add('hidden'));

    if (nicknameEl && user.nickname) {
      nicknameEl.textContent = user.nickname;
    }

    if (accountButton && accountDropdown && accountWrapper) {
      accountButton.addEventListener('click', () => {
        accountDropdown.classList.toggle('hidden');
      });

      document.addEventListener('click', (e) => {
        if (!accountWrapper.contains(e.target)) {
          accountDropdown.classList.add('hidden');
        }
      });
    }

    // Реальный logout
    logoutLinks.forEach((link) => {
      link.addEventListener('click', (e) => {
        e.preventDefault();
        clearUserSession();
        window.location.href = 'index.html';
      });
    });
  } else {
    // Нет юзера: скрываем ЛК, показываем "Начать"
    if (accountWrapper) accountWrapper.classList.add('hidden');
    startButtons.forEach((btn) => btn.classList.remove('hidden'));
  }
}

// ===================== Регистрация =====================
// ===================== Регистрация =====================

async function handleRegisterSubmit(e) {
  e.preventDefault();

  const nickname = document.getElementById('nickname')?.value.trim();
  const password = document.getElementById('password')?.value;
  const messageEl = document.getElementById('register-message');

  if (!nickname || !password) {
    if (messageEl) {
      messageEl.textContent = 'Заполните никнейм и пароль.';
      messageEl.classList.remove('text-emerald-600');
      messageEl.classList.add('text-red-500');
    }
    return;
  }

  try {
    // 1) Регистрация
    const res = await fetch(`${API_BASE_URL}/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ nickname, password }),
    });

    const data = await res.json().catch(() => ({}));

    if (!res.ok) {
      if (messageEl) {
        messageEl.textContent = data.error || 'Ошибка регистрации';
        messageEl.classList.remove('text-emerald-600');
        messageEl.classList.add('text-red-500');
      }
      return;
    }

    // 2) Пытаемся сразу залогинить
    if (messageEl) {
      messageEl.textContent = 'Аккаунт создан, входим...';
      messageEl.classList.remove('text-red-500');
      messageEl.classList.add('text-emerald-600');
    }

    try {
      const loginRes = await fetch(`${API_BASE_URL}/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ nickname, password }),
      });

      const loginData = await loginRes.json().catch(() => ({}));

      if (loginRes.ok) {
        // сохраняем сессию и идём на главную
        saveUserSession({
          nickname,
          access_token: loginData.access_token,
          refresh_token: loginData.refresh_token,
        });

        if (messageEl) {
          messageEl.textContent = 'Вы успешно зарегистрированы и вошли. Перенаправляем...';
        }

        setTimeout(() => {
          window.location.href = 'index.html';
        }, 600);
      } else {
        // авто-логин не вышел — отправляем на страницу логина
        if (messageEl) {
          messageEl.textContent =
            'Аккаунт создан. Теперь войдите под своим никнеймом и паролем.';
        }
        setTimeout(() => {
          window.location.href = 'login.html';
        }, 800);
      }
    } catch (loginErr) {
      console.error('Auto-login failed:', loginErr);
      if (messageEl) {
        messageEl.textContent =
          'Аккаунт создан. Теперь войдите под своим никнеймом и паролем.';
      }
      setTimeout(() => {
        window.location.href = 'login.html';
      }, 800);
    }
  } catch (err) {
    console.error(err);
    if (messageEl) {
      messageEl.textContent = 'Сервер недоступен.';
      messageEl.classList.remove('text-emerald-600');
      messageEl.classList.add('text-red-500');
    }
  }
}


// ===================== Логин =====================

async function handleLoginSubmit(e) {
  e.preventDefault();

  const nickname = document.getElementById('login-nickname')?.value.trim();
  const password = document.getElementById('login-password')?.value;
  const messageEl = document.getElementById('login-message');

  if (!nickname || !password) {
    if (messageEl) {
      messageEl.textContent = 'Введите никнейм и пароль.';
      messageEl.classList.remove('text-emerald-600');
      messageEl.classList.add('text-red-500');
    }
    return;
  }

  try {
    const res = await fetch(`${API_BASE_URL}/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ nickname, password }),
    });

    const data = await res.json().catch(() => ({}));

    if (!res.ok) {
      if (messageEl) {
        messageEl.textContent = data.error || 'Неверный логин или пароль.';
        messageEl.classList.remove('text-emerald-600');
        messageEl.classList.add('text-red-500');
      }
      return;
    }

    // Бэкенд возвращает { message, access_token, refresh_token }
    // Сохраняем никнейм + access_token (+ refresh_token на будущее)
    saveUserSession({
      nickname,
      access_token: data.access_token,
      refresh_token: data.refresh_token,
    });

    if (messageEl) {
      messageEl.textContent = 'Вы вошли в аккаунт. Перенаправляем...';
      messageEl.classList.remove('text-red-500');
      messageEl.classList.add('text-emerald-600');
    }

    setTimeout(() => {
      window.location.href = 'index.html';
    }, 600);
  } catch (err) {
    console.error(err);
    if (messageEl) {
      messageEl.textContent = 'Сервер недоступен.';
      messageEl.classList.remove('text-emerald-600');
      messageEl.classList.add('text-red-500');
    }
  }
}

// ===================== Инициализация =====================
document.addEventListener('DOMContentLoaded', () => {
  const user = getCurrentUser();
  const path = window.location.pathname;

  // Если мы прилетели сюда после истечения сессии — показываем ховер
  const expiredFlag = localStorage.getItem('sessionExpired');
  if (expiredFlag === '1') {
    localStorage.removeItem('sessionExpired');
    showSessionExpiredNotification();
  }

  // Если уже залогинен и мы на login.html или register.html — сразу на главную
  if (
    user &&
    user.token &&
    (path.endsWith('login.html') || path.endsWith('register.html'))
  ) {
    window.location.href = 'index.html';
    return;
  }

  const registerForm = document.getElementById('register-form');
  if (registerForm) {
    registerForm.addEventListener('submit', handleRegisterSubmit);
  }

  const loginForm = document.getElementById('login-form');
  if (loginForm) {
    loginForm.addEventListener('submit', handleLoginSubmit);
  }

  initAccountUI();
});

// Экспортим функции в window, чтобы использовать на других страницах
window.getCurrentUser = getCurrentUser;
window.getAuthHeaders = getAuthHeaders;
window.clearUserSession = clearUserSession;
window.handleSessionExpired = handleSessionExpired;