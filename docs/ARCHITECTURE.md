# 架构图（MVP）

## 1. 总览

```
+-------------+       +------------------+
|  Operator   |  HTTP |                  |
|  Browser    | <---> |  Vue3 Frontend   |
|  (Vue3)     |       |  (Vite)          |
+-------------+       +--------+---------+
                                 |  /api
                                 v
                        +--------+---------+
                        |                  |
                        |  Hertz Backend   |
                        |  + Scheduler     |
                        |  + Store         |
                        +--------+---------+
                                 |
                                 v
                        +--------+---------+
                        |  Memory/BoltDB   |
                        +------------------+
```

## 2. 调度闭环

```
+--------+   register    +---------+
|  Edge  | ------------->|         |
|  Node  | <------------- | Control |
| Agent  |  pull task    |  Plane  |
|        | ------------->|         |
|        |   report      |         |
|        | ------------->|         |
+--------+               +----+----+
                              |
                              | stats
                              v
                         +----+----+
                         |   UI    |
                         +---------+
```

## 3. 时序：一次任务分发

```
Operator    Backend         Scheduler       Node Agent
  |            |                 |               |
  | POST /tasks|                 |               |
  |----------->|                 |               |
  |            | CreateTask      |               |
  |            |---------------->|               |
  |            |                 | tick()        |
  |            |                 | pick nodes    |
  |            |                 | write asgns   |
  |            |                 |               |
  |            |                 |               | POST /agent/pull
  |            |                 |<--------------|
  |            |                 | items[]       |
  |            |                 |--------------->|
  |            |                 |               | execute (pull/cache/serve)
  |            |                 |               |
  |            |                 |               | POST /agent/report (done)
  |            |                 |<--------------|
  |            |                 | update asgn   |
  |            |                 | task=succeeded|
  |            |                 |               |
  | GET /stats/overview          |               |
  |<-----------|                 |               |
```

## 4. 状态机

### Task
```
pending -> dispatching -> running -> succeeded
                              \-> failed
```

### Assignment
```
assigned -> pulling -> caching -> serving -> done
        \-> failed
```

### Node
```
(register) -> online
online     -> offline  (heartbeat TTL expired)
offline    -> online   (heartbeat)
any        -> banned   (manual)
```
