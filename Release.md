# Release v0.7.0

## ✨ 新特性
- 直播频道列表窗口化：按固定行高仅渲染可视区，上千频道滚动更流畅；直播搜索改为全量频道检索（上游 [46765dd](https://github.com/xxl6097/TVBoxWeb/commit/46765dd)）
- 搜索聚合：搜索结果默认按影片聚合，支持在多个来源间选择，并保留按站源视图（上游 [46765dd](https://github.com/xxl6097/TVBoxWeb/commit/46765dd)）
- 播放器系统能力：新增 Media Session 锁屏控制、Wake Lock 防休眠、睡眠定时、音轨切换；字幕字号与延迟持久化，延迟档位增加 ±100ms（上游 [46765dd](https://github.com/xxl6097/TVBoxWeb/commit/46765dd)）
- 新增 `/api/img` 海报代理：统一代理海报、台标与媒体封面，具备 SSRF 校验、大小/类型限制、缓存与 CSP，解决 HTTPS 混合内容与防盗链问题（上游 [46765dd](https://github.com/xxl6097/TVBoxWeb/commit/46765dd)）
- 网盘播放自动匹配同目录字幕（SRT/VTT/ASS，优先中文轨）；网盘文件行新增下载按钮，代理透传 Basic Auth（上游 [ca421c1](https://github.com/xxl6097/TVBoxWeb/commit/ca421c1)）
- 首次使用新增三步引导向导，引导完成状态写回服务端（上游 [ca421c1](https://github.com/xxl6097/TVBoxWeb/commit/ca421c1)）
- 新增脱敏备份导出：导出时抹掉网盘密码，恢复时清除 `******` 掩码，避免上游 401（上游 [ca421c1](https://github.com/xxl6097/TVBoxWeb/commit/ca421c1)）
- 设置 → 网盘新增根目录浏览选择器，支持进入、返回与选择当前目录（上游 [e10d0d1](https://github.com/xxl6097/TVBoxWeb/commit/e10d0d1)）
- 网盘切集后按新分集自动匹配同目录字幕；手动字幕优先，并用 token 防止快速切集时旧字幕覆盖（上游 [e10d0d1](https://github.com/xxl6097/TVBoxWeb/commit/e10d0d1)）
- 隐私同意支持撤回，设置页新增撤回入口与状态显示（上游 [e10d0d1](https://github.com/xxl6097/TVBoxWeb/commit/e10d0d1)）
- 新增 TV 遥控器空间导航：方向键按几何位置移动焦点，支持遥控器返回键；弹层内导航隔离，播放/直播页保留原方向键语义；设置页新增开关并支持 `?tv=1` 启用（上游 [16c0b62](https://github.com/xxl6097/TVBoxWeb/commit/16c0b62)）
- PWA 安装入口：捕获安装事件，设置页新增「安装到桌面」，兼容 iOS 引导（上游 [16c0b62](https://github.com/xxl6097/TVBoxWeb/commit/16c0b62)）

## 📦 依赖变更
- 升级 xxl6097/TVBoxWeb：v1.14.6 → v1.17.0（[bfd5163](https://github.com/xxl6097/TVWeb/commit/bfd5163)）
- 上游连续发布 v1.15.0 / v1.16.0 / v1.17.0，共 4 个 feat 提交；Go 侧仅 internal/api、internal/store 变更，导出的 `tvbox` API（`Option` / `New` / `Handler` 等）未变，无破坏性变更，本项目无需改代码

## 🔧 其他
- 内嵌前端资源（dist）随上游更新，本项目无需单独构建前端
- 上游新增 `check:tv` 回归脚本，并补充脱敏备份（`SnapshotRedacted`）等单元测试

## 🔗 完整变更
https://github.com/xxl6097/TVWeb/compare/v0.6.2...v0.7.0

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
