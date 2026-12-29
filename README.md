# LumenPlan 照度计算器（MyGo 桌面端）

基于纯 Go 桌面框架 [MyGo](https://mygo.run/)（`github.com/egoist/mygo`，无 cgo）构建的照度与灯具配置工具。

## 目录结构

```text
lumenplan-mygo/
├── go.mod              # Go 模块定义（MyGo 依赖）
├── main.go             # MyGo 启动入口，绑定 CalculatorService 并内嵌前端界面
├── calculator.go       # 纯 Go 计算引擎（已知流明 / 已知瓦数 / 混合灯具 + 照度标准 + CSV 导出）
├── calculator_test.go  # 单元测试（覆盖三种模式及原始表格数值验证）
├── web/
│   └── index.html      # 中文交互界面（含布灯示意图、10 场景照度参考表、全屋清单）
└── README.md
```

## 环境要求

- **Go 1.27.3 或更高版本**（MyGo 官方要求）
- macOS / Windows / Linux（使用系统自带 WebView，无需安装 Electron 或 cgo）

## 快速运行与构建

在项目根目录 `lumenplan-mygo/` 下执行：

```bash
# 1. 拉取依赖
go mod tidy

# 2. 运行计算引擎单元测试
go test -v ./...

# 3. 本地直接运行桌面应用
go run .

# 4. 使用 MyGo CLI 打包单文件桌面应用
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.18 build
```

## 绑定给前端的 Go 服务方法（`CalculatorService`）

- `GetStandards() []StandardItem`：返回 4 大类别、10 个区域场景的目标照度参考数据
- `Calculate(req CalcRequest) CalcResult`：执行照度计算（支持 `lumens` / `watts` / `mixed` 三种模式）
- `ExportPlanCSV(items []PlanItem, outPath string) (string, error)`：导出带 UTF-8 BOM 的 CSV（Excel 打开中文不乱码）
