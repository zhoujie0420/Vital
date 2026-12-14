<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<view class="nav-bar">
			<text class="nav-back" @tap="goBack">‹ 返回</text>
			<text class="nav-title">设置</text>
			<view class="nav-placeholder"></view>
		</view>

		<view class="menu-card">
			<view v-if="isLoggedIn" class="menu-row" @tap="openBindModal">
				<view class="menu-left">
					<view class="menu-icon icon-blue">
						<AppleIcon name="lock" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">Web 登录账号</text>
						<text class="menu-sub">绑定后可与小程序数据双端同步</text>
					</view>
				</view>
				<view class="menu-row-right">
					<text class="menu-value" :class="{ bound: hasPassword }">
						{{ hasPassword ? (boundUsername || '已绑定') : '未绑定' }}
					</text>
					<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
				</view>
			</view>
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

		<!-- 绑定 Web 登录账号弹窗 -->
		<view v-if="showBindModal" class="modal-mask" @tap="showBindModal = false">
			<view class="modal-box" @tap.stop>
				<text class="modal-title">{{ hasPassword ? '修改 Web 登录账号' : '绑定 Web 登录账号' }}</text>
				<text class="modal-desc">设置用户名和密码后，即可在电脑或手机浏览器登录同一账号，与小程序共享所有训练与饮食数据。</text>
				<view class="modal-field">
					<text class="field-label">用户名（3-32 位）</text>
					<input v-model="bindForm.username" class="field-input" placeholder="如 alex_fit" />
				</view>
				<view class="modal-field">
					<text class="field-label">登录密码（至少 6 位）</text>
					<input v-model="bindForm.password" type="password" password class="field-input" placeholder="请输入登录密码" />
				</view>
				<view class="modal-actions">
					<view class="modal-btn cancel" @tap="showBindModal = false"><text>取消</text></view>
					<view class="modal-btn confirm" @tap="submitBind"><text>{{ binding ? '提交中...' : '确认绑定' }}</text></view>
				</view>
			</view>
		</view>
	</view>
</template>

<script setup>
	import { computed, ref, reactive } from 'vue'
	import { onShow } from '@dcloudio/uni-app'
	import { logout, getProfile, bindAccount } from '../../api/user'
	import { useUserStore } from '../../store'
	import { CURRENT_VERSION } from '../../utils/changelog'
	import AppleIcon from '../../components/AppleIcon.vue'

	const currentVersion = CURRENT_VERSION
	const userStore = useUserStore()
	const isLoggedIn = computed(() => userStore.isLoggedIn)

	const hasPassword = ref(false)
	const boundUsername = ref('')
	const showBindModal = ref(false)
	const binding = ref(false)
	const bindForm = reactive({ username: '', password: '' })

	const topPadding = computed(() => {
		const app = getApp()
		return (app.globalData?.customBarHeight || 88) + 8
	})

	const loadAccountStatus = async () => {
		if (!userStore.isLoggedIn) return
		try {
			const res = await getProfile()
			if (res?.data) {
				hasPassword.value = !!res.data.has_password
				boundUsername.value = res.data.username || ''
			}
		} catch (e) {}
	}

	onShow(() => {
		loadAccountStatus()
	})

	const openBindModal = () => {
		bindForm.username = boundUsername.value || ''
		bindForm.password = ''
		showBindModal.value = true
	}

	const submitBind = async () => {
		const username = bindForm.username.trim()
		const password = bindForm.password
		if (username.length < 3 || username.length > 32) {
			uni.showToast({ title: '用户名需为 3-32 位', icon: 'none' })
			return
		}
		if (!password || password.length < 6) {
			uni.showToast({ title: '密码至少需要 6 位', icon: 'none' })
			return
		}
		binding.value = true
		try {
			await bindAccount({ username, password })
			hasPassword.value = true
			boundUsername.value = username
			showBindModal.value = false
			uni.showToast({ title: '绑定成功', icon: 'success' })
		} catch (e) {} finally {
			binding.value = false
		}
	}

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
			.icon-blue { background: var(--accent-fill); }
			.icon-purple { background: #AF52DE; }
			.icon-orange { background: #FF9500; }

			.menu-text {
				display: block;
				font-size: $font-body;
				color: $color-label;
				font-weight: 400;
			}
			.menu-sub {
				display: block;
				font-size: $font-caption2;
				color: $color-label-quaternary;
				margin-top: 2rpx;
			}
		}

		.menu-value {
			font-size: $font-subhead;
			color: $color-label-quaternary;
			&.bound { color: $color-green; font-weight: 500; }
		}
		.menu-row-right {
			display: flex;
			align-items: center;
			gap: $spacing-sm;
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

// --- Modal ---
.modal-mask {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.45);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 999;
	padding: $spacing-xl;
}

.modal-box {
	width: 100%;
	max-width: 620rpx;
	background: $color-bg-elevated;
	border-radius: $radius-xl;
	padding: $spacing-xl;
}

.modal-title {
	display: block;
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
}

.modal-desc {
	display: block;
	font-size: $font-caption1;
	color: $color-label-tertiary;
	margin-top: 8rpx;
	line-height: 1.5;
	margin-bottom: $spacing-lg;
}

.modal-field {
	margin-bottom: $spacing-md;

	.field-label {
		display: block;
		font-size: $font-caption1;
		color: $color-label-secondary;
		font-weight: 500;
		margin-bottom: 8rpx;
	}

	.field-input {
		width: 100%;
		height: 84rpx;
		padding: 0 $spacing-md;
		background: $color-fill;
		border-radius: $radius-md;
		font-size: $font-body;
		color: $color-label;
		box-sizing: border-box;
	}
}

.modal-actions {
	display: flex;
	gap: $spacing-sm;
	margin-top: $spacing-lg;
}

.modal-btn {
	flex: 1;
	height: 84rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;
	@include press-effect;

	&.cancel {
		background: $color-fill;
		color: $color-label-secondary;
	}
	&.confirm {
		background: var(--accent-fill);
		color: #ffffff;
	}
}
</style>
