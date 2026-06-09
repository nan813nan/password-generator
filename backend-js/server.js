"use strict";

/**
 * 密码生成器 API 服务 (Node.js 标准库，零依赖)
 * 端口默认 8080，同时托管前端静态文件
 *   访问 http://localhost:8080 即可使用
 */
const http = require("http");
const fs = require("fs");
const path = require("path");
const { generate } = require("./generator");
const { analyze } = require("./strength");

const PORT = process.env.PORT || 8080;
const FRONTEND_DIR = path.join(__dirname, "..", "frontend");

//-------- MIME 类型 --------

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".js":   "application/javascript; charset=utf-8",
  ".css":  "text/css; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".png":  "image/png",
  ".svg":  "image/svg+xml",
  ".ico":  "image/x-icon",
};

function getMIME(filePath) {
  return MIME[path.extname(filePath).toLowerCase()] || "application/octet-stream";
}

//-------- 工具函数 --------

function json(res, status, data) {
  res.writeHead(status, {
    "Content-Type": "application/json; charset=utf-8",
    "Access-Control-Allow-Origin": "*",
    "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
    "Access-Control-Allow-Headers": "Content-Type",
  });
  res.end(JSON.stringify(data));
}

function error(res, status, message) {
  json(res, status, { error: http.STATUS_CODES[status] || "Error", message });
}

function parseBody(req) {
  return new Promise((resolve) => {
    let body = "";
    req.on("data", (chunk) => (body += chunk));
    req.on("end", () => {
      try { resolve(JSON.parse(body)); } catch { resolve(null); }
    });
  });
}

//-------- 静态文件服务 --------

function serveStatic(req, res, filePath) {
  // Windows 兼容：去掉前导 /，否则 path.resolve 会把它当绝对路径
  const cleanPath = filePath.replace(/^\/+/, "");
  const resolved = path.resolve(FRONTEND_DIR, cleanPath);

  // 安全检查：确保不越出 frontend 目录
  if (!resolved.startsWith(path.resolve(FRONTEND_DIR))) {
    return error(res, 403, "禁止访问");
  }

  // 如果是目录，默认读 index.html
  const finalPath = fs.statSync(resolved, { throwIfNoEntry: false })?.isDirectory()
    ? path.join(resolved, "index.html")
    : resolved;

  const data = fs.readFileSync(finalPath, { throwIfNoEntry: false });
  if (!data) return error(res, 404, "文件不存在");

  res.writeHead(200, { "Content-Type": getMIME(finalPath) });
  res.end(data);
}

//-------- API 路由 --------

const apiRoutes = {
  "/api/health": async (req, res) => {
    json(res, 200, { status: "ok" });
  },

  "/api/generate": async (req, res) => {
    if (req.method !== "POST") return error(res, 405, "仅支持 POST 请求");
    const body = await parseBody(req);
    if (!body) return error(res, 400, "请求格式错误");

    const opts = {
      length: Math.max(8, Math.min(32, body.length || 16)),
      includeUpper: body.includeUpper ?? true,
      includeLower: body.includeLower ?? true,
      includeDigits: body.includeDigits ?? true,
      includeSymbols: body.includeSymbols ?? true,
      excludeAmbiguous: body.excludeAmbiguous ?? false,
    };

    if (!opts.includeUpper && !opts.includeLower && !opts.includeDigits && !opts.includeSymbols) {
      opts.includeLower = true;
      opts.includeUpper = true;
      opts.includeDigits = true;
    }

    json(res, 200, generate(opts));
  },

  "/api/check-strength": async (req, res) => {
    if (req.method !== "POST") return error(res, 405, "仅支持 POST 请求");
    const body = await parseBody(req);
    if (!body) return error(res, 400, "请求格式错误");

    json(res, 200, analyze(body.password || ""));
  },
};

//-------- 主路由 --------

const server = http.createServer(async (req, res) => {
  // OPTIONS 预检
  if (req.method === "OPTIONS") {
    res.writeHead(204, {
      "Access-Control-Allow-Origin": "*",
      "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
      "Access-Control-Allow-Headers": "Content-Type",
    });
    return res.end();
  }

  const url = new URL(req.url, `http://localhost:${PORT}`);

  // 先匹配 API 路由
  if (apiRoutes[url.pathname]) {
    console.log(`[${req.method}] ${req.url}`);
    return await apiRoutes[url.pathname](req, res);
  }

  // 否则作为静态文件处理（GET/HEAD 请求）
  if (req.method === "GET" || req.method === "HEAD") {
    const file = url.pathname === "/" ? "/index.html" : url.pathname;
    try {
      return serveStatic(req, res, file);
    } catch {
      return error(res, 404, "未找到该页面");
    }
  }

  error(res, 404, "未找到该接口");
});

server.listen(PORT, () => {
  console.log("========================================");
  console.log("  密码生成器 API 服务 (Node.js)");
  console.log(`  访问地址: http://localhost:${PORT}`);
  console.log("  API 端点:");
  console.log("    POST /api/generate       - 生成密码");
  console.log("    POST /api/check-strength - 检测密码强度");
  console.log("    GET  /api/health         - 健康检查");
  console.log("========================================");
});
