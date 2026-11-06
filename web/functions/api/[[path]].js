export async function onRequest(context) {
  const origin = context.env.API_ORIGIN;
  const proxySecret = context.env.PROXY_SECRET;
  if (!origin || !proxySecret) {
    return Response.json(
      { error: "A integração com a API ainda não foi configurada.", code: 503 },
      { status: 503 },
    );
  }

  const incoming = new URL(context.request.url);
  const target = new URL(incoming.pathname + incoming.search, origin);
  const upstream = new Request(target, context.request);
  upstream.headers.set("X-Feedbacko-Proxy", proxySecret);
  return fetch(upstream);
}
