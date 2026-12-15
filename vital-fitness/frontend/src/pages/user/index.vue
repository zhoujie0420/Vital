<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<view class="page-header">
			<text class="page-title">我的</text>
		</view>

		<!-- 已登录：用户卡片 -->
		<view v-if="isLoggedIn" class="profile-card" @tap="goTo('/pages/user/profile')">
			<view class="profile-avatar">
				<text class="avatar-text">{{ (userStore.userInfo?.nickname || '用')[0] }}</text>
			</view>
			<view class="profile-info">
				<text class="profile-name">{{ userStore.userInfo?.nickname || '用户' }}</text>
				<text class="profile-sub">查看和编辑个人资料</text>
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

		<!-- 功能菜单 (iOS Settings Inset Grouped Style) -->
		<view class="menu-card">
			<view class="menu-row" @tap="goTo('/pages/user/profile')">
				<view class="menu-left">
					<view class="menu-icon icon-blue">
						<AppleIcon name="user" color="#ffffff" :size="32" />
					</view>
					<text class="menu-text">个人资料</text>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
			<view class="menu-row" @tap="goTo('/pages/statistics/index')">
				<view class="menu-left">
					<view class="menu-icon icon-green">
						<AppleIcon name="chart" color="#ffffff" :size="32" />
					</view>
					<text class="menu-text">趋势统计</text>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
			<view class="menu-row" @tap="goTo('/pages/diet/plan')">
				<view class="menu-left">
					<view class="menu-icon icon-teal">
						<AppleIcon name="target" color="#ffffff" :size="32" />
					</view>
					<text class="menu-text">饮食规划</text>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
			<view class="menu-row last" @tap="goTo('/pages/user/settings')">
				<view class="menu-left">
					<view class="menu-icon icon-gray">
						<AppleIcon name="settings" color="#ffffff" :size="32" />
					</view>
					<text class="menu-text">设置</text>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
		</view>

		<!-- 退出登录 -->
		<view v-if="isLoggedIn" class="logout-card" @tap="logout">
			<text class="logout-text">退出登录</text>
		</view>
	</view>
</template>

<script setup>
	import { computed } from 'vue'
	import { useUserStore } from '../../store'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import AppleIcon from '../../components/AppleIcon.vue'

	const userStore = useUserStore()

	const isLoggedIn = computed(() => !!userStore.token)

	const topPadding = computed(() => {
		const app = getApp()
		return (app.globalData?.customBarHeight || 88) + 8
	})

	const goToLogin = () => {
		uni.navigateTo({ url: '/pages/auth/login' })
	}

	const goTo = (url) => {
		// 未登录时，除统计页（仅本地展示）外的功能引导登录
		if (!checkLoggedIn()) {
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

// --- Profile Card ---
.profile-card {
	display: flex;
	align-items: center;
	@include card;
	padding: $spacing-xl;
	margin-bottom: $spacing-lg;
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

	.sf-chevron {
		font-size: 44rpx;
		color: $color-separator-opaque;
		font-weight: 300;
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

.icon-blue { background: #007AFF; }
.icon-green { background: #34C759; }
.icon-teal { background: #00A8C8; }
.icon-gray { background: #8E8E93; }

// --- Menu Card ---
.menu-card {
	@include card;
	padding: 0;
	overflow: hidden;
	margin-bottom: $spacing-xl;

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

			.menu-icon {
				width: 60rpx;
				height: 60rpx;
				border-radius: $radius-sm;
				display: flex;
				align-items: center;
				justify-content: center;
				flex-shrink: 0;
			}
			.menu-icon-letter {
				font-size: $font-subhead;
				font-weight: 700;
			}
			.bg-primary {
				background: $color-primary-light;
				.menu-icon-letter { color: $color-primary; }
			}
			.bg-green {
				background: $color-green-light;
				.menu-icon-letter { color: $color-green; }
			}
			.bg-teal {
				background: $color-teal-light;
				.menu-icon-letter { color: $color-teal; }
			}
			.bg-gray {
				background: $color-fill-secondary;
				.menu-icon-letter { color: $color-label-tertiary; }
			}

			.menu-text {
				font-size: $font-body;
				color: $color-label;
				font-weight: 400;
			}
		}

		.sf-chevron {
			font-size: 36rpx;
			color: $color-separator-opaque;
			font-weight: 300;
		}
	}
}

// --- Logout ---
.logout-card {
	@include card;
	text-align: center;
	padding: $spacing-lg;
	@include press-effect;

	.logout-text {
		font-size: $font-body;
		color: $color-red;
		font-weight: 500;
	}
}
</style>
