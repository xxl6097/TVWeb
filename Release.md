# Release v0.9.0

## ✨ 新特性
- 点播 HLS 新增「流畅」画质档（优先 480P 及以下），桌面端与移动端同步；自动模式在持续卡顿 6 秒后自动降一档并保留 ABR，流畅模式卡顿继续锁到更低档；手动锁档时只提示不擅自修改；单文件 / 单清晰度源明确提示无法切画质（上游 [dccf86f](https://github.com/xxl6097/TVBoxWeb/commit/dccf86f)）
- 播放历史与收藏支持同步到用户 WebDAV：新增 `/api/sync/upload`、`/api/sync/download`；同步点播历史、网盘历史、收藏及分组，合并策略只增不删、同一记录取更新时间较新者，同步文件限制 16MB（上游 [39cca2f](https://github.com/xxl6097/TVBoxWeb/commit/39cca2f)）
- 设置页新增云端同步：选择网盘、路径，执行上传与合并（上游 [39cca2f](https://github.com/xxl6097/TVBoxWeb/commit/39cca2f)）
- WebDAV 历史 / 收藏定时自动同步：新增 `/api/sync/config`，持久化同步源、路径、自动上传、启动合并与间隔；后台 worker 启动后先合并一次，之后按间隔先合并云端再上传；内容哈希去重，数据未变化时跳过写入；多设备采用合并后上传，避免互相覆盖（上游 [0096945](https://github.com/xxl6097/TVBoxWeb/commit/0096945)）
- 设置页新增自动上传、启动合并开关与同步间隔选择（上游 [0096945](https://github.com/xxl6097/TVBoxWeb/commit/0096945)）

## 📦 依赖变更
- 升级 xxl6097/TVBoxWeb：v1.19.0 → v1.22.0（[8facf1e](https://github.com/xxl6097/TVWeb/commit/8facf1e)）
- 上游连续发布 v1.20.0 / v1.21.0 / v1.22.0，共 3 个 feat 提交；导出的 `tvbox` API 未变（`tvbox.go` 仅新增内部同步 worker 启动调用），无破坏性变更

## 🔧 其他
- 上游新增 `check:quality` / `check:sync` 回归脚本，并补充同步合并、WebDAV 读写与自动同步竞态测试

## 🔗 完整变更
https://github.com/xxl6097/TVWeb/compare/v0.8.0...v0.9.0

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
