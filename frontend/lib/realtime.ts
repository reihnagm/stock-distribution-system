export type RealtimeEvent = { type: string; data: unknown; user_id?: number; role?: string; store_id?: number };

export function connectRealtime(onEvent: (event: RealtimeEvent) => void) {
  const api = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080/api/v1';
  const base = api.replace(/\/api\/v1\/?$/, '');
  const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null;
  if (!token) throw new Error('missing access token');
  const wsURL = base.replace(/^http:/, 'ws:').replace(/^https:/, 'wss:') + '/ws?token=' + encodeURIComponent(token);
  const socket = new WebSocket(wsURL);
  socket.onmessage = (message) => {
    try { onEvent(JSON.parse(message.data)); } catch { /* ignore malformed messages */ }
  };
  return socket;
}
