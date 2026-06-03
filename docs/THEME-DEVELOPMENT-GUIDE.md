# Yumi 主题开发完整指南

> 基于 Theme API 1.3.0 | 更新时间：2026-05-31

## 目录

- [主题包结构](#主题包结构)
- [开发流程](#开发流程)
- [Manifest 配置详解](#manifest-配置详解)
- [前端开发](#前端开发)
- [SDK 使用](#sdk-使用)
- [打包与安装](#打包与安装)
- [调试技巧](#调试技巧)
- [常见问题](#常见问题)

---

## 主题包结构

### 标准目录结构

```
my-theme/
├── manifest.json           # 必需：主题元数据和配置
├── thumbnail.png           # 可选：主题缩略图（推荐 400x300）
├── screenshots/            # 可选：主题截图画廊
│   ├── dashboard.png
│   └── mobile.png
└── ui/                     # 必需：所有前端资源必须在此目录
    ├── index.html          # 必需：主题入口 HTML
    ├── theme.css           # 推荐：主题样式
    ├── theme.js            # 推荐：主题逻辑
    └── assets/             # 可选：图片、字体等静态资源
        ├── logo.svg
        └── fonts/
```

### 关键要点

1. **`manifest.json` 必须在根目录**
2. **所有前端文件（HTML/CSS/JS）必须在 `ui/` 子目录下**
3. **`entrypoints` 中的路径相对于 `ui/` 目录**
4. **打包时可以有或没有顶层目录，引擎会自动规范化**

---

## 开发流程

### 1. 初始化主题项目

```bash
mkdir my-theme
cd my-theme
mkdir -p ui/assets screenshots
touch manifest.json ui/index.html ui/theme.css ui/theme.js
```

### 2. 编写 manifest.json

最小化配置：

```json
{
  "id": "my-theme",
  "name": "My Theme",
  "version": "1.0.0",
  "description": "A beautiful status page theme",
  "developer": {
    "name": "Your Name",
    "website": "https://example.com"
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
  "options": []
}
```

### 3. 创建 HTML 入口

`ui/index.html` 必须包含以下占位符：

```html
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title><!-- YUMI_TITLE -->Status Page</title>
  
  <!-- 引入主题样式 -->
  <link rel="stylesheet" href="theme.css">
  
  <!-- 引入动态生成的 CSS 变量 -->
  <link rel="stylesheet" href="/api/public/theme.css">
  
  <!-- YUMI_CONFIG 占位符：引擎会注入配置脚本 -->
  <!-- YUMI_CONFIG -->
  
  <!-- 引入 Yumi SDK -->
  <script src="/themes/sdk.js"></script>
</head>
<body>
  <div id="app">Loading...</div>
  
  <!-- 引入主题逻辑 -->
  <script src="theme.js"></script>
</body>
</html>
```

**重要占位符说明：**

- `<!-- YUMI_TITLE -->`: 会被替换为用户设置的页面标题
- `<!-- YUMI_CONFIG -->`: 会被注入包含 `window.YUMI_CONFIG` 的脚本
- `/api/public/theme.css`: 动态生成的 CSS 变量（来自 options 和 design_tokens）
- `/themes/sdk.js`: Yumi SDK，提供 `window.YumiSDK` 和 `window.YumiTheme`

### 4. 编写主题逻辑

`ui/theme.js` 基本模板：

```javascript
(function () {
  'use strict';

  // 检查 SDK 是否加载
  var SDK = window.YumiSDK || window.YumiTheme;
  if (!SDK || !SDK.createClient) {
    console.error('[Theme] Yumi SDK not loaded');
    return;
  }

  // 创建 API 客户端
  var client = SDK.createClient();
  
  // 状态管理
  var state = {
    options: {},
    agents: [],
    summary: null
  };

  // 初始化函数
  async function init() {
    try {
      // 获取引导数据（包含 theme + settings + status + summary）
      var boot = await client.getBootstrap();
      
      // 提取主题选项值
      state.options = client.optionValues(boot.theme);
      state.agents = (boot.status && boot.status.agents) || [];
      state.summary = boot.summary || {};
      
      // 应用主题配置
      applyThemeOptions();
      
      // 渲染页面
      render();
      
      // 启动 WebSocket 实时更新
      startWebSocket();
      
    } catch (err) {
      console.error('[Theme] Bootstrap failed:', err);
      document.getElementById('app').innerHTML = 
        '<div class="error">Failed to load data. Please check your token.</div>';
    }
  }

  function applyThemeOptions() {
    // 读取用户配置的选项
    var title = state.options.site_title || 'Status Page';
    document.title = title;
    
    // 应用其他选项...
  }

  function render() {
    var app = document.getElementById('app');
    var html = '<h1>' + (state.options.site_title || 'Status') + '</h1>';
    html += '<div class="summary">Total: ' + (state.summary.total || 0) + '</div>';
    html += '<div class="agents">';
    
    state.agents.forEach(function(agent) {
      html += '<div class="agent ' + agent.status + '">';
      html += '<h3>' + agent.name + '</h3>';
      html += '<p>CPU: ' + (agent.cpu_percent || 0).toFixed(1) + '%</p>';
      html += '</div>';
    });
    
    html += '</div>';
    app.innerHTML = html;
  }

  function startWebSocket() {
    var socket = client.connect({
      open: function() {
        console.log('[Theme] WebSocket connected');
      },
      close: function() {
        console.log('[Theme] WebSocket closed, reconnecting...');
        setTimeout(startWebSocket, 5000);
      },
      error: function(err) {
        console.error('[Theme] WebSocket error:', err);
      },
      status: function(agents) {
        // 收到状态更新
        state.agents = agents;
        state.summary = calculateSummary(agents);
        render();
      }
    });
  }

  function calculateSummary(agents) {
    var total = agents.length;
    var online = agents.filter(function(a) { return a.status === 'online'; }).length;
    return { total: total, online: online, offline: total - online };
  }

  // 页面加载完成后初始化
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
```

---

## Manifest 配置详解

### 完整 Manifest 示例

```json
{
  "id": "nebula",
  "name": "Nebula Status",
  "version": "1.0.0",
  "description": "深空星云科技风主题",
  "thumbnail": "thumbnail.png",
  "screenshots": ["screenshots/dashboard.png", "screenshots/mobile.png"],
  "tags": ["dark", "modern", "glassmorphism"],
  "homepage": "https://github.com/example/nebula-theme",
  "license": "MIT",
  
  "developer": {
    "name": "Your Name",
    "website": "https://example.com",
    "email": "hello@example.com"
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
    { "key": "appearance", "label": "外观", "order": 2 },
    { "key": "layout", "label": "布局", "order": 3 }
  ],
  
  "design_tokens": [
    {
      "key": "primary_color",
      "label": "主色调",
      "css_variable": "--theme-primary",
      "default": "#7c5cff"
    }
  ],
  
  "options": [
    {
      "key": "site_title",
      "label": "站点标题",
      "type": "string",
      "default": "Status Page",
      "group": "branding",
      "required": true,
      "placeholder": "输入站点标题"
    },
    {
      "key": "primary_color",
      "label": "主色调",
      "type": "color",
      "default": "#7c5cff",
      "css_variable": "--theme-primary",
      "group": "appearance"
    },
    {
      "key": "show_summary",
      "label": "显示统计摘要",
      "type": "boolean",
      "default": true,
      "group": "layout"
    },
    {
      "key": "card_density",
      "label": "卡片密度",
      "type": "select",
      "default": "comfortable",
      "choices": [
        { "label": "紧凑", "value": "compact" },
        { "label": "舒适", "value": "comfortable" },
        { "label": "宽松", "value": "spacious" }
      ],
      "group": "layout"
    }
  ]
}
```

### Option 类型详解

| 类型 | 说明 | 额外字段 | 示例 |
|------|------|---------|------|
| `string` | 单行文本 | `placeholder` | 站点标题 |
| `textarea` | 多行文本 | `placeholder` | 页脚 HTML |
| `number` | 数字输入 | `min`, `max`, `step`, `unit` | 刷新间隔 |
| `range` | 滑块 | `min`, `max`, `step`, `unit` | 卡片圆角 |
| `select` | 单选下拉 | `choices` | 视图模式 |
| `multiselect` | 多选 | `choices` | 启用的功能 |
| `boolean` | 开关 | - | 显示页脚 |
| `color` | 颜色选择器 | `css_variable` | 主题色 |
| `image` | 图片 URL | `accept` | Logo |
| `url` | URL 输入 | `placeholder` | 外部链接 |
| `json` | JSON 文本 | - | 自定义配置 |

### CSS 变量自动注入

带 `css_variable` 的 option 会自动写入 `/api/public/theme.css`：

```json
{
  "key": "primary_color",
  "type": "color",
  "default": "#7c5cff",
  "css_variable": "--theme-primary"
}
```

生成的 CSS：

```css
:root {
  --theme-primary: #7c5cff;
}
```

在主题 CSS 中直接使用：

```css
.button {
  background: var(--theme-primary);
}
```

---

## SDK 使用

### SDK 对象结构

```javascript
window.YumiSDK = {
  createClient: function(config) { /* ... */ }
}

window.YumiTheme = {
  version: '1.3.0',
  readConfig: function() { /* ... */ },
  createClient: function(config) { /* ... */ },
  client: /* 默认客户端实例 */
}
```

### 创建客户端

```javascript
var client = window.YumiSDK.createClient();
// 或
var client = window.YumiTheme.createClient();
```

### 可用方法

#### 核心数据

```javascript
// 获取引导数据（推荐：一次获取所有数据）
var boot = await client.getBootstrap();
// 返回: { api, theme, settings, status, summary, groups, tags }

// 获取主题信息
var theme = await client.getTheme();

// 获取动态 CSS
var css = await client.getThemeCSS();

// 获取节点状态
var status = await client.getStatus();
// 返回: { agents: [...] }

// 获取统计摘要
var summary = await client.getSummary();
// 返回: { summary: { total, online, offline, availability, ... } }
```

#### 节点查询

```javascript
// 获取节点列表（支持过滤）
var nodes = await client.getNodes({ 
  status: 'online',  // 'online' | 'offline' | 'error'
  group: 'production',
  tag: 'web',
  search: 'keyword'
});

// 获取单个节点详情
var node = await client.getNode(agentId);
// 返回: { node: {...}, ping_targets: [...] }

// 获取节点指标历史
var metrics = await client.getNodeMetrics(agentId, { limit: 100 });
// 返回: { node_id, metrics: [...], points: [...] }
```

#### 分组与标签

```javascript
// 获取分组统计
var groups = await client.getGroups();
// 返回: { groups: [{ name, total, online, offline, agents: [...] }] }

// 获取标签统计
var tags = await client.getTags();
// 返回: { tags: [{ name, total, online, offline, agents: [...] }] }

// 获取地理位置分布
var geo = await client.getGeo();
// 返回: { locations: [{ country, region, total, online, offline }] }
```

#### WebSocket 实时更新

```javascript
var socket = client.connect({
  open: function(event) {
    console.log('Connected');
  },
  close: function(event) {
    console.log('Disconnected');
  },
  error: function(event) {
    console.error('Error:', event);
  },
  status: function(agents, message) {
    // agents: 更新后的节点数组
    // message: 原始 WebSocket 消息
    console.log('Status update:', agents);
  },
  message: function(message) {
    // 原始消息: { type: 'status_update' | 'full_update', payload: {...} }
    console.log('Raw message:', message);
  }
});

// 关闭连接
socket.close();
```

#### 辅助方法

```javascript
// 提取主题选项值
var values = client.optionValues(themeResponse);
// 返回: { site_title: 'My Site', primary_color: '#7c5cff', ... }

// 构建静态资源 URL
var assetUrl = client.asset('logo.png');
// 返回: '/themes/static/logo.png'

var themeAssetUrl = client.themeAsset('assets/icon.svg');
// 返回: '/themes/assets/nebula/assets/icon.svg'
```

### 配置对象

```javascript
var config = client.config;
// {
//   token: 'ym_...',
//   apiBase: '/api/public',
//   wsBase: 'wss://example.com/ws/public',
//   assetBase: '/themes/static',
//   themeAssetBase: '/themes/assets/nebula',
//   activeTheme: 'nebula',
//   themeApiVersion: '1.3.0'
// }
```

---

## 打包与安装

### 1. 打包主题

```bash
# 方式 1: 从主题根目录打包（推荐）
cd my-theme
zip -r ../my-theme.ytp .

# 方式 2: 从父目录打包
zip -r my-theme.ytp my-theme/

# 两种方式都可以，引擎会自动规范化
```

**注意：**
- 文件扩展名必须是 `.ytp`（Yumi Theme Package）
- 确保 `manifest.json` 在 zip 的根目录或唯一一级子目录中
- 确保 `ui/` 目录包含所有前端文件

### 2. 安装主题

#### 通过 API

```bash
curl -X POST \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -F "theme=@my-theme.ytp" \
  https://your-yumi-server.com/api/themes/install
```

#### 通过 Dashboard

1. 登录 Yumi Dashboard
2. 进入 "主题" 页面
3. 点击 "安装主题"
4. 上传 `.ytp` 文件

### 3. 激活主题

```bash
curl -X POST \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"id":"my-theme"}' \
  https://your-yumi-server.com/api/themes/activate
```

### 4. 配置主题选项

```bash
# 读取当前选项
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  https://your-yumi-server.com/api/themes/my-theme/options

# 保存选项
curl -X POST \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"options":[{"key":"site_title","value":"My Status Page"}]}' \
  https://your-yumi-server.com/api/themes/my-theme/options
```

---

## 调试技巧

### 1. 检查配置注入

在浏览器控制台：

```javascript
console.log(window.YUMI_CONFIG);
// 应该输出配置对象

console.log(window.YumiSDK);
// 应该输出 SDK 对象

console.log(window.YumiTheme);
// 应该输出 Theme 对象
```

### 2. 测试 API 调用

```javascript
var client = window.YumiSDK.createClient();

// 测试引导数据
client.getBootstrap().then(function(data) {
  console.log('Bootstrap:', data);
}).catch(function(err) {
  console.error('Bootstrap failed:', err);
});

// 测试状态数据
client.getStatus().then(function(data) {
  console.log('Status:', data);
}).catch(function(err) {
  console.error('Status failed:', err);
});
```

### 3. 检查 Token

```javascript
var config = window.YUMI_CONFIG;
console.log('Token:', config.token);

// 手动测试 API
fetch('/api/public/status?token=' + encodeURIComponent(config.token))
  .then(r => r.json())
  .then(data => console.log('Manual fetch:', data))
  .catch(err => console.error('Manual fetch failed:', err));
```

### 4. 本地开发

在开发时，可以直接修改 `/opt/yumi/themes/my-theme/ui/` 下的文件，刷新浏览器即可看到效果（无需重新打包）。

### 5. 查看生成的 CSS 变量

访问：`https://your-yumi-server.com/api/public/theme.css?token=YOUR_TOKEN`

---

## 常见问题

### Q1: 主题安装后显示 "Loading..." 不消失

**可能原因：**
1. Token 无效或缺失
2. API 端点无法访问
3. JavaScript 错误

**解决方法：**
```javascript
// 1. 检查 token
console.log(window.YUMI_CONFIG.token);

// 2. 检查 API 可访问性
fetch('/api/public/status?token=' + window.YUMI_CONFIG.token)
  .then(r => r.json())
  .then(d => console.log('API OK:', d))
  .catch(e => console.error('API Error:', e));

// 3. 检查控制台错误
// 打开浏览器开发者工具 -> Console 标签
```

### Q2: CSS 变量不生效

**检查清单：**
1. `css_variable` 字段必须以 `--` 开头
2. 确保在 HTML 中引入了 `/api/public/theme.css`
3. Option 的 `type` 应为 `color`、`string` 或 `number`

```html
<!-- 必须包含这一行 -->
<link rel="stylesheet" href="/api/public/theme.css">
```

### Q3: 静态资源 404

**路径规则：**
- 主题内资源：`/themes/assets/{theme-id}/{path}`
- 默认主题资源：`/themes/static/{path}`

```javascript
// 正确的资源引用
var logo = client.themeAsset('assets/logo.png');
// 返回: /themes/assets/my-theme/assets/logo.png

// 在 HTML 中
<img src="/themes/assets/my-theme/assets/logo.png">
```

### Q4: WebSocket 连接失败

**检查：**
1. 服务器是否支持 WebSocket
2. Token 是否有 `public:read` 权限
3. 是否有反向代理配置问题

**降级方案：**
```javascript
// 使用 HTTP 轮询代替 WebSocket
setInterval(function() {
  client.getStatus().then(function(data) {
    updateUI(data.agents);
  });
}, 30000); // 每 30 秒刷新
```

### Q5: 主题包无法识别

**检查：**
1. `manifest.json` 是否在 zip 根目录或唯一一级子目录
2. `manifest.json` 格式是否正确（使用 JSON 验证器）
3. `id` 字段是否只包含字母、数字、`-` 和 `_`
4. `ui/` 目录是否存在且包含 `index.html`

```bash
# 检查 zip 结构
unzip -l my-theme.ytp

# 应该看到：
# manifest.json
# ui/index.html
# ui/theme.css
# ui/theme.js
```

### Q6: 主题选项不保存

**原因：**
- 选项的 `key` 必须唯一
- 保存时必须传递完整的 options 数组

```javascript
// 错误：只传递修改的选项
{ "options": [{ "key": "site_title", "value": "New Title" }] }

// 正确：传递所有选项
{
  "options": [
    { "key": "site_title", "value": "New Title", "type": "string", "default": "..." },
    { "key": "primary_color", "value": "#7c5cff", "type": "color", "default": "..." },
    // ... 其他所有选项
  ]
}
```

---

## 最佳实践

### 1. 性能优化

- 使用 WebSocket 而非频繁轮询
- 合理使用 `getBootstrap()` 一次获取所有数据
- 避免在渲染循环中进行 DOM 查询
- 使用 CSS 动画而非 JavaScript 动画

### 2. 响应式设计

```css
/* 移动端适配 */
@media (max-width: 768px) {
  .agent-grid {
    grid-template-columns: 1fr;
  }
}
```

### 3. 错误处理

```javascript
async function loadData() {
  try {
    var boot = await client.getBootstrap();
    render(boot);
  } catch (err) {
    console.error('Load failed:', err);
    showError('无法加载数据，请检查网络连接或 Token 配置');
  }
}
```

### 4. 国际化

```javascript
var i18n = {
  'zh-CN': { online: '在线', offline: '离线' },
  'en-US': { online: 'Online', offline: 'Offline' }
};

var lang = navigator.language || 'en-US';
var t = i18n[lang] || i18n['en-US'];

console.log(t.online); // "在线" 或 "Online"
```

### 5. 主题版本管理

在 `manifest.json` 中使用语义化版本：

```json
{
  "version": "1.2.3",
  "compatibility": {
    "yumi": ">=1.0.0",
    "theme_api": "1.3.0"
  }
}
```

---

## 参考资源

- [Yumi 官方文档](https://github.com/yumi/yumi)
- [Theme API 参考](./07-themes.md)
- [REST API 文档](./02-rest-api.md)
- [WebSocket 协议](./04-websocket.md)

---

## 更新日志

- **2026-05-31**: 初始版本，基于 Theme API 1.3.0
