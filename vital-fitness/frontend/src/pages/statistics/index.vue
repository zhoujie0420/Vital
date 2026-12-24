<template>
	<view class="page">
		<TopSafeHeader title="数据统计" />

		<!-- 本周健身复盘卡片 + 一键生成周报海报 -->
		<view class="weekly-card" v-if="weeklyReport">
			<view class="wc-top">
				<view>
					<text class="wc-title">本周健身复盘</text>
					<text class="wc-range tabular-nums">{{ weeklyRangeText }}</text>
				</view>
				<view class="wc-top-actions">
					<view class="wc-coach-btn" :class="{ loading: coachLoading }" @tap="generateCoach">
						<AppleIcon name="sparkles" color="#0062CE" :size="22" />
						<text>{{ coachLoading ? '分析中...' : (weeklyCoach ? '刷新点评' : '教练点评') }}</text>
					</view>
					<view class="wc-poster-btn" @tap="showWeeklyPoster = true">
						<AppleIcon name="share" color="#ffffff" :size="22" />
						<text>周报海报</text>
					</view>
				</view>
			</view>

			<view class="wc-goal-row">
				<text class="wc-goal-main tabular-nums">已练 {{ weeklyReport.sessions || 0 }} / {{ weeklyReport.weekly_goal || 4 }} 场</text>
				<text class="wc-goal-tag" :class="{ done: (weeklyReport.sessions || 0) >= (weeklyReport.weekly_goal || 4) }">
					{{ (weeklyReport.sessions || 0) >= (weeklyReport.weekly_goal || 4) ? '周目标已达成' : `距目标差 ${(weeklyReport.weekly_goal || 4) - (weeklyReport.sessions || 0)} 场` }}
				</text>
			</view>
			<view class="wc-progress-track">
				<view class="wc-progress-fill" :style="{ width: weeklyGoalPct }"></view>
			</view>

			<view class="wc-grid">
				<view class="wc-cell">
					<text class="wc-cell-label">本周容量</text>
					<text class="wc-cell-val tabular-nums">{{ formatVol(weeklyReport.total_volume) }}</text>
					<text class="wc-cell-sub tabular-nums" :class="weeklyVolumeDeltaClass">{{ weeklyVolumeDeltaText }}</text>
				</view>
				<view class="wc-cell">
					<text class="wc-cell-label">主练肌群</text>
					<text class="wc-cell-val">{{ weeklyReport.top_muscle || '待开练' }}</text>
					<text class="wc-cell-sub tabular-nums">{{ weeklyReport.total_sets || 0 }} 组 · {{ weeklyDurationText }}</text>
				</view>
				<view class="wc-cell">
					<text class="wc-cell-label">日均热量</text>
					<text class="wc-cell-val tabular-nums">{{ weeklyReport.avg_calories > 0 ? Math.round(weeklyReport.avg_calories) + ' kcal' : '--' }}</text>
					<text class="wc-cell-sub tabular-nums">饮食 {{ weeklyReport.diet_days || 0 }} 天 · 饮水 {{ weeklyReport.water_days || 0 }} 天</text>
				</view>
				<view class="wc-cell">
					<text class="wc-cell-label">本周体重</text>
					<text class="wc-cell-val tabular-nums">{{ weeklyReport.latest_weight > 0 ? weeklyReport.latest_weight + ' kg' : '--' }}</text>
					<text class="wc-cell-sub tabular-nums">{{ weeklyWeightDeltaText }}</text>
				</view>
			</view>

			<!-- AI / 智能每周复盘教练点评 -->
			<view v-if="weeklyCoach" class="coach-box">
				<view class="coach-head">
					<view class="coach-badge">
						<AppleIcon name="sparkles" color="#ffffff" :size="20" />
						<!-- #ifdef MP-WEIXIN -->
						<text>周度训练复盘</text>
						<!-- #endif -->
						<!-- #ifndef MP-WEIXIN -->
						<text>{{ weeklyCoach.source === 'ai' ? 'AI 教练点评' : '周度训练复盘' }}</text>
						<!-- #endif -->
					</view>
				</view>
				<text class="coach-summary">{{ weeklyCoach.summary }}</text>
				<view v-if="weeklyCoach.highlights && weeklyCoach.highlights.length > 0" class="coach-list">
					<text v-for="(h, idx) in weeklyCoach.highlights" :key="'hl-' + idx" class="coach-hl">✓ {{ h }}</text>
				</view>
				<view v-if="weeklyCoach.next_week_tips && weeklyCoach.next_week_tips.length > 0" class="coach-tips">
					<text class="coach-tips-title">下周行动建议</text>
					<text v-for="(tip, idx) in weeklyCoach.next_week_tips" :key="'tip-' + idx" class="coach-tip">{{ idx + 1 }}. {{ tip }}</text>
				</view>
			</view>
			<!-- 减载周智能提醒（Deload Radar） -->
			<view v-if="deloadAdvice.shouldSuggest && !deloadDismissed" class="deload-card">
				<view class="dl-head">
					<text class="dl-badge">恢复雷达</text>
					<text class="dl-dismiss" @tap="dismissDeload">本周不再提示</text>
				</view>
				<text class="dl-title">{{ deloadAdvice.title }}</text>
				<text class="dl-reason">{{ deloadAdvice.reason }}</text>
				<view class="dl-tips">
					<text v-for="(tip, idx) in deloadAdvice.tips" :key="'dl-' + idx" class="dl-tip">• {{ tip }}</text>
				</view>
			</view>
		</view>

		<!-- 时间段选择 -->
		<view class="period-bar">
			<view v-for="p in periods" :key="p.key" class="segment-item"
				:class="{ active: currentPeriod === p.key }" @tap="currentPeriod = p.key">
				<text>{{ p.label }}</text>
			</view>
		</view>

		<!-- 1. 肌群容量与有效组分布 -->
		<view class="stat-card">
			<view class="stat-header">
				<view class="stat-header-left">
					<view class="stat-dot dot-purple"></view>
					<text class="stat-label">肌群容量分布</text>
				</view>
				<text class="stat-summary" v-if="muscleDistribution.length > 0">
					{{ formatVol(stats.total_volume) }} · {{ stats.total_sets || 0 }} 组
				</text>
			</view>

			<view v-if="muscleDistribution.length > 0">
				<!-- 分段堆叠比例条 -->
				<view class="stacked-bar">
					<view
						v-for="m in muscleDistribution"
						:key="m.category"
						class="stacked-seg"
						:style="{ width: Math.max(m.percentage, 3) + '%', backgroundColor: muscleColor(m.category) }"
					></view>
				</view>

				<!-- 各肌群明细 -->
				<view class="muscle-list">
					<view v-for="m in muscleDistribution" :key="m.category" class="muscle-row">
						<view class="muscle-head">
							<view class="muscle-name-wrap">
								<view class="muscle-dot" :style="{ backgroundColor: muscleColor(m.category) }"></view>
								<text class="muscle-name">{{ m.category }}</text>
								<text class="muscle-sets tabular-nums">{{ m.sets }} 有效组</text>
							</view>
							<view class="muscle-val-wrap">
								<text class="muscle-vol tabular-nums">{{ formatVol(m.volume) }}</text>
								<text class="muscle-pct tabular-nums">{{ m.percentage }}%</text>
							</view>
						</view>
						<view class="muscle-track">
							<view
								class="muscle-fill"
								:style="{ width: Math.max(m.percentage, 4) + '%', backgroundColor: muscleColor(m.category) }"
							></view>
						</view>
					</view>
				</view>
			</view>
			<view v-else class="no-data">
				<view class="no-data-icon">
					<AppleIcon name="dumbbell" color="#8E8E93" :size="40" />
				</view>
				<text class="no-data-text">该周期暂无肌群容量数据</text>
			</view>
		</view>

		<!-- 1.5 个人最佳 PR 荣誉墙 & 三大项总和 -->
		<view class="stat-card" v-if="prHall.totalTrackedPRs > 0">
			<view class="stat-header">
				<view class="stat-header-left">
					<view class="stat-dot dot-gold"></view>
					<text class="stat-label">个人最佳 PR 荣誉墙</text>
				</view>
				<text class="stat-summary tabular-nums">{{ prHall.totalTrackedPRs }} 项纪录</text>
			</view>

			<!-- 三大项总和条（已记录任一大项时展示） -->
			<view v-if="prHall.bigThree.count > 0" class="big3-box">
				<view class="big3-head">
					<text class="big3-title">三大项预估 1RM 总和</text>
					<view class="big3-total-wrap">
						<text class="big3-total tabular-nums">{{ prHall.bigThree.total1RM }} kg</text>
						<text v-if="prHall.bigThree.bwRatio > 0" class="big3-bw tabular-nums">{{ prHall.bigThree.bwRatio }}× 体重</text>
					</view>
				</view>
				<view class="big3-cols">
					<view
						v-for="entry in prHall.bigThree.items"
						:key="entry.key"
						class="big3-col"
						:class="{ empty: !entry.item }"
						@tap="entry.item && selectExercise(entry.item.exercise_id)"
					>
						<text class="big3-col-label">{{ entry.label }}</text>
						<text class="big3-col-val tabular-nums">{{ entry.item ? entry.item.estimated_1rm + 'kg' : '待记录' }}</text>
						<text v-if="entry.item && entry.item.bw_ratio > 0" class="big3-col-bw tabular-nums">{{ entry.item.bw_ratio }}×BW</text>
					</view>
				</view>
			</view>

			<!-- Top 6 PR 卡片网格（点击直接切换下方进步曲线） -->
			<view class="pr-wall-grid">
				<view
					v-for="pr in prHall.topPRs"
					:key="'pr-' + pr.exercise_id"
					class="pr-wall-item"
					:class="{ active: selectedExerciseId === pr.exercise_id }"
					@tap="selectExercise(pr.exercise_id)"
				>
					<view class="pr-wall-top">
						<view class="pr-wall-dot" :style="{ backgroundColor: muscleColor(pr.category) }"></view>
						<text class="pr-wall-name">{{ pr.name }}</text>
					</view>
					<view class="pr-wall-mid">
						<text class="pr-wall-1rm tabular-nums">{{ pr.estimated_1rm }}</text>
						<text class="pr-wall-unit">kg 1RM</text>
					</view>
					<view class="pr-wall-foot">
						<text class="pr-wall-sub tabular-nums">最重 {{ pr.max_weight }}kg</text>
						<text class="pr-wall-share" @tap.stop="openPRPoster(pr)">晒卡</text>
					</view>
				</view>
			</view>
		</view>

		<!-- 2. 单动作重量 / 预估 1RM 长期进步曲线 -->
		<view class="stat-card">
			<view class="stat-header">
				<view class="stat-header-left">
					<view class="stat-dot dot-blue"></view>
					<text class="stat-label">动作进步曲线</text>
					<text class="independent-tag">独立周期</text>
				</view>
				<view class="mini-range-tabs" v-if="trainedExercises.length > 0">
					<text
						v-for="r in progressRanges"
						:key="r.key"
						class="mini-range-item"
						:class="{ active: progressPeriod === r.key }"
						@tap="selectProgressPeriod(r.key)"
					>
						{{ r.label }}
					</text>
				</view>
			</view>

			<view v-if="trainedExercises.length > 0">
				<!-- 已练动作横向切换 -->
				<scroll-view class="exercise-chips-scroll" scroll-x :show-scrollbar="false">
					<view class="exercise-chips">
						<view
							v-for="ex in trainedExercises"
							:key="ex.exercise_id"
							class="ex-chip"
							:class="{ active: selectedExerciseId === ex.exercise_id }"
							@tap="selectExercise(ex.exercise_id)"
						>
							<text class="ex-chip-name">{{ ex.name }}</text>
							<text class="ex-chip-count tabular-nums">{{ ex.sessions }}</text>
						</view>
					</view>
				</scroll-view>

				<!-- 指标切换：预估 1RM / 最高重量 / 单次容量 -->
				<view class="metric-tabs">
					<text
						v-for="mt in progressMetrics"
						:key="mt.key"
						class="metric-tab"
						:class="{ active: progressMetric === mt.key }"
						@tap="progressMetric = mt.key"
					>
						{{ mt.label }}
					</text>
				</view>

				<!-- 关键指标卡片 -->
				<view class="kpi-strip" v-if="progressPoints.length > 0">
					<view class="kpi-box">
						<text class="kpi-label">{{ progressMetric === 'volume' ? '最近容量' : (progressMetric === 'weight' ? '最近重量' : '当前 1RM') }}</text>
						<text class="kpi-val tabular-nums">{{ currentMetricText }}</text>
					</view>
					<view class="kpi-box">
						<text class="kpi-label">{{ progressMetric === 'volume' ? '单次峰值' : (progressMetric === 'weight' ? '历史最重' : '最高 1RM') }}</text>
						<text class="kpi-val tabular-nums">{{ peakMetricText }}</text>
					</view>
					<view class="kpi-box">
						<text class="kpi-label">区间变化</text>
						<text class="kpi-val tabular-nums" :class="deltaClass">{{ deltaMetricText }}</text>
					</view>
				</view>

				<!-- 折线图 -->
				<view v-if="progressChartPoints.length > 0" class="line-chart-box">
					<TrendLineChart
						:points="progressChartPoints"
						:color="progressChartColor"
						:unit="'kg'"
						:height="270"
					/>
				</view>
				<view v-else class="no-data compact">
					<text class="no-data-text">{{ progressLoading ? '加载曲线中...' : '该时间段暂无该动作记录' }}</text>
				</view>

				<!-- 最近节点明细 -->
				<view v-if="recentProgressRows.length > 0" class="progress-log">
					<view v-for="pt in recentProgressRows" :key="pt.date" class="progress-log-row">
						<text class="pl-date tabular-nums">{{ formatDay(pt.date) }}</text>
						<text class="pl-detail tabular-nums">{{ pt.max_weight }}kg × {{ pt.best_reps }} · {{ pt.sets }}组</text>
						<text class="pl-rm tabular-nums">1RM {{ pt.estimated_1rm }}kg</text>
					</view>
				</view>
			</view>

			<view v-else class="no-data">
				<view class="no-data-icon">
					<AppleIcon name="chart" color="#8E8E93" :size="40" />
				</view>
				<text class="no-data-text">完成训练后自动生成动作 1RM 进步曲线</text>
			</view>
		</view>

		<!-- 3. 训练次数 -->
		<view class="stat-card">
			<view class="stat-header">
				<view class="stat-header-left">
					<view class="stat-dot dot-red"></view>
					<text class="stat-label">训练场次</text>
				</view>
				<text class="stat-summary" v-if="workoutTotal > 0">共 {{ workoutTotal }} 场</text>
			</view>
			<view v-if="stats.workout_stats && stats.workout_stats.length > 0" class="chart-area">
				<view class="bar-chart">
					<view v-for="(s, i) in stats.workout_stats" :key="i" class="bar-col">
						<text class="bar-val" v-if="s.count > 0">{{ s.count }}</text>
						<view class="bar-track">
							<view class="bar-fill fill-red" :style="{ height: getWorkoutBarHeight(s.count) }"></view>
						</view>
						<text class="bar-day">{{ formatDay(s.day) }}</text>
					</view>
				</view>
			</view>
			<view v-else class="no-data">
				<view class="no-data-icon">
					<AppleIcon name="dumbbell" color="#8E8E93" :size="40" />
				</view>
				<text class="no-data-text">暂无训练数据</text>
			</view>
		</view>

		<!-- 4. 体重趋势（折线图 + 最新体重与区间变化） -->
		<view class="stat-card">
			<view class="stat-header">
				<view class="stat-header-left">
					<view class="stat-dot dot-green"></view>
					<text class="stat-label">体重趋势</text>
				</view>
				<view class="weight-summary-wrap" v-if="latestWeightVal !== null">
					<text class="stat-summary tabular-nums">{{ latestWeightVal }} kg</text>
					<text v-if="weightDeltaText" class="weight-delta tabular-nums" :class="weightDeltaClass">
						{{ weightDeltaText }}
					</text>
				</view>
			</view>
			<view v-if="weightChartPoints.length > 0" class="line-chart-box">
				<TrendLineChart
					:points="weightChartPoints"
					color="#34C759"
					unit="kg"
					:height="240"
					:target-value="targetWeightValue"
					:target-label="targetWeightValue > 0 ? '目标 ' + targetWeightValue + ' kg' : ''"
				/>
			</view>
			<view v-else class="no-data">
				<view class="no-data-icon">
					<AppleIcon name="scale" color="#8E8E93" :size="40" />
				</view>
				<text class="no-data-text">暂无体重数据</text>
			</view>
		</view>

		<!-- 5. 身体围度与体脂趋势 -->
		<view class="stat-card">
			<view class="stat-header">
				<view class="stat-header-left">
					<view class="stat-dot dot-teal"></view>
					<text class="stat-label">身体围度与体脂</text>
				</view>
				<view class="weight-summary-wrap" v-if="activeMeasurementLatest !== null">
					<text class="stat-summary tabular-nums">{{ activeMeasurementLatest }} {{ activeMeasurementField.unit }}</text>
					<text v-if="activeMeasurementDeltaText" class="weight-delta tabular-nums" :class="activeMeasurementDeltaClass">
						{{ activeMeasurementDeltaText }}
					</text>
				</view>
			</view>

			<view v-if="availableMeasurementFields.length > 0">
				<scroll-view class="exercise-chips-scroll" scroll-x :show-scrollbar="false">
					<view class="exercise-chips">
						<view
							v-for="f in availableMeasurementFields"
							:key="f.key"
							class="ex-chip"
							:class="{ active: selectedMeasurementKey === f.key }"
							@tap="selectedMeasurementKey = f.key"
						>
							<text class="ex-chip-name">{{ f.label }}</text>
						</view>
					</view>
				</scroll-view>
				<view v-if="activeMeasurementPoints.length > 0" class="line-chart-box">
					<TrendLineChart
						:points="activeMeasurementPoints"
						:color="activeMeasurementField.color"
						:unit="activeMeasurementField.unit"
						:height="240"
					/>
				</view>
			</view>
			<view v-else class="no-data">
				<view class="no-data-icon">
					<AppleIcon name="target" color="#8E8E93" :size="40" />
				</view>
				<text class="no-data-text">在体重记录中填写体脂率或围度即可追踪趋势</text>
			</view>
		</view>

		<!-- 6. 饮食热量 -->
		<view class="stat-card">
			<view class="stat-header">
				<view class="stat-header-left">
					<view class="stat-dot dot-orange"></view>
					<text class="stat-label">热量摄入</text>
				</view>
				<text class="stat-summary" v-if="dietTotal > 0">日均 {{ dietAvg }} kcal</text>
			</view>
			<view v-if="stats.diet_stats && stats.diet_stats.length > 0" class="chart-area">
				<view class="bar-chart">
					<view v-for="(s, i) in stats.diet_stats" :key="i" class="bar-col">
						<text class="bar-val" v-if="s.calories > 0">{{ Math.round(s.calories) }}</text>
						<view class="bar-track">
							<view class="bar-fill fill-orange" :style="{ height: getDietBarHeight(s.calories) }"></view>
						</view>
						<text class="bar-day">{{ formatDay(s.day) }}</text>
					</view>
				</view>
			</view>
			<view v-else class="no-data">
				<view class="no-data-icon">
					<AppleIcon name="utensils" color="#8E8E93" :size="40" />
				</view>
				<text class="no-data-text">暂无饮食数据</text>
			</view>
		</view>

		<!-- 每周复盘分享海报弹窗 -->
		<WeeklyReportModal
			:visible="showWeeklyPoster"
			:report="weeklyReport"
			:nickname="userNickname"
			@close="showWeeklyPoster = false"
		/>

		<!-- 单动作新 PR 纪念海报弹窗 -->
		<PRPosterModal
			:visible="showPRPoster"
			:pr="activePRForPoster"
			:nickname="userNickname"
			@close="showPRPoster = false"
		/>
	</view>
</template>

<script>
	import { getStats, getExerciseProgress, getWeeklyReport, getWeeklyCoach } from '../../api/stats'
	import { useUserStore } from '../../store'
	import { isLoggedIn as checkLoggedIn } from '../../utils/authGuard'
	import { isGuestDemoEnabled, getGuestDemoStats, getGuestDemoWeeklyReport } from '../../utils/demoData'
	import { getShareAppMessage, getShareTimeline } from '../../utils/share'
	import { BODY_MEASUREMENT_FIELDS, formatShortDate, formatVolume, getMuscleColor, evaluateDeloadNeed } from '../../utils/statsChart'
	import { formatDurationLabel } from '../../utils/workoutSession'
	import { buildPRHallOfFame } from '../../utils/tdeeCalc'
	import AppleIcon from '../../components/AppleIcon.vue'
	import TrendLineChart from '../../components/TrendLineChart.vue'
	import WeeklyReportModal from '../../components/WeeklyReportModal.vue'
	import PRPosterModal from '../../components/PRPosterModal.vue'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'

	export default {
		components: { AppleIcon, TrendLineChart, WeeklyReportModal, PRPosterModal, TopSafeHeader },
		data() {
			return {
				stats: {},
				weeklyReport: null,
				weeklyCoach: null,
				coachLoading: false,
				showWeeklyPoster: false,
				showPRPoster: false,
				activePRForPoster: null,
				deloadDismissed: false,
				currentPeriod: 'week',
				periods: [
					{ key: 'week', label: '周' },
					{ key: 'month', label: '月' },
					{ key: 'year', label: '年' }
				],
				selectedExerciseId: 0,
				progressPeriod: 'quarter',
				progressRanges: [
					{ key: 'month', label: '30天' },
					{ key: 'quarter', label: '90天' },
					{ key: 'year', label: '1年' },
					{ key: 'all', label: '全部' }
				],
				progressMetric: '1rm',
				progressMetrics: [
					{ key: '1rm', label: '预估 1RM' },
					{ key: 'weight', label: '最高重量' },
					{ key: 'volume', label: '单次容量' }
				],
				progressData: null,
				progressLoading: false,
				selectedMeasurementKey: 'body_fat'
			}
		},
		computed: {
			userNickname() {
				try {
					return useUserStore().userInfo?.nickname || ''
				} catch (e) {
					return ''
				}
			},
			prHall() {
				const bw = Number(this.latestWeightVal || this.weeklyReport?.latest_weight || useUserStore().userInfo?.weight || 0)
				return buildPRHallOfFame(this.trainedExercises, bw)
			},
			weeklyRangeText() {
				const r = this.weeklyReport
				if (!r || !r.week_start || !r.week_end) return ''
				return `${formatShortDate(r.week_start)} ~ ${formatShortDate(r.week_end)}`
			},
			weeklyGoalPct() {
				const r = this.weeklyReport
				if (!r) return '0%'
				const goal = Math.max(1, Number(r.weekly_goal || 4))
				return Math.min(100, Math.round((Number(r.sessions || 0) / goal) * 100)) + '%'
			},
			weeklyDurationText() {
				const sec = Number(this.weeklyReport?.total_duration_seconds || 0)
				return sec > 0 ? formatDurationLabel(sec) : '0 分钟'
			},
			weeklyVolumeDeltaText() {
				const r = this.weeklyReport
				if (!r) return ''
				if (!r.prev_volume) return r.sessions > 0 ? '本周新开启' : '等待开练'
				const pct = Number(r.volume_change_pct || 0)
				if (pct === 0) return '较上周持平'
				return `较上周 ${pct > 0 ? '+' : ''}${pct}%`
			},
			weeklyVolumeDeltaClass() {
				const r = this.weeklyReport
				if (!r || !r.prev_volume) return ''
				const pct = Number(r.volume_change_pct || 0)
				if (pct > 0) return 'delta-up'
				if (pct < 0) return 'delta-down'
				return ''
			},
			weeklyWeightDeltaText() {
				const r = this.weeklyReport
				if (!r || !r.latest_weight) return '本周未记录'
				const d = Number(r.weight_change || 0)
				if (d === 0) return '较上周持平'
				return `较上周 ${d > 0 ? '+' : ''}${d} kg`
			},
			topPadding() {
				const app = getApp()
				return (app.globalData?.customBarHeight || 88) + 8
			},
			workoutTotal() {
				return (this.stats.workout_stats || []).reduce((s, i) => s + i.count, 0)
			},
			dietTotal() {
				return (this.stats.diet_stats || []).reduce((s, i) => s + i.calories, 0)
			},
			dietAvg() {
				const list = (this.stats.diet_stats || []).filter(i => i.calories > 0)
				if (list.length === 0) return 0
				return Math.round(list.reduce((s, i) => s + i.calories, 0) / list.length)
			},
			muscleDistribution() {
				return this.stats.muscle_distribution || []
			},
			trainedExercises() {
				return this.stats.trained_exercises || []
			},
			progressPoints() {
				return this.progressData?.points || []
			},
			progressChartColor() {
				if (this.progressMetric === 'weight') return '#FA114F'
				if (this.progressMetric === 'volume') return '#AF52DE'
				return '#007AFF'
			},
			progressChartPoints() {
				return this.progressPoints.map(pt => ({
					label: formatShortDate(pt.date),
					value: this.progressMetric === 'weight'
						? pt.max_weight
						: (this.progressMetric === 'volume' ? pt.volume : pt.estimated_1rm)
				}))
			},
			recentProgressRows() {
				return [...this.progressPoints].reverse().slice(0, 5)
			},
			currentMetricText() {
				const pts = this.progressPoints
				if (pts.length === 0) return '--'
				const last = pts[pts.length - 1]
				if (this.progressMetric === 'volume') return formatVolume(last.volume)
				if (this.progressMetric === 'weight') return `${last.max_weight} kg`
				return `${last.estimated_1rm} kg`
			},
			peakMetricText() {
				const pts = this.progressPoints
				if (pts.length === 0) return '--'
				if (this.progressMetric === 'volume') {
					const maxV = Math.max(...pts.map(p => Number(p.volume || 0)))
					return formatVolume(maxV)
				}
				if (this.progressMetric === 'weight') return `${this.progressData?.best_weight || 0} kg`
				return `${this.progressData?.best_1rm || 0} kg`
			},
			deltaValue() {
				const pts = this.progressPoints
				if (pts.length < 2) return 0
				if (this.progressMetric === 'volume') {
					return Math.round((pts[pts.length - 1].volume - pts[0].volume) * 10) / 10
				}
				if (this.progressMetric === 'weight') return Number(this.progressData?.delta_weight || 0)
				return Number(this.progressData?.delta_1rm || 0)
			},
			deltaMetricText() {
				if (this.progressPoints.length < 2) return '持平'
				const d = this.deltaValue
				if (d === 0) return '0 kg'
				const sign = d > 0 ? '+' : ''
				if (this.progressMetric === 'volume') return `${sign}${Math.round(d)} kg`
				return `${sign}${d} kg`
			},
			deltaClass() {
				if (this.progressPoints.length < 2 || this.deltaValue === 0) return ''
				return this.deltaValue > 0 ? 'delta-up' : 'delta-down'
			},
			weightChartPoints() {
				return (this.stats.weight_trend || []).map(w => ({
					label: formatShortDate(w.day),
					value: Number(w.weight)
				}))
			},
			latestWeightVal() {
				const list = this.stats.weight_trend || []
				if (list.length === 0) return null
				return list[list.length - 1].weight
			},
			weightDeltaValue() {
				const list = this.stats.weight_trend || []
				if (list.length < 2) return 0
				return Math.round((Number(list[list.length - 1].weight) - Number(list[0].weight)) * 10) / 10
			},
			weightDeltaText() {
				const list = this.stats.weight_trend || []
				if (list.length < 2) return ''
				const d = this.weightDeltaValue
				if (d === 0) return '持平'
				return `${d > 0 ? '+' : ''}${d} kg`
			},
			weightDeltaClass() {
				if (this.weightDeltaValue === 0) return ''
				return this.weightDeltaValue < 0 ? 'delta-up' : 'delta-neutral'
			},
			deloadAdvice() {
				return evaluateDeloadNeed({
					weeklyReport: this.weeklyReport,
					weeklyStreak: Number(this.stats?.weekly_streak || 0)
				})
			},
			targetWeightValue() {
				return Number(this.stats.target_weight || 0)
			},
			measurementTrend() {
				return this.stats.body_measurements_trend || []
			},
			availableMeasurementFields() {
				return BODY_MEASUREMENT_FIELDS.filter(f =>
					this.measurementTrend.some(pt => Number(pt?.[f.key] || 0) > 0)
				)
			},
			activeMeasurementField() {
				return this.availableMeasurementFields.find(f => f.key === this.selectedMeasurementKey)
					|| this.availableMeasurementFields[0]
					|| BODY_MEASUREMENT_FIELDS[0]
			},
			activeMeasurementPoints() {
				const key = this.activeMeasurementField?.key
				if (!key) return []
				return this.measurementTrend
					.filter(pt => Number(pt?.[key] || 0) > 0)
					.map(pt => ({
						label: formatShortDate(pt.day),
						value: Number(pt[key])
					}))
			},
			activeMeasurementLatest() {
				const pts = this.activeMeasurementPoints
				if (pts.length === 0) return null
				return pts[pts.length - 1].value
			},
			activeMeasurementDelta() {
				const pts = this.activeMeasurementPoints
				if (pts.length < 2) return 0
				return Math.round((pts[pts.length - 1].value - pts[0].value) * 10) / 10
			},
			activeMeasurementDeltaText() {
				const pts = this.activeMeasurementPoints
				if (pts.length < 2) return ''
				const d = this.activeMeasurementDelta
				if (d === 0) return '持平'
				return `${d > 0 ? '+' : ''}${d}${this.activeMeasurementField.unit}`
			},
			activeMeasurementDeltaClass() {
				if (this.activeMeasurementDelta === 0) return ''
				return this.activeMeasurementDelta < 0 ? 'delta-up' : 'delta-neutral'
			}
		},
		onShow() { this.load() },
		onShareAppMessage() { return getShareAppMessage('statistics') },
		onShareTimeline() { return getShareTimeline('statistics') },
		watch: {
			currentPeriod() { this.load() }
		},
		methods: {
			async load() {
				if (!checkLoggedIn()) {
					if (isGuestDemoEnabled()) {
						this.stats = getGuestDemoStats()
						this.weeklyReport = getGuestDemoWeeklyReport()
					} else {
						this.stats = {}
						this.weeklyReport = null
					}
					this.progressData = null
					this.selectedExerciseId = 0
					return
				}
				try {
					const [res, weeklyRes] = await Promise.all([
						getStats(this.currentPeriod),
						getWeeklyReport().catch(() => null)
					])
					this.stats = res.data || {}
					if (weeklyRes?.data) {
						this.weeklyReport = weeklyRes.data
						this.restoreCachedCoach(weeklyRes.data.week_start)
					}
					if (this.availableMeasurementFields.length > 0 &&
						!this.availableMeasurementFields.some(f => f.key === this.selectedMeasurementKey)) {
						this.selectedMeasurementKey = this.availableMeasurementFields[0].key
					}
					const exercises = this.stats.trained_exercises || []
					if (exercises.length > 0) {
						const exists = exercises.some(e => e.exercise_id === this.selectedExerciseId)
						if (!exists) {
							this.selectedExerciseId = exercises[0].exercise_id
						}
						await this.loadExerciseProgress()
					} else {
						this.selectedExerciseId = 0
						this.progressData = null
					}
				} catch (e) {}
			},
			async selectExercise(exerciseId) {
				if (this.selectedExerciseId === exerciseId) return
				this.selectedExerciseId = exerciseId
				await this.loadExerciseProgress()
			},
			openPRPoster(pr) {
				if (!pr) return
				this.activePRForPoster = {
					exercise_name: pr.name,
					category: pr.category,
					estimated_1rm: pr.estimated_1rm,
					max_weight: pr.max_weight,
					bw_ratio: pr.bw_ratio,
					sessions: pr.sessions
				}
				this.showPRPoster = true
			},
			dismissDeload() {
				this.deloadDismissed = true
			},
			async selectProgressPeriod(period) {
				if (this.progressPeriod === period) return
				this.progressPeriod = period
				await this.loadExerciseProgress()
			},
			restoreCachedCoach(weekStart) {
				if (!weekStart) return
				try {
					const raw = uni.getStorageSync('vital_weekly_coach_v1')
					const parsed = typeof raw === 'string' ? JSON.parse(raw) : raw
					if (parsed && parsed.week_start === weekStart) {
						this.weeklyCoach = parsed
					}
				} catch (e) {}
			},
			async generateCoach() {
				if (this.coachLoading || !checkLoggedIn()) return
				this.coachLoading = true
				try {
					const res = await getWeeklyCoach()
					if (res?.data) {
						this.weeklyCoach = res.data
						try {
							uni.setStorageSync('vital_weekly_coach_v1', JSON.stringify(res.data))
						} catch (e) {}
					}
				} catch (e) {} finally {
					this.coachLoading = false
				}
			},
			async loadExerciseProgress() {
				if (!this.selectedExerciseId || !checkLoggedIn()) return
				this.progressLoading = true
				try {
					const res = await getExerciseProgress(this.selectedExerciseId, this.progressPeriod)
					this.progressData = res.data || null
				} catch (e) {
					this.progressData = null
				} finally {
					this.progressLoading = false
				}
			},
			formatDay(d) {
				return formatShortDate(d)
			},
			formatVol(v) {
				return formatVolume(v)
			},
			muscleColor(cat) {
				return getMuscleColor(cat)
			},
			getWorkoutBarHeight(count) {
				const max = Math.max(...(this.stats.workout_stats || []).map(s => s.count), 1)
				return Math.max((count / max) * 180, 8) + 'rpx'
			},
			getDietBarHeight(calories) {
				const max = Math.max(...(this.stats.diet_stats || []).map(s => s.calories), 1)
				return Math.max((calories / max) * 180, 8) + 'rpx'
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-lg;
	padding-bottom: calc(220rpx + env(safe-area-inset-bottom));
	min-height: 100vh;
	background: $color-bg;
}

.page-header {
	margin-bottom: $spacing-lg;
	.page-title { @include page-title; }
}

// --- Weekly Review Card ---
.weekly-card {
	@include card;
	padding: $spacing-xl;
	margin-bottom: $spacing-lg;
}

.wc-top {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;
}

.wc-title {
	display: block;
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
}

.wc-range {
	display: block;
	font-size: $font-caption1;
	color: $color-label-tertiary;
	margin-top: 2rpx;
}

.wc-top-actions {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.wc-coach-btn {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 12rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 22rpx;
	font-weight: 600;
	@include press-effect;
	&.loading { opacity: 0.6; }
}

.wc-poster-btn {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 12rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	color: #ffffff;
	font-size: 22rpx;
	font-weight: 600;
	@include press-effect;
}

.coach-box {
	margin-top: $spacing-md;
	padding: $spacing-md;
	border-radius: 20rpx;
	background: var(--accent-tint);
}

.coach-head {
	margin-bottom: 10rpx;
}

.coach-badge {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 4rpx 14rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	text { font-size: 20rpx; font-weight: 600; color: #ffffff; }
}

.coach-summary {
	display: block;
	font-size: $font-footnote;
	font-weight: 600;
	color: $color-label;
	line-height: 1.5;
	margin-bottom: 10rpx;
}

.coach-list {
	display: flex;
	flex-direction: column;
	gap: 6rpx;
	margin-bottom: 10rpx;
}

.coach-hl {
	font-size: 22rpx;
	color: $color-green;
	font-weight: 500;
	line-height: 1.45;
}

.coach-tips {
	padding-top: 10rpx;
	border-top: 0.5rpx solid $color-separator;
	display: flex;
	flex-direction: column;
	gap: 6rpx;
}

.coach-tips-title {
	font-size: 20rpx;
	font-weight: 700;
	color: $color-label-secondary;
	margin-bottom: 2rpx;
}

.coach-tip {
	font-size: 22rpx;
	color: $color-label-secondary;
	line-height: 1.5;
}

.wc-goal-row {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: 10rpx;
}

.wc-goal-main {
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
}

.wc-goal-tag {
	font-size: 22rpx;
	font-weight: 600;
	padding: 4rpx 14rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);

	&.done {
		background: var(--green-tint);
		color: $color-green;
	}
}

.wc-progress-track {
	height: 12rpx;
	border-radius: 999rpx;
	background: $color-fill;
	overflow: hidden;
	margin-bottom: $spacing-lg;
}

.wc-progress-fill {
	height: 100%;
	border-radius: 999rpx;
	background: linear-gradient(90deg, #FA114F, #34C759);
	min-width: 8rpx;
	transition: width 0.35s $ease-apple;
}

.wc-grid {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 14rpx;
}

.wc-cell {
	background: $color-fill;
	border-radius: 20rpx;
	padding: 18rpx 18rpx;
	display: flex;
	flex-direction: column;
	gap: 4rpx;
}

.wc-cell-label {
	font-size: 22rpx;
	color: $color-label-tertiary;
}

.wc-cell-val {
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
}

.wc-cell-sub {
	font-size: 22rpx;
	color: $color-label-secondary;
}

// --- Period Selector ---
.period-bar {
	@include segment-control;
	margin-bottom: $spacing-xl;
}

// --- Stat Card ---
.stat-card {
	@include card;
	margin-bottom: $spacing-md;
	padding: $spacing-xl;

	.stat-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: $spacing-lg;
		gap: $spacing-sm;

		.stat-header-left {
			display: flex;
			align-items: center;
			gap: $spacing-sm;
		}

		.stat-dot {
			width: 14rpx;
			height: 14rpx;
			border-radius: 50%;
			flex-shrink: 0;
		}
		.dot-red { background: $color-red; }
		.dot-green { background: $color-green; }
		.dot-orange { background: $color-accent; }
		.dot-blue { background: #007AFF; }
		.dot-purple { background: #AF52DE; }
		.dot-teal { background: #00C7BE; }

		.stat-label {
			font-size: $font-headline;
			font-weight: 600;
			color: $color-label;
			letter-spacing: -0.3rpx;
		}
		.independent-tag {
			font-size: 20rpx;
			color: $color-label-quaternary;
			background: $color-fill;
			padding: 2rpx 10rpx;
			border-radius: 999rpx;
			font-weight: 500;
		}
		.stat-summary {
			font-size: $font-caption1;
			color: $color-label-tertiary;
			font-weight: 500;
			font-variant-numeric: tabular-nums;
		}
	}
}

// --- Muscle Distribution ---
.stacked-bar {
	display: flex;
	height: 20rpx;
	border-radius: 10rpx;
	overflow: hidden;
	gap: 4rpx;
	margin-bottom: $spacing-lg;
	background: $color-fill;

	.stacked-seg {
		height: 100%;
		border-radius: 6rpx;
	}
}

.muscle-list {
	display: flex;
	flex-direction: column;
	gap: $spacing-md;
}

.muscle-row {
	.muscle-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 8rpx;
	}
	.muscle-name-wrap {
		display: flex;
		align-items: center;
		gap: 10rpx;
	}
	.muscle-dot {
		width: 12rpx;
		height: 12rpx;
		border-radius: 50%;
	}
	.muscle-name {
		font-size: $font-subhead;
		font-weight: 600;
		color: $color-label;
	}
	.muscle-sets {
		font-size: $font-caption2;
		color: $color-label-quaternary;
	}
	.muscle-val-wrap {
		display: flex;
		align-items: baseline;
		gap: 12rpx;
	}
	.muscle-vol {
		font-size: $font-footnote;
		font-weight: 600;
		color: $color-label;
	}
	.muscle-pct {
		font-size: $font-caption2;
		color: $color-label-tertiary;
		min-width: 68rpx;
		text-align: right;
	}
	.muscle-track {
		height: 12rpx;
		background: $color-fill;
		border-radius: 6rpx;
		overflow: hidden;
	}
	.muscle-fill {
		height: 100%;
		border-radius: 6rpx;
		transition: width 0.4s cubic-bezier(0.16, 1, 0.3, 1);
	}
}

// --- Exercise 1RM Progression ---
.mini-range-tabs {
	display: flex;
	align-items: center;
	gap: 8rpx;
	background: $color-fill;
	padding: 4rpx;
	border-radius: 14rpx;

	.mini-range-item {
		font-size: 22rpx;
		color: $color-label-tertiary;
		padding: 6rpx 12rpx;
		border-radius: 10rpx;
		font-weight: 500;

		&.active {
			background: $color-bg-elevated;
			color: $color-label;
			font-weight: 600;
			box-shadow: 0 2rpx 6rpx rgba(0, 0, 0, 0.06);
		}
	}
}

.exercise-chips-scroll {
	width: 100%;
	white-space: nowrap;
	margin-bottom: $spacing-md;
}

.exercise-chips {
	display: inline-flex;
	flex-wrap: nowrap;
	width: max-content;
	gap: 12rpx;
	padding-bottom: 4rpx;
}

.ex-chip {
	display: inline-flex;
	align-items: center;
	flex-shrink: 0;
	white-space: nowrap;
	gap: 8rpx;
	padding: 10rpx 20rpx;
	border-radius: 999rpx;
	background: $color-fill;
	transition: background 0.18s $ease-apple;

	.ex-chip-name {
		font-size: $font-footnote;
		font-weight: 500;
		color: $color-label-secondary;
	}
	.ex-chip-count {
		font-size: 20rpx;
		color: $color-label-quaternary;
	}

	&.active {
		background: #007AFF;
		.ex-chip-name { color: #FFFFFF; font-weight: 600; }
		.ex-chip-count { color: rgba(255, 255, 255, 0.8); }
	}
}

.metric-tabs {
	display: flex;
	gap: 12rpx;
	margin-bottom: $spacing-md;

	.metric-tab {
		font-size: $font-caption1;
		color: $color-label-tertiary;
		padding: 8rpx 18rpx;
		border-radius: 14rpx;
		background: $color-fill;
		font-weight: 500;

		&.active {
			background: rgba(0, 122, 255, 0.14);
			color: #007AFF;
			font-weight: 600;
		}
	}
}

.kpi-strip {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 12rpx;
	margin-bottom: $spacing-md;
}

.kpi-box {
	background: $color-fill;
	border-radius: 18rpx;
	padding: 16rpx 14rpx;
	display: flex;
	flex-direction: column;
	gap: 6rpx;

	.kpi-label {
		font-size: 22rpx;
		color: $color-label-tertiary;
	}
	.kpi-val {
		font-size: $font-subhead;
		font-weight: 700;
		color: $color-label;
	}
}

.delta-up { color: $color-green !important; }
.delta-down { color: $color-red !important; }
.delta-neutral { color: $color-accent !important; }

.line-chart-box {
	margin-top: 8rpx;
}

.progress-log {
	margin-top: $spacing-md;
	padding-top: $spacing-md;
	border-top: 1rpx solid $color-separator;
	display: flex;
	flex-direction: column;
	gap: 12rpx;
}

.progress-log-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	font-size: $font-caption1;

	.pl-date {
		color: $color-label-tertiary;
		width: 84rpx;
	}
	.pl-detail {
		flex: 1;
		color: $color-label-secondary;
	}
	.pl-rm {
		color: #007AFF;
		font-weight: 600;
	}
}

.weight-summary-wrap {
	display: flex;
	align-items: center;
	gap: 10rpx;

	.weight-delta {
		font-size: 22rpx;
		font-weight: 600;
		padding: 4rpx 10rpx;
		border-radius: 10rpx;
		background: $color-fill;
	}
}

.no-data {
	padding: $spacing-2xl 0;
	text-align: center;

	&.compact {
		padding: $spacing-lg 0;
	}

	.no-data-icon {
		width: 72rpx;
		height: 72rpx;
		border-radius: 50%;
		background: $color-fill;
		display: flex;
		align-items: center;
		justify-content: center;
		margin: 0 auto $spacing-sm;
	}
	.no-data-text {
		font-size: $font-subhead;
		color: $color-separator-opaque;
	}
}

// --- Bar Chart ---
.chart-area {
	padding-top: $spacing-md;
}

.bar-chart {
	display: flex;
	align-items: flex-end;
	justify-content: space-around;
	height: 260rpx;

	.bar-col {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;

		.bar-val {
			font-size: $font-caption2;
			color: $color-label-tertiary;
			margin-bottom: $spacing-xs;
			font-weight: 600;
			font-variant-numeric: tabular-nums;
		}

		.bar-track {
			width: 32rpx;
			background: $color-fill;
			border-radius: 16rpx;
			overflow: hidden;
			display: flex;
			align-items: flex-end;
			min-height: 8rpx;
		}

		.bar-fill {
			width: 100%;
			border-radius: 16rpx;
			min-height: 8rpx;
			transition: height 0.5s cubic-bezier(0.16, 1, 0.3, 1);
		}
		.fill-red {
			background: linear-gradient(180deg, $color-red, #DC2626);
		}
		.fill-orange {
			background: linear-gradient(180deg, $color-accent, #EA580C);
		}

		.bar-day {
			font-size: $font-caption2;
			color: $color-label-quaternary;
			margin-top: $spacing-sm;
			font-weight: 500;
		}
	}
}

.dot-gold { background: #FF9500; }

.big3-box {
	background: var(--fill-1);
	border-radius: 18rpx;
	padding: 20rpx;
	margin-bottom: 18rpx;
}

.big3-head {
	display: flex;
	align-items: baseline;
	justify-content: space-between;
	gap: 12rpx;
	margin-bottom: 14rpx;
}

.big3-title {
	font-size: 24rpx;
	font-weight: 600;
	color: $color-label-secondary;
}

.big3-total-wrap {
	display: flex;
	align-items: baseline;
	gap: 10rpx;
}

.big3-total {
	font-size: 36rpx;
	font-weight: 700;
	color: $color-label;
}

.big3-bw {
	padding: 3rpx 12rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 20rpx;
	font-weight: 700;
}

.big3-cols {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 10rpx;
}

.big3-col {
	background: $color-bg-elevated;
	border-radius: 14rpx;
	padding: 12rpx 10rpx;
	text-align: center;
	@include press-effect;
	&.empty { opacity: 0.55; }
}

.big3-col-label {
	display: block;
	font-size: 21rpx;
	color: $color-label-tertiary;
}

.big3-col-val {
	display: block;
	font-size: 26rpx;
	font-weight: 700;
	color: $color-label;
	margin-top: 4rpx;
}

.big3-col-bw {
	display: block;
	font-size: 19rpx;
	font-weight: 600;
	color: var(--accent-text);
	margin-top: 2rpx;
}

.pr-wall-grid {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 12rpx;
}

.pr-wall-item {
	background: var(--fill-1);
	border: 1.5rpx solid transparent;
	border-radius: 16rpx;
	padding: 16rpx 18rpx;
	@include press-effect;
	&.active {
		border-color: var(--accent-fill);
		background: var(--accent-tint);
	}
}

.pr-wall-top {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.pr-wall-dot {
	width: 12rpx;
	height: 12rpx;
	border-radius: 50%;
	flex-shrink: 0;
}

.pr-wall-name {
	font-size: 24rpx;
	font-weight: 600;
	color: $color-label;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.pr-wall-mid {
	display: flex;
	align-items: baseline;
	gap: 6rpx;
	margin-top: 8rpx;
}

.pr-wall-1rm {
	font-size: 34rpx;
	font-weight: 700;
	color: $color-label;
}

.pr-wall-unit {
	font-size: 20rpx;
	color: $color-label-tertiary;
}

.pr-wall-foot {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 8rpx;
	margin-top: 6rpx;
}

.pr-wall-sub {
	font-size: 21rpx;
	color: $color-label-tertiary;
}

.pr-wall-bw {
	font-size: 20rpx;
	font-weight: 700;
	color: var(--accent-text);
}

.pr-wall-share {
	padding: 4rpx 12rpx;
	border-radius: 999rpx;
	background: var(--orange-tint);
	color: var(--orange);
	font-size: 20rpx;
	font-weight: 700;
}

.deload-card {
	margin-top: 20rpx;
	padding: 20rpx 22rpx;
	border-radius: 20rpx;
	background: var(--orange-tint);
	border: 1rpx solid var(--separator);
}
.dl-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: 10rpx;
}
.dl-badge {
	padding: 4rpx 12rpx;
	border-radius: 999rpx;
	background: var(--orange);
	color: #ffffff;
	font-size: 20rpx;
	font-weight: 700;
}
.dl-dismiss {
	font-size: 22rpx;
	color: var(--label-3);
}
.dl-title {
	display: block;
	font-size: 28rpx;
	font-weight: 700;
	color: var(--label);
}
.dl-reason {
	display: block;
	font-size: 23rpx;
	color: var(--label-2);
	margin-top: 6rpx;
	line-height: 1.45;
}
.dl-tips {
	margin-top: 10rpx;
	display: flex;
	flex-direction: column;
	gap: 6rpx;
}
.dl-tip {
	font-size: 22rpx;
	color: var(--label-2);
	line-height: 1.4;
}
</style>
