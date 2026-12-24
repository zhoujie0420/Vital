-- Vital Fitness 激活与留存队列分析 SQL（MySQL 8.0）
-- 严格区分 T0（注册时刻）、48h 激活窗口与 W4（Day 21-27）留存窗口，仅统计已完成观测周期的成熟队列。

-- 1. 按注册周统计成熟队列的 48h 激活率与 W4 留存率
WITH user_events AS (
    SELECT
        u.id AS user_id,
        u.created_at AS signup_at,
        YEARWEEK(u.created_at, 1) AS cohort_week,
        MIN(e.event_at) AS first_action_at,
        MAX(CASE
            WHEN e.event_at >= DATE_ADD(u.created_at, INTERVAL 21 DAY)
             AND e.event_at <  DATE_ADD(u.created_at, INTERVAL 28 DAY)
            THEN 1 ELSE 0
        END) AS retained_w4
    FROM users u
    LEFT JOIN (
        SELECT user_id, created_at AS event_at FROM workouts WHERE deleted_at IS NULL
        UNION ALL
        SELECT user_id, created_at AS event_at FROM diet_records WHERE deleted_at IS NULL
        UNION ALL
        SELECT user_id, created_at AS event_at FROM weight_records WHERE deleted_at IS NULL
        UNION ALL
        SELECT user_id, created_at AS event_at FROM diet_plans WHERE deleted_at IS NULL
    ) e ON e.user_id = u.id
    WHERE u.deleted_at IS NULL
    GROUP BY u.id, u.created_at
)
SELECT
    cohort_week,
    COUNT(*) AS signups,
    SUM(CASE WHEN first_action_at IS NOT NULL AND first_action_at <= DATE_ADD(signup_at, INTERVAL 48 HOUR) THEN 1 ELSE 0 END) AS activated_48h,
    ROUND(100.0 * SUM(CASE WHEN first_action_at IS NOT NULL AND first_action_at <= DATE_ADD(signup_at, INTERVAL 48 HOUR) THEN 1 ELSE 0 END) / COUNT(*), 1) AS activation_rate_pct,
    SUM(CASE WHEN signup_at <= DATE_SUB(NOW(), INTERVAL 28 DAY) THEN 1 ELSE 0 END) AS mature_w4_users,
    SUM(CASE WHEN signup_at <= DATE_SUB(NOW(), INTERVAL 28 DAY) AND retained_w4 = 1 THEN 1 ELSE 0 END) AS retained_w4_users,
    ROUND(
        100.0 * SUM(CASE WHEN signup_at <= DATE_SUB(NOW(), INTERVAL 28 DAY) AND retained_w4 = 1 THEN 1 ELSE 0 END)
        / NULLIF(SUM(CASE WHEN signup_at <= DATE_SUB(NOW(), INTERVAL 28 DAY) THEN 1 ELSE 0 END), 0),
        1
    ) AS w4_retention_pct
FROM user_events
GROUP BY cohort_week
ORDER BY cohort_week DESC
LIMIT 12;

-- 2. 最近 4 周周活（WAU）与核心功能使用分布
SELECT
    YEARWEEK(event_at, 1) AS active_week,
    COUNT(DISTINCT user_id) AS wau,
    COUNT(DISTINCT CASE WHEN src = 'workout' THEN user_id END) AS workout_users,
    COUNT(DISTINCT CASE WHEN src = 'diet' THEN user_id END) AS diet_users,
    COUNT(DISTINCT CASE WHEN src = 'weight' THEN user_id END) AS weight_users
FROM (
    SELECT user_id, created_at AS event_at, 'workout' AS src FROM workouts WHERE deleted_at IS NULL AND created_at >= DATE_SUB(NOW(), INTERVAL 28 DAY)
    UNION ALL
    SELECT user_id, created_at AS event_at, 'diet' AS src FROM diet_records WHERE deleted_at IS NULL AND created_at >= DATE_SUB(NOW(), INTERVAL 28 DAY)
    UNION ALL
    SELECT user_id, created_at AS event_at, 'weight' AS src FROM weight_records WHERE deleted_at IS NULL AND created_at >= DATE_SUB(NOW(), INTERVAL 28 DAY)
) t
GROUP BY active_week
ORDER BY active_week DESC;
