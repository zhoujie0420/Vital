<template>
	<view v-if="visible" class="drawer-mask" @tap="$emit('close')">
		<view class="drawer-sheet" @tap.stop>
			<view class="sheet-handle"></view>
			<view class="drawer-head">
				<view>
					<text class="drawer-title">{{ exercise?.name || '动作档案' }}</text>
					<text class="drawer-sub">{{ exercise?.category || '力量' }} · 累计训练 {{ history?.total_sessions || 0 }} 次</text>
				</view>
				<view class="drawer-head-right">
					<text class="drawer-tut-btn" @tap="$emit('open-tutorial', exercise)">教学 ▶</text>
					<text class="drawer-close" @tap="$emit('close')">关闭</text>
				</view>
			</view>

			<!-- 核心 PR 指标 -->
			<view class="kpi-row">
				<view class="kpi-card">
					<text class="kpi-label">历史最重</text>
					<text class="kpi-val tabular-nums">{{ maxWeightText }}</text>
				</view>
				<view class="kpi-card">
					<text class="kpi-label">预估 1RM</text>
					<text class="kpi-val accent tabular-nums">{{ est1RMText }}</text>
				</view>
				<view class="kpi-card">
					<text class="kpi-label">单组最多</text>
					<text class="kpi-val tabular-nums">{{ history?.max_reps || 0 }} 次</text>
				</view>
			</view>

			<!-- 上次动作备忘 -->
			<view v-if="history?.last_note" class="memo-banner">
				<text class="memo-label">上次动作备忘</text>
				<text class="memo-text">{{ history.last_note }}</text>
			</view>

			<!-- 近期 1RM 迷你趋势图 -->
			<view v-if="chartPoints.length >= 2" class="chart-card">
				<text class="section-label">近期预估 1RM 趋势</text>
				<TrendLineChart :points="chartPoints" color="#007AFF" :unit="unit" :height="210" />
			</view>

			<!-- 最近 5 次训练明细 -->
			<text class="section-label">最近训练记录</text>
			<scroll-view scroll-y class="sessions-scroll">
				<view v-if="recentSessions.length === 0" class="empty-hist">
					<text>还没有该动作的历史记录，完成本次训练后将自动建档</text>
				</view>
				<view v-for="(s, idx) in recentSessions" :key="idx" class="session-item">
					<view class="si-top">
						<text class="si-date tabular-nums">{{ s.date || '历史记录' }}</text>
						<text class="si-meta tabular-nums">容量 {{ Math.round(s.volume || 0) }}kg · 1RM {{ s.estimated_1rm || 0 }}kg</text>
					</view>
					<view class="si-sets">
						<text
							v-for="(st, j) in s.sets"
							:key="j"
							class="si-chip tabular-nums"
							:class="st.set_type || 'normal'"
						>{{ formatSetChip(st) }}</text>
					</view>
					<text v-if="s.notes" class="si-note">备注：{{ s.notes }}</text>
				</view>
			</scroll-view>
		</view>
	</view>
</template>

<script>
import { kgToDisplay } from '../utils/workoutSession'
import { formatShortDate } from '../utils/statsChart'
import TrendLineChart from './TrendLineChart.vue'

export default {
	name: 'ExerciseHistoryDrawer',
	components: { TrendLineChart },
	props: {
		visible: { type: Boolean, default: false },
		exercise: { type: Object, default: null },
		history: { type: Object, default: null },
		unit: { type: String, default: 'kg' }
	},
	emits: ['close', 'open-tutorial'],
	computed: {
		maxWeightText() {
			if (!this.history || !this.history.total_sessions) return '--'
			const w = Number(this.history.max_weight || 0)
			return w > 0 ? `${kgToDisplay(w, this.unit)} ${this.unit}` : '自重'
		},
		est1RMText() {
			const rm = Number(this.history?.estimated_1rm || 0)
			return rm > 0 ? `${kgToDisplay(rm, this.unit)} ${this.unit}` : '--'
		},
		recentSessions() {
			return this.history?.recent_sessions || []
		},
		chartPoints() {
			return [...this.recentSessions]
				.reverse()
				.filter(s => Number(s.estimated_1rm || 0) > 0)
				.map(s => ({
					label: formatShortDate(s.date),
					value: Number(kgToDisplay(s.estimated_1rm, this.unit))
				}))
		}
	},
	methods: {
		formatSetChip(st) {
			const prefix = st.set_type === 'warmup' ? 'W ' : st.set_type === 'dropset' ? 'D ' : st.set_type === 'failure' ? 'F ' : ''
			const wStr = st.weight > 0 ? `${kgToDisplay(st.weight, this.unit)}${this.unit}` : '自重'
			const rpeStr = st.rpe > 0 ? ` @${st.rpe}` : ''
			return `${prefix}${wStr}×${st.reps}${rpeStr}`
		}
	}
}
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.drawer-mask {
	position: fixed;
	top: 0;
	right: 0;
	bottom: 0;
	left: 0;
	inset: 0;
	background: rgba(0, 0, 0, 0.5);
	z-index: 1200;
	display: flex;
	align-items: flex-end;
}

.drawer-sheet {
	width: 100%;
	max-height: 82vh;
	background: $color-bg-elevated;
	border-radius: 32rpx 32rpx 0 0;
	padding: 16rpx $spacing-lg calc(28rpx + env(safe-area-inset-bottom));
	display: flex;
	flex-direction: column;
}

.sheet-handle {
	width: 72rpx;
	height: 8rpx;
	border-radius: 999rpx;
	background: $color-separator-opaque;
	margin: 0 auto 16rpx;
}

.drawer-head {
	display: flex;
	justify-content: space-between;
	align-items: flex-start;
	margin-bottom: $spacing-md;
}

.drawer-title {
	display: block;
	font-size: $font-title3;
	font-weight: 700;
	color: $color-label;
}

.drawer-sub {
	display: block;
	font-size: $font-caption1;
	color: $color-label-tertiary;
	margin-top: 4rpx;
}

.drawer-head-right {
	display: flex;
	align-items: center;
	gap: 14rpx;
}

.drawer-tut-btn {
	padding: 8rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 23rpx;
	font-weight: 700;
}

.drawer-close {
	font-size: $font-subhead;
	color: var(--accent-text);
	font-weight: 600;
	padding: 6rpx 10rpx;
}

.kpi-row {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 12rpx;
	margin-bottom: $spacing-md;
}

.kpi-card {
	background: $color-fill;
	border-radius: 18rpx;
	padding: 16rpx 14rpx;
	text-align: center;
}

.kpi-label {
	display: block;
	font-size: 20rpx;
	color: $color-label-tertiary;
	margin-bottom: 6rpx;
}

.kpi-val {
	display: block;
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
	&.accent { color: var(--accent-text); }
}

.memo-banner {
	background: var(--yellow-tint);
	border-left: 6rpx solid var(--yellow);
	border-radius: 14rpx;
	padding: 12rpx 16rpx;
	margin-bottom: $spacing-md;
}

.memo-label {
	display: block;
	font-size: 20rpx;
	font-weight: 700;
	color: var(--yellow);
	margin-bottom: 4rpx;
}

.memo-text {
	display: block;
	font-size: $font-footnote;
	color: $color-label;
	line-height: 1.45;
}

.chart-card {
	background: $color-fill;
	border-radius: 20rpx;
	padding: 14rpx 14rpx 8rpx;
	margin-bottom: $spacing-md;
}

.section-label {
	display: block;
	font-size: $font-caption1;
	font-weight: 600;
	color: $color-label-secondary;
	margin-bottom: 10rpx;
}

.sessions-scroll {
	max-height: 38vh;
}

.empty-hist {
	padding: 40rpx 0;
	text-align: center;
	text {
		font-size: $font-footnote;
		color: $color-label-tertiary;
	}
}

.session-item {
	background: $color-fill;
	border-radius: 18rpx;
	padding: 14rpx 16rpx;
	margin-bottom: 12rpx;
}

.si-top {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: 10rpx;
}

.si-date {
	font-size: $font-footnote;
	font-weight: 700;
	color: $color-label;
}

.si-meta {
	font-size: 20rpx;
	color: $color-label-tertiary;
}

.si-sets {
	display: flex;
	flex-wrap: wrap;
	gap: 8rpx;
}

.si-chip {
	padding: 4rpx 12rpx;
	border-radius: 10rpx;
	background: $color-bg-elevated;
	font-size: 22rpx;
	color: $color-label;
	font-weight: 500;
	&.warmup { color: #FF9500; background: rgba(255, 149, 0, 0.12); }
	&.dropset { color: #AF52DE; background: rgba(175, 82, 222, 0.12); }
	&.failure { color: #FF3B30; background: rgba(255, 59, 48, 0.12); }
}

.si-note {
	display: block;
	margin-top: 8rpx;
	font-size: 22rpx;
	color: $color-label-secondary;
}
</style>
