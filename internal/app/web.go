package app

import _ "embed"

//go:embed chat_page_fallback.html
var embeddedChatPageFallback string

var chatPage = embeddedChatPageFallback

const secureChatPageFallback = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Alaric</title>
<link rel="stylesheet" href="/fallback.css">
</head>
<body>
<main class="fallback-shell">
<h1>Alaric 前端资源未构建</h1>
<p>当前没有找到已构建的前端资源。请在仓库根目录运行 <code>cd frontend && npm run build:embed</code> 后重新启动 Web 服务。</p>
<p>后端服务仍可用，接口调用请使用 <code>Authorization: Bearer</code> 请求头。</p>
</main>
</body>
</html>
`

const secureChatPageFallbackCSS = `html,body{margin:0;min-height:100%;background:#0d1117;color:#c9d1d9;font:14px/1.6 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}.fallback-shell{max-width:680px;margin:12vh auto 0;padding:0 24px}h1{margin:0 0 12px;font-size:24px;line-height:1.25;color:#f0f6fc}p{margin:10px 0;color:#8b949e}code{padding:2px 5px;border:1px solid #30363d;border-radius:4px;background:#161b22;color:#f0f6fc;font-family:Consolas,"Courier New",monospace;font-size:13px}`
