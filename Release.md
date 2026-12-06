# Release v0.11.0

## ✨ 新特性
- 设置页「系统更新」新增「重启服务」按钮：二次点击确认后调用 `POST /api/restart`，重启期间会中断播放、下载与同步，服务恢复后自动刷新页面（上游 [cbf5964](https://github.com/xxl6097/TVBoxWeb/commit/cbf5964)）
- 服务端新增 `tvbox.WithRestarter` 扩展点与 `/api/restart` 接口：未注入重启器时接口返回「未启用」、界面不显示按钮；`/api/status` 返回 `canRestart` 供前端判断（上游 [cbf5964](https://github.com/xxl6097/TVBoxWeb/commit/cbf5964)）
- TVWeb 通过 `internal.Restarter` 将 `igs.Service.Restart()` 注入重启扩展点，实际重启由 go-service 执行（[6bc3343](https://github.com/xxl6097/TVWeb/commit/6bc3343)）

## 📦 依赖变更
- 升级 xxl6097/TVBoxWeb：v1.23.0 → v1.24.0（[6bc3343](https://github.com/xxl6097/TVWeb/commit/6bc3343)）
- 上游新增重启扩展点，导出 API 向后兼容，无破坏性变更

## 🔗 完整变更
https://github.com/xxl6097/TVWeb/compare/v0.10.0...v0.11.0

---
### 🚀 github加速

```
[
  "https://ghfast.top/",
  "https://gh-proxy.com/",
  "https://ghproxy.1888866.xyz/",
  "https://github.moeyy.xyz/",
  "https://bgithub.xyz/",
  "https://kkgithub.com/",
  "https://gitclone.com/",
  "https://gh.api.99988866.xyz/"
]
```
