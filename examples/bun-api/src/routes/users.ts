import type { Database } from "bun:sqlite";
import type { User } from "../db";
import type { Router } from "../router";

type NewUser = Pick<User, "name" | "email">;

function isNewUser(body: unknown): body is NewUser {
  const candidate = body as NewUser;
  return typeof candidate?.name === "string" && typeof candidate?.email === "string";
}

export function userRoutes(router: Router, db: Database) {
  router.get("/users", () => {
    const users = db.query<User, []>("SELECT * FROM users ORDER BY id").all();
    return Response.json(users);
  });

  router.get("/users/:id", (_, { id }) => {
    const user = db.query<User, [number]>("SELECT * FROM users WHERE id = ?").get(Number(id));
    return user ? Response.json(user) : Response.json({ error: "User not found" }, { status: 404 });
  });

  router.post("/users", async (request) => {
    const body = await request.json().catch(() => null);
    if (!isNewUser(body)) {
      return Response.json({ error: "name and email are required" }, { status: 400 });
    }
    const user = db
      .query<User, [string, string]>("INSERT INTO users (name, email) VALUES (?, ?) RETURNING *")
      .get(body.name, body.email);
    return Response.json(user, { status: 201 });
  });

  router.delete("/users/:id", (_, { id }) => {
    const { changes } = db.run("DELETE FROM users WHERE id = ?", [Number(id)]);
    return new Response(null, { status: changes ? 204 : 404 });
  });
}
