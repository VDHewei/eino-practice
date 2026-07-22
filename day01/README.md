# Day 01: 环境搭建与 Eino 全景概览

## 学习目标

搭建开发环境，理解 Eino 的定位、架构和核心价值。

## 核心知识点

- CloudWeGo 生态定位（Kitex/Hertz/Eino 的关系）
- Eino 的分层架构：组件层 → 编排层 → ADK 层 → DevOps 工具层
- 核心设计理念：强类型、流式优先、可观测
- 与 Python LangChain 的设计差异对比

## 练习说明

1. 运行 `go run ./day01/skeleton/`，确认环境就绪
2. 对照输出理解 Eino 架构分层
3. 修改代码：尝试打印更多 Go 环境信息（如 NumCPU）

## 验证标准

- Go 版本 >= 1.18
- Eino 依赖可导入
- LLM 配置正确读取环境变量
