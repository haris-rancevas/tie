import { createApp } from "./app";
import { config } from "./config";
import { openDatabase } from "./db";

const server = Bun.serve({
  port: config.port,
  fetch: createApp(openDatabase(config.databasePath)),
});

console.log(`Listening on ${server.url}`);
