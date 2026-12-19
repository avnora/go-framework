package controllers

import "github.com/avnora/go-framework/core"

func HealthCheck(c *core.Context) {
	c.JSON(200, map[string]string{"status": "ok", "framework": "AvnoraGo"})
}

func HomeIndex(c *core.Context) {
	c.HTML(200, `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>AvnoraGo — Engineering What's Next.</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body { background: #0B0D0E; color: #F3F5F6; font-family: Inter, system-ui, sans-serif; min-height: 100vh; display: flex; align-items: center; justify-content: center; padding: 2rem; }
    .card { max-width: 680px; width: 100%; background: #131619; border: 1px solid #23282E; border-radius: 16px; padding: 2.5rem; box-shadow: 0 24px 64px rgba(0,0,0,.45); }
    .badge { display: inline-block; font-size: .75rem; font-weight: 700; letter-spacing: .08em; color: #22D3EE; background: rgba(6,182,212,.12); border: 1px solid rgba(6,182,212,.3); padding: .35rem .75rem; border-radius: 999px; margin-bottom: 1.25rem; }
    h1 { font-size: 2.25rem; font-weight: 800; letter-spacing: -.03em; margin-bottom: .6rem; }
    h1 span { color: #06B6D4; }
    p { color: #9CA3AF; line-height: 1.6; margin-bottom: 1.75rem; }
    .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: .85rem; margin-bottom: 1.75rem; }
    .tile { background: #0B0D0E; border: 1px solid #1F242A; border-radius: 10px; padding: 1rem; }
    .tile strong { display: block; font-size: .85rem; color: #F3F5F6; margin-bottom: .25rem; }
    .tile span { font-size: .8rem; color: #9CA3AF; }
    .actions { display: flex; gap: .75rem; flex-wrap: wrap; }
    a { text-decoration: none; font-size: .875rem; font-weight: 600; padding: .65rem 1.1rem; border-radius: 8px; }
    .primary { background: #06B6D4; color: #0B0D0E; }
    .ghost { background: #1B2026; color: #E5E7EB; border: 1px solid #2A3139; }
    code { color: #67E8F9; font-family: ui-monospace, monospace; }
  </style>
</head>
<body>
  <div class="card">
    <div class="badge">AVNORA · GO FRAMEWORK</div>
    <h1>Avnora<span>Go</span> is running.</h1>
    <p>Engineering What's Next. Zero-dependency Go web framework with Middleware Pipeline, AES-256-GCM, JWT HS256, TOTP 2FA, CircuitBreaker, and 150+ built-in capabilities.</p>
    <div class="grid">
      <div class="tile"><strong>CLI</strong><span><code>.\avnora help</code></span></div>
      <div class="tile"><strong>Migrations</strong><span><code>.\avnora migrate</code></span></div>
      <div class="tile"><strong>Tests</strong><span><code>.\avnora test</code></span></div>
    </div>
    <div class="actions">
      <a class="primary" href="/health">Health Check (/health)</a>
      <a class="ghost" href="javascript:location.reload()">Refresh</a>
    </div>
  </div>
</body>
</html>`)
}
