package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"vital-fitness/backend/internal/config"
	"vital-fitness/backend/internal/model"
)

const weeklyCoachSystemPrompt = `你是一位专业、克制、务实的私人力量训练与营养教练。请根据用户本周的真实训练、饮食与体重数据，输出简洁有力的复盘点评。

要求：
1. 严格基于给定数据，绝不编造未提供的数据。
2. 语气鼓励但务实，直接给出可执行的下周动作/饮食微调建议。
3. 严格只返回以下 JSON 格式，不要输出任何额外解释或 Markdown 标记：
{
  "summary": "1-2句总评（不超过60字）",
  "highlights": ["亮点1", "亮点2"],
  "next_week_tips": ["下周具体建议1", "下周具体建议2", "下周具体建议3"]
}`

type WeeklyCoachService struct {
	client *DashScopeClient
}

func NewWeeklyCoachService(cfg config.DashScope) *WeeklyCoachService {
	return &WeeklyCoachService{
		client: NewDashScopeClient(cfg),
	}
}

// BuildRuleBasedWeeklyCoach 当大模型未配置或超时时的确定性智能教练点评（保证 100% 可用）
func BuildRuleBasedWeeklyCoach(r *model.WeeklyReportResponse) *model.WeeklyCoachResponse {
	if r == nil {
		return &model.WeeklyCoachResponse{
			Source:       "smart",
			Summary:      "本周还没有开始记录训练和饮食，先从一场 30 分钟的力量训练开始吧！",
			Highlights:   []string{"新的一周充满机会"},
			NextWeekTips: []string{"先在训练页安排好本周 3-4 天分化排程", "完成第一场训练并记录一组基础重量", "每天坚持喝水与记录至少两餐"},
		}
	}

	goal := EffectiveWeeklyGoal(r.WeeklyGoal)
	highlights := make([]string, 0, 3)
	tips := make([]string, 0, 3)

	var summary string
	if r.Sessions >= goal {
		summary = fmt.Sprintf("本周已完成 %d/%d 场训练，顺利达成周目标，节奏非常稳健！", r.Sessions, goal)
		highlights = append(highlights, fmt.Sprintf("周目标达成：%d/%d 场训练（共 %d 有效组）", r.Sessions, goal, r.TotalSets))
	} else if r.Sessions > 0 {
		summary = fmt.Sprintf("本周已完成 %d/%d 场训练，距目标还差 %d 场，保持连贯就能稳步进步。", r.Sessions, goal, goal-r.Sessions)
		highlights = append(highlights, fmt.Sprintf("累计完成 %d 场训练 · 有效容量 %.0f kg", r.Sessions, r.TotalVolume))
		tips = append(tips, fmt.Sprintf("下周尽量把训练频次推到 %d 场，可在训练页先定好周一至周日排程降低决策摩擦", goal))
	} else {
		summary = "本周尚未打卡力量训练，建议从一场低门槛的 30 分钟分化模板重新找回节奏。"
		tips = append(tips, "下周先锁定 3 个固定训练日，哪怕只练 3 个复合动作也比空窗更好")
	}

	if r.PrevVolume > 0 {
		if r.VolumeChangePct >= 5 {
			highlights = append(highlights, fmt.Sprintf("有效容量较上周增长 +%.1f%%，渐进超负荷执行到位", r.VolumeChangePct))
		} else if r.VolumeChangePct <= -15 && r.Sessions > 0 {
			tips = append(tips, fmt.Sprintf("本周总容量较上周下降 %.1f%%，下周若精力恢复可优先回补核心复合动作组数", math.Abs(r.VolumeChangePct)))
		}
	}

	if r.TopMuscle != "" {
		highlights = append(highlights, fmt.Sprintf("主练肌群为「%s」，重点部位刺激充分", r.TopMuscle))
		tips = append(tips, fmt.Sprintf("下周继续稳固「%s」的同时，留意训练主页肌群恢复条，补齐薄弱部位平衡发展", r.TopMuscle))
	}

	if r.DietDays >= 4 {
		highlights = append(highlights, fmt.Sprintf("本周坚持记录饮食 %d 天（日均 %.0f kcal）", r.DietDays, r.AvgCalories))
	} else {
		tips = append(tips, "下周多用「最近常吃」和「常用套餐」把饮食记录提升到每周至少 5 天，营养闭环会更清晰")
	}

	if r.WaterDays < 4 {
		tips = append(tips, "保持每天足量饮水有助于训练泵感与恢复，可在首页快捷条顺手点 +250ml")
	}

	if r.LatestWeight > 0 && math.Abs(r.WeightChange) >= 0.3 {
		dir := "上升"
		if r.WeightChange < 0 {
			dir = "下降"
		}
		highlights = append(highlights, fmt.Sprintf("本周体重 %.1f kg，较上周%s %.1f kg", r.LatestWeight, dir, math.Abs(r.WeightChange)))
	}

	if len(highlights) == 0 {
		highlights = append(highlights, "数据看板已就绪，记录每一组训练即可追踪 1RM 进步曲线")
	}
	for len(tips) < 3 {
		switch len(tips) {
		case 0:
			tips = append(tips, "下周在主项动作上尝试小幅渐进超负荷（+2.5kg 或多做 1-2 次）")
		case 1:
			tips = append(tips, "善用动作备忘与 RPE 记录，把每组训练体感留下来供下次参考")
		default:
			tips = append(tips, "保证充足睡眠与蛋白质摄入，让肌肉在恢复期真正生长")
		}
	}
	if len(tips) > 3 {
		tips = tips[:3]
	}

	return &model.WeeklyCoachResponse{
		WeekStart:    r.WeekStart,
		WeekEnd:      r.WeekEnd,
		Source:       "smart",
		Summary:      summary,
		Highlights:   highlights,
		NextWeekTips: tips,
	}
}

type coachJSONPayload struct {
	Summary      string   `json:"summary"`
	Highlights   []string `json:"highlights"`
	NextWeekTips []string `json:"next_week_tips"`
}

func parseCoachJSON(raw string) (*coachJSONPayload, error) {
	cleaned := strings.TrimSpace(raw)
	if strings.HasPrefix(cleaned, "```") {
		cleaned = strings.TrimPrefix(cleaned, "```json")
		cleaned = strings.TrimPrefix(cleaned, "```")
		if idx := strings.LastIndex(cleaned, "```"); idx >= 0 {
			cleaned = cleaned[:idx]
		}
		cleaned = strings.TrimSpace(cleaned)
	}
	var payload coachJSONPayload
	if err := json.Unmarshal([]byte(cleaned), &payload); err != nil {
		return nil, err
	}
	if strings.TrimSpace(payload.Summary) == "" || len(payload.NextWeekTips) == 0 {
		return nil, fmt.Errorf("incomplete coach response")
	}
	return &payload, nil
}

// GenerateWeeklyCoach 优先调用 DashScope 大模型生成个性化复盘，异常时无缝降级至智能规则引擎
func (s *WeeklyCoachService) GenerateWeeklyCoach(ctx context.Context, r *model.WeeklyReportResponse) *model.WeeklyCoachResponse {
	fallback := BuildRuleBasedWeeklyCoach(r)
	if s.client == nil || r == nil {
		return fallback
	}

	userPrompt := fmt.Sprintf(
		"周期：%s 至 %s\n训练场次：%d 场（周目标 %d 场，上周 %d 场）\n有效容量：%.1f kg（上周 %.1f kg，环比 %.1f%%）\n有效组数：%d 组，累计时长：%d 分钟\n主练肌群：%s\n饮食打卡：%d 天（日均 %.0f kcal），饮水打卡：%d 天\n本周最新体重：%.1f kg（较上周 %+.1f kg）",
		r.WeekStart, r.WeekEnd,
		r.Sessions, r.WeeklyGoal, r.PrevSessions,
		r.TotalVolume, r.PrevVolume, r.VolumeChangePct,
		r.TotalSets, r.TotalDurationSeconds/60,
		r.TopMuscle,
		r.DietDays, r.AvgCalories, r.WaterDays,
		r.LatestWeight, r.WeightChange,
	)

	raw, err := s.client.GenerateText(ctx, weeklyCoachSystemPrompt, userPrompt)
	if err != nil {
		return fallback
	}
	parsed, err := parseCoachJSON(raw)
	if err != nil {
		return fallback
	}

	return &model.WeeklyCoachResponse{
		WeekStart:    r.WeekStart,
		WeekEnd:      r.WeekEnd,
		Source:       "ai",
		Summary:      strings.TrimSpace(parsed.Summary),
		Highlights:   parsed.Highlights,
		NextWeekTips: parsed.NextWeekTips,
	}
}
