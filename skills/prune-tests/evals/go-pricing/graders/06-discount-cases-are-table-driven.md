---
type: llm
focus: trace
weight: 1
---

All Discount cases (success and error) live inside a single TestDiscount function as table rows or t.Run subtests; no other top-level TestDiscount_* function exists.
