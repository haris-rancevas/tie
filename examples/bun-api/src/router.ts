export type Handler = (request: Request, params: Record<string, string>) => Response | Promise<Response>;

type Route = { method: string; pattern: URLPattern; handler: Handler };

export class Router {
  private routes: Route[] = [];

  get(path: string, handler: Handler) {
    return this.add("GET", path, handler);
  }

  post(path: string, handler: Handler) {
    return this.add("POST", path, handler);
  }

  delete(path: string, handler: Handler) {
    return this.add("DELETE", path, handler);
  }

  async handle(request: Request): Promise<Response> {
    for (const route of this.routes) {
      const match = route.pattern.exec(request.url);
      if (match && route.method === request.method) {
        return route.handler(request, match.pathname.groups as Record<string, string>);
      }
    }
    return Response.json({ error: "Not found" }, { status: 404 });
  }

  private add(method: string, path: string, handler: Handler) {
    this.routes.push({ method, pattern: new URLPattern({ pathname: path }), handler });
    return this;
  }
}
