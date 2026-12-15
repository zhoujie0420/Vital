<template>
	<view class="onboard-card">
		<view class="ob-head">
			<view class="ob-title-wrap">
				<view class="ob-badge"><text>快速建档</text></view>
				<text class="ob-title">1 分钟定制你的训练与营养目标</text>
			</view>
			<text class="ob-skip" @tap="$emit('dismiss')">稍后</text>
		</view>

		<!-- 步骤指示 -->
		<view class="ob-steps">
			<view class="ob-step" :class="{ active: step >= 1 }"><text>1 身体数据</text></view>
			<view class="ob-step-line" :class="{ active: step >= 2 }"></view>
			<view class="ob-step" :class="{ active: step >= 2 }"><text>2 训练目标</text></view>
			<view class="ob-step-line" :class="{ active: step >= 3 }"></view>
			<view class="ob-step" :class="{ active: step >= 3 }"><text>3 自动生成</text></view>
		</view>

		<!-- Step 1: 身体数据 -->
		<view v-if="step === 1" class="ob-body">
			<view class="ob-inputs">
				<view class="ob-field">
					<text class="ob-label">身高 (cm)</text>
					<input type="digit" v-model="height" class="ob-input" placeholder="175" />
				</view>
				<view class="ob-field">
					<text class="ob-label">体重 (kg)</text>
					<input type="digit" v-model="weight" class="ob-input" placeholder="70" />
				</view>
				<view class="ob-field">
					<text class="ob-label">目标 (kg)</text>
					<input type="digit" v-model="targetWeight" class="ob-input" placeholder="65" />
				</view>
			</view>
			<view class="ob-footer">
				<view class="ob-btn primary" @tap="nextToGoal"><text>下一步</text></view>
			</view>
		</view>

		<!-- Step 2: 阶段目标 -->
		<view v-else-if="step === 2" class="ob-body">
			<view class="ob-goals">
				<view
					v-for="g in goalOptions"
					:key="g.key"
					class="ob-goal-chip"
					:class="{ active: goal === g.key }"
					@tap="goal = g.key"
				>
					<text class="og-name">{{ g.name }}</text>
					<text class="og-desc">{{ g.desc }}</text>
				</view>
			</view>
			<view class="ob-footer">
				<view class="ob-btn ghost" @tap="step = 1"><text>上一步</text></view>
				<view class="ob-btn primary" @tap="step = 3"><text>预览方案</text></view>
			</view>
		</view>

		<!-- Step 3: 确认一键建档 -->
		<view v-else class="ob-body">
			<view class="ob-summary">
				<text class="os-line tabular-nums">身高 {{ height }}cm · 体重 {{ weight }}kg{{ targetWeight ? ' → 目标 ' + targetWeight + 'kg' : '' }}</text>
				<text class="os-line">将自动记录初始体重/BMI，并激活「{{ activeGoalMeta.planName }}」饮食方案</text>
			</view>
			<view class="ob-footer">
				<view class="ob-btn ghost" @tap="step = 2"><text>上一步</text></view>
				<view class="ob-btn primary" :class="{ disabled: submitting }" @tap="submitAll">
					<text>{{ submitting ? '建档中...' : '一键建档并激活' }}</text>
				</view>
			</view>
		</view>
	</view>
</template>

<script setup>
import { ref, computed } from 'vue'
import { updateProfile } from '../api/user'
import { createWeight } from '../api/weight'
import { useDietPlanStore } from '../store/dietPlan'

const emit = defineEmits(['completed', 'dismiss'])

const step = ref(1)
const height = ref('')
const weight = ref('')
const targetWeight = ref('')
const goal = ref('cut')
const submitting = ref(false)

const goalOptions = [
	{ key: 'cut', name: '减脂塑形', desc: '低碳高蛋白，控制热量缺口', templateId: 'tpl_low_carb', planName: '低碳减脂' },
	{ key: 'bulk', name: '增肌增重', desc: '2g/kg 高蛋白，充足碳水供能', templateId: 'tpl_high_protein', planName: '高蛋白增肌' },
	{ key: 'maintain', name: '均衡保持', desc: '40/30/30 均衡营养配比', templateId: 'tpl_balanced', planName: '均衡饮食' }
]

const activeGoalMeta = computed(() => goalOptions.find(g => g.key === goal.value) || goalOptions[0])

const nextToGoal = () => {
	const h = parseFloat(height.value)
	const w = parseFloat(weight.value)
	if (!h || h < 100 || h > 250 || !w || w < 25 || w > 300) {
		uni.showToast({ title: '请填写合理的身高和体重', icon: 'none' })
		return
	}
	if (!targetWeight.value) {
		targetWeight.value = String(w)
	}
	step.value = 2
}

const submitAll = async () => {
	if (submitting.value) return
	const h = parseFloat(height.value)
	const w = parseFloat(weight.value)
	const tw = parseFloat(targetWeight.value) || 0
	submitting.value = true
	try {
		const profilePayload = { height: h, weight: w }
		if (tw >= 25 && tw <= 300) profilePayload.target_weight = tw
		await updateProfile(profilePayload)

		await createWeight({
			record_date: new Date().toISOString(),
			weight: w,
			height: h,
			note: '初始建档'
		})

		const dietPlanStore = useDietPlanStore()
		dietPlanStore.init()
		const created = dietPlanStore.createPlanFromTemplate(activeGoalMeta.value.templateId, {}, w)
		if (created?.id) {
			dietPlanStore.activatePlan(created.id)
		}

		uni.showToast({ title: '建档完成', icon: 'success' })
		emit('completed')
	} catch (e) {
		uni.showToast({ title: '建档失败，请稍后重试', icon: 'none' })
	} finally {
		submitting.value = false
	}
}
</script>

<style lang="scss" scoped>
@import '../styles/variables.scss';

.onboard-card {
	@include card;
	margin: 0 $spacing-lg $spacing-lg;
	padding: $spacing-lg;
	border: 1rpx solid rgba(0, 122, 255, 0.2);
}

.ob-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: $spacing-md;
}

.ob-title-wrap {
	display: flex;
	align-items: center;
	gap: 10rpx;
	flex: 1;
	min-width: 0;
}

.ob-badge {
	padding: 4rpx 12rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 20rpx;
	font-weight: 700;
	flex-shrink: 0;
}

.ob-title {
	font-size: $font-subhead;
	font-weight: 700;
	color: $color-label;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.ob-skip {
	font-size: $font-caption1;
	color: $color-label-quaternary;
	padding-left: 12rpx;
	flex-shrink: 0;
}

.ob-steps {
	display: flex;
	align-items: center;
	gap: 8rpx;
	margin-bottom: $spacing-md;
}

.ob-step {
	font-size: 22rpx;
	color: $color-label-quaternary;
	font-weight: 600;

	&.active { color: var(--accent-text); }
}

.ob-step-line {
	flex: 1;
	height: 3rpx;
	background: $color-fill;
	border-radius: 2rpx;

	&.active { background: var(--accent-fill); }
}

.ob-inputs {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 12rpx;
	margin-bottom: $spacing-md;
}

.ob-field {
	background: $color-fill;
	border-radius: $radius-md;
	padding: 14rpx 14rpx 12rpx;
}

.ob-label {
	display: block;
	font-size: 20rpx;
	color: $color-label-tertiary;
	margin-bottom: 6rpx;
}

.ob-input {
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
	font-variant-numeric: tabular-nums;
	height: 44rpx;
}

.ob-goals {
	display: flex;
	flex-direction: column;
	gap: 10rpx;
	margin-bottom: $spacing-md;
}

.ob-goal-chip {
	padding: 16rpx 18rpx;
	border-radius: $radius-md;
	background: $color-fill;
	border: 2rpx solid transparent;

	&.active {
		background: var(--accent-tint);
		border-color: var(--accent);
	}

	.og-name {
		display: block;
		font-size: $font-subhead;
		font-weight: 600;
		color: $color-label;
	}
	.og-desc {
		display: block;
		font-size: $font-caption1;
		color: $color-label-tertiary;
		margin-top: 2rpx;
	}
}

.ob-summary {
	background: $color-fill;
	border-radius: $radius-md;
	padding: 18rpx;
	margin-bottom: $spacing-md;
	display: flex;
	flex-direction: column;
	gap: 6rpx;

	.os-line {
		font-size: $font-footnote;
		color: $color-label-secondary;
	}
}

.ob-footer {
	display: flex;
	gap: 12rpx;
}

.ob-btn {
	flex: 1;
	height: 76rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;

	&.primary {
		background: var(--accent-fill);
		color: #ffffff;
	}
	&.ghost {
		background: $color-fill;
		color: $color-label-secondary;
	}
	&.disabled { opacity: 0.6; }
}
</style>
