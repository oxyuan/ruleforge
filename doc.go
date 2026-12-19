// Package ruleforge 是通用规则引擎内核 RuleForge 的模块根包，提供 Runtime、Compiled 等统一接入入口，
// 底层能力按依赖方向分布在子包中：
//
//   - rule：Token、操作符、组件、事实上下文、过程追踪与表达式树节点。
//   - condition：条件契约、基础条件、值域、比较策略与外部数据源声明。
//   - registry：条件注册表与启动期校验。
//   - engine：规则校验、表达式树编译、求值、匹配与结构化规则组。
//   - render：规则描述、Token 标注、OR 分支展开与树形输出。
//   - meta：规则配置页元数据。
package ruleforge
