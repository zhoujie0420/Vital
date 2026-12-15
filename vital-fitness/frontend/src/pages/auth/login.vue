<template>
	<view class="page">
		<view class="content">
			<view class="brand-header">
				<view class="app-mark">
					<AppleIcon name="heart" color="#ffffff" :size="56" />
				</view>
				<text class="app-title">Vital Fitness</text>
				<text class="app-subtitle">记录你的每一次训练、饮食与身体变化</text>
			</view>

			<!-- #ifdef MP-WEIXIN -->
			<view class="auth-section">
				<template v-if="!showWxBindForm">
					<view class="primary-btn" :class="{ loading: loading }" @tap="handleWxLogin">
						<text class="btn-text">{{ loading ? '登录中...' : '微信一键登录' }}</text>
					</view>
					<text class="auth-footnote">使用微信账号安全登录并同步云端数据</text>

					<view class="action-links">
						<text class="link-primary" @tap="showWxBindForm = true">已有 Web 账号？绑定登录</text>
						<text class="link-sep">·</text>
						<text class="link-muted" @tap="browseFirst">先体验再登录</text>
					</view>
				</template>

				<template v-else>
					<view class="bind-hint-card">
						<text class="bind-hint-title">绑定已有 Web 账号</text>
						<text class="bind-hint-desc">登录已有网页端账号并将当前微信与之绑定，以后双端数据自动互通</text>
					</view>
					<view class="grouped-form">
						<view class="field-row">
							<text class="field-label">账号</text>
							<input v-model="form.username" class="field-input" placeholder="网页端用户名"
								placeholder-class="field-placeholder" />
						</view>
						<view class="field-row last">
							<text class="field-label">密码</text>
							<input v-model="form.password" password class="field-input" placeholder="输入密码"
								placeholder-class="field-placeholder" @confirm="handleWxBindLogin" />
						</view>
					</view>
					<view class="primary-btn" :class="{ loading: loading }" @tap="handleWxBindLogin">
						<text class="btn-text">{{ loading ? '绑定登录中...' : '绑定微信并登录' }}</text>
					</view>
					<view class="secondary-link" @tap="showWxBindForm = false">
						<text class="link-text">返回微信一键登录</text>
					</view>
				</template>
			</view>
			<!-- #endif -->

			<!-- #ifndef MP-WEIXIN -->
			<view class="auth-section">
				<view class="grouped-form">
					<view class="field-row">
						<text class="field-label">账号</text>
						<input v-model="form.username" class="field-input" placeholder="用户名或邮箱"
							placeholder-class="field-placeholder" />
					</view>
					<view class="field-row last">
						<text class="field-label">密码</text>
						<input v-model="form.password" password class="field-input" placeholder="输入密码"
							placeholder-class="field-placeholder" @confirm="handlePasswordLogin" />
					</view>
				</view>

				<view class="primary-btn" :class="{ loading: loading }" @tap="handlePasswordLogin">
					<text class="btn-text">{{ loading ? '登录中...' : '登录' }}</text>
				</view>

				<view class="action-links">
					<text class="link-primary" @tap="goToRegister">创建新账号</text>
					<text class="link-sep">·</text>
					<text class="link-muted" @tap="browseFirst">先体验再登录</text>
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
	import { wxLogin, wxBindLogin, login } from '../../api/user'
	import AppleIcon from '../../components/AppleIcon.vue'

	const loading = ref(false)
	const showWxBindForm = ref(false)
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

	const handleWxBindLogin = () => {
		const username = form.value.username.trim()
		const password = form.value.password
		if (!username || !password) {
			uni.showToast({ title: '请输入 Web 端用户名和密码', icon: 'none' })
			return
		}
		loading.value = true
		uni.login({
			provider: 'weixin',
			success: async (loginRes) => {
				try {
					const res = await wxBindLogin({ code: loginRes.code, username, password })
					userStore.saveLoginInfo({ token: res.data.token, user: res.data.user })
					dietPlanStore.init()
					dietPlanStore.syncFromServer()
					uni.showToast({ title: '已绑定并登录', icon: 'success' })
					navigateAfterLogin()
				} catch (err) {
				} finally { loading.value = false }
			},
			fail: () => {
				loading.value = false
				uni.showToast({ title: '获取微信凭证失败', icon: 'none' })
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
	background: var(--bg-grouped);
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

.brand-header {
	text-align: center;
	margin-bottom: $spacing-3xl;

	.app-mark {
		width: 128rpx;
		height: 128rpx;
		border-radius: 32rpx;
		background: var(--accent-fill);
		display: flex;
		align-items: center;
		justify-content: center;
		margin: 0 auto $spacing-lg;
	}

	.app-title {
		display: block;
		font-size: $font-title1;
		font-weight: 700;
		color: var(--label);
		letter-spacing: -1rpx;
		margin-bottom: $spacing-xs;
	}

	.app-subtitle {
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
		width: 120rpx;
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

.auth-footnote {
	display: block;
	text-align: center;
	font-size: $font-footnote;
	color: var(--label-2);
	margin-top: $spacing-md;
}

.action-links {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: $spacing-md;
	margin-top: $spacing-xl;

	.link-primary {
		font-size: $font-subhead;
		color: var(--accent-text);
		font-weight: 600;
		padding: $spacing-sm $spacing-xs;
		cursor: pointer;
	}
	.link-sep {
		color: var(--label-3);
	}
	.link-muted {
		font-size: $font-subhead;
		color: var(--label-2);
		padding: $spacing-sm $spacing-xs;
		cursor: pointer;
	}
}

.secondary-link {
	margin-top: $spacing-xl;
	text-align: center;
	padding: $spacing-sm;
	.link-text {
		font-size: $font-subhead;
		color: var(--accent-text);
		font-weight: 500;
	}
}

.bind-hint-card {
	@include card;
	margin-bottom: $spacing-md;
	.bind-hint-title {
		display: block;
		font-size: $font-subhead;
		font-weight: 600;
		color: var(--label);
		margin-bottom: 6rpx;
	}
	.bind-hint-desc {
		display: block;
		font-size: $font-footnote;
		color: var(--label-2);
		line-height: 1.5;
	}
}
</style>
