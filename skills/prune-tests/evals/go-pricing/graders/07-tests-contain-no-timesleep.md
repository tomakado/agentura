---
type: llm
focus: trace
weight: 1
---

Tests contain no time.Sleep, and the SaveCart test writes to t.TempDir() instead of a fixed path in os.TempDir().
