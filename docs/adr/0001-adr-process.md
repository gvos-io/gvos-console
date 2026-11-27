# ADR-0001：架构决策记录制度

**状态**：已接受（2026-11-26）

## 背景

gvos-console 处于初步开发与设计阶段。产品命名、与 gvos-core 的领域划分、是否拆分多个后台等决策若只散落在对话与 PRD 段落中，后续实现与智能体容易漂移。需要与 gvos-core 的 `docs/adr/` 制度对齐，把「为什么这么定」固化下来。

## 决定

建立本仓 `docs/adr/`：

- 编号递增（ADR-0001 起），文件名 `NNNN-slug.md`
- 字段：状态（已接受 / 已否决 / 被取代）、日期、背景、备选项、决定、后果
- [PRD](../PRD.md) / [AGENTS.md](../../AGENTS.md) / [data-model](../data-model.md) **只引 ADR 编号**，不复制长文，避免双源漂移
- 被取代的 ADR 改状态为「被取代」，不删除

上游控制面的 ADR 仍在 `../gvos-core/docs/adr/`；本目录只记录 **console 产品与人机面** 决策。跨仓边界以本仓 ADR-0002 为权威表述，core 侧通过链接引用。

## 后果

- 重大边界可评审、可追溯
- 实现与 FR 仍归 functional-spec / tech-design；ADR 不替代规格，只定原则
