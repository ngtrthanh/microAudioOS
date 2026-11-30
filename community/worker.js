// Research archive + static community engineering tab. Old public routes and all API operations are retired.
const headers = {"Cache-Control":"no-store","Content-Type":"text/plain; charset=utf-8","X-Content-Type-Options":"nosniff"};
export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (request.method !== "GET" && request.method !== "HEAD")
      return new Response("Public submissions are closed.", {status:410,headers});
    if (url.pathname === "/api" || url.pathname.startsWith("/api/"))
      return new Response("Community API retired.", {status:410,headers});
    if (url.pathname === "/flash" || url.pathname.startsWith("/flash/") ||
        url.pathname === "/lab" || url.pathname.startsWith("/lab/"))
      return new Response(null,{status:302,headers:{"Location":"/","Cache-Control":"no-store"}});
    if (!["/","/index.html","/archive.css","/community","/community/","/community/index.html","/community/lego.js"].includes(url.pathname))
      return new Response("Archived content is no longer published.",{status:410,headers});
    return env.ASSETS.fetch(request);
  }
};
