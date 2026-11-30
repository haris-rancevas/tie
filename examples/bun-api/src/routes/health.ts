import type { Router } from "../router";

export function healthRoutes(router: Router) {
  router.get("/health", () => Response.json({ status: "ok", uptime: process.uptime() }));
}
