---
title: 设计
linkTitle: 设计
weight: 20
description: >-
  架构决策记录（ADR）：关键取舍、边界与被否决方案。
---

架构决策记录（Architecture Decision Record）记录"为什么这样做"，与代码同等重要。

{{< cards >}}
{{< card link="/design/adr-001/" title="ADR-001">}}不把堡垒机契约塞进底座统一信封，保护 A 层回归。{{< /card >}}
{{< card link="/design/adr-002/" title="ADR-002">}}保留参照前端的可对比性，把适配放进胶水层。{{< /card >}}
{{< card link="/design/adr-003/" title="ADR-003">}}39/52 资源组落真实表，13 组用 bastion_entities 兜底。{{< /card >}}
{{< /cards >}}
