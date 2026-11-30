export async function withLogging(request: Request, next: () => Promise<Response>): Promise<Response> {
  const started = performance.now();
  const response = await next();
  const elapsed = (performance.now() - started).toFixed(1);
  console.log(`${request.method} ${new URL(request.url).pathname} ${response.status} ${elapsed}ms`);
  return response;
}
