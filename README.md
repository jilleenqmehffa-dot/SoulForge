# SoulForge - 个人私有化数字孪生引擎

## 项目概述

这是一个个人私有化部署的数字孪生引擎系统，旨在为个人用户提供轻量级、低资源占用的数字孪生解决方案。

## 架构概览

本项目采用轻量级事件驱动架构，结合模块化单体应用设计。核心技术栈包括：

- 时序数据存储：InfluxDB
- 元数据存储：SQLite
- 通信协议：MQTT (设备通信) 和 WebSocket (前端实时推送)
- 可视化技术：Three.js (3D), ECharts (2D)
- 部署方式：Docker Compose
- 认证方式：JWT (用户) 和 API Key (设备)

## 目录结构

```
SoulForge/
├── README.md                      # 项目说明文档
├── LICENSE                        # 许可证
├── architecture-decision-record.md # 架构决策记录
├── .gitignore                     # Git忽略规则
├── docker/
│   ├── docker-compose.yml         # Docker Compose配置文件
│   └── development/               # 开发环境Docker配置
│       └── docker-compose.yml
├── src/
│   ├── main.go                    # 主程序入口 (Go示例)
│   ├── config/
│   │   ├── config.go              # 配置管理
│   │   ├── app_config.yaml        # 应用配置文件
│   │   └── env.go                 # 环境变量处理
│   ├── core/
│   │   ├── server.go              # 服务器核心
│   │   ├── mqtt_client.go         # MQTT客户端
│   │   └── websocket.go           # WebSocket服务
│   ├── modules/
│   │   ├── device_manager/        # 设备管理模块
│   │   │   ├── device.go          # 设备结构定义
│   │   │   ├── service.go         # 设备服务逻辑
│   │   │   └── handler.go         # 设备处理器
│   │   ├── data_processor/        # 数据处理模块
│   │   │   ├── processor.go       # 数据处理逻辑
│   │   │   ├── influx_client.go   # InfluxDB客户端
│   │   │   └── sqlite_client.go   # SQLite客户端
│   │   ├── visualization/         # 可视化模块
│   │   │   ├── three_handler.go   # Three.js相关接口
│   │   │   └── echarts_data.go    # ECharts数据接口
│   │   └── rules_engine/          # 规则引擎模块
│   │       ├── rule.go            # 规则定义
│   │       ├── engine.go          # 规则引擎
│   │       └── evaluator.go       # 规则评估器
│   ├── api/
│   │   ├── auth/
│   │   │   ├── jwt_handler.go     # JWT认证处理
│   │   │   ├── middleware.go      # 认证中间件
│   │   │   └── apikey_auth.go     # API Key认证
│   │   ├── v1/                    # API V1版本
│   │   │   ├── routes.go          # V1路由定义
│   │   │   ├── device.go          # 设备API
│   │   │   ├── dashboard.go       # 仪表盘API
│   │   │   └── user.go            # 用户API
│   │   └── router.go              # 路由配置
│   ├── auth/
│   │   ├── jwt.go                 # JWT工具函数
│   │   ├── encrypt.go             # 加密解密工具
│   │   └── apikey.go              # API Key管理
│   ├── storage/
│   │   ├── sqlite.go              # SQLite操作
│   │   ├── influxdb.go            # InfluxDB操作
│   │   └── backup.go              # 备份工具
│   ├── utils/
│   │   ├── logger.go              # 日志工具
│   │   ├── helper.go              # 通用辅助函数
│   │   └── constants.go           # 常量定义
│   └── static/
│       ├── frontend/              # 前端静态文件
│       │   ├── index.html         # 前端主页面
│       │   ├── css/               # 样式文件
│       │   ├── js/                # JavaScript文件
│       │   ├── lib/               # 库文件(Three.js, ECharts)
│       │   └── assets/            # 资源文件(图标,图片)
│       └── docs/                  # 文档静态资源
├── docs/
│   ├── architecture-decision-record.md
│   ├── installation.md            # 安装指南
│   ├── configuration.md           # 配置说明
│   ├── deployment.md              # 部署指南
│   └── api-reference.md           # API参考文档
├── migrations/                    # 数据库迁移脚本
│   ├── 001_initial.sql
│   └── 002_device_data.sql
├── tests/                         # 测试文件
│   ├── unit/                      # 单元测试
│   ├── integration/               # 集成测试
│   └── fixtures/                  # 测试数据
├── tools/                         # 开发工具
│   ├── scripts/                   # 脚本工具
│   │   ├── setup_dev_env.sh       # 开发环境设置
│   │   └── deploy.sh              # 部署脚本
│   └── mock_data/                 # 模拟数据
├── go.mod                         # Go模块依赖 (示例)
├── go.sum                         # Go模块校验和 (示例)
└── Makefile                       # 构建脚本
```

## 安装说明

详细安装说明请见[docs/installation.md](docs/installation.md)

## 配置说明

请查看[config/app_config.yaml.example](config/app_config.yaml.example)中的示例配置文件，并根据您的环境进行调整。

## 技术栈说明

1. **后端**: 使用Go实现，提供REST API和WebSocket连接
2. **时序数据库**: InfluxDB，用于高效存储传感器读数等时间序列数据
3. **元数据库**: SQLite，轻量级数据库用于存储设备配置、用户信息等
4. **消息代理**: MQTT服务器(Redis/Mosquitto)，实现设备与平台间的通信
5. **前端**: 基于Web技术，使用 Three.js 实现3D可视化，ECharts 实现2D仪表盘

有关技术细节及架构决策说明，参见[架构决策记录](architecture-decision-record.md)。

## 许可证

MIT License，详见[LICENSE](LICENSE)文件。