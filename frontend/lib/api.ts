const API = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080/api/v1';

async function refreshAccessToken() {
  const refreshToken = typeof window !== 'undefined' ? localStorage.getItem('refresh_token') : null;
  if (!refreshToken) return null;
  const res = await fetch(`${API}/auth/refresh`, {
    method: 'POST',
    headers: {'Content-Type':'application/json'},
    body: JSON.stringify({refresh_token: refreshToken}),
  });
  if (!res.ok) return null;
  const body = await res.json();
  localStorage.setItem('token', body.data.access_token);
  localStorage.setItem('refresh_token', body.data.refresh_token);
  return body.data.access_token as string;
}

export async function api(path:string, options:RequestInit={}, retry=true){
  const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null;
  const headers = new Headers(options.headers);
  if (options.body) headers.set('Content-Type','application/json');
  if(token) headers.set('Authorization',`Bearer ${token}`);
  let res = await fetch(`${API}${path}`,{...options,headers,cache:'no-store'});
  if (res.status === 401 && retry && typeof window !== 'undefined' && path !== '/auth/login' && path !== '/auth/refresh') {
    const nextToken = await refreshAccessToken();
    if (nextToken) {
      headers.set('Authorization', `Bearer ${nextToken}`);
      res = await fetch(`${API}${path}`,{...options,headers,cache:'no-store'});
    }
  }
  const body = await res.json().catch(()=>({}));
  if(!res.ok) throw new Error(body.message ?? 'Request gagal');
  return body.data;
}

export async function logout(){
  const refreshToken = typeof window !== 'undefined' ? localStorage.getItem('refresh_token') : null;
  try { if (refreshToken) await api('/auth/logout',{method:'POST',body:JSON.stringify({refresh_token:refreshToken})},false); } catch {}
  localStorage.removeItem('token'); localStorage.removeItem('refresh_token'); location.href='/login';
}
