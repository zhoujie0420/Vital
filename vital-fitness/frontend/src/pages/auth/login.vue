<template>
	<view class="page">
		<view class="bg-layer">
			<view class="bg-orb orb-1"></view>
			<view class="bg-orb orb-2"></view>
		</view>

		<view class="content">
			<view class="logo-section">
				<view class="logo-mark">
					<text class="logo-letter">V</text>
				</view>
				<text class="app-title">Vital Fitness</text>
				<text class="app-subtitle">记录每一个进步的瞬间</text>
			</view>

			<!-- #ifdef MP-WEIXIN -->
			<view class="login-section">
				<view class="login-btn" :class="{ loading: loading }" @tap="handleWxLogin">
					<text class="btn-text">{{ loading ? '登录中...' : '微信一键登录' }}</text>
				</view>
				<text class="login-hint">使用微信账号安全登录</text>
				<view class="browse-btn" @tap="browseFirst">
					<text class="browse-text">先体验再登录</text>
				</view>
			</view>
			<!-- #endif -->

			<!-- #ifndef MP-WEIXIN -->
			<view class="login-section">
				<view class="form-card">
					<view class="input-group">
						<text class="input-label">用户名 / 邮箱</text>
						<input v-model="form.username" class="form-input" placeholder="请输入用户名或邮箱"
							placeholder-class="input-placeholder" />
					</view>
					<view class="input-group">
						<text class="input-label">密码</text>
						<input v-model="form.password" password class="form-input" placeholder="请输入密码"
							placeholder-class="input-placeholder" @confirm="handlePasswordLogin" />
					</view>
				</view>

				<view class="login-btn primary-login" :class="{ loading: loading }" @tap="handlePasswordLogin">
					<text class="btn-text">{{ loading ? '登录中...' : '登录' }}</text>
				</view>

				<view class="auth-links">
					<text class="auth-link" @tap="goToRegister">没有账号？立即注册</text>
				</view>

				<view class="browse-btn" @tap="browseFirst">
					<text class="browse-text">先体验再登录</text>
				</view>
			</view>
			<!-- #endif -->
		</view>
	</view>
</template>

<script setup>
	import { ref } from 'vue'
	import { useUserStore } from '../../store'
	import { useDietPlanStore } from '../../store/dietPlan'
	import { wxLogin, login } from '../../api/user'

	const loading = ref(false)
	const userStore = useUserStore()
	const dietPlanStore = useDietPlanStore()
	const form = ref({ username: '', password: '' })

	const navigateAfterLogin = () => {
		setTimeout(() => {
			const pages = getCurrentPages()
			if (pages.length > 1) {
				uni.navigateBack()
			} else {
				uni.switchTab({ url: '/pages/index/index' })
			}
		}, 600)
	}

	const handlePasswordLogin = async () => {
		const username = form.value.username.trim()
		const password = form.value.password
		if (!username || !password) {
			uni.showToast({ title: '请输入用户名和密码', icon: 'none' })
			return
		}
		loading.value = true
		try {
			const res = await login({ username, password })
			userStore.saveLoginInfo({ token: res.data.token, user: res.data.user })
			dietPlanStore.init()
			dietPlanStore.syncFromServer()
			uni.showToast({ title: '登录成功', icon: 'success' })
			navigateAfterLogin()
		} catch (err) {
			// request.js 已提示具体错误
		} finally {
			loading.value = false
		}
	}

	const handleWxLogin = () => {
		loading.value = true
		uni.login({
			provider: 'weixin',
			success: async (loginRes) => {
				try {
					const res = await wxLogin(loginRes.code)
					userStore.saveLoginInfo({ token: res.data.token, user: res.data.user })
					dietPlanStore.init()
					dietPlanStore.syncFromServer()
					uni.showToast({ title: '登录成功', icon: 'success' })
					navigateAfterLogin()
				} catch (err) {
					uni.showToast({ title: '登录失败', icon: 'none' })
				} finally { loading.value = false }
			},
			fail: () => {
				loading.value = false
				uni.showToast({ title: '微信登录取消', icon: 'none' })
			}
		})
	}

	const goToRegister = () => {
		uni.navigateTo({ url: '/pages/auth/register' })
	}

	const browseFirst = () => {
		const pages = getCurrentPages()
		if (pages.length > 1) {
			uni.navigateBack()
		} else {
			uni.switchTab({ url: '/pages/index/index' })
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	min-height: 100vh;
	background: #111110;
	position: relative;
	overflow: hidden;
}

.bg-layer {
	position: absolute;
	top: 0; left: 0; right: 0; bottom: 0;

	.bg-orb {
		position: absolute;
		border-radius: 50%;
		filter: blur(120rpx);
	}
	.orb-1 {
		width: 520rpx; height: 520rpx;
		background: rgba(16, 185, 129, 0.20);
		top: -100rpx; right: -120rpx;
	}
	.orb-2 {
		width: 480rpx; height: 480rpx;
		background: rgba(20, 184, 166, 0.12);
		bottom: 80rpx; left: -160rpx;
	}
}

.content {
	position: relative;
	z-index: 1;
	min-height: 100vh;
	display: flex;
	flex-direction: column;
	justify-content: center;
	padding: 60rpx 48rpx;
	max-width: 720rpx;
	margin: 0 auto;
}

.logo-section {
	text-align: center;
	margin-bottom: 88rpx;

	.logo-mark {
		width: 140rpx;
		height: 140rpx;
		border-radius: $radius-2xl;
		background: $color-primary;
		display: flex;
		align-items: center;
		justify-content: center;
		margin: 0 auto 36rpx;
		box-shadow: 0 8rpx 40rpx rgba(16, 185, 129, 0.3);

		.logo-letter {
			font-size: 64rpx;
			font-weight: 700;
			color: #fff;
			letter-spacing: -2rpx;
		}
	}

	.app-title {
		display: block;
		font-size: 52rpx;
		font-weight: 700;
		color: #FAFAF9;
		letter-spacing: -1.5rpx;
		margin-bottom: $spacing-sm;
	}
	.app-subtitle {
		display: block;
		font-size: $font-subhead;
		color: rgba(250, 250, 249, 0.35);
		font-weight: 400;
		letter-spacing: 0.5rpx;
	}
}

.form-card {
	background: rgba(250, 250, 249, 0.05);
	border: 0.5rpx solid rgba(250, 250, 249, 0.10);
	border-radius: $radius-xl;
	padding: $spacing-xl;
	margin-bottom: $spacing-lg;

	.input-group {
		margin-bottom: $spacing-lg;
		&:last-child { margin-bottom: 0; }
	}
	.input-label {
		display: block;
		font-size: $font-caption1;
		color: rgba(250, 250, 249, 0.55);
		margin-bottom: $spacing-xs;
		font-weight: 500;
	}
	.form-input {
		width: 100%;
		height: 84rpx;
		padding: 0 $spacing-lg;
		border-radius: $radius-md;
		background: rgba(250, 250, 249, 0.07);
		border: 1rpx solid rgba(250, 250, 249, 0.08);
		color: #FAFAF9;
		font-size: $font-body;
		box-sizing: border-box;
	}
}

.input-placeholder {
	color: rgba(250, 250, 249, 0.25);
}

.login-section {
	.login-btn {
		background: rgba(250, 250, 249, 0.08);
		border: 0.5rpx solid rgba(250, 250, 249, 0.10);
		backdrop-filter: saturate(180%) blur(40px);
		-webkit-backdrop-filter: saturate(180%) blur(40px);
		border-radius: $radius-lg;
		padding: $spacing-xl 0;
		text-align: center;
		transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1);

		&.primary-login {
			background: $color-primary;
			border-color: transparent;
			box-shadow: 0 8rpx 32rpx rgba(16, 185, 129, 0.32);
		}

		&:active {
			transform: scale(0.97);
			opacity: 0.9;
		}
		&.loading { opacity: 0.5; pointer-events: none; }

		.btn-text {
			font-size: $font-callout;
			font-weight: 600;
			color: #FAFAF9;
		}
	}

	.auth-links {
		margin-top: $spacing-lg;
		text-align: center;
		.auth-link {
			font-size: $font-subhead;
			color: $color-primary;
			font-weight: 500;
		}
	}

	.login-hint {
		display: block;
		text-align: center;
		font-size: $font-caption1;
		color: rgba(250, 250, 249, 0.2);
		margin-top: $spacing-lg;
	}

	.browse-btn {
		margin-top: $spacing-xl;
		text-align: center;
		padding: $spacing-md 0;

		&:active { opacity: 0.6; }

		.browse-text {
			font-size: $font-subhead;
			color: rgba(250, 250, 249, 0.55);
			font-weight: 500;
			letter-spacing: 0.5rpx;
			text-decoration: underline;
			text-decoration-color: rgba(250, 250, 249, 0.2);
			text-underline-offset: 6rpx;
		}
	}
}
</style>
