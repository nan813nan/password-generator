# 🔐 密码生成器 & 强度检测

一个功能丰富、界面现代的随机密码生成器 Web 应用，同时包含科学的密码强度检测功能。

## ✨ 功能特点

### 密码生成
- 🎛️ **高度可定制**：长度 8-32 位，可选择大写/小写/数字/特殊符号
- 🔒 **密码学安全**：使用加密级随机数（Go `crypto/rand` / Node.js `crypto.randomInt`）
- 👁️ **排除易混淆字符**：可选排除 `0O1lI` 等容易看错的字符
- 📋 **一键复制**：点击按钮即可复制到剪贴板
- 📜 **生成历史**：自动保存最近 10 条记录（localStorage）

### 密码强度检测
- 📊 **科学评分**：多维度分析，0-100 分精准评分
- 🎨 **颜色标识**：红→橙→黄→蓝→绿，直观显示强度等级
- 🔍 **模式识别**：检测重复字符、连续序列、键盘布局模式、常见弱密码
- 💡 **改进建议**：针对性给出具体优化建议

### 界面体验
- 🌓 **深色/浅色主题**：一键切换，跟随系统偏好
- 📱 **响应式设计**：完美适配桌面和移动端
- ✨ **流畅动画**：细腻的过渡和反馈动画
- 🎯 **双栏布局**：生成和检测一目了然

## 🛠️ 技术栈

| 层级 | 技术 | 说明 |
|---|---|---|
| 后端 | **Node.js 24+** 或 **Go 1.21+** | 均为标准库，零第三方依赖 |
| 前端 | **React 18** + **Tailwind CSS** | CDN 引入，无需 Node.js 构建环境 |
| 存储 | 无（内存计算） | 历史记录使用浏览器 localStorage |

## 🚀 快速启动

### 前置条件

- Node.js 24+ 或 Go 1.21+
- 现代浏览器（Chrome / Edge / Firefox）

### 方式一：一键启动

**Windows**：双击运行 `start.bat`

**Linux / macOS**：
```bash
chmod +x start.sh
./start.sh
```

### 方式二：手动启动

```bash
# Node.js 后端（推荐）
cd backend-js
node server.js

# 或者 Go 后端
cd backend
go run main.go
```

然后在浏览器打开 **http://localhost:8080**

> 服务器会自动托管前端页面和 API，一个端口搞定一切。

## 📡 API 接口文档

### POST /api/generate

生成随机密码。

**请求：**
```json
{
    "length": 16,
    "includeUpper": true,
    "includeLower": true,
    "includeDigits": true,
    "includeSymbols": true,
    "excludeAmbiguous": false
}
```

| 参数 | 类型 | 默认值 | 说明 |
|---|---|---|---|
| length | int | 16 | 密码长度 (8-32) |
| includeUpper | bool | true | 包含大写字母 A-Z |
| includeLower | bool | true | 包含小写字母 a-z |
| includeDigits | bool | true | 包含数字 0-9 |
| includeSymbols | bool | true | 包含特殊符号 |
| excludeAmbiguous | bool | false | 排除易混淆字符 |

**响应：**
```json
{
    "password": "xK9#mP2$vL7@nQ4!",
    "entropy": 94.2
}
```

### POST /api/check-strength

检测密码强度。

**请求：**
```json
{
    "password": "mypassword123"
}
```

**响应：**
```json
{
    "score": 23,
    "level": "弱",
    "entropy": 31.0,
    "suggestions": [
        "建议将密码长度增加到至少12个字符",
        "添加大写字母 (A-Z)",
        "添加特殊符号 (如 !@#$%^&*)",
        "避免使用连续递增或递减的字符序列（如 abc、123）"
    ]
}
```

### GET /api/health

健康检查。返回 `{"status":"ok"}`

## 📁 项目结构

```
password-generator/
├── backend/                    # Go 版本后端
│   ├── main.go                 # HTTP 服务器 + CORS/日志中间件
│   ├── handler/handler.go      # API 请求/响应处理
│   ├── generator/generator.go  # crypto/rand 密码生成 + Fisher-Yates 洗牌
│   ├── strength/strength.go    # 多维度密码强度分析算法
│   └── go.mod
├── backend-js/                 # Node.js 版本后端
│   ├── server.js               # HTTP 服务器 + 静态文件托管 + API 路由
│   ├── generator.js            # crypto 模块密码生成
│   └── strength.js             # 密码强度分析算法
├── frontend/
│   └── index.html              # React 18 + Tailwind CSS 单页应用
├── start.bat                   # Windows 启动脚本
├── start.sh                    # Linux/macOS 启动脚本
├── .gitignore
├── README.md
└── CLAUDE.md                   # Claude Code 开发者指引
```

## 🔬 强度算法说明

评分采用加权多维度模型：

| 维度 | 权重 | 分析内容 |
|---|---|---|
| 长度 | 25% | 按长度分阶梯评分（6以下→25, 20以上→100） |
| 字符多样性 | 30% | 检测大小写/数字/符号，评估分布均匀性 |
| 信息熵 | 30% | 基于字符池大小和长度计算 `L × log₂(N)` |
| 模式惩罚 | 15% | 重复字符、递增/递减序列、键盘模式、常见弱密码黑名单 |

## 🌐 在线演示

> *部署后更新此链接*

---

📝 **License**: MIT
