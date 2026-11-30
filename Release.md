# Release v0.5.1

## 🐛 修复
- 网盘「继续观看」进入播放页后返回键失效：点返回会再次跳回播放页、退不出去。网盘页跳转播放页前先用 `router.replace` 把 `?continue=` 从当前历史条目抹掉（保留其它参数），返回时落到干净的 `/webdav`，不再重复触发续播（上游 [a7a3cb1](https://github.com/xxl6097/TVBoxWeb/commit/a7a3cb1)）
- 播放页 / 直播页的返回判断改用 Vue Router 的 `history.state.back`，不再用 `window.history.length`：直接打开播放页、分享链接或刷新时不会误判成「有上一页」导致 `back()` 退出应用，没有上一页时回首页（上游 [a7a3cb1](https://github.com/xxl6097/TVBoxWeb/commit/a7a3cb1)）

## 📦 依赖变更
- 升级 xxl6097/TVBoxWeb：v1.14.3 → v1.14.4
- 上游本次仅含移动端导航修复（网盘续播参数只消费一次、播放/直播页返回判断不再依赖 `window.history.length`），无破坏性接口变更

## 🔗 完整变更
https://github.com/xxl6097/TVWeb/compare/v0.5.0...v0.5.1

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
