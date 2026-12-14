<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<view class="nav-bar">
			<text class="nav-back" @tap="goBack">‹ 返回</text>
			<text class="nav-title">设置</text>
			<view class="nav-placeholder"></view>
		</view>

		<view class="menu-card">
			<view class="menu-row" @tap="goToChangelog">
				<view class="menu-left">
					<view class="menu-icon icon-purple">
						<AppleIcon name="history" color="#ffffff" :size="32" />
					</view>
					<text class="menu-text">版本变动</text>
				</view>
				<view class="menu-row-right">
					<text class="menu-value">v{{ currentVersion }}</text>
					<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
				</view>
			</view>
			<view class="menu-row last" @tap="clearCache">
				<view class="menu-left">
					<view class="menu-icon icon-orange">
						<AppleIcon name="trash" color="#ffffff" :size="32" />
					</view>
					<text class="menu-text">清除缓存</text>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
		</view>

		<view v-if="isLoggedIn" class="logout-btn" @tap="handleLogout">
			<text class="logout-text">退出登录</text>
		</view>
	</view>
</template>

<script setup>
	import { computed } from 'vue'
	import { logout } from '../../api/user'
	import { useUserStore } from '../../store'
	import { CURRENT_VERSION } from '../../utils/changelog'
	import AppleIcon from '../../components/AppleIcon.vue'

	const currentVersion = CURRENT_VERSION
	const userStore = useUserStore()
	const isLoggedIn = computed(() => userStore.isLoggedIn)

	const topPadding = computed(() => {
		const app = getApp()
		return (app.globalData?.customBarHeight || 88) + 8
	})

	const goBack = () => uni.navigateBack()
	const goToChangelog = () => uni.navigateTo({ url: '/pages/user/changelog' })
	const clearCache = () => {
		uni.showModal({
			title: '清除缓存',
			content: '将清除本地缓存数据（不会退出登录），确定继续？',
			success: (res) => {
				if (res.confirm) {
					try {
						const token = uni.getStorageSync('token')
						const userInfo = uni.getStorageSync('userInfo')
						uni.clearStorageSync()
						if (token) uni.setStorageSync('token', token)
						if (userInfo) uni.setStorageSync('userInfo', userInfo)
					} catch (e) {}
					uni.showToast({ title: '已清除缓存', icon: 'success' })
				}
			}
		})
	}
	const handleLogout = () => {
		uni.showModal({
			title: '退出登录', content: '确定退出当前账号？',
			success: async (res) => {
				if (res.confirm) {
					try { await logout() } catch (e) {}
					userStore.logout()
					uni.showToast({ title: '已退出登录', icon: 'success' })
					setTimeout(() => uni.navigateBack(), 800)
				}
			}
		})
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-xl;
	min-height: 100vh;
	background: $color-bg;
}

.nav-bar {
	@include nav-bar;
	.nav-back { font-size: $font-callout; color: $color-primary; font-weight: 500; }
	.nav-title { font-size: $font-headline; font-weight: 600; color: $color-label; }
	.nav-placeholder { width: 80rpx; }
}

.menu-card {
	@include card;
	padding: 0;
	overflow: hidden;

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
			.icon-purple { background: #AF52DE; }
			.icon-orange { background: #FF9500; }

			.menu-text {
				font-size: $font-body;
				color: $color-label;
				font-weight: 400;
			}
		}

		.menu-value {
			font-size: $font-subhead;
			color: $color-label-quaternary;
		}
		.menu-row-right {
			display: flex;
			align-items: center;
			gap: $spacing-sm;
		}
		.sf-chevron {
			font-size: 36rpx;
			color: $color-separator-opaque;
			font-weight: 300;
		}
	}
}

.logout-btn {
	margin-top: $spacing-2xl;
	@include card;
	padding: $spacing-lg 0;
	text-align: center;
	@include press-effect;

	.logout-text {
		font-size: $font-body;
		color: $color-red;
		font-weight: 500;
	}
}
</style>
