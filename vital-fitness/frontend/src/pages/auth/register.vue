<template>
	<view class="page">
		<!-- #ifdef MP-WEIXIN -->
		<view class="mp-content">
			<text class="hint">请使用微信登录</text>
			<view class="primary-btn" @tap="toLogin">
				<text class="btn-text">去登录</text>
			</view>
		</view>
		<!-- #endif -->

		<!-- #ifndef MP-WEIXIN -->
		<view class="content">
			<view class="header">
				<view class="back-btn" @tap="toLogin">
					<AppleIcon name="chevron-left" color="#0062CE" :size="32" />
					<text class="back-text">返回登录</text>
				</view>
				<text class="title">创建账号</text>
				<text class="subtitle">开启你的训练、饮食与体重追踪</text>
			</view>

			<view class="grouped-form">
				<view class="field-row">
					<text class="field-label">用户名</text>
					<input v-model="form.username" class="field-input" placeholder="3-30 位字母/数字/下划线"
						placeholder-class="field-placeholder" />
				</view>
				<view class="field-row">
					<text class="field-label">昵称</text>
					<input v-model="form.nickname" class="field-input" placeholder="选填，首页展示名称"
						placeholder-class="field-placeholder" />
				</view>
				<view class="field-row">
					<text class="field-label">密码</text>
					<input v-model="form.password" password class="field-input" placeholder="至少 6 位密码"
						placeholder-class="field-placeholder" />
				</view>
				<view class="field-row last">
					<text class="field-label">确认密码</text>
					<input v-model="form.confirmPassword" password class="field-input" placeholder="再次输入密码"
						placeholder-class="field-placeholder" @confirm="handleRegister" />
				</view>
			</view>

			<view class="primary-btn" :class="{ loading: loading }" @tap="handleRegister">
				<text class="btn-text">{{ loading ? '创建中...' : '创建并登录' }}</text>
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
	import AppleIcon from '../../components/AppleIcon.vue'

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
		} finally {
			loading.value = false
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	min-height: 100vh;
	background: var(--bg-grouped);
}

.mp-content {
	min-height: 100vh;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	padding: $spacing-2xl;

	.hint {
		display: block;
		font-size: $font-body;
		color: var(--label-2);
		margin-bottom: $spacing-xl;
	}
}

.content {
	min-height: 100vh;
	display: flex;
	flex-direction: column;
	justify-content: center;
	padding: $spacing-2xl $spacing-lg;
	max-width: 720rpx;
	margin: 0 auto;
}

.header {
	margin-bottom: $spacing-2xl;

	.back-btn {
		display: inline-flex;
		align-items: center;
		gap: 4rpx;
		min-height: 88rpx;
		margin-bottom: $spacing-sm;
		cursor: pointer;
	}
	.back-text {
		font-size: $font-callout;
		color: var(--accent-text);
		font-weight: 500;
	}
	.title {
		display: block;
		font-size: $font-largeTitle;
		font-weight: 700;
		color: var(--label);
		letter-spacing: -1.2rpx;
		margin-bottom: $spacing-xs;
	}
	.subtitle {
		display: block;
		font-size: $font-subhead;
		color: var(--label-2);
	}
}

.grouped-form {
	@include card;
	padding: 0;
	overflow: hidden;
	margin-bottom: $spacing-xl;

	.field-row {
		display: flex;
		align-items: center;
		min-height: 104rpx;
		padding: 0 $spacing-lg;
		position: relative;

		&::after {
			content: '';
			position: absolute;
			bottom: 0;
			left: $spacing-lg;
			right: 0;
			height: 0.5px;
			background: var(--separator);
		}
		&.last::after { display: none; }
	}

	.field-label {
		width: 152rpx;
		font-size: $font-body;
		color: var(--label);
		font-weight: 500;
		flex-shrink: 0;
	}

	.field-input {
		flex: 1;
		height: 88rpx;
		font-size: $font-body;
		color: var(--label);
	}
}

.field-placeholder {
	color: var(--placeholder);
}

.primary-btn {
	@include primary-button;
	cursor: pointer;

	.btn-text {
		color: #ffffff;
		font-size: $font-headline;
		font-weight: 600;
	}
}

.footer-link {
	margin-top: $spacing-xl;
	text-align: center;
	.link {
		font-size: $font-subhead;
		color: var(--accent-text);
		font-weight: 500;
		padding: $spacing-sm;
		cursor: pointer;
	}
}
</style>
