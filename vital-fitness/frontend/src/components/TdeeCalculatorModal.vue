<template>
	<view v-if="visible" class="modal-mask" @tap="emitClose">
		<view class="tdee-sheet" @tap.stop>
			<view class="sheet-handle"></view>
			<view class="sheet-head">
				<text class="sheet-title">TDEE 热量与营养计算器</text>
				<text class="sheet-close" @tap="emitClose">关闭</text>
			</view>

			<scroll-view scroll-y class="tdee-scroll">
				<!-- 基础身体参数 -->
				<view class="gender-seg">
					<text class="g-item" :class="{ active: gender === 1 }" @tap="gender = 1">男</text>
					<text class="g-item" :class="{ active: gender === 2 }" @tap="gender = 2">女</text>
					<text class="g-item" :class="{ active: gender === 0 }" @tap="gender = 0">通用</text>
				</view>

				<view class="inputs-grid">
					<view class="in-box">
						<text class="in-label">体重 (kg)</text>
						<input v-model="weightKg" type="digit" class="in-input tabular-nums" placeholder="70" />
					</view>
					<view class="in-box">
						<text class="in-label">身高 (cm)</text>
						<input v-model="heightCm" type="digit" class="in-input tabular-nums" placeholder="175" />
					</view>
					<view class="in-box">
						<text class="in-label">年龄</text>
						<input v-model="age" type="number" class="in-input tabular-nums" placeholder="26" />
					</view>
				</view>

				<!-- 活动强度 -->
				<text class="block-label">日常活动与训练频率</text>
				<view class="activity-grid">
					<view
						v-for="lv in activityLevels"
						:key="lv.key"
						class="act-chip"
						:class="{ active: activityMultiplier === lv.multiplier }"
						@tap="activityMultiplier = lv.multiplier"
					>
						<text class="act-title">{{ lv.label }}</text>
						<text class="act-desc">{{ lv.desc }}</text>
					</view>
				</view>

				<!-- 目标模式 -->
				<text class="block-label">当前阶段目标</text>
				<view class="goal-row">
					<view
						v-for="g in goalModes"
						:key="g.key"
						class="goal-chip"
						:class="{ active: goalMode === g.key }"
						@tap="goalMode = g.key"
					>
						<text class="goal-name">{{ g.label }}</text>
						<text class="goal-desc">{{ g.desc }}</text>
					</view>
				</view>

				<!-- 科学计算结果卡片 -->
				<view v-if="result" class="result-card">
					<view class="res-top">
						<view class="res-kpi">
							<text class="res-kpi-label">基础代谢 BMR</text>
							<text class="res-kpi-val tabular-nums">{{ result.bmr }} kcal</text>
						</view>
						<view class="res-kpi">
							<text class="res-kpi-label">每日消耗 TDEE</text>
							<text class="res-kpi-val tabular-nums">{{ result.tdee }} kcal</text>
						</view>
					</view>

					<view class="res-target">
						<text class="res-target-label">推荐每日摄入（{{ result.goalLabel }}）</text>
						<view class="res-target-num">
							<text class="res-cal tabular-nums">{{ result.targetCalories }}</text>
							<text class="res-unit">kcal / 天</text>
						</view>
					</view>

					<view class="macro-bar">
						<view class="mb-seg seg-p" :style="{ width: result.proteinPct + '%' }"></view>
						<view class="mb-seg seg-c" :style="{ width: result.carbsPct + '%' }"></view>
						<view class="mb-seg seg-f" :style="{ width: result.fatPct + '%' }"></view>
					</view>

					<view class="macro-grid">
						<view class="mg-cell">
							<view class="mg-dot seg-p"></view>
							<text class="mg-name">蛋白质 {{ result.proteinPct }}%</text>
							<text class="mg-val tabular-nums">{{ result.proteinG }} g</text>
						</view>
						<view class="mg-cell">
							<view class="mg-dot seg-c"></view>
							<text class="mg-name">碳水 {{ result.carbsPct }}%</text>
							<text class="mg-val tabular-nums">{{ result.carbsG }} g</text>
						</view>
						<view class="mg-cell">
							<view class="mg-dot seg-f"></view>
							<text class="mg-name">脂肪 {{ result.fatPct }}%</text>
							<text class="mg-val tabular-nums">{{ result.fatG }} g</text>
						</view>
					</view>
				</view>
				<view v-else class="result-empty">
					<text>请填写有效身高和体重以计算 TDEE</text>
				</view>
			</scroll-view>

			<view class="sheet-footer">
				<view class="apply-btn" :class="{ disabled: !result }" @tap="applyAsDietPlan">
					<text>一键设为当前饮食方案</text>
				</view>
			</view>
		</view>
	</view>
</template>

<script setup>
	import { ref, computed, watch } from 'vue'
	import { ACTIVITY_LEVELS, GOAL_MODES, calculateTDEE } from '../utils/tdeeCalc'
	import { useDietPlanStore } from '../store/dietPlan'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../utils/authGuard'

	const props = defineProps({
		visible: { type: Boolean, default: false },
		initialWeight: { type: [Number, String], default: '' },
		initialHeight: { type: [Number, String], default: '' },
		initialGender: { type: Number, default: 1 }
	})

	const emit = defineEmits(['close', 'applied'])

	const activityLevels = ACTIVITY_LEVELS
	const goalModes = GOAL_MODES

	const gender = ref(1)
	const weightKg = ref('70')
	const heightCm = ref('175')
	const age = ref('26')
	const activityMultiplier = ref(1.55)
	const goalMode = ref('cut')

	watch(() => props.visible, (val) => {
		if (val) {
			if (props.initialWeight && Number(props.initialWeight) > 0) {
				weightKg.value = String(props.initialWeight)
			}
			if (props.initialHeight && Number(props.initialHeight) > 0) {
				heightCm.value = String(props.initialHeight)
			}
			if (props.initialGender === 1 || props.initialGender === 2 || props.initialGender === 0) {
				gender.value = props.initialGender
			}
		}
	})

	const result = computed(() => calculateTDEE({
		gender: gender.value,
		weightKg: parseFloat(weightKg.value),
		heightCm: parseFloat(heightCm.value),
		age: parseInt(age.value, 10) || 26,
		activityMultiplier: activityMultiplier.value,
		goalMode: goalMode.value
	}))

	const emitClose = () => emit('close')

	const applyAsDietPlan = () => {
		if (!result.value) return
		if (!checkLoggedIn()) {
			requireLogin()
			return
		}
		const r = result.value
		try {
			const dietPlanStore = useDietPlanStore()
			dietPlanStore.init()
			const plan = dietPlanStore.createCustomPlan({
				name: `TDEE ${r.goalLabel} (${r.targetCalories}kcal)`,
				calories: r.targetCalories,
				protein: r.proteinG,
				carbs: r.carbsG,
				fat: r.fatG
			})
			dietPlanStore.activatePlan(plan.id)
			uni.showToast({ title: '已应用为当前饮食方案', icon: 'success' })
			emit('applied', plan)
			emit('close')
		} catch (e) {
			uni.showToast({ title: '方案应用失败，请重试', icon: 'none' })
		}
	}
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.modal-mask {
	position: fixed;
	inset: 0;
	z-index: 1200;
	background: rgba(0, 0, 0, 0.45);
	display: flex;
	align-items: flex-end;
	justify-content: center;
}

.tdee-sheet {
	width: 100%;
	max-height: 88vh;
	background: $color-bg-elevated;
	border-radius: 32rpx 32rpx 0 0;
	padding: 16rpx $spacing-xl calc(28rpx + env(safe-area-inset-bottom));
	display: flex;
	flex-direction: column;
	box-sizing: border-box;
}

.sheet-handle {
	width: 72rpx;
	height: 8rpx;
	border-radius: 999rpx;
	background: $color-separator-opaque;
	margin: 0 auto 14rpx;
}

.sheet-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: 18rpx;
	.sheet-title { font-size: $font-headline; font-weight: 700; color: $color-label; }
	.sheet-close { font-size: $font-subhead; font-weight: 600; color: var(--accent-text); }
}

.tdee-scroll {
	max-height: 66vh;
}

.gender-seg {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 8rpx;
	background: $color-fill;
	padding: 6rpx;
	border-radius: 16rpx;
	margin-bottom: 16rpx;
}

.g-item {
	text-align: center;
	padding: 12rpx 0;
	border-radius: 12rpx;
	font-size: 26rpx;
	font-weight: 600;
	color: $color-label-secondary;
	&.active {
		background: $color-bg-elevated;
		color: $color-label;
		box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.08);
	}
}

.inputs-grid {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 12rpx;
	margin-bottom: 18rpx;
}

.in-box {
	background: $color-fill;
	border-radius: 16rpx;
	padding: 12rpx 14rpx;
}

.in-label {
	display: block;
	font-size: 21rpx;
	color: $color-label-tertiary;
	margin-bottom: 4rpx;
}

.in-input {
	font-size: 30rpx;
	font-weight: 700;
	color: $color-label;
	height: 44rpx;
}

.block-label {
	display: block;
	font-size: 24rpx;
	font-weight: 600;
	color: $color-label-secondary;
	margin-bottom: 10rpx;
}

.activity-grid {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 10rpx;
	margin-bottom: 18rpx;
}

.act-chip {
	background: $color-fill;
	border: 1.5rpx solid transparent;
	border-radius: 16rpx;
	padding: 14rpx 16rpx;
	&.active {
		border-color: var(--accent-fill);
		background: var(--accent-tint);
		.act-title { color: var(--accent-text); }
	}
}

.act-title {
	display: block;
	font-size: 25rpx;
	font-weight: 700;
	color: $color-label;
}

.act-desc {
	display: block;
	font-size: 20rpx;
	color: $color-label-tertiary;
	margin-top: 2rpx;
}

.goal-row {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 10rpx;
	margin-bottom: 18rpx;
}

.goal-chip {
	background: $color-fill;
	border: 1.5rpx solid transparent;
	border-radius: 16rpx;
	padding: 14rpx 10rpx;
	text-align: center;
	&.active {
		border-color: var(--accent-fill);
		background: var(--accent-tint);
		.goal-name { color: var(--accent-text); }
	}
}

.goal-name {
	display: block;
	font-size: 25rpx;
	font-weight: 700;
	color: $color-label;
}

.goal-desc {
	display: block;
	font-size: 19rpx;
	color: $color-label-tertiary;
	margin-top: 4rpx;
	line-height: 1.3;
}

.result-card {
	background: var(--fill-1);
	border-radius: 20rpx;
	padding: 20rpx;
	margin-bottom: 16rpx;
}

.res-top {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 12rpx;
	margin-bottom: 16rpx;
}

.res-kpi {
	background: $color-bg-elevated;
	border-radius: 14rpx;
	padding: 12rpx 16rpx;
}

.res-kpi-label {
	display: block;
	font-size: 21rpx;
	color: $color-label-tertiary;
}

.res-kpi-val {
	display: block;
	font-size: 28rpx;
	font-weight: 700;
	color: $color-label;
	margin-top: 4rpx;
}

.res-target {
	display: flex;
	align-items: baseline;
	justify-content: space-between;
	margin-bottom: 14rpx;
}

.res-target-label {
	font-size: 24rpx;
	font-weight: 600;
	color: $color-label-secondary;
}

.res-target-num {
	display: flex;
	align-items: baseline;
	gap: 6rpx;
}

.res-cal {
	font-size: 44rpx;
	font-weight: 800;
	color: var(--accent-text);
}

.res-unit {
	font-size: 22rpx;
	color: $color-label-tertiary;
}

.macro-bar {
	display: flex;
	height: 12rpx;
	border-radius: 999rpx;
	overflow: hidden;
	gap: 3rpx;
	margin-bottom: 14rpx;
}

.mb-seg { height: 100%; }
.seg-p { background: #00A8C8; }
.seg-c { background: #FF9500; }
.seg-f { background: #FFCC00; }

.macro-grid {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 10rpx;
}

.mg-cell {
	background: $color-bg-elevated;
	border-radius: 14rpx;
	padding: 12rpx;
	text-align: center;
}

.mg-dot {
	width: 12rpx;
	height: 12rpx;
	border-radius: 50%;
	margin: 0 auto 6rpx;
}

.mg-name {
	display: block;
	font-size: 20rpx;
	color: $color-label-tertiary;
}

.mg-val {
	display: block;
	font-size: 28rpx;
	font-weight: 700;
	color: $color-label;
	margin-top: 4rpx;
}

.result-empty {
	padding: 32rpx;
	text-align: center;
	font-size: 24rpx;
	color: $color-label-tertiary;
}

.sheet-footer {
	padding-top: 14rpx;
}

.apply-btn {
	@include primary-button;
	&.disabled { opacity: 0.45; }
}
</style>
