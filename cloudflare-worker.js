// cloudflare-worker.js
// Cloudflare Worker для Steam-tunnel (бесплатный proxy)
// Развернуть: wrangler deploy (нужен аккаунт на cloudflare.com)

export default {
  async fetch(request, env) {
    const url = new URL(request.url);

    // Проксируем запросы к Steam
    if (url.pathname === "/proxy") {
      return proxyRequest(request);
    }

    // Health check
    if (url.pathname === "/health") {
      return new Response("OK", { status: 200 });
    }

    // По умолчанию — страница с инструкцией
    return new Response(
      `<h1>Steam-tunnel Cloudflare Worker</h1>
       <p>Worker запущен. Для настройки:</p>
       <ol>
         <li>Добавьте в config.toml: <code>worker_url = "https://your-worker.your-subdomain.workers.dev"</code></li>
         <li>Запустите: <code>steam-tunnel up</code></li>
       </ol>`,
      { status: 200, headers: { "Content-Type": "text/html" } }
    );
  },
};

async function proxyRequest(request) {
  const url = new URL(request.url);
  const target = url.searchParams.get("url");

  if (!target) {
    return new Response("Missing target URL", { status: 400 });
  }

  // Создаём новый запрос
  const targetUrl = new URL(target);
  const headers = new Headers(request.headers);
  headers.delete("cf-connecting-ip");
  headers.delete("cf-ipcountry");

  try {
    const response = await fetch(targetUrl.toString(), {
      method: request.method,
      headers: headers,
      body: request.body,
    });

    const respHeaders = new Headers(response.headers);
    respHeaders.set("Access-Control-Allow-Origin", "*");

    return new Response(response.body, {
      status: response.status,
      headers: respHeaders,
    });
  } catch (err) {
    return new Response("Proxy error: " + err.message, { status: 502 });
  }
}
