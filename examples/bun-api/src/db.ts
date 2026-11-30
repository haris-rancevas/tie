import { Database } from "bun:sqlite";

export type User = {
  id: number;
  name: string;
  email: string;
  createdAt: string;
};

export function openDatabase(path: string): Database {
  const db = new Database(path, { create: true });
  db.run(`
    CREATE TABLE IF NOT EXISTS users (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      name TEXT NOT NULL,
      email TEXT NOT NULL UNIQUE,
      createdAt TEXT NOT NULL DEFAULT (datetime('now'))
    )
  `);
  return db;
}
