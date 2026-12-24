<template>
	<view class="page">
		<TopSafeHeader title="我的" />

		<!-- 已登录：用户卡片 -->
		<view v-if="isLoggedIn" class="profile-card" @tap="goTo('/pages/user/profile')">
			<view class="profile-avatar">
				<text class="avatar-text">{{ (userStore.userInfo?.nickname || '用')[0] }}</text>
			</view>
			<view class="profile-info">
				<text class="profile-name">{{ userStore.userInfo?.nickname || '用户' }}</text>
				<text class="profile-sub">{{ profileMetaText }}</text>
			</view>
			<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
		</view>

		<!-- 未登录：引导登录卡片 -->
		<view v-else class="profile-card guest-card" @tap="goToLogin">
			<view class="profile-avatar guest-avatar">
				<AppleIcon name="user" color="#ffffff" :size="44" />
			</view>
			<view class="profile-info">
				<text class="profile-name">登录 Vital Fitness</text>
				<text class="profile-sub">多端同步训练与饮食数据</text>
			</view>
			<view class="login-btn-small"><text>登录</text></view>
		</view>

		<!-- 个人训练概览数据条 -->
		<view v-if="isLoggedIn" class="summary-strip">
			<view class="strip-cell" @tap="goTo('/pages/workout/list')">
				<text class="strip-val tabular-nums">{{ overview.workoutCount }}</text>
				<text class="strip-label">累计训练场次</text>
			</view>
			<view class="strip-divider"></view>
			<view class="strip-cell" @tap="goTo('/pages/statistics/index')">
				<text class="strip-val tabular-nums">{{ overview.weeklyStreak > 0 ? overview.weeklyStreak + ' 周' : overview.currentStreak + ' 天' }}</text>
				<text class="strip-label">{{ overview.weeklyStreak > 0 ? '连续达标周数' : '当前连续打卡' }}</text>
			</view>
			<view class="strip-divider"></view>
			<view class="strip-cell" @tap="goTo('/pages/weight/list')">
				<text class="strip-val tabular-nums">{{ overview.latestWeight ? overview.latestWeight + ' kg' : '--' }}</text>
				<text class="strip-label">当前体重</text>
			</view>
		</view>

		<!-- 健身工具箱 -->
		<text class="group-title">健身工具箱</text>
		<view class="menu-card">
			<view class="menu-row" @tap="showTdeeModal = true">
				<view class="menu-left">
					<view class="menu-icon icon-orange">
						<AppleIcon name="flame" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">TDEE 热量与营养计算器</text>
						<text class="menu-sub">科学测算减脂/维持/增肌热量，一键设为饮食方案</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
			<view class="menu-row last" @tap="showPlateModal = true">
				<view class="menu-left">
					<view class="menu-icon icon-purple">
						<AppleIcon name="dumbbell" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">杠铃片配重、1RM 与热身规划</text>
						<text class="menu-sub">单边配重、60%–95% 强度表与正式组热身递进</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
		</view>

		<!-- 功能菜单 (iOS Settings Inset Grouped Style) -->
		<text class="group-title">管理与偏好</text>
		<view class="menu-card">
			<view class="menu-row" @tap="goTo('/pages/user/profile')">
				<view class="menu-left">
					<view class="menu-icon icon-blue">
						<AppleIcon name="user" color="#ffffff" :size="32" />
					</view>
					<text class="menu-text">个人资料与目标</text>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
			<view class="menu-row" @tap="goTo('/pages/workout/plan')">
				<view class="menu-left">
					<view class="menu-icon icon-red">
						<AppleIcon name="calendar" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">训练计划与模板</text>
						<text class="menu-sub">每周排程、16 套全分化与自定义模板</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
			<view class="menu-row" @tap="goTo('/pages/diet/plan')">
				<view class="menu-left">
					<view class="menu-icon icon-teal">
						<AppleIcon name="target" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">饮食规划</text>
						<text class="menu-sub">均衡、碳循环与每日营养目标</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
			<!-- #ifdef MP-WEIXIN -->
			<button class="menu-row menu-btn-row" open-type="share">
				<view class="menu-left">
					<view class="menu-icon icon-indigo">
						<AppleIcon name="share" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">推荐给健身搭子</text>
						<text class="menu-sub">分享小程序给微信好友</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</button>
			<!-- #endif -->
			<!-- #ifndef MP-WEIXIN -->
			<view class="menu-row" @tap="shareOnWeb">
				<view class="menu-left">
					<view class="menu-icon icon-indigo">
						<AppleIcon name="share" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">推荐给健身搭子</text>
						<text class="menu-sub">复制推荐文案分享给好友</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
			<!-- #endif -->
			<view class="menu-row last" @tap="goTo('/pages/user/settings')">
				<view class="menu-left">
					<view class="menu-icon icon-gray">
						<AppleIcon name="settings" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">训练偏好与系统设置</text>
						<text class="menu-sub">默认单位、休息计时、账号同步与备份</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
		</view>

		<!-- 退出登录 -->
		<view v-if="isLoggedIn" class="logout-card" @tap="logout">
			<text class="logout-text">退出登录</text>
		</view>

		<!-- TDEE 科学计算器 -->
		<TdeeCalculatorModal
			:visible="showTdeeModal"
			:initial-weight="overview.latestWeight || userStore.userInfo?.weight || 70"
			:initial-height="profileHeight || userStore.userInfo?.height || 175"
			:initial-gender="profileGender"
			@close="showTdeeModal = false"
		/>

		<!-- 杠铃片配重 & 1RM 速查 -->
		<PlateCalculatorModal
			:visible="showPlateModal"
			:initial-weight="60"
			:initial-reps="8"
			:unit="preferredUnit"
			@close="showPlateModal = false"
		/>
	</view>
</template>

<script setup>
	import { computed, ref, reactive } from 'vue'
	import { onShow, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
	import { useUserStore } from '../../store'
	import { getDashboard } from '../../api/stats'
	import { getProfile } from '../../api/user'
	import { loadWorkoutPrefs } from '../../utils/workoutPrefs'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import { getShareAppMessage, getShareTimeline } from '../../utils/share'
	import AppleIcon from '../../components/AppleIcon.vue'
	import TdeeCalculatorModal from '../../components/TdeeCalculatorModal.vue'
	import PlateCalculatorModal from '../../components/PlateCalculatorModal.vue'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'

	const userStore = useUserStore()
	const isLoggedIn = computed(() => !!userStore.token)
	const showTdeeModal = ref(false)
	const showPlateModal = ref(false)
	const preferredUnit = ref('kg')
	const profileHeight = ref(0)
	const profileGender = ref(1)

	const overview = reactive({
		workoutCount: 0,
		currentStreak: 0,
		weeklyStreak: 0,
		latestWeight: ''
	})

	const topPadding = computed(() => {
		const app = getApp()
		return (app.globalData?.customBarHeight || 88) + 8
	})

	const profileMetaText = computed(() => {
		const parts = []
		if (profileHeight.value > 0) parts.push(`${profileHeight.value}cm`)
		if (overview.latestWeight) parts.push(`${overview.latestWeight}kg`)
		return parts.length > 0 ? `${parts.join(' · ')} · 点击编辑资料` : '查看和编辑个人资料与目标'
	})

	const loadOverview = async () => {
		preferredUnit.value = loadWorkoutPrefs().unit
		if (!checkLoggedIn()) {
			overview.workoutCount = 0
			overview.currentStreak = 0
			overview.weeklyStreak = 0
			overview.latestWeight = ''
			return
		}
		try {
			const [dashRes, profRes] = await Promise.all([
				getDashboard().catch(() => null),
				getProfile().catch(() => null)
			])
			if (dashRes?.data) {
				overview.workoutCount = Number(dashRes.data.workout_count || 0)
				overview.currentStreak = Number(dashRes.data.current_streak || 0)
				overview.weeklyStreak = Number(dashRes.data.weekly_streak || 0)
				overview.latestWeight = dashRes.data.latest_weight || ''
			}
			if (profRes?.data) {
				profileHeight.value = Number(profRes.data.height || 0)
				profileGender.value = Number(profRes.data.gender ?? 1)
				if (!overview.latestWeight && profRes.data.weight > 0) {
					overview.latestWeight = profRes.data.weight
				}
			}
		} catch (e) {}
	}

	onShow(() => {
		loadOverview()
	})

	onShareAppMessage(() => getShareAppMessage('user'))
	onShareTimeline(() => getShareTimeline('user'))

	const goToLogin = () => {
		uni.navigateTo({ url: '/pages/auth/login' })
	}

	const goTo = (url) => {
		const guestAllowed = ['/pages/statistics/index', '/pages/user/settings', '/pages/diet/plan', '/pages/workout/plan']
		if (!guestAllowed.includes(url) && !checkLoggedIn()) {
			requireLogin()
			return
		}
		const tabbarPages = ['/pages/index/index', '/pages/workout/list', '/pages/diet/list', '/pages/statistics/index', '/pages/user/index']
		if (tabbarPages.includes(url)) {
			uni.switchTab({ url })
		} else {
			uni.navigateTo({ url })
		}
	}

	const shareOnWeb = () => {
		const text = 'Vital Fitness · 简洁无广告的健身训练与饮食记录，微信搜索「Vital Fitness」即可体验'
		uni.setClipboardData({
			data: text,
			success: () => uni.showToast({ title: '推荐文案已复制', icon: 'success' })
		})
	}

	const logout = () => {
		uni.showModal({
			title: '确认退出',
			content: '确定要退出登录吗？',
			success: (res) => {
				if (res.confirm) {
					userStore.logout()
					uni.showToast({ title: '已退出登录', icon: 'success' })
				}
			}
		})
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

.group-title {
	display: block;
	font-size: $font-footnote;
	font-weight: 600;
	color: $color-label-tertiary;
	margin: 0 0 12rpx 8rpx;
}

// --- Profile Card ---
.profile-card {
	display: flex;
	align-items: center;
	@include card;
	padding: $spacing-xl;
	margin-bottom: $spacing-md;
	@include press-effect;

	.profile-avatar {
		width: 108rpx;
		height: 108rpx;
		border-radius: 50%;
		background: var(--accent-fill);
		display: flex;
		align-items: center;
		justify-content: center;
		margin-right: $spacing-lg;
		flex-shrink: 0;

		.avatar-text {
			color: #fff;
			font-size: 44rpx;
			font-weight: 600;
		}
	}

	.guest-avatar {
		background: $color-separator-opaque;
		box-shadow: none;
	}

	.profile-info {
		flex: 1;

		.profile-name {
			display: block;
			font-size: $font-title3;
			font-weight: 600;
			color: $color-label;
			letter-spacing: -0.5rpx;
		}
		.profile-sub {
			display: block;
			font-size: $font-caption1;
			color: $color-label-quaternary;
			margin-top: 4rpx;
		}
	}

	.login-btn-small {
		padding: $spacing-xs $spacing-lg;
		background: var(--accent-fill);
		border-radius: $radius-full;
		text {
			font-size: $font-caption1;
			color: #ffffff;
			font-weight: 600;
		}
	}
}

.summary-strip {
	@include card;
	padding: 20rpx 12rpx;
	margin-bottom: $spacing-lg;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.strip-cell {
	flex: 1;
	text-align: center;
	@include press-effect;
}

.strip-val {
	display: block;
	font-size: 32rpx;
	font-weight: 700;
	color: $color-label;
}

.strip-label {
	display: block;
	font-size: 21rpx;
	color: $color-label-tertiary;
	margin-top: 4rpx;
}

.strip-divider {
	width: 1rpx;
	height: 44rpx;
	background: $color-separator;
}

.icon-blue { background: #007AFF; }
.icon-red { background: #FF3B30; }
.icon-green { background: #34C759; }
.icon-teal { background: #00A8C8; }
.icon-orange { background: #FF9500; }
.icon-purple { background: #AF52DE; }
.icon-indigo { background: #5856D6; }
.icon-gray { background: #8E8E93; }

// --- Menu Card ---
.menu-card {
	@include card;
	padding: 0;
	overflow: hidden;
	margin-bottom: $spacing-lg;

	.menu-btn-row {
		width: 100%;
		background: transparent;
		border: none;
		border-radius: 0;
		margin: 0;
		line-height: normal;
		text-align: left;
		box-sizing: border-box;

		&::before { display: none; }
		&::after {
			top: auto;
			width: auto;
			transform: none;
			border: none;
			border-radius: 0;
		}
	}

	.menu-row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: $spacing-lg $spacing-xl;
		position: relative;
		@include press-effect;

		&::after {
			content: '';
			position: absolute;
			bottom: 0;
			left: 100rpx;
			right: $spacing-xl;
			height: 0.5rpx;
			background: $color-separator;
		}

		&.last::after { display: none; }

		.menu-left {
			display: flex;
			align-items: center;
			gap: $spacing-md;
			flex: 1;
			min-width: 0;
			padding-right: 12rpx;

			.menu-icon {
				width: 60rpx;
				height: 60rpx;
				border-radius: $radius-sm;
				display: flex;
				align-items: center;
				justify-content: center;
				flex-shrink: 0;
			}
			.menu-text {
				display: block;
				font-size: $font-body;
				color: $color-label;
				font-weight: 500;
			}
			.menu-sub {
				display: block;
				font-size: 22rpx;
				color: $color-label-tertiary;
				margin-top: 2rpx;
			}
		}
	}
}

.logout-card {
	@include card;
	padding: $spacing-lg;
	text-align: center;
	margin-top: $spacing-md;
	@include press-effect;

	.logout-text {
		font-size: $font-body;
		color: $color-red;
		font-weight: 600;
	}
}
</style>
