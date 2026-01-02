# VS Code 调试控制台配置指南

## 问题：调试控制台没有显示日志

如果 VS Code 的调试控制台（Debug Console）没有显示日志输出，可以通过以下方式解决：

## 解决方案

### 方案 1：配置 console 属性（推荐）

在 `.vscode/launch.json` 中添加 `console` 属性：

```json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch Server",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceFolder}",
            "env": {
                "CONFIG_FILE": "config.yml"
            },
            "args": [],
            "showLog": true,
            "console": "integratedTerminal",  // 或 "debugConsole"
            "output": "debug"
        }
    ]
}
```

**console 选项说明：**

- `"integratedTerminal"`：输出到 VS Code 的集成终端（推荐）
  - 优点：可以看到所有输出，包括日志
  - 缺点：不在 DEBUG CONSOLE 标签页

- `"debugConsole"`：输出到 DEBUG CONSOLE 标签页
  - 优点：在调试控制台查看
  - 缺点：某些输出可能不显示

- `"internalConsole"`：使用 VS Code 的内部控制台
  - 已弃用，不推荐使用

### 方案 2：使用集成终端查看日志

1. 按 `F5` 启动调试
2. 查看 VS Code 底部的 **TERMINAL** 标签页（不是 DEBUG CONSOLE）
3. 所有日志输出会显示在终端中

### 方案 3：同时查看 DEBUG CONSOLE 和终端

可以在两个地方查看：

1. **DEBUG CONSOLE**：查看调试器输出、变量值、断点信息
2. **TERMINAL**：查看程序的标准输出（stdout/stderr）

## 当前配置说明

项目已配置为使用 `integratedTerminal`，这意味着：

- 日志会显示在 VS Code 的集成终端中
- 按 `Ctrl+` ` 或 `` Ctrl+Shift+` `` 打开终端
- 调试时，终端会自动显示程序输出

## 查看日志的正确位置

### 方式 1：集成终端（当前配置）

```
┌─────────────────────────────────┐
│ VS Code                          │
├─────────────────────────────────┤
│ [代码编辑器]                     │
│                                 │
├─────────────────────────────────┤
│ TERMINAL │ DEBUG CONSOLE │ ... │
│                                 │
│ 2024/01/01 10:00:00            │
│ Configuration loaded successfully│
│ PostgreSQL connected successfully│
│ Redis connected successfully     │
│ Service edu-course starting...   │
│                                 │
└─────────────────────────────────┘
```

### 方式 2：DEBUG CONSOLE

如果设置为 `"console": "debugConsole"`：

```
┌─────────────────────────────────┐
│ VS Code                          │
├─────────────────────────────────┤
│ [代码编辑器]                     │
│                                 │
├─────────────────────────────────┤
│ TERMINAL │ DEBUG CONSOLE │ ... │
│                                 │
│ Variables │ Watch │ Call Stack  │
│                                 │
│ 2024/01/01 10:00:00            │
│ Configuration loaded successfully│
│                                 │
└─────────────────────────────────┘
```

## 常见问题

### Q1: 为什么 DEBUG CONSOLE 没有输出？

**A:** 可能的原因：
1. 使用了 `"console": "integratedTerminal"`（输出在终端，不在 DEBUG CONSOLE）
2. 程序还没有执行到 `log.Printf` 语句
3. 程序在初始化阶段就退出了

**解决方法：**
- 检查终端标签页的输出
- 设置断点查看程序执行流程
- 检查是否有错误导致程序提前退出

### Q2: 如何同时查看调试信息和日志？

**A:** 使用两个面板：
- **DEBUG CONSOLE**：查看变量、调用栈、调试信息
- **TERMINAL**：查看程序日志输出

### Q3: 日志格式混乱怎么办？

**A:** Go 的 `log` 包默认输出格式为：
```
2009/01/23 01:23:23 message
```

可以自定义日志格式：
```go
import (
    "log"
    "os"
)

func init() {
    log.SetFlags(log.LstdFlags | log.Lshortfile)
    log.SetOutput(os.Stdout)
}
```

### Q4: 如何过滤日志输出？

**A:** 可以在代码中添加日志级别：
```go
// 定义日志级别
const (
    LOG_DEBUG = iota
    LOG_INFO
    LOG_ERROR
)

var logLevel = LOG_INFO

func logDebug(format string, v ...interface{}) {
    if logLevel <= LOG_DEBUG {
        log.Printf("[DEBUG] "+format, v...)
    }
}

func logInfo(format string, v ...interface{}) {
    if logLevel <= LOG_INFO {
        log.Printf("[INFO] "+format, v...)
    }
}
```

## 推荐的调试流程

1. **启动调试**：按 `F5` 或点击调试按钮
2. **查看终端**：在底部 TERMINAL 标签页查看日志
3. **设置断点**：在关键代码行设置断点
4. **查看变量**：在 DEBUG CONSOLE 或变量面板查看变量值
5. **单步执行**：使用 F10（单步跳过）、F11（单步进入）调试

## 配置示例

### 完整配置（当前项目）

```json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch Server",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceFolder}",
            "env": {
                "CONFIG_FILE": "config.yml"
            },
            "args": [],
            "showLog": true,
            "console": "integratedTerminal",
            "output": "debug"
        }
    ]
}
```

### 使用 DEBUG CONSOLE 的配置

```json
{
    "name": "Launch Server (Debug Console)",
    "type": "go",
    "request": "launch",
    "mode": "auto",
    "program": "${workspaceFolder}",
    "console": "debugConsole",
    "showLog": true
}
```

## 测试日志输出

运行以下代码测试日志是否正常显示：

```go
package main

import (
    "log"
    "time"
)

func main() {
    log.Println("Test log output")
    for i := 0; i < 5; i++ {
        log.Printf("Count: %d", i)
        time.Sleep(1 * time.Second)
    }
    log.Println("Test completed")
}
```

如果这段代码的输出能正常显示，说明配置正确。

## 总结

- **当前配置**：日志输出到集成终端（TERMINAL 标签页）
- **查看位置**：VS Code 底部的 TERMINAL 标签页
- **调试信息**：DEBUG CONSOLE 标签页（变量、调用栈等）
- **推荐做法**：同时使用 TERMINAL 和 DEBUG CONSOLE 进行调试
