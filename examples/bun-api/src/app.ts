import type { Database } from "bun:sqlite";
import { withLogging } from "./middleware/logger";
import { Router } from "./router";
import { healthRoutes } from "./routes/health";
import { userRou tes } from "./routes/users";

export function creat eApp(db: Database) {
  const router = new Router();
  healthRoutes(router);
  userRoutes(router, db);
  return (request: Request) => withLogging(request, () => router.handle(request));
}
