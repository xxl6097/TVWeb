# Release v0.8.0

## ✨ 新特性
- 搜索改为按站源流式返回：新增 `/api/search/stream`，以 NDJSON 逐站源推送，前端用 ReadableStream 边收边展示，不再等待全部站源返回（上游 [3d70a1e](https://github.com/xxl6097/TVBoxWeb/commit/3d70a1e)）
- 搜索结果实时合并：哪个站源先返回就先显示，同一条目自动去重；骨架屏仅在零结果时显示，并补充站源进度与部分失败提示（上游 [3d70a1e](https://github.com/xxl6097/TVBoxWeb/commit/3d70a1e)）
- 老浏览器自动回退一次性搜索接口，功能不降级（上游 [3d70a1e](https://github.com/xxl6097/TVBoxWeb/commit/3d70a1e)）
- Service Worker 排除搜索流缓存并升级到 `yzz-v3`，避免流式响应被缓存（上游 [3d70a1e](https://github.com/xxl6097/TVBoxWeb/commit/3d70a1e)）

## 📦 依赖变更
- 升级 xxl6097/TVBoxWeb：v1.18.0 → v1.19.0（[17b4a13](https://github.com/xxl6097/TVWeb/commit/17b4a13)）
- 上游为 1 个 feat 提交，仅新增 `/api/search/stream` 与前端流式搜索；原 `/api/search` 保留作为回退，导出的 `tvbox` API 未变，无破坏性变更

## 🔧 其他
- 上游新增后端流式顺序测试（`search_stream_test.go`）与 `check:search-stream` 回归脚本

## 🔗 完整变更
https://github.com/xxl6097/TVWeb/compare/v0.7.1...v0.8.0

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
