import Cookies from 'js-cookie';

const COOKIE_TOKEN_KEY = 'nano-kvm-token';
const AUTH_MARKER_KEY = 'nano-kvm-auth';

// Rigel (02/12) : un marqueur par protocole. Mesuré dans Brave : après des
// connexions en https, le marqueur posé avec l'attribut Secure n'est ni
// lisible ni remplaçable depuis une page http, et la connexion en http
// revenait sans fin sur la page de connexion. Le serveur fait de même pour
// son cookie (service/authcookie).
function markerKey() {
  return window.location.protocol === 'https:' ? AUTH_MARKER_KEY : `${AUTH_MARKER_KEY}-http`;
}

export function existToken() {
  const token = Cookies.get(markerKey()) || Cookies.get(COOKIE_TOKEN_KEY);
  return !!token;
}

export function getToken() {
  const token = Cookies.get(COOKIE_TOKEN_KEY);
  if (!token) return null;

  return token;
}

export function setToken(token: string) {
  void token;
  Cookies.set(markerKey(), '1', {
    expires: 30,
    sameSite: 'strict',
    secure: window.location.protocol === 'https:'
  });
}

export function removeToken() {
  Cookies.remove(AUTH_MARKER_KEY);
  Cookies.remove(`${AUTH_MARKER_KEY}-http`);
  Cookies.remove(COOKIE_TOKEN_KEY);
}
