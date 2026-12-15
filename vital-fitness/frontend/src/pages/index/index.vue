<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<!-- Apple Health Large Title Header -->
		<view class="header">
			<view class="greeting">
				<text class="greeting-date">{{ todayStr }} · {{ greetingTime }}</text>
				<text class="greeting-title">摘要</text>
			</view>
			<view class="header-avatar" @tap="goTo('/pages/user/index')" aria-label="个人中心">
				<text v-if="isLoggedIn" class="avatar-letter">{{ (userStore.userInfo?.nickname || '你')[0] }}</text>
				<AppleIcon v-else name="user" color="#ffffff" :size="36" />
			</view>
		</view>

		<!-- Signature Element: Apple Fitness Activity Trio SVG Rings -->
		<ActivityRings
			:date-label="todayStr"
			:today-workouts="Number(dashboard.today_workouts || 0)"
			:workout-goal="1"
			:today-calories="Math.round(Number(dashboard.today_calories || 0))"
			:calorie-goal="Math.round(todayTargets.calories || 2000)"
			:latest-weight="dashboard.latest_weight || ''"
			@tap-workout="goTo('/pages/workout/add')"
			@tap-diet="goTo('/pages/diet/add')"
			@tap-weight="goTo('/pages/weight/add')"
		/>

		<!-- 30 天连续训练打卡与活跃热力点阵 -->
		<StreakCard
			:current-streak="Number(dashboard.current_streak || 0)"
			:longest-streak="Number(dashboard.longest_streak || 0)"
			:active-days-30="Number(dashboard.active_days_30 || 0)"
			:recent-30-days="dashboard.recent_30_days || []"
			@tap-card="goTo('/pages/workout/list')"
		/>

		<!-- 今日饮食规划 -->
		<view class="section" v-if="dietPlanStore.activePlan">
			<view class="section-header">
				<text class="section-title">今日营养</text>
				<text class="section-link" @tap="goTo('/pages/diet/plan')">方案设置</text>
			</view>
			<view class="diet-plan-card">
				<view class="dp-top">
					<view class="dp-remaining">
						<text class="dp-remaining-val tabular-nums" :class="{ 'dp-over': remainingCal < 0 }">{{ Math.abs(remainingCal) }}</text>
						<text class="dp-remaining-unit">千卡</text>
					</view>
					<view class="dp-status-pill" :class="{ over: remainingCal < 0 }">
						<text>{{ remainingCal >= 0 ? '今日剩余额度' : '已超出目标' }}</text>
					</view>
				</view>

				<view class="dp-macros">
					<view class="dp-macro">
						<view class="dp-macro-head">
							<text class="dp-macro-name">蛋白质</text>
							<text class="dp-macro-val tabular-nums">{{ todayConsumed.protein }} / {{ todayTargets.protein }} g</text>
						</view>
						<view class="dp-macro-track">
							<view class="dp-macro-fill fill-teal" :style="{ width: macroPct(todayConsumed.protein, todayTargets.protein) }"></view>
						</view>
					</view>
					<view class="dp-macro">
						<view class="dp-macro-head">
							<text class="dp-macro-name">碳水化合物</text>
							<text class="dp-macro-val tabular-nums">{{ todayConsumed.carbs }} / {{ todayTargets.carbs }} g</text>
						</view>
						<view class="dp-macro-track">
							<view class="dp-macro-fill fill-orange" :style="{ width: macroPct(todayConsumed.carbs, todayTargets.carbs) }"></view>
						</view>
					</view>
					<view class="dp-macro">
						<view class="dp-macro-head">
							<text class="dp-macro-name">脂肪</text>
							<text class="dp-macro-val tabular-nums">{{ todayConsumed.fat }} / {{ todayTargets.fat }} g</text>
						</view>
						<view class="dp-macro-track">
							<view class="dp-macro-fill fill-yellow" :style="{ width: macroPct(todayConsumed.fat, todayTargets.fat) }"></view>
						</view>
					</view>
				</view>

				<view class="dp-meals">
					<view class="dp-meal" @tap="goTo('/pages/diet/add?meal=breakfast')"><text>记早餐</text></view>
					<view class="dp-meal" @tap="goTo('/pages/diet/add?meal=lunch')"><text>记午餐</text></view>
					<view class="dp-meal" @tap="goTo('/pages/diet/add?meal=dinner')"><text>记晚餐</text></view>
					<view class="dp-meal" @tap="goTo('/pages/diet/add?meal=snack')"><text>记加餐</text></view>
				</view>
			</view>
		</view>

		<view class="section" v-else>
			<view class="diet-plan-empty" @tap="goTo('/pages/diet/plan')">
				<view class="dpe-icon-badge">
					<AppleIcon name="target" color="#ffffff" :size="36" />
				</view>
				<view class="dpe-body">
					<text class="dpe-title">设置饮食规划</text>
					<text class="dpe-desc">选择均衡、碳循环或自定义目标，自动追踪每日营养</text>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
		</view>

		<!-- Apple Health Inset Grouped Categories -->
		<view class="section">
			<text class="section-title">健康分类</text>
			<view class="grouped-list">
				<view class="grouped-row" @tap="goTo('/pages/workout/list')">
					<view class="row-left">
						<view class="row-icon icon-move">
							<AppleIcon name="dumbbell" color="#ffffff" :size="34" />
						</view>
						<view class="row-info">
							<text class="row-title">训练记录</text>
							<text class="row-sub tabular-nums">累计 {{ dashboard.workout_count || 0 }} 次训练</text>
						</view>
					</view>
					<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
				</view>

				<view class="grouped-row" @tap="goTo('/pages/diet/list')">
					<view class="row-left">
						<view class="row-icon icon-diet">
							<AppleIcon name="utensils" color="#ffffff" :size="34" />
						</view>
						<view class="row-info">
							<text class="row-title">饮食记录</text>
							<text class="row-sub">记录每日餐次与营养摄入</text>
						</view>
					</view>
					<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
				</view>

				<view class="grouped-row" @tap="goTo('/pages/weight/list')">
					<view class="row-left">
						<view class="row-icon icon-body">
							<AppleIcon name="scale" color="#ffffff" :size="34" />
						</view>
						<view class="row-info">
							<text class="row-title">体重与身体测量</text>
							<text class="row-sub">{{ dashboard.latest_weight ? `最近 ${dashboard.latest_weight} kg` : '记录体重与 BMI 变化' }}</text>
						</view>
					</view>
					<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
				</view>

				<view class="grouped-row last" @tap="goTo('/pages/statistics/index')">
					<view class="row-left">
						<view class="row-icon icon-stats">
							<AppleIcon name="chart" color="#ffffff" :size="34" />
						</view>
						<view class="row-info">
							<text class="row-title">趋势统计</text>
							<text class="row-sub">按周、月、年查看健康趋势</text>
						</view>
					</view>
					<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
				</view>
			</view>
		</view>
	</view>
</template>

<script setup>
	import { ref, computed } from 'vue'
	import { onShow } from '@dcloudio/uni-app'
	import { useUserStore } from '../../store'
	import { useDietPlanStore } from '../../store/dietPlan'
	import { getDashboard } from '../../api/stats'
	import { getDietRecords } from '../../api/diet'
	import { getTodayTargets } from '../../utils/dietPlanCalc'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import AppleIcon from '../../components/AppleIcon.vue'
	import ActivityRings from '../../components/ActivityRings.vue'
	import StreakCard from '../../components/StreakCard.vue'

	const userStore = useUserStore()
	const dietPlanStore = useDietPlanStore()
	const dashboard = ref({})
	const todayDietRecords = ref([])
	const isLoggedIn = computed(() => !!userStore.token)

	const todayTargets = computed(() => {
		if (!dietPlanStore.activePlan) return { calories: 0, protein: 0, carbs: 0, fat: 0 }
		return getTodayTargets(dietPlanStore.activePlan, new Date())
	})

	const todayConsumed = computed(() => {
		const records = todayDietRecords.value
		return {
			calories: Math.round(records.reduce((s, r) => s + (r.total_calories || 0), 0)),
			protein: Math.round(records.reduce((s, r) => s + (r.protein || 0), 0)),
			carbs: Math.round(records.reduce((s, r) => s + (r.carbs || 0), 0)),
			fat: Math.round(records.reduce((s, r) => s + (r.fat || 0), 0))
		}
	})

	const remainingCal = computed(() => {
		return Math.round(todayTargets.value.calories - todayConsumed.value.calories)
	})

	const macroPct = (consumed, target) => {
		if (!target || target <= 0) return '0%'
		return Math.min(Math.round((consumed / target) * 100), 100) + '%'
	}

	const topPadding = computed(() => {
		const app = getApp()
		return (app.globalData?.customBarHeight || 88) + 8
	})

	const greetingTime = computed(() => {
		const h = new Date().getHours()
		if (h < 6) return '夜深了'
		if (h < 12) return '早上好'
		if (h < 18) return '下午好'
		return '晚上好'
	})

	const todayStr = computed(() => {
		const d = new Date()
		const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
		return `${d.getMonth() + 1}月${d.getDate()}日 ${weekdays[d.getDay()]}`
	})

	const goTo = (url) => {
		const tabbarPages = ['/pages/index/index', '/pages/workout/list', '/pages/diet/list', '/pages/statistics/index', '/pages/user/index']
		const publicPages = [...tabbarPages, '/pages/auth/login', '/pages/auth/register']
		const urlPath = url.split('?')[0]
		if (!publicPages.includes(urlPath) && !checkLoggedIn()) {
			requireLogin()
			return
		}
		if (tabbarPages.includes(url)) {
			uni.switchTab({ url })
		} else {
			uni.navigateTo({ url })
		}
	}

	const loadDashboard = async () => {
		if (!checkLoggedIn()) return
		try {
			const res = await getDashboard()
			dashboard.value = res.data || {}
		} catch (e) {}
	}

	onShow(() => {
		loadDashboard()
		dietPlanStore.init()
		dietPlanStore.syncFromServer()
		loadTodayDiet()
	})

	const loadTodayDiet = async () => {
		if (!checkLoggedIn()) return
		try {
			const res = await getDietRecords({ page: 1, page_size: 50 })
			const all = res.data || []
			const todayKey = new Date().toISOString().split('T')[0]
			todayDietRecords.value = all.filter(r => {
				const d = new Date(r.record_date)
				return d.toISOString().split('T')[0] === todayKey
			})
		} catch (e) {}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	min-height: 100vh;
	background: var(--bg-grouped);
	padding-bottom: 160rpx;
}

.header {
	display: flex;
	justify-content: space-between;
	align-items: flex-end;
	padding: $spacing-sm $spacing-lg $spacing-lg;

	.greeting {
		.greeting-date {
			display: block;
			font-size: $font-footnote;
			color: var(--label-2);
			font-weight: 600;
			margin-bottom: 4rpx;
		}
		.greeting-title {
			display: block;
			@include page-title;
		}
	}

	.header-avatar {
		width: 88rpx; // 44 pt hit target
		height: 88rpx;
		border-radius: 50%;
		background: var(--accent-fill);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		@include press-effect;

		.avatar-letter {
			color: #ffffff;
			font-size: $font-headline;
			font-weight: 600;
		}
	}
}

.section {
	padding: 0 $spacing-lg;
	margin-bottom: $spacing-xl;

	.section-title {
		display: block;
		font-size: $font-title2;
		font-weight: 700;
		color: var(--label);
		margin-bottom: $spacing-md;
		letter-spacing: -0.6rpx;
	}
}

.section-header {
	display: flex;
	justify-content: space-between;
	align-items: baseline;
	margin-bottom: $spacing-md;

	.section-title { margin-bottom: 0; }
	.section-link {
		font-size: $font-subhead;
		color: var(--accent-text);
		font-weight: 500;
		padding: $spacing-xs 0;
		cursor: pointer;
	}
}

// --- Diet Plan Card ---
.diet-plan-card {
	@include card;
	padding: $spacing-lg;

	.dp-top {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		margin-bottom: $spacing-lg;
	}

	.dp-remaining {
		display: flex;
		align-items: baseline;
		gap: $spacing-xs;

		.dp-remaining-val {
			font-size: 64rpx;
			font-weight: 700;
			color: var(--label);
			letter-spacing: -1.6rpx;
			line-height: 1.05;
		}
		.dp-over { color: var(--red); }
		.dp-remaining-unit {
			font-size: $font-footnote;
			color: var(--label-2);
			font-weight: 500;
		}
	}

	.dp-status-pill {
		padding: 6rpx $spacing-md;
		border-radius: $radius-full;
		background: var(--green-tint);
		text {
			font-size: $font-caption1;
			color: var(--green);
			font-weight: 600;
		}
		&.over {
			background: var(--red-tint);
			text { color: var(--red); }
		}
	}

	.dp-macros {
		display: flex;
		flex-direction: column;
		gap: $spacing-md;
		margin-bottom: $spacing-lg;
	}

	.dp-macro {
		.dp-macro-head {
			display: flex;
			justify-content: space-between;
			align-items: center;
			margin-bottom: 8rpx;
		}
		.dp-macro-name {
			font-size: $font-footnote;
			color: var(--label);
			font-weight: 500;
		}
		.dp-macro-val {
			font-size: $font-footnote;
			color: var(--label-2);
			font-weight: 500;
		}
		.dp-macro-track {
			height: 12rpx;
			background: var(--fill-2);
			border-radius: $radius-full;
			overflow: hidden;
		}
		.dp-macro-fill {
			height: 100%;
			border-radius: $radius-full;
			min-width: 6rpx;
			transition: width 0.35s $ease-apple;
		}
		.fill-teal { background: var(--ring-body); }
		.fill-orange { background: #FF9500; }
		.fill-yellow { background: #FFCC00; }
	}

	.dp-meals {
		display: flex;
		gap: $spacing-sm;

		.dp-meal {
			flex: 1;
			min-height: 76rpx;
			display: flex;
			align-items: center;
			justify-content: center;
			background: var(--fill-2);
			border-radius: $radius-sm;
			cursor: pointer;
			@include press-effect;

			text {
				font-size: $font-footnote;
				color: var(--accent-text);
				font-weight: 600;
			}
		}
	}
}

.diet-plan-empty {
	@include card;
	display: flex;
	align-items: center;
	gap: $spacing-md;
	cursor: pointer;
	@include press-effect;

	.dpe-icon-badge {
		width: 72rpx;
		height: 72rpx;
		border-radius: 18rpx;
		background: #34C759;
		display: flex;
		align-items: center;
		justify-content: center;
		flex-shrink: 0;
	}
	.dpe-body {
		flex: 1;
		.dpe-title {
			display: block;
			font-size: $font-headline;
			font-weight: 600;
			color: var(--label);
		}
		.dpe-desc {
			display: block;
			font-size: $font-footnote;
			color: var(--label-2);
			margin-top: 4rpx;
		}
	}
}

// --- Apple Inset Grouped List ---
.grouped-list {
	@include card;
	padding: 0;
	overflow: hidden;

	.grouped-row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		min-height: 112rpx;
		padding: $spacing-md $spacing-lg;
		position: relative;
		cursor: pointer;
		@include press-effect;

		&::after {
			content: '';
			position: absolute;
			bottom: 0;
			left: 116rpx;
			right: 0;
			height: 0.5px;
			background: var(--separator);
		}
		&.last::after { display: none; }

		.row-left {
			display: flex;
			align-items: center;
			gap: $spacing-md;
		}
		.row-icon {
			width: 64rpx;
			height: 64rpx;
			border-radius: 16rpx;
			display: flex;
			align-items: center;
			justify-content: center;
			flex-shrink: 0;
		}
		.icon-move { background: #FA114F; }
		.icon-diet { background: #34C759; }
		.icon-body { background: #00A8C8; }
		.icon-stats { background: #007AFF; }

		.row-info {
			.row-title {
				display: block;
				font-size: $font-body;
				font-weight: 500;
				color: var(--label);
			}
			.row-sub {
				display: block;
				font-size: $font-footnote;
				color: var(--label-2);
				margin-top: 2rpx;
			}
		}
	}
}
</style>
