# 密码生成器 & 强度检测

一个功能丰富的随机密码生成器 Web 应用，同时包含密码强度检测功能。前后端分离架构。

## 技术栈

- **后端**: Node.js 24+（标准库，零依赖）或 Go 1.21+
- **前端**: React 18 + Tailwind CSS（CDN 引入）
- 所有计算在内存中完成，无需数据库

## 快速启动

### 前置条件

- Node.js 24+ 已安装（或 Go 1.21+），`start.bat`/`start.sh` 会自动选择

### Windows

双击运行 `start.bat`

### Linux / macOS

```bash
chmod +x start.sh
./start.sh
```

### 手动启动

```bash
# Node.js 后端（推荐，零依赖）
cd backend-js && node server.js

# 或者 Go 后端
cd backend && go run main.go

# 然后在浏览器中打开
# frontend/index.html
```

## API 接口

### POST /api/generate

生成随机密码。

**请求体:**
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

**响应:**
```json
{
    "password": "xK9#mP2$vL7@nQ4!",
    "entropy": 94.2
}
```

### POST /api/check-strength

检测密码强度。

**请求体:**
```json
{
    "password": "mypassword123"
}
```

**响应:**
```json
{
    "score": 45,
    "level": "中",
    "entropy": 52.3,
    "suggestions": ["建议将密码长度增加到至少12个字符", "添加大写字母 (A-Z)", "添加特殊符号"]
}
```

### GET /api/health

健康检查。

## 项目结构

```
password-generator/
├── backend/              # Go 版本后端
│   ├── main.go           # HTTP 服务器入口
│   ├── handler/          # API 请求处理器
│   ├── generator/        # 密码生成逻辑（crypto/rand）
│   ├── strength/         # 密码强度分析算法
│   └── go.mod
├── backend-js/           # Node.js 版本后端（当前可用）
│   ├── server.js         # HTTP 服务器 + 路由
│   ├── generator.js      # 密码生成逻辑（crypto 模块）
│   └── strength.js       # 密码强度分析算法
├── frontend/
│   └── index.html        # React + Tailwind 单页应用
├── start.bat / start.sh  # 跨平台启动脚本
├── README.md
└── CLAUDE.md
```

Go 和 Node.js 两个后端提供完全相同的 API，前端无需任何修改即可切换。

## 核心功能

### 密码生成
- 可设置长度 8-32 位
- 选择包含的字符类型：大写、小写、数字、特殊符号
- 可排除易混淆字符（0O1lI）
- 使用加密级随机数（crypto/rand 或 crypto.randomInt）
- 一键复制到剪贴板
- 最近 10 条生成历史（localStorage）

### 密码强度检测
- 多维度分析：长度 + 字符多样性 + 信息熵 + 模式惩罚
- 0-100 分科学评分，权重 25%/30%/30%/15%
- 颜色标识等级：极弱/弱/中/强/极强
- 检测重复、序列、键盘模式、常见弱密码
- 提供具体改进建议

### 界面特性
- 深色/浅色主题切换（跟随系统偏好）
- 响应式设计，移动端友好
- 流畅动画效果
