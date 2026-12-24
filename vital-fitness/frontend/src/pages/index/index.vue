<template>
	<view class="page">
		<TopSafeHeader title="摘要" :subtitle="`${todayStr} · ${greetingTime}`">
			<template #right>
				<view class="header-right-group">
					<view class="header-share-btn" @tap="showDailyPoster = true" aria-label="生成今日三环卡片">
						<AppleIcon name="share" color="#0062CE" :size="28" />
					</view>
					<view class="header-avatar" @tap="goTo('/pages/user/index')" aria-label="个人中心">
						<text v-if="isLoggedIn" class="avatar-letter">{{ (userStore.userInfo?.nickname || '你')[0] }}</text>
						<AppleIcon v-else name="user" color="#ffffff" :size="30" />
					</view>
				</view>
			</template>
		</TopSafeHeader>

		<!-- 游客态示例数据预览条（让新用户首屏看到真实效果，支持一键登录或关闭） -->
		<view class="section" v-if="isGuestDemoActive">
			<view class="guest-demo-bar">
				<view class="gdb-left">
					<text class="gdb-badge">示例预览</text>
					<text class="gdb-text">正在预览示例数据，登录后记录你的真实进度</text>
				</view>
				<view class="gdb-actions">
					<text class="gdb-exit" @tap="toggleGuestDemo(false)">退出</text>
					<text class="gdb-login" @tap="goTo('/pages/auth/login')">去登录</text>
				</view>
			</view>
		</view>
		<view class="section" v-else-if="!isLoggedIn">
			<view class="guest-demo-bar muted">
				<text class="gdb-text">当前为游客空白视图</text>
				<view class="gdb-actions">
					<text class="gdb-login" @tap="toggleGuestDemo(true)">看示例效果</text>
				</view>
			</view>
		</view>

		<!-- 新用户 3 步快速建档引导（资料未完善时显示） -->
		<OnboardingCard
			v-if="showOnboarding"
			@completed="onOnboardingCompleted"
			@dismiss="dismissOnboarding"
		/>

		<!-- 新用户行为驱动起步清单（Endowed Progress：建档后直达第一餐与第一场训练） -->
		<view class="section" v-if="showStarterChecklist">
			<view class="starter-card">
				<view class="sc-head">
					<view class="sc-head-left">
						<text class="sc-title">开启你的健康记录</text>
						<text class="sc-progress tabular-nums">{{ starterDoneCount }}/3 已完成</text>
					</view>
					<text class="sc-dismiss" @tap="dismissStarterChecklist">不再显示</text>
				</view>
				<view class="sc-bar-track">
					<view class="sc-bar-fill" :style="{ width: Math.round((starterDoneCount / 3) * 100) + '%' }"></view>
				</view>
				<view class="sc-items">
					<view class="sc-item" :class="{ done: starterSteps.plan }" @tap="!starterSteps.plan && goTo('/pages/diet/plan')">
						<view class="sc-check"><text>{{ starterSteps.plan ? '✓' : '1' }}</text></view>
						<view class="sc-item-body">
							<text class="sc-item-title">设定身体目标与饮食规划</text>
							<text class="sc-item-sub">按体重自动算出每日热量与蛋白质额度</text>
						</view>
						<text v-if="!starterSteps.plan" class="sc-go">去设置 ›</text>
					</view>
					<view class="sc-item" :class="{ done: starterSteps.diet }" @tap="!starterSteps.diet && goTo('/pages/diet/add')">
						<view class="sc-check"><text>{{ starterSteps.diet ? '✓' : '2' }}</text></view>
						<view class="sc-item-body">
							<text class="sc-item-title">记下第一餐饮食</text>
							<text class="sc-item-sub">134 种食物或 3 秒极速记热量，实时看缺口</text>
						</view>
						<text v-if="!starterSteps.diet" class="sc-go">去记录 ›</text>
					</view>
					<view class="sc-item last" :class="{ done: starterSteps.workout }" @tap="!starterSteps.workout && goTo('/pages/workout/add')">
						<view class="sc-check"><text>{{ starterSteps.workout ? '✓' : '3' }}</text></view>
						<view class="sc-item-body">
							<text class="sc-item-title">完成第一场力量训练</text>
							<text class="sc-item-sub">下次练同动作自动带出上次重量与历史 PR</text>
						</view>
						<text v-if="!starterSteps.workout" class="sc-go">去开练 ›</text>
					</view>
				</view>
			</view>
		</view>

		<!-- Signature Element: Apple Fitness Activity Trio SVG Rings -->
		<ActivityRings
			:date-label="todayStr"
			:today-workouts="Number(dashboard.today_workouts || 0)"
			:weekly-workouts="Number(dashboard.weekly_workouts || 0)"
			:weekly-goal="Number(dashboard.weekly_workout_goal || 4)"
			:today-calories="Math.round(Number(dashboard.today_calories || 0))"
			:calorie-goal="Math.round(todayTargets.calories || 2000)"
			:latest-weight="dashboard.latest_weight || ''"
			@tap-workout="goTo('/pages/workout/add')"
			@tap-diet="goTo('/pages/diet/add')"
			@tap-weight="goTo('/pages/weight/add')"
		/>

		<!-- 离线待同步训练提示条 -->
		<view class="section" v-if="pendingOfflineCount > 0">
			<view class="offline-sync-bar" @tap="syncOfflineWorkouts">
				<view class="osb-left">
					<view class="osb-dot"></view>
					<view>
						<text class="osb-title">有 {{ pendingOfflineCount }} 场离线训练待上传</text>
						<text class="osb-sub">点击立即同步至云端并更新圆环</text>
					</view>
				</view>
				<text class="osb-cta">{{ syncingOffline ? '同步中...' : '同步' }}</text>
			</view>
		</view>

		<!-- 今日训练计划推荐卡（基于每周训练排程） -->
		<view class="section" v-if="todaySchedule">
			<view class="today-plan-card" :class="{ rest: todaySchedule.type === 'rest' }" @tap="startTodaySchedule">
				<view class="tp-left">
					<view class="tp-icon" :class="{ rest: todaySchedule.type === 'rest' }">
						<AppleIcon :name="todaySchedule.type === 'rest' ? 'heart' : 'play'" color="#ffffff" :size="28" />
					</view>
					<view>
						<text class="tp-eyebrow">今日排程 · {{ todaySchedule.type === 'rest' ? '主动恢复' : '计划训练' }}</text>
						<text class="tp-title">{{ todaySchedule.title }}</text>
					</view>
				</view>
				<view class="tp-cta" :class="{ rest: todaySchedule.type === 'rest' }">
					<text>{{ todaySchedule.type === 'rest' ? '调整排程' : (Number(dashboard.today_workouts || 0) > 0 ? '再练一场' : '一键开练') }}</text>
				</view>
			</view>
		</view>

		<!-- 30 天训练节律与活跃热力点阵（周达标优先，减少合理休息日断签焦虑） -->
		<StreakCard
			:current-streak="Number(dashboard.current_streak || 0)"
			:longest-streak="Number(dashboard.longest_streak || 0)"
			:active-days-30="Number(dashboard.active_days_30 || 0)"
			:weekly-workouts="Number(dashboard.weekly_workouts || 0)"
			:weekly-goal="Number(dashboard.weekly_workout_goal || 4)"
			:weekly-streak="Number(dashboard.weekly_streak || 0)"
			:recent-30-days="dashboard.recent_30_days || []"
			@tap-card="goTo('/pages/workout/list')"
		/>

		<!-- 今日饮食规划 -->
		<view class="section" v-if="dietPlanStore.activePlan || isGuestDemoActive">
			<view class="section-header">
				<view class="section-title-group">
					<text class="section-title">今日营养</text>
					<view
						v-if="carbCycleInfo"
						class="carb-day-pill"
						:class="carbCycleInfo.dayType"
						@tap="toggleTodayCarbDay"
					>
						<text>{{ carbCycleInfo.dayType === 'high' ? '高碳训练日' : '低碳休息日' }} · 切换</text>
					</view>
				</view>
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

		<!-- 今日饮水快捷打卡条 -->
		<view class="section">
			<view class="home-water-card">
				<view class="hw-left">
					<view class="hw-icon">
						<AppleIcon name="droplet" color="#ffffff" :size="26" />
					</view>
					<view class="hw-info">
						<text class="hw-title">今日饮水</text>
						<text class="hw-val tabular-nums">{{ waterTotal }} / {{ waterGoal }} ml</text>
					</view>
				</view>
				<view class="hw-actions">
					<text v-if="waterRecords.length > 0" class="hw-undo" @tap="undoWater">撤销</text>
					<text class="hw-add" @tap="quickAddWater(250)">+250ml</text>
				</view>
			</view>
		</view>

		<!-- 身体测量快捷入口（去除与底部 TabBar 重复的训练/饮食/统计跳转） -->
		<view class="section">
			<text class="section-title">身体测量</text>
			<view class="grouped-list">
				<view class="grouped-row last" @tap="goTo('/pages/weight/list')">
					<view class="row-left">
						<view class="row-icon icon-body">
							<AppleIcon name="scale" color="#ffffff" :size="34" />
						</view>
						<view class="row-info">
							<text class="row-title">体重与围度记录</text>
							<text class="row-sub">{{ dashboard.latest_weight ? `最近 ${dashboard.latest_weight} kg · 查看趋势与目标` : '记录体重、BMI 与围度变化' }}</text>
						</view>
					</view>
					<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
				</view>
			</view>
		</view>

		<!-- 今日三环打卡海报弹窗 -->
		<DailyRingsPosterModal
			:visible="showDailyPoster"
			:summary="dailyPosterSummary"
			:nickname="userStore.userInfo?.nickname || ''"
			@close="showDailyPoster = false"
		/>
	</view>
</template>

<script setup>
	import { ref, computed } from 'vue'
	import { onShow, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
	import { useUserStore } from '../../store'
	import { useDietPlanStore } from '../../store/dietPlan'
	import { getDashboard } from '../../api/stats'
	import { createWorkoutSession } from '../../api/workout'
	import { getDietRecords } from '../../api/diet'
	import { getDailyWater, addWaterRecord, deleteWaterRecord } from '../../api/water'
	import { getProfile } from '../../api/user'
	import { getTodayTargets, getCarbCycleDayType } from '../../utils/dietPlanCalc'
	import { getTodaySchedulePlan } from '../../utils/workoutSession'
	import { getPendingWorkoutSessions, syncPendingWorkoutSessions } from '../../utils/offlineSync'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import { getShareAppMessage, getShareTimeline } from '../../utils/share'
	import {
		isGuestDemoEnabled,
		setGuestDemoEnabled,
		getGuestDemoDashboard,
		getGuestDemoTodayDiet,
		getGuestDemoTargets
	} from '../../utils/demoData'
	import AppleIcon from '../../components/AppleIcon.vue'
	import ActivityRings from '../../components/ActivityRings.vue'
	import StreakCard from '../../components/StreakCard.vue'
	import OnboardingCard from '../../components/OnboardingCard.vue'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'
	import DailyRingsPosterModal from '../../components/DailyRingsPosterModal.vue'

	const ONBOARDING_DISMISS_KEY = 'vital_onboarding_dismissed_v1'
	const STARTER_DISMISS_KEY = 'vital_starter_checklist_dismissed_v1'

	function getLocalTodayKey() {
		const d = new Date()
		return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
	}

	const userStore = useUserStore()
	const dietPlanStore = useDietPlanStore()
	const dashboard = ref({})
	const todayDietRecords = ref([])
	const waterTotal = ref(0)
	const waterGoal = ref(2000)
	const waterRecords = ref([])
	const profileIncomplete = ref(false)
	const onboardingDismissed = ref(false)
	const starterDismissed = ref(false)
	const todayCarbOverride = ref(null)
	const pendingOfflineCount = ref(0)
	const syncingOffline = ref(false)
	const showDailyPoster = ref(false)
	const isLoggedIn = computed(() => !!userStore.token)
	const guestDemoEnabled = ref(isGuestDemoEnabled())
	const isGuestDemoActive = computed(() => !isLoggedIn.value && guestDemoEnabled.value)

	const toggleGuestDemo = (enabled) => {
		guestDemoEnabled.value = enabled
		setGuestDemoEnabled(enabled)
		if (enabled) {
			dashboard.value = getGuestDemoDashboard()
			todayDietRecords.value = getGuestDemoTodayDiet()
			waterTotal.value = 1500
			waterGoal.value = 2200
		} else {
			dashboard.value = {}
			todayDietRecords.value = []
			waterTotal.value = 0
			waterGoal.value = 2000
		}
	}
	const showOnboarding = computed(() => isLoggedIn.value && profileIncomplete.value && !onboardingDismissed.value)
	const starterSteps = computed(() => ({
		plan: !!dietPlanStore.activePlan,
		diet: todayDietRecords.value.length > 0 || Number(dashboard.value?.today_calories || 0) > 0,
		workout: Number(dashboard.value?.workout_count || 0) > 0
	}))
	const starterDoneCount = computed(() => {
		const s = starterSteps.value
		return (s.plan ? 1 : 0) + (s.diet ? 1 : 0) + (s.workout ? 1 : 0)
	})
	const showStarterChecklist = computed(() => {
		return isLoggedIn.value && !showOnboarding.value && !starterDismissed.value && starterDoneCount.value < 3
	})
	const todaySchedule = computed(() => getTodaySchedulePlan(dashboard.value?.workout_schedule))

	const carbCycleInfo = computed(() => {
		const plan = dietPlanStore.activePlan
		if (!plan || plan.type !== 'carb_cycle') return null
		return getCarbCycleDayType(plan, new Date(), {
			workoutSchedule: dashboard.value?.workout_schedule,
			overrideType: todayCarbOverride.value
		})
	})

	const toggleTodayCarbDay = () => {
		if (!carbCycleInfo.value) return
		const next = carbCycleInfo.value.dayType === 'high' ? 'low' : 'high'
		todayCarbOverride.value = next
		dietPlanStore.setCarbOverride(getLocalTodayKey(), next)
		uni.showToast({ title: next === 'high' ? '今日已切换为高碳训练日' : '今日已切换为低碳休息日', icon: 'none' })
	}

	const dismissStarterChecklist = () => {
		starterDismissed.value = true
		try { uni.setStorageSync(STARTER_DISMISS_KEY, '1') } catch (e) {}
	}

	const startTodaySchedule = () => {
		const plan = todaySchedule.value
		if (!plan) return
		if (plan.type === 'rest') {
			goTo('/pages/workout/plan')
			return
		}
		if (plan.type === 'custom' && plan.id) {
			goTo('/pages/workout/add?templateId=' + plan.id)
			return
		}
		if (plan.type === 'builtin' && plan.id) {
			goTo('/pages/workout/add?routine=' + plan.id)
			return
		}
		goTo('/pages/workout/add')
	}

	const todayTargets = computed(() => {
		if (isGuestDemoActive.value && !dietPlanStore.activePlan) {
			return getGuestDemoTargets()
		}
		if (!dietPlanStore.activePlan) return { calories: 0, protein: 0, carbs: 0, fat: 0 }
		return getTodayTargets(dietPlanStore.activePlan, new Date(), {
			workoutSchedule: dashboard.value?.workout_schedule,
			overrideType: todayCarbOverride.value
		})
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

	const dailyPosterSummary = computed(() => ({
		dateLabel: todayStr.value,
		weeklyWorkouts: Number(dashboard.value.weekly_workouts || 0),
		weeklyGoal: Number(dashboard.value.weekly_workout_goal || 4),
		weeklyStreak: Number(dashboard.value.weekly_streak || 0),
		todayCalories: Math.round(Number(dashboard.value.today_calories || todayConsumed.value.calories || 0)),
		calorieGoal: Math.round(todayTargets.value.calories || 2000),
		todayProtein: todayConsumed.value.protein,
		waterTotal: waterTotal.value,
		waterGoal: waterGoal.value,
		latestWeight: dashboard.value.latest_weight || ''
	}))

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
		const publicPages = [...tabbarPages, '/pages/auth/login', '/pages/auth/register', '/pages/workout/plan', '/pages/diet/plan']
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
		if (!checkLoggedIn()) {
			dashboard.value = guestDemoEnabled.value ? getGuestDemoDashboard() : {}
			return
		}
		try {
			const res = await getDashboard()
			dashboard.value = res.data || {}
			if (dashboard.value.daily_water_goal && waterRecords.value.length === 0) {
				waterGoal.value = Number(dashboard.value.daily_water_goal)
			}
		} catch (e) {}
	}

	const loadTodayWater = async () => {
		if (!checkLoggedIn()) {
			waterTotal.value = guestDemoEnabled.value ? 1500 : 0
			waterGoal.value = guestDemoEnabled.value ? 2200 : 2000
			waterRecords.value = []
			return
		}
		try {
			const res = await getDailyWater(getLocalTodayKey())
			if (res?.data) {
				waterTotal.value = res.data.total_ml || 0
				waterGoal.value = res.data.goal_ml || 2000
				waterRecords.value = res.data.records || []
			}
		} catch (e) {}
	}

	const quickAddWater = async (ml) => {
		if (!checkLoggedIn()) { requireLogin(); return }
		try {
			const res = await addWaterRecord({ amount_ml: ml, record_date: getLocalTodayKey() })
			if (res?.data) {
				waterTotal.value = res.data.total_ml || (waterTotal.value + ml)
				waterRecords.value = res.data.records || waterRecords.value
			}
			uni.showToast({ title: `+${ml}ml 已打卡`, icon: 'success' })
		} catch (e) {}
	}

	const undoWater = async () => {
		if (!checkLoggedIn() || !waterRecords.value.length) return
		const last = waterRecords.value[waterRecords.value.length - 1]
		if (!last?.id) return
		try {
			await deleteWaterRecord(last.id)
			await loadTodayWater()
			uni.showToast({ title: `已撤销 ${last.amount_ml}ml`, icon: 'none' })
		} catch (e) {}
	}

	const checkOnboardingProfile = async () => {
		if (!checkLoggedIn()) {
			profileIncomplete.value = false
			return
		}
		try {
			onboardingDismissed.value = !!uni.getStorageSync(ONBOARDING_DISMISS_KEY)
			starterDismissed.value = !!uni.getStorageSync(STARTER_DISMISS_KEY)
		} catch (e) {}
		try {
			const res = await getProfile()
			const p = res?.data
			profileIncomplete.value = !p || !p.height || !p.weight
		} catch (e) {}
	}

	const dismissOnboarding = () => {
		onboardingDismissed.value = true
		try { uni.setStorageSync(ONBOARDING_DISMISS_KEY, '1') } catch (e) {}
	}

	const onOnboardingCompleted = async () => {
		profileIncomplete.value = false
		await Promise.all([loadDashboard(), loadTodayDiet(), dietPlanStore.syncFromServer()])
	}

	const syncOfflineWorkouts = async (silentIfFailed = false) => {
		pendingOfflineCount.value = getPendingWorkoutSessions().length
		if (pendingOfflineCount.value === 0 || !checkLoggedIn() || syncingOffline.value) return
		syncingOffline.value = true
		try {
			const res = await syncPendingWorkoutSessions((payload) =>
				createWorkoutSession(payload, { silent: true })
			)
			pendingOfflineCount.value = getPendingWorkoutSessions().length
			if (res.synced > 0) {
				uni.showToast({ title: `已同步 ${res.synced} 场离线训练`, icon: 'success' })
				loadDashboard()
			} else if (!silentIfFailed && res.remaining > 0) {
				uni.showToast({ title: '网络暂未恢复，稍后将自动重试', icon: 'none' })
			}
		} finally {
			syncingOffline.value = false
		}
	}

	onShow(() => {
		todayCarbOverride.value = dietPlanStore.getCarbOverride(getLocalTodayKey())
		loadDashboard()
		syncOfflineWorkouts(true)
		dietPlanStore.init()
		dietPlanStore.syncFromServer()
		loadTodayDiet()
		loadTodayWater()
		checkOnboardingProfile()
	})

	onShareAppMessage(() => getShareAppMessage('home'))
	onShareTimeline(() => getShareTimeline('home'))

	const loadTodayDiet = async () => {
		if (!checkLoggedIn()) {
			todayDietRecords.value = guestDemoEnabled.value ? getGuestDemoTodayDiet() : []
			return
		}
		try {
			const res = await getDietRecords({ page: 1, page_size: 50 })
			const all = res.data || []
			const todayKey = getLocalTodayKey()
			todayDietRecords.value = all.filter(r => {
				const d = new Date(r.record_date)
				const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
				return key === todayKey
			})
		} catch (e) {}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	min-height: 100vh;
	background: var(--bg-grouped);
	padding-bottom: calc(220rpx + env(safe-area-inset-bottom));
}

.header-right-group {
	display: flex;
	align-items: center;
	gap: 14rpx;
}

.header-share-btn {
	width: 60rpx;
	height: 60rpx;
	border-radius: 50%;
	background: var(--accent-tint);
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;
}

.header-avatar {
	width: 64rpx;
	height: 64rpx;
	border-radius: 50%;
	background: var(--accent-fill);
	display: flex;
	align-items: center;
	justify-content: center;
	cursor: pointer;
	@include press-effect;

	.avatar-letter {
		color: #ffffff;
		font-size: $font-subhead;
		font-weight: 600;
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

// --- Today Schedule Plan Card ---
.today-plan-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-sm;
	@include press-effect;
}

.tp-left {
	display: flex;
	align-items: center;
	gap: $spacing-md;
	flex: 1;
	min-width: 0;
}

.tp-icon {
	width: 60rpx;
	height: 60rpx;
	border-radius: 18rpx;
	background: #FA114F;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	&.rest { background: #34C759; }
}

.tp-eyebrow {
	display: block;
	font-size: 22rpx;
	color: var(--label-2);
	font-weight: 500;
}

.tp-title {
	display: block;
	font-size: $font-headline;
	font-weight: 700;
	color: var(--label);
	margin-top: 2rpx;
}

.tp-cta {
	padding: 12rpx 22rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	flex-shrink: 0;
	text { font-size: 24rpx; font-weight: 600; color: #ffffff; }
	&.rest {
		background: var(--fill-2);
		text { color: var(--label-2); }
	}
}

// --- Home Water Card ---
.home-water-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-sm;
}

.hw-left {
	display: flex;
	align-items: center;
	gap: $spacing-md;
}

.hw-icon {
	width: 56rpx;
	height: 56rpx;
	border-radius: 16rpx;
	background: linear-gradient(135deg, #32ADE6, #007AFF);
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
}

.hw-title {
	display: block;
	font-size: $font-footnote;
	color: var(--label-2);
	font-weight: 500;
}

.hw-val {
	display: block;
	font-size: $font-subhead;
	font-weight: 700;
	color: var(--label);
}

.hw-actions {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.hw-undo {
	padding: 10rpx 16rpx;
	border-radius: 999rpx;
	background: var(--fill-2);
	color: var(--label-2);
	font-size: 22rpx;
	font-weight: 600;
}

.hw-add {
	padding: 10rpx 20rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 24rpx;
	font-weight: 600;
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

.offline-sync-bar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 14rpx;
	background: var(--orange-tint);
	border: 1rpx solid rgba(255, 149, 0, 0.28);
	border-radius: $radius-lg;
	padding: 18rpx 22rpx;
	@include press-effect;
	.osb-left {
		display: flex;
		align-items: center;
		gap: 14rpx;
	}
	.osb-dot {
		width: 14rpx;
		height: 14rpx;
		border-radius: 50%;
		background: #FF9500;
		flex-shrink: 0;
	}
	.osb-title {
		display: block;
		font-size: $font-subhead;
		font-weight: 700;
		color: var(--label);
	}
	.osb-sub {
		display: block;
		font-size: 22rpx;
		color: var(--label-2);
		margin-top: 2rpx;
	}
	.osb-cta {
		padding: 10rpx 22rpx;
		border-radius: 999rpx;
		background: #FF9500;
		color: #ffffff;
		font-size: 24rpx;
		font-weight: 700;
		flex-shrink: 0;
	}
}

.section-title-group {
	display: flex;
	align-items: center;
	gap: 14rpx;
}

.carb-day-pill {
	padding: 6rpx 16rpx;
	border-radius: 999rpx;
	font-size: 22rpx;
	font-weight: 600;
	@include press-effect;
	&.high {
		background: var(--orange-tint);
		color: var(--orange);
	}
	&.low {
		background: var(--accent-tint);
		color: var(--accent-text);
	}
}

.starter-card {
	@include card;
	padding: $spacing-lg;
	border: 1rpx solid rgba(0, 98, 206, 0.18);
}
.sc-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: 14rpx;
}
.sc-head-left {
	display: flex;
	align-items: baseline;
	gap: 12rpx;
}
.sc-title {
	font-size: $font-headline;
	font-weight: 700;
	color: var(--label);
}
.sc-progress {
	font-size: 22rpx;
	font-weight: 600;
	color: var(--accent-text);
}
.sc-dismiss {
	font-size: 24rpx;
	color: var(--label-3);
}
.sc-bar-track {
	height: 10rpx;
	border-radius: 999rpx;
	background: var(--fill-2);
	overflow: hidden;
	margin-bottom: 18rpx;
}
.sc-bar-fill {
	height: 100%;
	border-radius: 999rpx;
	background: var(--accent-fill);
	transition: width 0.25s ease;
}
.sc-items {
	display: flex;
	flex-direction: column;
}
.sc-item {
	display: flex;
	align-items: center;
	gap: 16rpx;
	padding: 16rpx 0;
	border-bottom: 1rpx solid var(--separator);
	&.last { border-bottom: none; padding-bottom: 4rpx; }
	&.done { opacity: 0.62; }
}
.sc-check {
	width: 44rpx;
	height: 44rpx;
	border-radius: 50%;
	background: var(--fill-2);
	color: var(--label-2);
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: 24rpx;
	font-weight: 700;
	flex-shrink: 0;
	.sc-item.done & {
		background: var(--accent-fill);
		color: #ffffff;
	}
}
.sc-item-body {
	flex: 1;
	min-width: 0;
}
.sc-item-title {
	display: block;
	font-size: $font-subhead;
	font-weight: 600;
	color: var(--label);
}
.sc-item-sub {
	display: block;
	font-size: 22rpx;
	color: var(--label-3);
	margin-top: 2rpx;
}
.sc-go {
	font-size: 24rpx;
	font-weight: 600;
	color: var(--accent-text);
	flex-shrink: 0;
}

.guest-demo-bar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 14rpx;
	padding: 16rpx 22rpx;
	border-radius: 20rpx;
	background: var(--accent-tint);
	border: 1rpx solid var(--separator);

	&.muted {
		background: var(--bg-cell);
		border-color: var(--separator);
	}
}
.gdb-left {
	display: flex;
	align-items: center;
	gap: 10rpx;
	flex: 1;
	min-width: 0;
}
.gdb-badge {
	padding: 4rpx 12rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	color: #ffffff;
	font-size: 20rpx;
	font-weight: 700;
	flex-shrink: 0;
}
.gdb-text {
	font-size: 22rpx;
	color: var(--label-2);
	line-height: 1.35;
}
.gdb-actions {
	display: flex;
	align-items: center;
	gap: 14rpx;
	flex-shrink: 0;
}
.gdb-exit {
	font-size: 22rpx;
	color: var(--label-3);
}
.gdb-login {
	padding: 8rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	color: #ffffff;
	font-size: 22rpx;
	font-weight: 600;
}
</style>
