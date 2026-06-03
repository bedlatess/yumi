# Theme 主题开发

主题是一个可安装的静态包，由 Yumi 服务端在 `/opt/yumi/themes/<id>/` 解压、按 manifest 加载入口文件，并通过 `/themes/ui` 等路径对外提供。激活后的主题会**完全接管**公开页 (`/`)，替代默认的 [`frontend/public-page/`](../frontend/public-page/)。

当前 Theme API 版本：**1.3.0**（`ThemeAPIVersion` 定义于 [theme/engine.go](../backend/server/theme/engine.go)）。

## 主题包结构

```
my-theme/
├── manifest.json           # 必需
├── index.html              # entrypoints.ui，HTML 入口
├── theme.css               # 可选，entrypoints.css
├── theme.js                # 可选，entrypoints.js
├── thumbnail.png           # 可选，封面图
├── screenshots/            # 可选，画廊截图
└── assets/                 # 静态资源（图片、字体、组件）
```

打包成 `.zip` 通过 `POST /api/themes/install` 上传安装。文件结构以 `manifest.json` 所在目录为根，**zip 中可以有顶层目录或没有，引擎会自动 normalize**。

## manifest.json

完整字段对应 [theme/engine.go](../backend/server/theme/engine.go) 的 `Manifest`：

```json
{
  "id": "ocean",
  "name": "Ocean Status",
  "version": "1.0.0",
  "description": "深色海洋风状态页",
  "thumbnail": "thumbnail.png",
  "screenshots": ["screenshots/light.png", "screenshots/dark.png"],
  "tags": ["dark", "minimal"],
  "homepage": "https://example.com/theme/ocean",
  "license": "MIT",
  "developer": {
    "name": "Acme",
    "website": "https://acme.dev",
    "email": "themes@acme.dev"
  },
  "compatibility": {
    "yumi": ">=1.0.0",
    "theme_api": "1.3.0"
  },
  "entrypoints": {
    "ui": "index.html",
    "css": "theme.css",
    "js": "theme.js"
  },
  "option_groups": [
    { "key": "branding", "label": "品牌", "order": 1 },
    { "key": "layout", "label": "布局", "order": 2 }
  ],
  "design_tokens": [
    { "key": "primary", "label": "Primary", "css_variable": "--color-primary", "default": "#2dd4bf" }
  ],
  "slots": [
    { "key": "header", "label": "页头插槽", "required": false }
  ],
  "options": [
    {
      "key": "site_title",
      "label": "站点标题",
      "type": "string",
      "default": "Yumi Status",
      "group": "branding",
      "required": true,
      "placeholder": "我的状态页"
    },
    {
      "key": "primary_color",
      "label": "主色",
      "type": "color",
      "default": "#2dd4bf",
      "css_variable": "--color-primary",
      "group": "branding"
    },
    {
      "key": "card_density",
      "label": "卡片密度",
      "type": "select",
      "default": "comfortable",
      "choices": [
        { "label": "紧凑", "value": "compact" },
        { "label": "舒适", "value": "comfortable" }
      ],
      "group": "layout"
    }
  ]
}
```

## Option 类型

支持的 `type` 值（`/api/public/capabilities` 的 `option_types` 字段也会列出）：

| Type | 说明 | 额外字段 |
|------|------|---------|
| `string` | 单行文本 | `placeholder` |
| `textarea` | 多行文本 | `placeholder` |
| `number` | 数字输入 | `min` `max` `step` `unit` |
| `range` | 滑块 | `min` `max` `step` `unit` |
| `select` | 单选 | `choices` |
| `multiselect` | 多选（数组值） | `choices` |
| `boolean` | 开关 | — |
| `color` | 颜色选择 | `css_variable` |
| `image` | 图片 URL | `accept` |
| `url` | URL 输入 | `placeholder` |
| `json` | JSON 文本 | — |

带 `css_variable` 的 option 会自动写入 `/api/public/theme.css`，主题前端无需自行注入。

## 安装与激活

```bash
# 安装（multipart 上传 zip）
curl -X POST -H "Authorization: Bearer $JWT" \
  -F "file=@my-theme.zip" \
  https://api.pawn.eu.org/api/themes/install

# 列出已安装
curl -H "Authorization: Bearer $JWT" https://api.pawn.eu.org/api/themes

# 激活
curl -X POST -H "Authorization: Bearer $JWT" -H "Content-Type: application/json" \
  -d '{"id":"ocean"}' \
  https://api.pawn.eu.org/api/themes/activate

# 删除
curl -X DELETE -H "Authorization: Bearer $JWT" -H "Content-Type: application/json" \
  -d '{"id":"ocean"}' \
  https://api.pawn.eu.org/api/themes

# 读 / 写 option 值
curl -H "Authorization: Bearer $JWT" https://api.pawn.eu.org/api/themes/ocean/options
curl -X POST -H "Authorization: Bearer $JWT" -H "Content-Type: application/json" \
  -d '{"options":[{"key":"site_title","value":"我的站"}]}' \
  https://api.pawn.eu.org/api/themes/ocean/options
```

## 运行时端点

激活后，公开页通过以下路径提供（无需 JWT，仅需公开 token）：

| 路径 | 用途 |
|------|------|
| `GET /themes/ui` | 主题 UI 入口（自动注入 `YUMI_CONFIG` + SDK） |
| `GET /themes/sdk.js` | 主题 SDK，返回 `window.YumiSDK` |
| `GET /themes/static/*filepath` | 默认 public-page 静态资源 |
| `GET /themes/assets/:id/*filepath` | 当前主题包内资源 |
| `GET /api/public/theme` | 当前主题元数据 + 选项值 + URL |
| `GET /api/public/theme.css` | 由 option/design_token 生成的 CSS 变量 |
| `GET /api/public/theme/schema` | manifest schema、option 类型、入口字段，给主题作者参考 |
| `GET /api/public/bootstrap` | theme + settings + status + summary + groups + tags 一次返回 |

## 主题前端与 SDK

引擎会在 `index.html` 注入：

```html
<script>
  window.YUMI_CONFIG = {
    token: 'ym_...',
    apiBase: '/api/public',
    wsBase: 'wss://.../ws/public',
    activeTheme: 'ocean',
    themeAssetBase: '/themes/assets/ocean',
    themeApiVersion: '1.3.0',
    sdk: '/themes/sdk.js',
    ...
  };
</script>
<script src="/themes/sdk.js"></script>
```

主题代码可以直接：

```javascript
const sdk = window.YumiSDK.create();
const boot = await sdk.getBootstrap();
const status = await sdk.getStatus();
const css = await sdk.getThemeCSS();

const ws = new WebSocket(sdk.config.wsBase + '?token=' + encodeURIComponent(sdk.config.token));
ws.onmessage = (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.type === 'status_update') update(msg.payload.agents);
};
```

完整 SDK 方法见 `/themes/sdk.js`：`getBootstrap` `getTheme` `getThemeCSS` `getThemeSchema` `getCapabilities` `getOpenAPI` `getSummary` `getStatus` `getSettings` `getNodes` `getNode` `getNodeMetrics` `getGroups` `getTags` `getGeo` `getTimeline` `getCompat` `getPrometheus` `getPingTargets` `getNodePingStatus` `getPingChart` `optionValues`。

## 兼容字段约定

`compatibility.theme_api` 用于声明所需 Theme API 版本。当前主版本为 `1`：跨主版本的 manifest 字段可能不兼容，跨次版本只增字段。

## 排错清单

- 主题包不识别：检查 `manifest.json` 是否在 zip 顶层（或唯一一级目录内）
- CSS 没生效：option `css_variable` 字段必须以 `--` 开头，且选项 `type` 应为 `color` / `string` / `number`
- 公开页 401：浏览器 URL 中没带 `?token=`，或 token 缺少 `public:read` capability
- 静态资源 404：路径必须以 `/themes/assets/<id>/` 起手，引擎会拒绝穿越
