// server.js — версия под "type": "module"

import express from "express";
import path from "path";
import { fileURLToPath } from "url";
import { createProxyMiddleware } from "http-proxy-middleware";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const app = express();

// Статика: здесь лежат index.html, register.html, login.html
const staticDir = path.join(__dirname, "public");
app.use(express.static(staticDir));

// ⚠️ Проксим ТОЛЬКО /api → Go-бэк на :8080
app.use(
  "/api",
  createProxyMiddleware({
    target: "http://localhost:8080",
    changeOrigin: true,
    pathRewrite: {
      "^/api/api": "/api", // /api/register → /register, /api/api/v1/logout → /api/v1/logout
    },
  })
);

const PORT = 3000;
app.listen(PORT, () => {
  console.log(`Front+proxy on http://localhost:${PORT}`);
});
