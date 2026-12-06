# Release v0.10.0

## ✨ 新特性
- 默认屏蔽伦理 / 三级等分类：新增默认屏蔽词表 `伦理片`、`港台三级`、`三级`、`伦理`、`倫理`、`韩国伦理`、`西方伦理`、`日本伦理`，分类名 / 类型名包含任意词即隐藏，父分类命中时子分类一并隐藏（上游 [ed8b938](https://github.com/xxl6097/TVBoxWeb/commit/ed8b938)）
- 订阅 JSON 根部的 `ignoreAthical` 与默认词表取并集：订阅未配置时默认词仍生效，配置后在默认词基础上追加；分类、点播列表、搜索、联想与首页更新统一走该词表（上游 [ed8b938](https://github.com/xxl6097/TVBoxWeb/commit/ed8b938)）

## 📦 依赖变更
- 升级 xxl6097/TVBoxWeb：v1.22.0 → v1.23.0（[0bb4445](https://github.com/xxl6097/TVWeb/commit/0bb4445)）
- 上游新增 `WithIgnoreWords` 选项与「默认词 + 订阅词」合并逻辑，导出 API 向后兼容，无破坏性变更

## 🔗 完整变更
https://github.com/xxl6097/TVWeb/compare/v0.9.0...v0.10.0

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
