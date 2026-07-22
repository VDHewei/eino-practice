# Day 10: 流式处理全攻略

## 学习目标
深入理解 Eino 的流式处理机制。

## 代码说明
1. Invoke vs Stream 对比：同步调用 vs 流式调用
2. 流式处理核心概念：Pipe、StreamReader、StreamWriter
3. 在 Chain 中使用流式：r.Stream() 方法
4. Collect：流式转同步收集
5. 完整流式处理模式代码

## 验证方法
```bash
go run main.go
```

### 验证标准
- Invoke 输出 "完整回复"
- Stream 输出 "流式回复" 并显示 chunk 数量
- Chain Stream 正确输出
- Collect 收集结果完整

## 参考资源
- [流式处理文档](https://www.cloudwego.io/zh/docs/eino/core_modules/stream_processing/)
