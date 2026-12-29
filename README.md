# LumenPlan 照度计算器（MyGo 桌面端）

基于纯 Go 桌面框架 [MyGo](https://mygo.run/)（`github.com/egoist/mygo`，无 cgo）构建的照度与灯具配置工具：输入房间面积与目标照度，即可估算所需总光通量、灯具数量、实际照度、功率密度（LPD）与年用电成本，并可保存全屋清单、导出 CSV。

## 功能

- **三种计算模式**
  - `lumens`（已知灯具流明）：按单灯流明向上取整计算灯具数量，并按假定光效估算单灯瓦数。
  - `watts`（已知瓦数）：按光效把瓦数换算为流明，再计算所需数量。
  - `mixed`（混合灯具）：按灯具分组（瓦数 × 光效 × 数量）汇总总光通量与总功率。
- **面积输入**：可直接填面积，也可按长 × 宽计算。
- **修正系数**：支持利用系数（UF）与维护系数（MF），总光通量 = 目标照度 × 面积 ÷ (UF × MF)。
- **照度标准参考表**：内置 4 大类别、10 个场景（家居、办公与学习、商业空间、辅助与通行）的目标照度与预设值。
- **全屋清单与 CSV 导出**：按房间保存配灯结果，导出带 UTF-8 BOM 的 CSV，Excel 打开中文不乱码。
- **中文交互界面**：含布灯示意图、场景照度参考表与全屋清单。

## 目录结构

```text
lumenplan-mygo/
├── go.mod              # Go 模块定义（MyGo 依赖，v0.11.1）
├── go.sum              # 依赖校验和
├── main.go            # MyGo 启动入口，绑定 CalculatorService 并内嵌前端界面
├── calculator.go      # 纯 Go 计算引擎（三种模式 + 照度标准 + CSV 导出）
├── calculator_test.go # 单元测试（覆盖三种模式及原始表格数值验证）
├── web/
│   └── index.html     # 中文交互界面（含布灯示意图、10 场景照度参考表、全屋清单）
├── justfile           # 任务入口（run / build / build-darwin-arm64 / gate 等）
├── .golangci.yml     # ohmygo 严格 lint 配置
├── .ohmygo/          # ohmygo 项目配置（审计豁免等）
├── LICENSE           # MIT 许可证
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

# 4. 使用 MyGo CLI 打包单文件桌面应用（使用 go.mod 中固定的版本）
go run github.com/egoist/mygo/cmd/mygo@v0.11.1 build
```

也可以用 `just`（项目任务入口，见 `justfile`）：

```bash
just run                 # 本地运行桌面应用
just build              # 构建 Linux 二进制到 dist/lumenplan-linux-amd64
just build-darwin-arm64 # 交叉编译 macOS arm64 到 dist/lumenplan-darwin-arm64
just gate              # 格式化检查、vet、lint、测试、漏洞检查、tidy 检查与构建
```

## 交叉编译

本机（Linux x86-64）与 macOS arm64 两个二进制均已实测可编译，产物位于 `dist/`（已被 `.gitignore` 排除，不提交）：

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/lumenplan-linux-amd64 .
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -o dist/lumenplan-darwin-arm64 .
```

## 绑定给前端的 Go 服务方法（`CalculatorService`）

- `GetStandards() []StandardItem`：返回 4 大类别、10 个区域场景的目标照度参考数据。
- `Calculate(req CalcRequest) CalcResult`：执行照度计算（支持 `lumens` / `watts` / `mixed` 三种模式）。
- `ExportPlanCSV(items []PlanItem, outPath string) (string, error)`：导出带 UTF-8 BOM 的 CSV（Excel 打开中文不乱码）。

> 说明：`web/index.html` 目前在前端用 JS 复算同一套公式（与 Go 引擎公式一致），Go 服务已绑定但前端尚未调用；改计算口径时需两处同步。

## 代码质量

项目接入了 [ohmyGO](https://github.com/boracomet/ohmyGO) 工具链（`ohmygo init` 生成 `.golangci.yml`、`justfile`、`.ohmygo/project.json`）：

- `ohmygo audit`：100/100，0 errors / 0 warnings
- `golangci-lint run ./...`：0 issues
- `ohmygo gate`：audit / fmt / vet / lint / test / tidy 全部通过；`govulncheck` 因其版本无法解析 Go 1.27.3 标准库源码而失败（工具兼容性问题，非项目代码问题）

## 许可证

本项目采用 [MIT 许可证](LICENSE)。
