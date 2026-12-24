package service

import (
	"math"
	"time"
)

// CohortUserRecord 描述单个用户的注册时刻与后续行为时间点，用于纯函数计算激活率与留存率
type CohortUserRecord struct {
	UserID   uint
	SignupAt time.Time
	Events   []time.Time
}

// CohortRetentionReport 严格区分早期激活窗口（48h）与成熟队列留存窗口（W4: Day 21-27）
type CohortRetentionReport struct {
	TotalSignups      int     `json:"total_signups"`
	Mature48hSignups  int     `json:"mature_48h_signups"`
	Activated48h      int     `json:"activated_48h"`
	ActivationRatePct float64 `json:"activation_rate_pct"`
	MatureW4Signups   int     `json:"mature_w4_signups"`
	RetainedW4        int     `json:"retained_w4"`
	W4RetentionPct    float64 `json:"w4_retention_pct"`
}

// ComputeCohortRetention 计算给定用户集合的 48h 激活率与 W4 留存率（不把未满观测窗口的新用户计入流失）
func ComputeCohortRetention(users []CohortUserRecord, now time.Time) CohortRetentionReport {
	rep := CohortRetentionReport{
		TotalSignups: len(users),
	}

	for _, u := range users {
		age := now.Sub(u.SignupAt)

		// 48 小时成熟窗口
		if age >= 48*time.Hour {
			rep.Mature48hSignups++
			deadline := u.SignupAt.Add(48 * time.Hour)
			for _, ev := range u.Events {
				if !ev.Before(u.SignupAt) && !ev.After(deadline) {
					rep.Activated48h++
					break
				}
			}
		}

		// W4（Day 21 - Day 27）成熟窗口：需满 28 天才计入分母
		if age >= 28*24*time.Hour {
			rep.MatureW4Signups++
			w4Start := u.SignupAt.Add(21 * 24 * time.Hour)
			w4End := u.SignupAt.Add(28 * 24 * time.Hour)
			for _, ev := range u.Events {
				if !ev.Before(w4Start) && ev.Before(w4End) {
					rep.RetainedW4++
					break
				}
			}
		}
	}

	if rep.Mature48hSignups > 0 {
		rep.ActivationRatePct = math.Round(float64(rep.Activated48h)*1000/float64(rep.Mature48hSignups)) / 10
	}
	if rep.MatureW4Signups > 0 {
		rep.W4RetentionPct = math.Round(float64(rep.RetainedW4)*1000/float64(rep.MatureW4Signups)) / 10
	}
	return rep
}
