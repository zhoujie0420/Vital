<template>
	<view class="page">
		<TopSafeHeader title="饮食规划" show-back />

		<!-- 好友分享的饮食方案预览卡（1 带 1 搭子裂变闭环） -->
		<view v-if="sharedPlan" class="shared-card">
			<view class="shared-head">
				<text class="shared-badge">搭子分享的方案</text>
				<text class="shared-close" @tap="sharedPlan = null">关闭</text>
			</view>
			<text class="shared-name">{{ sharedPlan.name }}</text>
			<text class="shared-meta tabular-nums">
				{{ typeLabel(sharedPlan.type) }} · {{ sharedPlan.calories }} kcal · 蛋 {{ sharedPlan.protein }}g / 碳 {{ sharedPlan.carbs }}g / 脂 {{ sharedPlan.fat }}g
			</text>
			<view class="shared-actions">
				<view
					v-if="sharedPlan.templateId && latestWeight > 0"
					class="shared-btn primary"
					@tap="applySharedByWeight"
				>
					<text>按我的体重 ({{ latestWeight }}kg) 一键套用</text>
				</view>
				<view
					class="shared-btn"
					:class="sharedPlan.templateId && latestWeight > 0 ? 'secondary' : 'primary'"
					@tap="applySharedDirectly"
				>
					<text>直接套用并启用</text>
				</view>
			</view>
		</view>

		<!-- 当前方案 — 压缩为一行 + 分享给搭子 -->
		<view v-if="store.activePlan" class="active-bar">
			<view class="ab-left" @tap="editPlan(store.activePlan.id)">
				<view class="ab-dot"></view>
				<text class="ab-name">{{ store.activePlan.name }}</text>
				<text class="ab-cal">{{ store.activePlan.macroTargets.calories }} kcal</text>
			</view>
			<view class="ab-right">
				<!-- #ifdef MP-WEIXIN -->
				<button open-type="share" class="ab-share-btn">分享搭子</button>
				<!-- #endif -->
				<!-- #ifndef MP-WEIXIN -->
				<text class="ab-share-btn" @tap.stop="copySharedLink">分享搭子</text>
				<!-- #endif -->
				<text class="ab-chevron" @tap="editPlan(store.activePlan.id)">›</text>
			</view>
		</view>
		<view v-else class="no-plan-bar">
			<text class="np-text">暂未启用方案</text>
		</view>

		<!-- 碳循环 ↔ 每周训练排程自动联动开关 -->
		<view v-if="store.activePlan && store.activePlan.type === 'carb_cycle'" class="sync-card">
			<view class="sync-left">
				<text class="sync-title">自动跟随每周训练排程</text>
				<text class="sync-desc">开启后，训练日自动采用高碳目标、休息日自动采用低碳目标</text>
			</view>
			<switch
				:checked="followScheduleEnabled"
				color="#0062CE"
				@change="onToggleFollowSchedule"
			/>
		</view>

		<!-- 体重变化 ≥2kg 重算目标轻提示 -->
		<view v-if="weightDrift.shouldPrompt" class="recalc-card">
			<view class="recalc-left">
				<text class="recalc-title">体重已{{ weightDrift.deltaKg > 0 ? '增加' : '下降' }} {{ Math.abs(weightDrift.deltaKg) }} kg</text>
				<text class="recalc-desc">可按当前体重 {{ latestWeight }} kg 重新计算每日热量与碳蛋脂目标</text>
			</view>
			<view class="recalc-btn" @tap="recalcActivePlan"><text>重算</text></view>
		</view>

		<!-- 我的方案列表 -->
		<view v-if="store.plans.length > 0" class="section">
			<text class="section-title">我的方案</text>
			<view v-for="plan in store.plans" :key="plan.id" class="plan-row">
				<view class="plan-row-left" @tap="editPlan(plan.id)">
					<text class="pr-name">{{ plan.name }}</text>
					<text class="pr-detail">{{ typeLabel(plan.type) }} · {{ plan.macroTargets.calories }}kcal · 蛋白{{ plan.macroTargets.protein }}g</text>
				</view>
				<view class="plan-row-right">
					<view v-if="plan.isActive" class="pr-badge active"><text>使用中</text></view>
					<text v-else class="pr-action" @tap="activate(plan.id)">启用</text>
					<text class="pr-delete" @tap="deletePlan(plan)">删除</text>
				</view>
			</view>
		</view>

		<!-- 快速创建 — 直接展示模板 -->
		<view class="section">
			<text class="section-title">从模板创建</text>
			<view v-for="tpl in systemTemplates" :key="tpl.id" class="tpl-row" @tap="createFromTemplate(tpl.id)">
				<view class="tpl-row-left">
					<text class="tr-name">{{ tpl.name }}</text>
					<text class="tr-desc">{{ tpl.description }}</text>
				</view>
				<text class="tr-chevron">›</text>
			</view>
		</view>

		<!-- 自定义 -->
		<view class="custom-btn" @tap="createCustom">
			<text>+ 自定义方案</text>
		</view>
	</view>
</template>

<script setup>
	import { ref, computed } from 'vue'
	import { onLoad, onShow, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
	import { useDietPlanStore } from '../../store/dietPlan'
	import { useUserStore } from '../../store'
	import { PUBLIC_TEMPLATES } from '../../utils/dietPlanTemplates'
	import { checkWeightDriftForPlan } from '../../utils/dietPlanCalc'
	import { buildSharedDietPlanPath, parseSharedDietPlanQuery } from '../../utils/dietPlanShare'
	import { getShareAppMessage, getShareTimeline } from '../../utils/share'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'

	const store = useDietPlanStore()
	const userStore = useUserStore()
	const systemTemplates = PUBLIC_TEMPLATES
	const latestWeight = ref(0)
	const sharedPlan = ref(null)

	onLoad((options) => {
		const parsed = parseSharedDietPlanQuery(options)
		if (parsed) {
			sharedPlan.value = parsed
		}
	})

	const followScheduleEnabled = computed(() => {
		return Boolean(store.activePlan?.cycleConfig?.followWorkoutSchedule)
	})

	const weightDrift = computed(() => {
		return checkWeightDriftForPlan(store.activePlan, latestWeight.value, 2)
	})

	const topPadding = computed(() => {
		const app = getApp()
		return (app.globalData?.customBarHeight || 88) + 8
	})

	onShow(() => {
		store.init()
		store.syncFromServer()
		latestWeight.value = Number(userStore.userInfo?.weight || 0)
	})

	const onToggleFollowSchedule = (e) => {
		const plan = store.activePlan
		if (!plan || plan.type !== 'carb_cycle') return
		const enabled = Boolean(e?.detail?.value)
		store.updatePlan(plan.id, {
			cycleConfig: {
				...(plan.cycleConfig || {}),
				followWorkoutSchedule: enabled
			}
		})
		uni.showToast({ title: enabled ? '已联动每周训练排程' : '已切换为固定星期映射', icon: 'none' })
	}

	const recalcActivePlan = () => {
		if (!store.activePlan || latestWeight.value <= 0) return
		store.recalculatePlanForWeight(store.activePlan.id, latestWeight.value)
		uni.showToast({ title: `已按 ${latestWeight.value} kg 重算目标`, icon: 'success' })
	}

	onShareAppMessage(() => {
		const base = getShareAppMessage('dietPlan')
		if (store.activePlan) {
			return {
				...base,
				title: `分享我的「${store.activePlan.name}」饮食方案，按你的体重一键套用`,
				path: buildSharedDietPlanPath(store.activePlan)
			}
		}
		return base
	})
	onShareTimeline(() => getShareTimeline('dietPlan'))

	const copySharedLink = () => {
		if (!store.activePlan) return
		const path = buildSharedDietPlanPath(store.activePlan)
		const fullUrl = typeof window !== 'undefined' && window.location?.origin
			? `${window.location.origin}/#${path}`
			: path
		uni.setClipboardData({
			data: fullUrl,
			success: () => uni.showToast({ title: '方案分享链接已复制', icon: 'success' })
		})
	}

	const applySharedByWeight = () => {
		if (!sharedPlan.value?.templateId || latestWeight.value <= 0) return
		const created = store.createPlanFromTemplate(
			sharedPlan.value.templateId,
			{ name: sharedPlan.value.name },
			latestWeight.value
		)
		if (created?.id) {
			store.activatePlan(created.id)
			sharedPlan.value = null
			uni.showToast({ title: `已按 ${latestWeight.value}kg 套用并启用`, icon: 'success' })
		}
	}

	const applySharedDirectly = () => {
		if (!sharedPlan.value) return
		const sp = sharedPlan.value
		let created = null
		if (sp.templateId && sp.calories <= 0) {
			created = store.createPlanFromTemplate(sp.templateId, { name: sp.name }, latestWeight.value || 70)
		} else {
			created = store.createCustomPlan({
				name: sp.name,
				calories: Math.max(800, sp.calories || 2000),
				protein: Math.max(0, sp.protein || 140),
				carbs: Math.max(0, sp.carbs || 200),
				fat: Math.max(0, sp.fat || 55)
			})
		}
		if (created?.id) {
			store.activatePlan(created.id)
			sharedPlan.value = null
			uni.showToast({ title: '已套用并启用该方案', icon: 'success' })
		}
	}

	const goBack = () => uni.navigateBack()

	const typeLabel = (type) => {
		return { fixed: '固定比例', carb_cycle: '碳循环', carb_taper: '碳水渐降' }[type] || type
	}

	const activate = (id) => {
		store.activatePlan(id)
		uni.showToast({ title: '已启用', icon: 'success' })
	}

	const editPlan = (id) => {
		uni.navigateTo({ url: '/pages/diet/plan-edit?mode=edit&planId=' + id })
	}

	const deletePlan = (plan) => {
		uni.showModal({
			title: '删除方案',
			content: `确定删除「${plan.name}」？`,
			success: (res) => {
				if (res.confirm) {
					store.deletePlan(plan.id)
					uni.showToast({ title: '已删除', icon: 'success' })
				}
			}
		})
	}

	// 点模板直接进编辑页，一步到位
	const createFromTemplate = (templateId) => {
		uni.navigateTo({ url: '/pages/diet/plan-edit?mode=template&templateId=' + templateId })
	}

	const createCustom = () => {
		uni.navigateTo({ url: '/pages/diet/plan-edit?mode=custom' })
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page { padding: 0 $spacing-xl; padding-bottom: 40rpx; min-height: 100vh; background: $color-bg; }

.nav-bar { @include nav-bar;
	.nav-back { font-size: $font-callout; color: $color-primary; font-weight: 500; }
	.nav-title { font-size: $font-headline; font-weight: 600; color: $color-label; }
	.nav-placeholder { width: 80rpx; }
}

// --- Active bar (compact) ---
.active-bar {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-lg;
	display: flex;
	justify-content: space-between;
	align-items: center;
	background: var(--accent-fill);
	border-color: transparent;
	@include press-effect;

	.ab-left { display: flex; align-items: center; gap: $spacing-sm; flex: 1; min-width: 0; }
	.ab-right { display: flex; align-items: center; gap: 12rpx; flex-shrink: 0; }
	.ab-share-btn {
		margin: 0;
		padding: 6rpx 16rpx;
		line-height: 1.4;
		border-radius: 999rpx;
		background: rgba(255, 255, 255, 0.22);
		color: #ffffff;
		font-size: 22rpx;
		font-weight: 600;
		border: none;
		&::after { border: none; }
	}
	.ab-dot { width: 14rpx; height: 14rpx; border-radius: 50%; background: #ffffff; }
	.ab-name { font-size: $font-body; font-weight: 600; color: #ffffff; }
	.ab-cal { font-size: $font-footnote; color: rgba(255,255,255,0.88); font-variant-numeric: tabular-nums; }
	.ab-chevron { font-size: 36rpx; color: rgba(255,255,255,0.75); font-weight: 300; }
}

.shared-card {
	@include card;
	padding: $spacing-lg;
	margin-bottom: $spacing-lg;
	background: var(--accent-tint);
	border-color: var(--separator);
}
.shared-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10rpx; }
.shared-badge {
	padding: 4rpx 14rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	color: #ffffff;
	font-size: 20rpx;
	font-weight: 700;
}
.shared-close { font-size: 24rpx; color: var(--label-3); }
.shared-name { display: block; font-size: $font-headline; font-weight: 700; color: var(--label); }
.shared-meta { display: block; font-size: 24rpx; color: var(--label-2); margin-top: 6rpx; }
.shared-actions { display: flex; flex-wrap: wrap; gap: 12rpx; margin-top: 18rpx; }
.shared-btn {
	flex: 1;
	min-width: 240rpx;
	text-align: center;
	padding: 14rpx 20rpx;
	border-radius: 999rpx;
	font-size: 24rpx;
	font-weight: 600;
	&.primary { background: var(--accent-fill); color: #ffffff; }
	&.secondary { background: var(--bg-cell); color: var(--accent-text); }
}

.no-plan-bar {
	@include card;
	padding: $spacing-lg $spacing-xl;
	margin-bottom: $spacing-lg;
	text-align: center;

	.np-text { font-size: $font-subhead; color: $color-label-quaternary; }
}

.sync-card, .recalc-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-lg;
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-md;
}
.sync-left, .recalc-left { flex: 1; }
.sync-title, .recalc-title { display: block; font-size: $font-subhead; font-weight: 600; color: $color-label; }
.sync-desc, .recalc-desc { display: block; font-size: $font-caption2; color: $color-label-tertiary; margin-top: 4rpx; line-height: 1.4; }
.recalc-card { border-color: var(--separator); background: var(--accent-tint); }
.recalc-btn {
	flex-shrink: 0;
	padding: 10rpx 24rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	text { font-size: $font-caption1; font-weight: 600; color: #ffffff; }
}

// --- Section ---
.section { margin-bottom: $spacing-lg; }
.section-title {
	display: block;
	font-size: $font-footnote;
	font-weight: 600;
	color: $color-label-quaternary;
	text-transform: uppercase;
	letter-spacing: 2rpx;
	margin-bottom: $spacing-md;
}

// --- Plan rows ---
.plan-row {
	@include card;
	padding: $spacing-md $spacing-xl;
	margin-bottom: $spacing-xs;
	display: flex;
	justify-content: space-between;
	align-items: center;

	.plan-row-left {
		flex: 1;
		@include press-effect;

		.pr-name { display: block; font-size: $font-body; font-weight: 600; color: $color-label; }
		.pr-detail { display: block; font-size: $font-caption2; color: $color-label-quaternary; margin-top: 2rpx; font-variant-numeric: tabular-nums; }
	}

	.plan-row-right {
		display: flex;
		align-items: center;
		gap: $spacing-md;
		flex-shrink: 0;

		.pr-badge {
			padding: 4rpx $spacing-sm;
			border-radius: $spacing-xs;
			font-size: $font-caption2;
			font-weight: 600;

			&.active { background: $color-primary-light; color: $color-primary; }
		}
		.pr-action { font-size: $font-caption1; color: $color-primary; font-weight: 600; &:active { opacity: 0.5; } }
		.pr-delete { font-size: $font-caption1; color: $color-red; font-weight: 500; &:active { opacity: 0.5; } }
	}
}

// --- Template rows (direct, no intermediate page) ---
.tpl-row {
	@include card;
	padding: $spacing-md $spacing-xl;
	margin-bottom: $spacing-xs;
	display: flex;
	justify-content: space-between;
	align-items: center;
	@include press-effect;

	.tpl-row-left {
		flex: 1;
		.tr-name { display: block; font-size: $font-body; font-weight: 600; color: $color-label; }
		.tr-desc { display: block; font-size: $font-caption2; color: $color-label-quaternary; margin-top: 2rpx; line-height: 1.4; }
	}
	.tr-chevron { font-size: 36rpx; color: $color-separator-opaque; font-weight: 300; flex-shrink: 0; }
}

// --- Custom button ---
.custom-btn {
	@include card;
	text-align: center;
	padding: $spacing-lg;
	margin-top: $spacing-sm;
	@include press-effect;

	text { font-size: $font-subhead; color: $color-primary; font-weight: 600; }
}
</style>
