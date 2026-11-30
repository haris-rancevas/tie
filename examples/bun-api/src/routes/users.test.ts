import { describe, expect, test } from "bun:test";
import { createApp } from "../app";
import { openDatabase } from "../db";

const app = createApp(openDatabase(":memory:"));

function call(method: string, path: string, body?: unknown) {
  return app(new Request(`http://localhost${path}`, { method, body: body && JSON.stringify(body) }));
}

describe("users", () => {
  test("creates and lists users", async () => {
    const created = await call("POST", "/users", { name: "Ada", email: "ada@example.com" });
    expect(created.status).toBe(201);
    const users = await (await call("GET", "/users")).json();
    expect(users).toHaveLength(1);
    expect(users[0].name).toBe("Ada");
  });

  test("rejects users without an email", async () => {
    const response = await call("POST", "/users", { name: "Nobody" });
    expect(response.status).toBe(400);
  });

  test("returns 404 for unknown users", async () => {
    expect((await call("GET", "/users/999")).status).toBe(404);
  });
});
