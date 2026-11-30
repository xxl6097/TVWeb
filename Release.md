# Release v0.6.0

## ✨ 新特性
- 分类屏蔽升级为「屏蔽词表」：订阅根部 `ignoreAthical` 从布尔开关改成字符串数组，例如 `["伦理片", "港台三级", "两性课堂"]`，分类名 / 类型名包含任意词即隐藏，父分类命中时子分类一并隐藏，分类、搜索、推荐、订阅抓取统一走同一词表（上游 [6fa0b97](https://github.com/xxl6097/TVBoxWeb/commit/6fa0b97)）
- 旧布尔写法继续兼容：`true` 等价于 `["伦理","倫理"]`，`false` 或缺省表示不屏蔽，已存在的数据文件和订阅不需要改也能正常启动（上游 [6fa0b97](https://github.com/xxl6097/TVBoxWeb/commit/6fa0b97)）
- 屏蔽词表随订阅持久化：写入前自动去空白、去重，重启与 Restore 后恢复，`/api/status` 回传词表数组、前端 Status 类型同步（上游 [6fa0b97](https://github.com/xxl6097/TVBoxWeb/commit/6fa0b97)）

## 📦 依赖变更
- 升级 xxl6097/TVBoxWeb：v1.14.4 → v1.14.5
- 上游把原先「伦理片」专用的 `internal/cms/athical.go` 重构成通用的 `internal/cms/ignore.go`，配置项向下兼容，无破坏性变更

## 🔗 完整变更
https://github.com/xxl6097/TVWeb/compare/v0.5.1...v0.6.0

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
