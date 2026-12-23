<template>
	<view class="streak-card" @tap="$emit('tap-card')">
		<view class="streak-top">
			<view class="streak-main">
				<view class="streak-flame" :class="{ active: isStreakActive }">
					<AppleIcon name="flame" :color="isStreakActive ? '#FFFFFF' : '#8E8E93'" :size="32" />
				</view>
				<view class="streak-title-col">
					<view class="streak-headline">
						<text class="streak-num tabular-nums">{{ headlineNumber }}</text>
						<text class="streak-unit">{{ headlineUnit }}</text>
					</view>
					<text class="streak-sub tabular-nums">
						本周 {{ weeklyWorkouts }}/{{ weeklyGoal }} 场 · 近 30 天打卡 {{ activeDays30 }} 天{{ longestStreak > 0 ? ` · 最长 ${longestStreak} 天` : '' }}
					</text>
				</view>
			</view>
			<AppleIcon name="chevron-right" color="#8E8E93" :size="30" />
		</view>

		<!-- 30 天活跃热力点阵（3 行 × 10 列） -->
		<view class="streak-grid">
			<view
				v-for="(item, idx) in normalizedDays"
				:key="item.date"
				class="streak-cell"
				:class="[
					'level-' + getLevel(item.workouts),
					{ today: idx === normalizedDays.length - 1 }
				]"
			></view>
		</view>

		<view class="streak-foot">
			<text class="streak-foot-label">{{ startLabel }}</text>
			<view class="streak-legend">
				<text class="legend-text">低</text>
				<view class="legend-dot level-0"></view>
				<view class="legend-dot level-1"></view>
				<view class="legend-dot level-2"></view>
				<view class="legend-dot level-3"></view>
				<text class="legend-text">高</text>
			</view>
			<text class="streak-foot-label">今天</text>
		</view>
	</view>
</template>

<script setup>
import { computed } from 'vue'
import AppleIcon from './AppleIcon.vue'
import { buildFallback30Days, formatShortDate, getStreakLevel } from '../utils/statsChart'

const props = defineProps({
	currentStreak: { type: Number, default: 0 },
	longestStreak: { type: Number, default: 0 },
	activeDays30: { type: Number, default: 0 },
	weeklyWorkouts: { type: Number, default: 0 },
	weeklyGoal: { type: Number, default: 4 },
	weeklyStreak: { type: Number, default: 0 },
	recent30Days: { type: Array, default: () => [] }
})

defineEmits(['tap-card'])

const isStreakActive = computed(() => props.weeklyStreak > 0 || props.weeklyWorkouts > 0 || props.currentStreak > 0)
const headlineNumber = computed(() => {
	if (props.weeklyStreak > 0) return props.weeklyStreak
	return props.weeklyWorkouts
})
const headlineUnit = computed(() => {
	if (props.weeklyStreak > 0) return '周连续达标'
	return `/ ${props.weeklyGoal} 场本周训练`
})

const normalizedDays = computed(() => {
	if (Array.isArray(props.recent30Days) && props.recent30Days.length === 30) {
		return props.recent30Days
	}
	return buildFallback30Days()
})

const startLabel = computed(() => {
	const first = normalizedDays.value[0]
	return first ? formatShortDate(first.date) : '30天前'
})

const getLevel = (workouts) => getStreakLevel(workouts)
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.streak-card {
	@include card;
	margin: 0 $spacing-lg $spacing-lg;
	padding: $spacing-lg;
	transition: transform 0.18s $ease-apple;

	&:active {
		transform: scale(0.99);
	}
}

.streak-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: $spacing-md;
}

.streak-main {
	display: flex;
	align-items: center;
	gap: $spacing-md;
}

.streak-flame {
	width: 68rpx;
	height: 68rpx;
	border-radius: 20rpx;
	background: $color-fill;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;

	&.active {
		background: linear-gradient(135deg, #FF9500, #FA114F);
		box-shadow: 0 6rpx 16rpx rgba(250, 17, 79, 0.25);
	}
}

.streak-title-col {
	display: flex;
	flex-direction: column;
	gap: 4rpx;
}

.streak-headline {
	display: flex;
	align-items: baseline;
	gap: 8rpx;
}

.streak-num {
	font-size: 42rpx;
	font-weight: 800;
	color: $color-label;
	line-height: 1;
	letter-spacing: -1rpx;
}

.streak-unit {
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
}

.streak-sub {
	font-size: $font-caption1;
	color: $color-label-tertiary;
}

.streak-grid {
	display: grid;
	grid-template-columns: repeat(10, 1fr);
	gap: 10rpx;
	margin-bottom: $spacing-sm;
}

.streak-cell {
	height: 26rpx;
	border-radius: 8rpx;
	background: $color-fill;

	&.level-1 {
		background: rgba(250, 17, 79, 0.38);
	}
	&.level-2 {
		background: rgba(250, 17, 79, 0.72);
	}
	&.level-3 {
		background: #FA114F;
	}
	&.today {
		box-shadow: inset 0 0 0 2.5rpx $color-label;
	}
}

.streak-foot {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.streak-foot-label {
	font-size: $font-caption2;
	color: $color-label-quaternary;
	font-variant-numeric: tabular-nums;
}

.streak-legend {
	display: flex;
	align-items: center;
	gap: 6rpx;

	.legend-text {
		font-size: 20rpx;
		color: $color-label-quaternary;
	}

	.legend-dot {
		width: 14rpx;
		height: 14rpx;
		border-radius: 4rpx;
		background: $color-fill;

		&.level-1 { background: rgba(250, 17, 79, 0.38); }
		&.level-2 { background: rgba(250, 17, 79, 0.72); }
		&.level-3 { background: #FA114F; }
	}
}
</style>
