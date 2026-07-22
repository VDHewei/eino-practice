# Day 07: Chain 编排入门

## 学习目标
掌握 Chain（链式编排），将多个组件串联为管道。

## 代码说明
1. 简单 Chain：PromptTemplate → ChatModel
2. Chain + Lambda：添加后处理节点
3. Chain + Branch：条件分支选择不同路径
4. 摘要链：完整的数据处理管道

## 验证方法
```bash
go run main.go
```

### 验证标准
- 简单 Chain 输出 "Chain 输出"
- Lambda 后处理输出 "【处理后】"
- 条件分支正确路由（en→English, zh→中文）
- 摘要链输出大写格式

## 参考资源
- [编排文档](https://www.cloudwego.io/zh/docs/eino/overview/compose/)
- [Chain 示例](https://github.com/cloudwego/eino-examples/tree/main/compose/chain)
