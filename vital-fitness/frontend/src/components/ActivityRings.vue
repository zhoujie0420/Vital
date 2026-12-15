<template>
	<view class="activity-card">
		<view class="activity-header">
			<view class="activity-title-group">
				<text class="activity-eyebrow">健身记录</text>
				<text class="activity-date">{{ dateLabel }}</text>
			</view>
			<text class="activity-hint">点击圆环快速记录</text>
		</view>

		<view class="ring-trio">
			<view class="ring-col" @tap="$emit('tap-workout')">
				<view class="ring-wrap">
					<image class="ring-svg" :src="workoutRingSvg" mode="aspectFit" aria-hidden="true" />
					<view class="ring-center">
						<text class="ring-value tabular-nums">{{ workoutDisplayValue }}</text>
						<text class="ring-unit">{{ isWeeklyMode ? '场' : '次' }}</text>
					</view>
				</view>
				<text class="ring-title ring-title-move">{{ isWeeklyMode ? '本周训练' : '训练' }}</text>
				<text class="ring-sub tabular-nums">{{ workoutSubLabel }}</text>
			</view>

			<view class="ring-col" @tap="$emit('tap-diet')">
				<view class="ring-wrap">
					<image class="ring-svg" :src="dietRingSvg" mode="aspectFit" aria-hidden="true" />
					<view class="ring-center">
						<text class="ring-value tabular-nums">{{ todayCalories }}</text>
						<text class="ring-unit">千卡</text>
					</view>
				</view>
				<text class="ring-title ring-title-diet">热量</text>
				<text class="ring-sub tabular-nums">目标 {{ calorieGoal }}</text>
			</view>

			<view class="ring-col" @tap="$emit('tap-weight')">
				<view class="ring-wrap">
					<image class="ring-svg" :src="weightRingSvg" mode="aspectFit" aria-hidden="true" />
					<view class="ring-center">
						<text class="ring-value tabular-nums">{{ latestWeight || '--' }}</text>
						<text class="ring-unit">kg</text>
					</view>
				</view>
				<text class="ring-title ring-title-body">体重</text>
				<text class="ring-sub">{{ latestWeight ? '已记录' : '去记录' }}</text>
			</view>
		</view>
	</view>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
	dateLabel: { type: String, default: '' },
	todayWorkouts: { type: Number, default: 0 },
	workoutGoal: { type: Number, default: 1 },
	weeklyWorkouts: { type: Number, default: null },
	weeklyGoal: { type: Number, default: 0 },
	todayCalories: { type: Number, default: 0 },
	calorieGoal: { type: Number, default: 2000 },
	latestWeight: { type: [Number, String], default: '' }
})

defineEmits(['tap-workout', 'tap-diet', 'tap-weight'])

const isWeeklyMode = computed(() => props.weeklyWorkouts !== null && props.weeklyGoal > 0)
const workoutDisplayValue = computed(() => isWeeklyMode.value ? props.weeklyWorkouts : props.todayWorkouts)
const workoutSubLabel = computed(() => {
	if (isWeeklyMode.value) {
		if (props.todayWorkouts > 0) return `今日已练 · 目标 ${props.weeklyGoal}`
		return `周目标 ${props.weeklyGoal} 场`
	}
	return `目标 ${props.workoutGoal} 次`
})

function buildRingSvg(progress, color, trackColor) {
	const r = 40
	const c = 2 * Math.PI * r
	const clamped = Math.max(0.04, Math.min(progress, 1))
	const dash = (clamped * c).toFixed(2)
	const gap = (c - clamped * c).toFixed(2)
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">` +
		`<circle cx="50" cy="50" r="${r}" fill="none" stroke="${trackColor}" stroke-width="10"/>` +
		`<circle cx="50" cy="50" r="${r}" fill="none" stroke="${color}" stroke-width="10" stroke-linecap="round" stroke-dasharray="${dash} ${gap}" transform="rotate(-90 50 50)"/>` +
		`</svg>`
	return 'data:image/svg+xml;utf8,' + encodeURIComponent(svg)
}

const workoutRingSvg = computed(() => {
	const current = isWeeklyMode.value ? props.weeklyWorkouts : props.todayWorkouts
	const goal = isWeeklyMode.value ? props.weeklyGoal : props.workoutGoal
	const pct = goal > 0 ? current / goal : 0
	return buildRingSvg(pct, '#FA114F', 'rgba(250,17,79,0.18)')
})

const dietRingSvg = computed(() => {
	const pct = props.calorieGoal > 0 ? props.todayCalories / props.calorieGoal : 0
	return buildRingSvg(pct, '#34C759', 'rgba(52,199,89,0.18)')
})

const weightRingSvg = computed(() => {
	const pct = props.latestWeight ? 1 : 0.08
	return buildRingSvg(pct, '#00A8C8', 'rgba(0,168,200,0.18)')
})
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.activity-card {
	@include card;
	margin: 0 $spacing-lg $spacing-lg;
	padding: $spacing-lg;
}

.activity-header {
	display: flex;
	justify-content: space-between;
	align-items: baseline;
	margin-bottom: $spacing-lg;

	.activity-title-group {
		display: flex;
		align-items: baseline;
		gap: $spacing-sm;
	}
	.activity-eyebrow {
		font-size: $font-headline;
		font-weight: 600;
		color: var(--label);
	}
	.activity-date {
		font-size: $font-footnote;
		color: var(--label-2);
		font-weight: 500;
	}
	.activity-hint {
		font-size: $font-caption1;
		color: var(--label-2);
	}
}

.ring-trio {
	display: flex;
	justify-content: space-around;
	align-items: flex-start;
	gap: $spacing-sm;
}

.ring-col {
	flex: 1;
	display: flex;
	flex-direction: column;
	align-items: center;
	min-height: 88rpx;
	cursor: pointer;
	@include press-effect;
}

.ring-wrap {
	position: relative;
	width: 176rpx;
	height: 176rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	margin-bottom: $spacing-sm;
}

.ring-svg {
	position: absolute;
	inset: 0;
	width: 100%;
	height: 100%;
}

.ring-center {
	position: relative;
	z-index: 1;
	text-align: center;

	.ring-value {
		display: block;
		font-size: 36rpx;
		font-weight: 700;
		color: var(--label);
		line-height: 1.1;
		letter-spacing: -0.8rpx;
	}
	.ring-unit {
		display: block;
		font-size: $font-caption2;
		color: var(--label-2);
		margin-top: 2rpx;
		font-weight: 500;
	}
}

.ring-title {
	font-size: $font-subhead;
	font-weight: 600;
	line-height: 1.3;
}
.ring-title-move { color: var(--pink); }
.ring-title-diet { color: var(--green); }
.ring-title-body { color: var(--teal); }

.ring-sub {
	font-size: $font-caption1;
	color: var(--label-2);
	margin-top: 2rpx;
}
</style>
