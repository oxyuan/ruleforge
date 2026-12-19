# RuleForge

RuleForge 是一个 Go 实现的通用规则引擎内核，提供结构化规则的表示、校验、编译、求值与多视图渲染能力。规则以 Token 序列描述，条件以自描述定义注册，调用方通过上下文注入事实数据。

## 能力

- 统一接入入口：根包提供 `Runtime`、`Compiled` 与函数式选项，封装条件注册、规则编译、匹配、数据源汇总、渲染与配置页元数据；条件侧提供 `NewEnumCondition`、`NewCodeCondition`、`NewDateCondition` 常用构造器。
- Token 列表校验：完整语法解析、括号匹配、条件与比较操作符邻接关系、条件声明的操作符白名单、枚举值域、整数与日期格式、单值操作符限制；校验错误通过 `ValidationError` 携带 Token 下标。
- 表达式树编译：校验与建树共用同一递归下降解析器，支持树到 Token 的往返序列化并移除多余括号。
- 条件求值：条件以注册表声明，比较策略由值域决定；`AND`/`OR` 支持全量求值与短路求值两种策略；求值追踪可通过 `WithTrace(false)` 关闭，开启时以文本树与结构化节点树两种形式输出。
- 匹配结果：`Result` 同时携带匹配结论、文本追踪、结构化追踪与规则错误，区分规则无效与规则未命中；支持复用已编译表达式树进行匹配。
- 数据源声明：条件声明所需 `Source`，调用方按条件码或规则文档汇总后自行预取数据；汇总前执行完整规则校验，内核不发起任何 I/O。
- 规则渲染：中文描述、Token 标注、`OR` 分支展开、图形化树输出；非法规则与超出上限的展开直接返回错误。
- 配置页元数据：输出连接符列表与条件配置链（操作符选项、输入组件、枚举选项、单位描述），未注册条件码返回错误。
- 结构化输入：`Clause`/`Group` 描述“组间 OR、组内 AND”的规则组并转换为 Token；`GroupsFromTokens` 将已有规则按 DNF 转换为规则组，配置页可直接编辑，转换数量上限 1024 并返回 `ErrTooManyGroups`。
- 规则文档与作用域：`rule.Document` 携带 schema 版本、作用域与 Token 列表；引擎提供按作用域校验、编译与匹配的入口。
- 启动期校验：条件码范围与唯一性、名称/组件/操作符/作用域/值域非空、操作符合法性与值域比较器支持能力、数据源声明、枚举选项完整性、声明条件码完备性检查。

具体条件实现、事实数据采集、规则持久化与执行调度由调用方提供。调用方通过 `registry.New` 注入条件，通过 `Context` 提供事实数据，通过 `Source` 声明外部依赖。

## 设计特点

通用规则引擎通常以文本脚本、DSL 或 JSON AST 作为规则输入。RuleForge 的设计重心集中在以下方面：

1. **Token 序列作为持久化协议**：规则以 `condition`/`operator`/`value` 三类 Token 的平铺序列存储与传输，前端配置页与后端求值共用同一份结构，无需文本语法解析与代码生成。`rule.Document` 在外层补充 schema 版本与作用域字段。
2. **条件定义同时驱动元数据与求值**：单个条件实现同时提供条件码、名称、输入组件、允许操作符、作用域、值域与取值逻辑；`meta.BuildPage` 直接由同一批描述生成前端配置项，减少配置页与求值逻辑的平行维护。
3. **单一语法解析器**：`Validate`、`Compile`、`Match` 共用递归下降解析器，语法错误在建树前统一返回，避免校验与建树各写一套规则；解析错误统一携带出错 Token 下标。
4. **注册表启动期强校验**：条件码在 `[0, 128)` 内唯一，数组寻址实现 O(1) 查找；缺少声明条件码、重复条件码、元数据缺失、操作符与值域比较器不匹配、数据源空值或重复均在构造阶段返回错误并终止。
5. **多值集合语义**：条件实际值按列表处理并去重，`EQUAL` 要求集合完全相等，`NOT_EQUAL`/`NOT_IN` 要求与期望值不相交，`IN` 要求存在交集，`>`/`≥`/`<`/`≤` 要求全部实际值满足比较。该语义直接适配一个条件对应多个实际编码的场景。
6. **可配置求值策略与树形追踪**：默认 `FullEvaluation` 对 `AND`/`OR` 两侧子树全部求值；通过 `engine.WithEvaluationMode(engine.ShortCircuitEvaluation)`（或配置字符串 `ParseEvaluationMode("short_circuit")`）可切换为短路求值，被跳过的右侧分支记录 `右侧分支短路跳过`。`engine.New` 校验求值模式取值。默认开启求值追踪，`engine.WithTrace(false)` 可跳过追踪分配，`Result.Trace` 与 `Result.TraceEntries` 保持为空。追踪以树形结构输出，节点行首标注 `✓`/`✗`，逻辑节点显示 `AND`/`OR` 并展开子树；`Trace.Entries()` 与 `Result.TraceEntries` 提供带节点类型与结论标记的结构化数据。
7. **数据源声明与懒加载配合**：条件通过 `RequiredSources` 声明外部数据源，`Registry.RequiredSources`/`Engine.RequiredSources`/`Engine.RequiredSourcesForDocument` 在规则校验通过后按引用的条件码汇总依赖集合，调用方只需预取规则实际用到的数据。
8. **值域与比较策略同源**：枚举校验、追踪文案、中文描述与树形输出均读取同一 `ValueDomain` 与 `Comparator`，避免同一比较语义在多个位置重复实现。`BaseCondition[T]` 懒加载值域并保持实例唯一，特殊语义条件可嵌入后实现自定义 `Match`。值域通过 `OperatorSupport` 与 `RawValueValidator` 向注册表与规则校验暴露操作符支持范围和原始值格式约束。

## 目录结构

```text
ruleforge/
├── doc.go                     模块根包说明
├── runtime.go                 Runtime、Compiled、Option、类型别名与统一接入方法
├── rule/                      规则协议与数据模型
│   ├── token.go               TokenKind、Token、Operator、Component、操作符集合函数、Token 构造与解析方法
│   ├── document.go            Document、SchemaVersion、版本校验
│   ├── context.go             Context 事实容器与批量构造、克隆、键枚举
│   ├── trace.go               Trace 树形求值追踪、TraceEntry 结构化输出与 JSON 序列化
│   └── node.go                Node 表达式树节点
├── condition/                 条件契约与值域比较
│   ├── condition.go           Descriptor、Condition、Definition、BaseCondition、Source、Scope
│   ├── domain.go              Domain、ValueDomain[T]、OperatorSupport、RawValueValidator、枚举/编码/日期值域
│   └── comparator.go          Comparator[T]、CodeSetComparator、DateComparator、ParseDate、CompareDates、Normalize
├── registry/                  条件注册表
│   └── registry.go            Registry 构造校验、查找、作用域过滤、数据源汇总
├── engine/                    规则运行时
│   ├── engine.go              Engine、EvaluationMode、Result、Match、MatchNode、ReferencedCodes、RequiredSources、ContainsCondition
│   ├── errors.go              ValidationError
│   ├── document.go            作用域校验、规则文档校验/编译/匹配、文档数据源汇总
│   ├── validate.go            Validate 与 ValidateValue
│   ├── node.go                递归下降解析、Compile、Tokens 序列化
│   ├── evaluator.go           Evaluate 表达式树求值
│   └── group.go               Clause、Group、TokensFromGroups、ValidateGroups
├── render/                    渲染视图
│   └── render.go              Describe、Annotate、Expand、Tree、分支上限控制
├── meta/                      配置页元数据
│   └── meta.go                Connector、Item、Config、Page、Connectors、Configs、BuildPage
└── internal/testkit/          跨包测试共用的示例条件与辅助
```

包依赖方向为：

```text
rule ← condition ← registry ← engine ← render
                    ↑            ↑
                    └── meta     └── ruleforge（根包 Runtime）
```

`rule` 不依赖其他子包；`condition` 依赖 `rule`；`registry` 依赖 `condition`；`engine` 依赖 `rule`、`condition`、`registry`；`render` 依赖 `engine`、`condition`、`rule`；`meta` 与 `registry` 同层，依赖 `rule`、`condition`、`registry`；根包 `ruleforge` 聚合以上子包提供统一接入入口。`internal/testkit` 仅被各包测试导入。

## Token 协议

Token 的 JSON 结构为 `{"kind":"condition|operator|value","value":"..."}`。条件 Token 的 `value` 为条件码；操作符 Token 的 `value` 为操作符码字符串；值 Token 的 `value` 为原始输入值，多个值以半角逗号分隔。

`rule.Document` 的 JSON 结构为 `{"version":1,"scope":"single","tokens":[...]}`。`version` 与 `rule.SchemaVersion` 不一致时校验与匹配返回版本错误；`scope` 为空时跳过作用域检查，非空时规则引用的每个条件都必须声明包含该作用域。

| 操作符码 | 符号 | 中文名称 | 类别 |
| --- | --- | --- | --- |
| 1 | `&&` | 且 | 逻辑 |
| 2 | `\|\|` | 或 | 逻辑 |
| 3 | `(` | （ | 左括号 |
| 4 | `)` | ） | 右括号 |
| 11 | `=` | 等于 | 多值比较 |
| 12 | `≠` | 不等于 | 单值比较 |
| 13 | `in` | 包含 | 多值比较 |
| 14 | `not in` | 不包含 | 多值比较 |
| 21 | `>` | 大于 | 单值比较 |
| 22 | `≥` | 大于等于 | 单值比较 |
| 23 | `<` | 小于 | 单值比较 |
| 24 | `≤` | 小于等于 | 单值比较 |

`AND`、`OR` 在同一括号层级内按自左向右结合，优先级通过括号显式表达。语法要求比较单元为“条件 比较操作符 值”，逻辑操作符两侧为完整比较单元或括号分组。单值比较操作符后禁止配置逗号分隔的多个值；比较操作符必须属于对应条件在 `Definition.Operators` 中声明的集合。

### 求值追踪

`Trace` 以树形结构输出求值链路：每个节点行首标注 `✓`/`✗`，逻辑节点显示 `AND`/`OR` 并通过树分支展开子节点，条件节点展示实际值、期望值与判定原因：

```text
✓ AND
├── ✓ 标签 等于 [1]: 实际=[1], 期望=[1] (集合完全相等)
└── ✓ 状态 等于 [2]: 实际=[2], 期望=[2] (集合完全相等)
```

逻辑节点通过 `Trace.BeginGroup`/`EndGroup` 组织子树，条件实现通过 `Trace.AppendResult` 记录叶子结论。比较失败时附带原因，例如 `(实际值为空)`、`(存在交集: 1)`、`(4 <= 5)`。规则校验失败与表达式树构建失败同样写入 `Result.Trace` 与 `Result.Err`。

短路模式下，`AND` 左分支为假或 `OR` 左分支为真时，右侧分支以树节点形式记录 `右侧分支短路跳过`：

```text
✓ OR
├── ✓ 状态 等于 [2]: 实际=[2], 期望=[2] (集合完全相等)
└── 右侧分支短路跳过
```

`Trace.Entries()` 返回 `[]TraceEntry`，节点包含 `kind`（`group`/`condition`/`note`）、`message`、`passed` 与 `children`；`json.Marshal(trace)` 与 `Result.TraceEntries` 输出同一结构。`Trace` 方法支持 nil 接收者，`Evaluate` 传入 nil Trace 时跳过追踪记录；`engine.WithTrace(false)` 下匹配过程不创建 Trace，失败原因通过 `Result.Err` 返回。

### 错误判定

- 规则校验错误可通过 `errors.As(err, *engine.ValidationError)` 获取 `TokenIndex`（从 0 开始，整体规则错误为 -1）与 `Message`。
- 规则文档版本错误可通过 `errors.Is(err, rule.ErrUnsupportedVersion)` 判断。
- OR 分支展开超限可通过 `errors.Is(err, render.ErrTooManyBranches)` 判断。
- `Result.Err` 区分规则/上下文错误与正常未命中；`Match`、`MatchNode`、`MatchDocument` 失败时返回错误描述。

## 最简接入

```go
import (
    "github.com/oxyuan/ruleforge"
    "github.com/oxyuan/ruleforge/condition"
    "github.com/oxyuan/ruleforge/rule"
)

level := condition.NewEnumCondition(
    ruleforge.Definition{
        Code:      1,
        Label:     "等级",
        Component: rule.ComponentSelect,
        Operators: rule.MembershipOperators(),
        Scopes:    condition.NewScopeSet("order"),
    },
    []condition.Option{
        {Value: "1", Label: "标准"},
        {Value: "2", Label: "高级"},
    },
    "levels",
)

runtime, err := ruleforge.New(level)
if err != nil {
    return err
}
// 需要开关时使用 NewWith：
// runtime, err = ruleforge.NewWith([]ruleforge.Condition{level}, ruleforge.WithShortCircuit(), ruleforge.WithTrace(false))

compiled, err := runtime.Compile(rule.NewComparisonTokens(1, rule.OpEqual, "2"))
if err != nil {
    return err
}
result := compiled.Match(rule.NewContext().Set("levels", []int{2}))
// result.Err == nil && result.Matched == true
// compiled.Describe() == "等级 = '高级'"
// compiled.Sources() 为该规则声明的数据源列表
// compiled.Expand() / compiled.Tree() 直接返回渲染结果或错误
```

`Runtime` 同时提供 `Validate`、`Compile`、`Match`、`RequiredSources`、`Expand`、`Tree`、`GroupsFromTokens`、`Page`、`PageForScope` 等方法；规则文档场景使用 `CompileDocument`、`MatchDocument`、`RequiredSourcesForDocument`。配置页编辑已有规则时可调用 `GroupsFromTokens` 转为 `Clause`/`Group` 结构。

## 快速开始

```go
import (
    "github.com/oxyuan/ruleforge/condition"
    "github.com/oxyuan/ruleforge/engine"
    "github.com/oxyuan/ruleforge/registry"
    "github.com/oxyuan/ruleforge/render"
    "github.com/oxyuan/ruleforge/rule"
)

levelCondition := condition.NewBaseCondition[int](
    condition.Definition{
        Code:      1,
        Label:     "等级",
        Component: rule.ComponentSelect,
        Operators: rule.MembershipOperators(),
        Scopes:    condition.NewScopeSet("order"),
    },
    func() *condition.ValueDomain[int] {
        return condition.EnumDomain([]condition.Option{
            {Value: "1", Label: "标准"},
            {Value: "2", Label: "高级"},
        })
    },
    func(ctx *rule.Context) []int { return ctx.Ints("levels") },
)
reg, err := registry.New(levelCondition)
if err != nil {
    return err
}
eng, err := engine.New(reg)
if err != nil {
    return err
}
// 切换为短路求值：engine.New(reg, engine.WithEvaluationMode(engine.ShortCircuitEvaluation))
// 关闭求值追踪：engine.New(reg, engine.WithTrace(false))

tokens := []rule.Token{
    rule.NewConditionToken(1),
    rule.NewOperatorToken(rule.OpEqual),
    rule.NewValueToken("2"),
}
result := eng.Match(tokens, rule.NewContext().Set("levels", []int{2}))
// result.Err == nil && result.Matched == true
// result.Trace == "✓ 等级 等于 [2]: 实际=[2], 期望=[2] (集合完全相等)\n"
// result.TraceEntries 为结构化节点树
description := render.Describe(eng, tokens) // "等级 = '高级'"
```

完整可执行示例见 `engine/example_test.go`。

## 接入流程

```go
// 1. 启动期注册条件并应用开关
runtime, err := ruleforge.NewWith(conditions,
    ruleforge.WithShortCircuit(), // 默认 FullEvaluation
    ruleforge.WithTrace(false),   // 默认开启求值追踪
)
if err != nil {
    return err
}

// 2. 解析持久化的规则文档，按作用域校验并编译后缓存 Compiled
var doc rule.Document
if err := json.Unmarshal(storedJSON, &doc); err != nil {
    return err
}
compiled, err := runtime.CompileDocument(doc)
if err != nil {
    return err
}

// 3. 按文档引用的条件汇总数据源，预取后装配 Context
sources, err := runtime.RequiredSourcesForDocument(doc)
if err != nil {
    return err
}
context := rule.NewContextWith(loadFacts(sources))

// 4. 使用已编译规则匹配
result := compiled.Match(context)
if result.Err != nil {
    return result.Err
}

// 5. 配置页元数据、规则描述、OR 展开与规则组反解
page, err := runtime.PageForScope("order")
description := compiled.Describe()
expanded, err := compiled.Expand()
tree, err := compiled.Tree()
groups, err := runtime.GroupsFromTokens(doc.Tokens)
```

## 测试

```bash
go test -race -cover ./...
go test ./engine -run=^$ -fuzz=FuzzValidateAndCompile -fuzztime=10s
go test ./engine -run=^$ -bench=. -benchmem
```

测试全部采用集成方式，使用真实条件实现与注册表覆盖根包 Runtime 接入流程、注册表校验、规则校验与错误下标、建树往返、集合与日期比较、特殊语义条件、全量求值与短路求值追踪、追踪开关、结构化追踪 JSON、已编译节点匹配、规则文档与作用域校验、数据源汇总、渲染、元数据、规则组正反向转换与并发匹配。解析器同时提供模糊测试与序列化幂等性检查。
