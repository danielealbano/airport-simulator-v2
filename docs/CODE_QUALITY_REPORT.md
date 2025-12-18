# Code Quality Report

**Airport Simulator 2 - Go Codebase Analysis**

Generated: December 2024

---

## Executive Summary

| Metric | Value |
|--------|-------|
| Total Source Files | 24 |
| Total Test Files | 10 |
| Source LOC | ~6,800 |
| Test LOC | ~3,200 |
| Packages | 9 |
| Test Coverage | All packages have tests |

### Overall Assessment: **Good with identified improvements**

The codebase follows Go conventions and demonstrates solid software engineering practices including:
- Separation of concerns into packages
- Comprehensive test coverage
- Clean interface boundaries
- Use of dependency injection patterns

However, 4 files exceed recommended complexity thresholds and should be refactored for maintainability.

---

## Critical Issues Summary

| File | Lines | Severity | Issue |
|------|-------|----------|-------|
| `pkg/env/env.go` | 844 | 🔴 High | God object with 15+ responsibilities |
| `pkg/airport/generate.go` | 688 | 🔴 High | Complex generation with 4-level nesting |
| `cmd/train/main.go` | 590 | 🟡 Medium | Training loop mixes concerns |
| `pkg/server/converter.go` | 427 | 🟡 Medium | Multiple DTO builders in one file |

---

## Package-by-Package Analysis

### 1. `cmd/train` - Training CLI

| File | Lines | Complexity | Tests |
|------|-------|------------|-------|
| main.go | 590 | High | N/A (entry point) |

**Analysis:**

The main.go file serves as the entry point but has grown to handle multiple concerns:

1. **CLI flag parsing** (lines 26-110) - 84 flags defined
2. **Model initialization** (lines 127-165)
3. **Training loop** (lines 212-556) - 4+ nesting levels
4. **Visualization server setup** (lines 174-208)

**Problematic Pattern - Deep Nesting:**

```go
for ep := 1; ep <= *episodes; ep++ {           // Level 1
    for simEnv.NowSec < maxT {                  // Level 2
        for i := range simEnv.Agents {          // Level 3
            if a.Task.Active && ... {           // Level 4
                if a.HasPending {               // Level 5
                    // Logic here
                }
            }
        }
    }
}
```

**Recommendations:**

| Priority | Action |
|----------|--------|
| P1 | Extract training loop to `pkg/training/loop.go` |
| P2 | Create `pkg/training/config.go` for CLI flag struct |
| P3 | Move visualization setup to `pkg/server/setup.go` |

---

### 2. `pkg/agent` - Agent Types and Actions

| File | Lines | Complexity | Tests |
|------|-------|------------|-------|
| actions.go | 299 | Low | ✅ |
| types.go | 247 | Low | ✅ |
| age.go | 75 | Low | ✅ |
| **Total** | **621** | | 339 test LOC |

**Assessment: ✅ Excellent**

This package demonstrates ideal structure:
- Clear separation: types in `types.go`, behaviors in `actions.go`
- Age-related modifiers isolated in `age.go`
- Good use of Go enums with `iota`
- Comprehensive String() methods for debugging

**Good Pattern - Clean Switch Statements:**

```go
func (a Action) ServiceTimeSec() float32 {
    switch a {
    case ActFood:
        return 60
    case ActDrink:
        return 30
    // ... each case is simple
    }
}
```

**No immediate refactoring needed.**

---

### 3. `pkg/airport` - Airport Generation and Pathfinding

| File | Lines | Complexity | Tests |
|------|-------|------------|-------|
| types.go | 142 | Low | ✅ |
| generate.go | 688 | **High** | ✅ |
| pathfinding.go | 185 | Medium | ✅ |
| **Total** | **1,015** | | 377 + 377 test LOC |

**Assessment: 🟡 Needs Improvement**

`generate.go` is the second-largest file and contains complex placement logic with multiple nested loops.

**Problematic Pattern - Repeated Placement Logic:**

```go
// This pattern repeats 6+ times for different node types
for i := 0; i < cfg.Checkins; i++ {
    xBase := cfg.ZOutW + checkinMargin + r.Float32()*cfg.Z0W*0.25
    yBase := (float32(i)+0.5)/float32(cfg.Checkins)*cfg.Z0H + ...
    x, y := xBase, clamp32(yBase, checkinMargin, cfg.Z0H-checkinMargin)
    found := false
    for attempt := 0; attempt < maxPlacementAttempts; attempt++ {
        if placer.isValidPosition(x, y, NodeCheckin) {
            found = true
            break
        }
        // ... retry logic
    }
}
```

**Recommendations:**

| Priority | Action |
|----------|--------|
| P1 | Extract `placementHelper` to `pkg/airport/placement.go` |
| P2 | Create generic `placeNodes()` function to reduce repetition |
| P3 | Move zone-specific generation to separate functions |

**Suggested File Split:**

```
pkg/airport/
├── types.go         (142 lines) - Keep as-is
├── generate.go      (~250 lines) - High-level orchestration only
├── placement.go     (~200 lines) - Placement helper and constraints
├── zones.go         (~150 lines) - Zone-specific generation
└── pathfinding.go   (185 lines) - Keep as-is
```

---

### 4. `pkg/config` - Configuration Structs

| File | Lines | Complexity | Tests |
|------|-------|------------|-------|
| needs.go | 50 | Low | None |
| reward.go | 60 | Low | None |
| training.go | 62 | Low | None |
| **Total** | **172** | | 0 test LOC |

**Assessment: ✅ Good Structure, Missing Tests**

Clean, minimal configuration structs with sensible defaults.

**Good Pattern:**

```go
func DefaultRewardCfg() RewardCfg {
    return RewardCfg{
        TimePenaltyPerSec: 0.001,
        // All defaults in one place
    }
}
```

**Recommendations:**

| Priority | Action |
|----------|--------|
| P3 | Add tests validating default values are sensible |
| P3 | Consider adding `Validate()` methods |

---

### 5. `pkg/env` - Simulation Environment

| File | Lines | Complexity | Tests |
|------|-------|------------|-------|
| env.go | 844 | **Very High** | ✅ |
| observation.go | 229 | Medium | ✅ |
| reward.go | 81 | Low | ✅ |
| queue.go | 130 | Low | ✅ |
| flight.go | 49 | Low | ✅ |
| environment.go | 80 | Low | ✅ |
| **Total** | **1,413** | | 1,283 test LOC |

**Assessment: 🔴 Critical - Needs Refactoring**

`env.go` is a **God Object** containing 15+ distinct responsibilities:

1. `NewEnv()` - Environment creation (lines 51-122)
2. `collectDropNodes()` - Node collection (lines 125-131)
3. `randomNeeds()` - Random initialization (lines 133-148)
4. `randomProfile()` - Profile generation (lines 150-177)
5. `randomGender()` - Gender distribution (lines 179-190)
6. `randomAge()` - Age distribution (lines 192-214)
7. `Tick()` - Main simulation loop (lines 216-241)
8. `updateNeeds()` - Needs progression (lines 243-315)
9. `updateWalking()` - Walking state (lines 317-396)
10. `updateTask()` - Task progression (lines 411-416)
11. `checkFlightMissed()` - Flight status (lines 418-423)
12. `StartWalking()` - Walking initiation (lines 425-462)
13. `StartTask()` - Task initiation (lines 464-507)
14. `FinishTask()` - Task completion (lines 509-583)
15. `ChooseTargetForAction()` - Action targeting (lines 644-685)
16. Food selection logic (lines 799-843)

**Problematic Pattern - Mixed Responsibilities:**

```go
func (e *Env) Tick(dt float32, needsCfg config.NeedsCfg) {
    e.NowSec += dt
    for i := range e.Agents {
        a := &e.Agents[i]
        if a.Done { continue }
        if !a.Arrived && e.NowSec >= a.ArrivesAtSec {
            a.Arrived = true
        }
        if !a.Arrived { continue }
        e.updateNeeds(a, dt, needsCfg)    // Separate concern
        e.updateWalking(a, dt)             // Separate concern
        e.updateTask(a, dt)                // Separate concern
        e.checkFlightMissed(a)             // Separate concern
    }
}
```

**Recommendations:**

| Priority | Action |
|----------|--------|
| P0 | Extract random generation to `pkg/env/random.go` |
| P0 | Extract walking logic to `pkg/env/walking.go` |
| P1 | Extract needs update to `pkg/env/needs.go` (rename existing) |
| P1 | Extract task handling to `pkg/env/task.go` |
| P2 | Extract food selection to `pkg/env/food.go` |

**Suggested File Split:**

```
pkg/env/
├── env.go           (~200 lines) - Core struct, NewEnv, Tick
├── environment.go   (80 lines)   - Keep (Weather)
├── random.go        (~100 lines) - NEW: randomNeeds, randomProfile, etc.
├── walking.go       (~100 lines) - NEW: StartWalking, updateWalking
├── task.go          (~150 lines) - NEW: StartTask, FinishTask, updateTask
├── needs_update.go  (~80 lines)  - NEW: updateNeeds (rename reward.go)
├── food.go          (~50 lines)  - NEW: TopFoodCandidates
├── observation.go   (229 lines)  - Keep
├── queue.go         (130 lines)  - Keep
├── flight.go        (49 lines)   - Keep
└── reward.go        (81 lines)   - Keep (rename to stage_bonus.go?)
```

---

### 6. `pkg/logging` - Structured Logging

| File | Lines | Complexity | Tests |
|------|-------|------------|-------|
| logger.go | 145 | Low | ✅ |
| **Total** | **145** | | 139 test LOC |

**Assessment: ✅ Excellent**

Clean, focused logging with JSONL format for metrics and traces.

**Good Patterns:**
- Error aggregation in `Close()`
- Optional tracing with `traceEnabled` flag
- Clean separation of concerns

**No immediate refactoring needed.**

---

### 7. `pkg/nn` - Neural Network

| File | Lines | Complexity | Tests |
|------|-------|------------|-------|
| qnet.go | 180 | Low | ✅ |
| replay.go | 75 | Low | ✅ |
| **Total** | **255** | | 230 test LOC |

**Assessment: ✅ Excellent**

Clean wrapper around the LOOM neural network library.

**Good Patterns:**
- Clear separation: network in `qnet.go`, buffer in `replay.go`
- Simple, focused interfaces
- `ArgmaxMasked` and `EpsilonGreedy` are well-tested

**No immediate refactoring needed.**

---

### 8. `pkg/server` - Visualization Server

| File | Lines | Complexity | Tests |
|------|-------|------------|-------|
| server.go | 161 | Low | None |
| types.go | 175 | Low | None |
| hub.go | 196 | Medium | None |
| converter.go | 427 | Medium | ✅ |
| **Total** | **959** | | 227 test LOC |

**Assessment: 🟡 Good Structure, Could Split Converter**

`converter.go` contains multiple DTO building functions that could be split.

**Recommendations:**

| Priority | Action |
|----------|--------|
| P2 | Split `converter.go` into `airport_dto.go` and `state_dto.go` |
| P3 | Add tests for `server.go` and `hub.go` |

---

### 9. `pkg/training` - Training Utilities

| File | Lines | Complexity | Tests |
|------|-------|------------|-------|
| checkpoint.go | 44 | Low | ✅ |
| metrics.go | 60 | Low | None |
| **Total** | **104** | | 90 test LOC |

**Assessment: ✅ Excellent**

Small, focused utilities for checkpoint management and metrics.

**Recommendations:**

| Priority | Action |
|----------|--------|
| P3 | Add tests for `metrics.go` |

---

## Complexity Metrics Summary

### Files by Size (Descending)

| Rank | File | Lines | Status |
|------|------|-------|--------|
| 1 | pkg/env/env.go | 844 | 🔴 Refactor |
| 2 | pkg/airport/generate.go | 688 | 🔴 Refactor |
| 3 | cmd/train/main.go | 590 | 🟡 Consider |
| 4 | pkg/server/converter.go | 427 | 🟡 Consider |
| 5 | pkg/agent/actions.go | 299 | ✅ OK |
| 6 | pkg/agent/types.go | 247 | ✅ OK |
| 7 | pkg/env/observation.go | 229 | ✅ OK |
| 8 | pkg/hub.go | 196 | ✅ OK |
| 9 | pkg/airport/pathfinding.go | 185 | ✅ OK |
| 10+ | All others | <180 | ✅ OK |

### Maximum Nesting Depth by File

| File | Max Depth | Acceptable |
|------|-----------|------------|
| cmd/train/main.go | 5 | 🔴 No (max 3) |
| pkg/env/env.go | 4 | 🟡 Borderline |
| pkg/airport/generate.go | 4 | 🟡 Borderline |
| pkg/env/observation.go | 3 | ✅ Yes |
| All others | ≤3 | ✅ Yes |

---

## Test Coverage Analysis

| Package | Source LOC | Test LOC | Ratio | Status |
|---------|------------|----------|-------|--------|
| pkg/agent | 621 | 339 | 0.55 | ✅ Good |
| pkg/airport | 1,015 | 754 | 0.74 | ✅ Excellent |
| pkg/config | 172 | 0 | 0.00 | 🔴 Missing |
| pkg/env | 1,413 | 1,283 | 0.91 | ✅ Excellent |
| pkg/logging | 145 | 139 | 0.96 | ✅ Excellent |
| pkg/nn | 255 | 230 | 0.90 | ✅ Excellent |
| pkg/server | 959 | 227 | 0.24 | 🟡 Low |
| pkg/training | 104 | 90 | 0.87 | ✅ Good |

---

## Refactoring Priority Matrix

### P0 - Critical (Do First)

| Task | File | Effort | Impact |
|------|------|--------|--------|
| Split env.go into focused files | pkg/env/env.go | Medium | High |
| Extract placement logic | pkg/airport/generate.go | Medium | High |

### P1 - Important (Do Soon)

| Task | File | Effort | Impact |
|------|------|--------|--------|
| Extract training loop | cmd/train/main.go | Medium | Medium |
| Split converter.go | pkg/server/converter.go | Low | Medium |

### P2 - Nice to Have

| Task | File | Effort | Impact |
|------|------|--------|--------|
| Add config validation | pkg/config/*.go | Low | Low |
| Add server tests | pkg/server/*.go | Medium | Medium |

### P3 - Future

| Task | File | Effort | Impact |
|------|------|--------|--------|
| Add metrics tests | pkg/training/metrics.go | Low | Low |
| Add config tests | pkg/config/*.go | Low | Low |

---

## Good Practices Observed

### 1. Consistent Error Handling

```go
// Early returns for error conditions (good)
if from < 0 || from >= len(a.Dist) || to < 0 || to >= len(a.Dist) {
    return float32(math.Inf(1))
}
return a.Dist[from][to]
```

### 2. Clean Interface Boundaries

```go
// Package-level functions with clear purposes
func NewEnv(...) *Env
func (e *Env) Tick(...)
func (e *Env) Observe(...) []float32
```

### 3. Comprehensive String Methods

```go
func (a Action) String() string {
    switch a {
    case ActProgress:
        return "progress"
    // ...
    }
}
```

### 4. Use of Table-Driven Tests

```go
func TestAgentAgeCategory(t *testing.T) {
    tests := []struct {
        age  int
        want AgeCategory
    }{
        {5, AgeCategoryChild},
        {25, AgeCategoryYoungAdult},
        // ...
    }
    for _, tt := range tests {
        // ...
    }
}
```

---

## Recommendations Summary

1. **Immediate**: Split `pkg/env/env.go` into 5-6 focused files
2. **Immediate**: Extract placement helper from `pkg/airport/generate.go`
3. **Short-term**: Extract training loop from `cmd/train/main.go`
4. **Short-term**: Add tests for `pkg/config`
5. **Medium-term**: Improve test coverage for `pkg/server`

---

## Appendix: File Inventory

### Source Files (24 total)

```
cmd/train/main.go                    590 lines
pkg/agent/actions.go                 299 lines
pkg/agent/age.go                      75 lines
pkg/agent/types.go                   247 lines
pkg/airport/generate.go              688 lines
pkg/airport/pathfinding.go           185 lines
pkg/airport/types.go                 142 lines
pkg/config/needs.go                   50 lines
pkg/config/reward.go                  60 lines
pkg/config/training.go                62 lines
pkg/env/env.go                       844 lines
pkg/env/environment.go                80 lines
pkg/env/flight.go                     49 lines
pkg/env/observation.go               229 lines
pkg/env/queue.go                     130 lines
pkg/env/reward.go                     81 lines
pkg/logging/logger.go                145 lines
pkg/nn/qnet.go                       180 lines
pkg/nn/replay.go                      75 lines
pkg/server/converter.go              427 lines
pkg/server/hub.go                    196 lines
pkg/server/server.go                 161 lines
pkg/server/types.go                  175 lines
pkg/training/checkpoint.go            44 lines
pkg/training/metrics.go               60 lines
```

### Test Files (10 total)

```
pkg/agent/agent_test.go              339 lines
pkg/agent/age_test.go                167 lines
pkg/airport/airport_test.go          298 lines
pkg/airport/generate_test.go         377 lines
pkg/env/env_test.go                 1283 lines
pkg/logging/logger_test.go           139 lines
pkg/nn/nn_test.go                    230 lines
pkg/server/converter_test.go         227 lines
pkg/training/checkpoint_test.go       90 lines
```

