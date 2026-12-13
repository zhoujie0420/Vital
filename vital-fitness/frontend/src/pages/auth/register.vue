<template>
	<view class="page">
		<!-- #ifdef MP-WEIXIN -->
		<view class="mp-content">
			<text class="hint">请使用微信登录</text>
			<view class="link-btn" @tap="toLogin">
				<text class="link-text">去登录</text>
			</view>
		</view>
		<!-- #endif -->

		<!-- #ifndef MP-WEIXIN -->
		<view class="bg-layer">
			<view class="bg-orb orb-1"></view>
			<view class="bg-orb orb-2"></view>
		</view>

		<view class="content">
			<view class="header">
				<text class="back-link" @tap="toLogin">‹ 返回登录</text>
				<text class="title">创建账号</text>
				<text class="subtitle">开启你的训练、饮食与体重追踪</text>
			</view>

			<view class="form-card">
				<view class="input-group">
					<text class="input-label">用户名 *</text>
					<input v-model="form.username" class="form-input" placeholder="3-30 位字母/数字/下划线"
						placeholder-class="input-placeholder" />
				</view>
				<view class="input-group">
					<text class="input-label">昵称（可选）</text>
					<input v-model="form.nickname" class="form-input" placeholder="展示在首页的称呼"
						placeholder-class="input-placeholder" />
				</view>
				<view class="input-group">
					<text class="input-label">密码 *</text>
					<input v-model="form.password" password class="form-input" placeholder="至少 6 位密码"
						placeholder-class="input-placeholder" />
				</view>
				<view class="input-group">
					<text class="input-label">确认密码 *</text>
					<input v-model="form.confirmPassword" password class="form-input" placeholder="请再次输入密码"
						placeholder-class="input-placeholder" @confirm="handleRegister" />
				</view>
			</view>

			<view class="submit-btn" :class="{ loading: loading }" @tap="handleRegister">
				<text class="btn-text">{{ loading ? '注册中...' : '注册并登录' }}</text>
			</view>

			<view class="footer-link">
				<text class="link" @tap="toLogin">已有账号？返回登录</text>
			</view>
		</view>
		<!-- #endif -->
	</view>
</template>

<script setup>
	import { ref } from 'vue'
	import { useUserStore } from '../../store'
	import { useDietPlanStore } from '../../store/dietPlan'
	import { register } from '../../api/user'

	const userStore = useUserStore()
	const dietPlanStore = useDietPlanStore()
	const loading = ref(false)
	const form = ref({
		username: '',
		nickname: '',
		password: '',
		confirmPassword: ''
	})

	const toLogin = () => {
		const pages = getCurrentPages()
		if (pages.length > 1) {
			uni.navigateBack()
		} else {
			uni.redirectTo({ url: '/pages/auth/login' })
		}
	}

	const handleRegister = async () => {
		const username = form.value.username.trim()
		const nickname = form.value.nickname.trim()
		const password = form.value.password
		const confirmPassword = form.value.confirmPassword

		if (username.length < 3 || username.length > 30) {
			uni.showToast({ title: '用户名长度需在 3-30 位之间', icon: 'none' })
			return
		}
		if (password.length < 6) {
			uni.showToast({ title: '密码不能少于 6 位', icon: 'none' })
			return
		}
		if (password !== confirmPassword) {
			uni.showToast({ title: '两次输入的密码不一致', icon: 'none' })
			return
		}

		loading.value = true
		try {
			const res = await register({ username, nickname, password })
			userStore.saveLoginInfo({ token: res.data.token, user: res.data.user })
			dietPlanStore.init()
			dietPlanStore.syncFromServer()
			uni.showToast({ title: '注册成功', icon: 'success' })
			setTimeout(() => {
				uni.switchTab({ url: '/pages/index/index' })
			}, 600)
		} catch (e) {
			// request.js 已提示错误
		} finally {
			loading.value = false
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

.mp-content {
	min-height: 100vh;
	background: $color-bg;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	padding: $spacing-2xl;

	.hint {
		display: block;
		font-size: $font-body;
		color: $color-label-quaternary;
		margin-bottom: $spacing-xl;
	}
	.link-btn {
		@include primary-button;
		padding: $spacing-md $spacing-3xl;
	}
	.link-text {
		color: #fff;
		font-size: $font-callout;
		font-weight: 600;
	}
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
		width: 480rpx; height: 480rpx;
		background: rgba(16, 185, 129, 0.18);
		top: -120rpx; right: -100rpx;
	}
	.orb-2 {
		width: 440rpx; height: 440rpx;
		background: rgba(20, 184, 166, 0.12);
		bottom: 40rpx; left: -140rpx;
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

.header {
	margin-bottom: 48rpx;

	.back-link {
		display: inline-block;
		font-size: $font-subhead;
		color: $color-primary;
		margin-bottom: $spacing-lg;
	}
	.title {
		display: block;
		font-size: 48rpx;
		font-weight: 700;
		color: #FAFAF9;
		margin-bottom: $spacing-xs;
	}
	.subtitle {
		display: block;
		font-size: $font-subhead;
		color: rgba(250, 250, 249, 0.4);
	}
}

.form-card {
	background: rgba(250, 250, 249, 0.05);
	border: 0.5rpx solid rgba(250, 250, 249, 0.10);
	border-radius: $radius-xl;
	padding: $spacing-xl;
	margin-bottom: $spacing-lg;

	.input-group {
		margin-bottom: $spacing-md;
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
		height: 82rpx;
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

.submit-btn {
	background: $color-primary;
	border-radius: $radius-lg;
	padding: $spacing-xl 0;
	text-align: center;
	box-shadow: 0 8rpx 32rpx rgba(16, 185, 129, 0.32);
	transition: all 0.2s ease;

	&:active { transform: scale(0.97); opacity: 0.9; }
	&.loading { opacity: 0.5; pointer-events: none; }

	.btn-text {
		font-size: $font-callout;
		font-weight: 600;
		color: #FAFAF9;
	}
}

.footer-link {
	margin-top: $spacing-xl;
	text-align: center;
	.link {
		font-size: $font-subhead;
		color: rgba(250, 250, 249, 0.55);
	}
}
</style>
