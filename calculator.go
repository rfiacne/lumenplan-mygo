// Package main implements the LumenPlan illuminance calculator desktop app.
package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// FixtureGroup describes a group of identical fixtures inside a mixed-wattage space.
type FixtureGroup struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Watts    float64 `json:"watts"`
	Efficacy float64 `json:"efficacy"`
	Qty      int     `json:"qty"`
}

// CalcRequest contains inputs for all three calculation modes:
// "lumens" (已知灯具流明), "watts" (已知瓦数), and "mixed" (混合灯具).
type CalcRequest struct {
	Mode            string         `json:"mode"`
	AreaMode        string         `json:"areaMode"`
	TargetLux       float64        `json:"targetLux"`
	Area            float64        `json:"area"`
	Length          float64        `json:"length"`
	Width           float64        `json:"width"`
	UF              float64        `json:"uf"`
	MF              float64        `json:"mf"`
	FixtureLumens   float64        `json:"fixtureLumens"`
	AssumedEfficacy float64        `json:"assumedEfficacy"`
	Efficacy        float64        `json:"efficacy"`
	FixtureWatts    float64        `json:"fixtureWatts"`
	ManualCount     *int           `json:"manualCount,omitempty"`
	HoursPerDay     float64        `json:"hoursPerDay"`
	ElecRate        float64        `json:"elecRate"`
	MixedFixtures   []FixtureGroup `json:"mixedFixtures"`
}

// CalcResult holds the computed lighting and energy metrics.
type CalcResult struct {
	Area           float64 `json:"area"`
	NetLumens      float64 `json:"netLumens"`
	TotalLumens    float64 `json:"totalLumens"`
	ProvidedLumens float64 `json:"providedLumens"`
	LumenGap       float64 `json:"lumenGap"`
	PerFixtureLm   float64 `json:"perFixtureLm"`
	PerFixtureW    float64 `json:"perFixtureW"`
	ExactCount     float64 `json:"exactCount"`
	AutoCount      int     `json:"autoCount"`
	Count          int     `json:"count"`
	ActualLux      float64 `json:"actualLux"`
	LuxDeltaPct    float64 `json:"luxDeltaPct"`
	TotalPower     float64 `json:"totalPower"`
	LPD            float64 `json:"lpd"`
	AnnualKWh      float64 `json:"annualKwh"`
	AnnualCost     float64 `json:"annualCost"`
}

// StandardItem represents a zone illuminance reference entry.
type StandardItem struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Room     string `json:"room"`
	Range    string `json:"range"`
	Note     string `json:"note"`
	Lux      int    `json:"lux"`
	Presets  []int  `json:"presets"`
}

// PlanItem represents one saved room entry in the multi-room lighting plan.
type PlanItem struct {
	Name         string  `json:"name"`
	Mode         string  `json:"mode"`
	Detail       string  `json:"detail"`
	Area         float64 `json:"area"`
	TargetLux    float64 `json:"targetLux"`
	ActualLux    float64 `json:"actualLux"`
	Qty          int     `json:"qty"`
	PerFixtureLm float64 `json:"perFixtureLm"`
	PerFixtureW  float64 `json:"perFixtureW"`
	TotalPower   float64 `json:"totalPower"`
	AnnualCost   float64 `json:"annualCost"`
}

// CalculatorService is bound to the MyGo frontend for typed IPC calls.
type CalculatorService struct{}

func clamp(v, minV, maxV, fallback float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

// GetStandards returns the built-in Chinese target illuminance reference table.
func (CalculatorService) GetStandards() []StandardItem {
	return []StandardItem{
		{
			ID: "home_living", Category: "家居空间", Room: "客厅 / 起居室",
			Range: "100–300 lx", Note: "日常活动约 100 lx，阅读书写区可补光至 300 lx",
			Lux: 300, Presets: []int{100, 300},
		},
		{
			ID: "home_bedroom", Category: "家居空间", Room: "卧室",
			Range: "75–150 lx", Note: "基础照明偏柔和，床头阅读可局部加强",
			Lux: 150, Presets: []int{75, 150},
		},
		{
			ID: "home_kitchen", Category: "家居空间", Room: "厨房",
			Range: "100–150 lx（台面可更高）", Note: "切菜、洗碗区建议用灯带/射灯做局部补光",
			Lux: 150, Presets: []int{100, 150},
		},
		{
			ID: "home_bath", Category: "家居空间", Room: "卫生间",
			Range: "100–150 lx", Note: "台盆镜前注意正上方或两侧补光，减少面部阴影",
			Lux: 150, Presets: []int{100, 150},
		},
		{
			ID: "office_general", Category: "办公与学习", Room: "常规办公室 / 书写阅读区",
			Range: "300–500 lx", Note: "兼顾屏幕观看与纸质阅读，注意控制眩光",
			Lux: 300, Presets: []int{300, 500},
		},
		{
			ID: "office_draft", Category: "办公与学习", Room: "精细制图 / 深度阅读",
			Range: "500–750+ lx", Note: "建议结合台灯或任务照明，避免全屋盲目拉高",
			Lux: 500, Presets: []int{500, 750},
		},
		{
			ID: "comm_display", Category: "商业空间", Room: "消费 / 陈列区",
			Range: "200–500 lx", Note: "重点商品可做局部提亮，与环境形成层次",
			Lux: 300, Presets: []int{200, 500},
		},
		{
			ID: "comm_corridor", Category: "商业空间", Room: "交通通道 / 走廊",
			Range: "150–200 lx", Note: "商场通道一般不宜压过店铺主照明，以免“抢戏”",
			Lux: 150, Presets: []int{150, 200},
		},
		{
			ID: "comm_lounge", Category: "商业空间", Room: "服务 / 休息区",
			Range: "100–150 lx", Note: "偏放松，色温常见 3000–4500K",
			Lux: 150, Presets: []int{100, 150},
		},
		{
			ID: "circ_passage", Category: "辅助与通行", Room: "走道 / 楼梯间 / 车库通道",
			Range: "50–150 lx", Note: "优先保证地面连续性与防跌倒可视度",
			Lux: 100, Presets: []int{50, 150},
		},
	}
}

// Calculate computes total luminous flux, fixture counts, achieved illuminance,
// lighting power density, and annual energy estimates.
func (CalculatorService) Calculate(req CalcRequest) CalcResult {
	e := clamp(req.TargetLux, 1, 10000, 300)
	l := clamp(req.Length, 0.5, 500, 6)
	w := clamp(req.Width, 0.5, 500, 6)
	a := clamp(req.Area, 0.5, 100000, 36)
	if req.AreaMode == "dims" {
		a = l * w
	}
	uf := clamp(req.UF, 0.05, 1.5, 0.8)
	mf := clamp(req.MF, 0.05, 1.0, 0.8)

	netLumens := e * a
	totalLumens := netLumens / (uf * mf)

	var perFixtureLm, perFixtureW, exactCount, totalPower, providedLumens float64
	var autoCount int
	count := 0

	switch req.Mode {
	case "watts":
		eff := clamp(req.Efficacy, 1, 400, 120)
		perFixtureW = clamp(req.FixtureWatts, 0.5, 5000, 40)
		perFixtureLm = eff * perFixtureW
		if perFixtureLm > 0 {
			exactCount = totalLumens / perFixtureLm
		}
		autoCount = int(math.Max(1, math.Ceil(exactCount)))
		count = autoCount
		if req.ManualCount != nil && *req.ManualCount > 0 {
			count = *req.ManualCount
		}
		providedLumens = float64(count) * perFixtureLm
		totalPower = float64(count) * perFixtureW

	case "mixed":
		for _, g := range req.MixedFixtures {
			gw := clamp(g.Watts, 0.5, 5000, 10)
			ge := clamp(g.Efficacy, 1, 400, 100)
			qty := g.Qty
			if qty < 0 {
				qty = 0
			}
			if qty > 200 {
				qty = 200
			}
			lm := gw * ge
			totalPower += float64(qty) * gw
			providedLumens += float64(qty) * lm
			count += qty
		}
		if count > 0 {
			perFixtureLm = providedLumens / float64(count)
			perFixtureW = totalPower / float64(count)
		}
		exactCount = float64(count)
		autoCount = count

	default: // "lumens"
		perFixtureLm = clamp(req.FixtureLumens, 10, 500000, 2500)
		eff := clamp(req.AssumedEfficacy, 1, 400, 120)
		perFixtureW = perFixtureLm / eff
		if perFixtureLm > 0 {
			exactCount = totalLumens / perFixtureLm
		}
		autoCount = int(math.Max(1, math.Ceil(exactCount)))
		count = autoCount
		if req.ManualCount != nil && *req.ManualCount > 0 {
			count = *req.ManualCount
		}
		providedLumens = float64(count) * perFixtureLm
		totalPower = float64(count) * perFixtureW
	}

	var actualLux float64
	if a > 0 {
		actualLux = (providedLumens * uf * mf) / a
	}
	var luxDeltaPct float64
	if e > 0 {
		luxDeltaPct = ((actualLux - e) / e) * 100
	}
	var lpd float64
	if a > 0 {
		lpd = totalPower / a
	}

	hrs := clamp(req.HoursPerDay, 0, 24, 6)
	rate := clamp(req.ElecRate, 0, 10, 0.18)
	annualKWh := (totalPower / 1000.0) * hrs * 365.0
	annualCost := annualKWh * rate

	return CalcResult{
		Area:           a,
		NetLumens:      netLumens,
		TotalLumens:    totalLumens,
		ProvidedLumens: providedLumens,
		LumenGap:       totalLumens - providedLumens,
		PerFixtureLm:   perFixtureLm,
		PerFixtureW:    perFixtureW,
		ExactCount:     exactCount,
		AutoCount:      autoCount,
		Count:          count,
		ActualLux:      actualLux,
		LuxDeltaPct:    luxDeltaPct,
		TotalPower:     totalPower,
		LPD:            lpd,
		AnnualKWh:      annualKWh,
		AnnualCost:     annualCost,
	}
}

// ExportPlanCSV writes the multi-room lighting plan as a UTF-8 BOM CSV file.
func (CalculatorService) ExportPlanCSV(items []PlanItem, outPath string) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("配灯清单为空，无法导出")
	}
	cleanPath := strings.TrimSpace(outPath)
	if cleanPath == "" {
		cleanPath = "lighting_plan.csv"
	}
	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	// UTF-8 BOM so Excel displays Chinese text cleanly.
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"房间", "模式", "灯具明细", "面积(m²)", "目标照度(lx)", "实际照度(lx)", "数量(盏)", "单灯流明(lm)", "单灯瓦数(W)", "总功率(W)", "预估年电费"}); err != nil {
		return "", err
	}
	for _, it := range items {
		if err := w.Write([]string{
			it.Name,
			it.Mode,
			it.Detail,
			fmt.Sprintf("%.1f", it.Area),
			fmt.Sprintf("%.0f", it.TargetLux),
			fmt.Sprintf("%.0f", math.Round(it.ActualLux)),
			strconv.Itoa(it.Qty),
			fmt.Sprintf("%.0f", math.Round(it.PerFixtureLm)),
			fmt.Sprintf("%.1f", it.PerFixtureW),
			fmt.Sprintf("%.0f", math.Round(it.TotalPower)),
			fmt.Sprintf("%.2f", it.AnnualCost),
		}); err != nil {
			return "", err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}

	if err := os.WriteFile(absPath, buf.Bytes(), 0o600); err != nil {
		return "", err
	}
	return absPath, nil
}
