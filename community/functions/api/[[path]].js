// Legacy Pages route retired together with the community publication.
export async function onRequest() {
 return new Response("Community API retired.",{status:410,headers:{"Cache-Control":"no-store","Content-Type":"text/plain; charset=utf-8"}});
}
