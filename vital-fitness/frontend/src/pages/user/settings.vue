<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<view class="nav-bar">
			<text class="nav-back" @tap="goBack">‹ 返回</text>
			<text class="nav-title">设置</text>
			<view class="nav-placeholder"></view>
		</view>

		<!-- 训练偏好设置 -->
		<text class="section-label">训练偏好（实时生效）</text>
		<view class="menu-card prefs-card">
			<view class="pref-row">
				<view>
					<text class="menu-text">默认重量单位</text>
					<text class="menu-sub">新建训练与杠铃片工具默认使用</text>
				</view>
				<view class="unit-seg">
					<text class="us-item" :class="{ active: prefs.unit === 'kg' }" @tap="updatePref({ unit: 'kg' })">kg</text>
					<text class="us-item" :class="{ active: prefs.unit === 'lbs' }" @tap="updatePref({ unit: 'lbs' })">lbs</text>
				</view>
			</view>
			<view class="pref-row col">
				<view class="pref-head-row">
					<text class="menu-text">默认组间休息时长</text>
					<text class="menu-value tabular-nums">{{ prefs.defaultRestSeconds }} 秒</text>
				</view>
				<view class="rest-chips">
					<text
						v-for="sec in restPresetOptions"
						:key="sec"
						class="rest-chip tabular-nums"
						:class="{ active: prefs.defaultRestSeconds === sec }"
						@tap="updatePref({ defaultRestSeconds: sec })"
					>{{ sec }}s</text>
				</view>
			</view>
			<view class="pref-row">
				<view>
					<text class="menu-text">沉浸专注训练舱（默认开启）</text>
					<text class="menu-sub">深色护眼聚焦单动作大舞台，训练中可随时切换全景</text>
				</view>
				<switch
					:checked="prefs.immersiveMode"
					color="#007AFF"
					@change="(e) => updatePref({ immersiveMode: !!e.detail.value })"
				/>
			</view>
			<view class="pref-row">
				<view>
					<text class="menu-text">全屏沉浸式组间休息倒计时环</text>
					<text class="menu-sub">完成一组弹出大倒计时环与下一组预告，可一键收起</text>
				</view>
				<switch
					:checked="prefs.restFullscreen"
					color="#007AFF"
					@change="(e) => updatePref({ restFullscreen: !!e.detail.value })"
				/>
			</view>
			<view class="pref-row">
				<view>
					<text class="menu-text">训练中保持屏幕常亮</text>
					<text class="menu-sub">组间无需反复解锁手机（小程序端生效）</text>
				</view>
				<switch
					:checked="prefs.keepScreenOn"
					color="#007AFF"
					@change="(e) => updatePref({ keepScreenOn: !!e.detail.value })"
				/>
			</view>
			<view class="pref-row">
				<view>
					<text class="menu-text">完成单组自动开启休息计时</text>
					<text class="menu-sub">勾选 ✓ 后自动启动组间休息倒计时</text>
				</view>
				<switch
					:checked="prefs.autoStartRest"
					color="#007AFF"
					@change="(e) => updatePref({ autoStartRest: !!e.detail.value })"
				/>
			</view>
			<view class="pref-row last">
				<view>
					<text class="menu-text">休息结束与最后 3 秒震动提醒</text>
					<text class="menu-sub">倒计时 3-2-1 轻震提示，归零强震提醒开下一组</text>
				</view>
				<switch
					:checked="prefs.restVibrate"
					color="#007AFF"
					@change="(e) => updatePref({ restVibrate: !!e.detail.value })"
				/>
			</view>
		</view>

		<text class="section-label">账号与数据</text>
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
			<view v-if="isLoggedIn" class="menu-row" @tap="handleExportData">
				<view class="menu-left">
					<view class="menu-icon icon-green">
						<AppleIcon name="share" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">导出个人数据</text>
						<text class="menu-sub">导出训练、饮食、体重与饮水 JSON 备份</text>
					</view>
				</view>
				<view class="menu-row-right">
					<text class="menu-value">{{ exporting ? '导出中...' : 'JSON' }}</text>
					<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
				</view>
			</view>
			<view class="menu-row" @tap="showPrivacyModal = true">
				<view class="menu-left">
					<view class="menu-icon icon-teal">
						<AppleIcon name="alert" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">隐私保护指引</text>
						<text class="menu-sub">权限说明、数据安全与用户权利</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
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
			<!-- #ifdef MP-WEIXIN -->
			<button class="menu-row menu-btn-row" open-type="feedback">
				<view class="menu-left">
					<view class="menu-icon icon-blue">
						<AppleIcon name="message" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">意见与反馈</text>
						<text class="menu-sub">缺动作/食物或功能建议随时提</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</button>
			<!-- #endif -->
			<!-- #ifndef MP-WEIXIN -->
			<view class="menu-row" @tap="openWebFeedback">
				<view class="menu-left">
					<view class="menu-icon icon-blue">
						<AppleIcon name="message" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">意见与反馈</text>
						<text class="menu-sub">缺动作/食物或功能建议随时提</text>
					</view>
				</view>
				<AppleIcon name="chevron-right" color="#8E8E93" :size="32" />
			</view>
			<!-- #endif -->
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

		<view v-if="isLoggedIn" class="danger-zone">
			<text class="danger-link" @tap="openDeleteModal">注销账号并清除所有云端数据</text>
		</view>

		<!-- 隐私保护指引弹窗 -->
		<view v-if="showPrivacyModal" class="modal-mask" @tap="showPrivacyModal = false">
			<view class="modal-box" @tap.stop>
				<text class="modal-title">隐私保护指引</text>
				<scroll-view scroll-y class="privacy-scroll">
					<text class="privacy-section-title">1. 我们收集的信息</text>
					<text class="privacy-p">为提供训练记录、饮食热量计算、体重趋势分析与多端同步服务，我们仅收集您主动录入的昵称、身高、体重、围度、训练记录、饮食与饮水数据。</text>
					<text class="privacy-section-title">2. 权限使用说明</text>
					<text class="privacy-p">• 相册与摄像头：仅在您使用「AI 拍照识别食物」功能时调用，用于分析餐食热量，不会在后台静默访问。</text>
					<text class="privacy-p">• 相册写入权限：仅在您主动点击「保存海报」时用于保存训练战报或周报图片。</text>
					<text class="privacy-section-title">3. 您的数据权利</text>
					<text class="privacy-p">您可随时在「设置 → 导出个人数据」导出全部 JSON 备份，或通过「注销账号」永久删除账号及所有关联云端记录。如有疑问可联系：1747364257@qq.com。</text>
				</scroll-view>
				<view class="modal-actions">
					<view class="modal-btn confirm" @tap="showPrivacyModal = false"><text>我知道了</text></view>
				</view>
			</view>
		</view>

		<!-- 注销账号二次确认弹窗 -->
		<view v-if="showDeleteModal" class="modal-mask" @tap="showDeleteModal = false">
			<view class="modal-box" @tap.stop>
				<text class="modal-title danger-title">永久注销账号</text>
				<text class="modal-desc">注销后将永久清空您在云端的全部训练、饮食、体重、围度、饮水记录与自定义模板，且无法恢复。建议先点击「导出个人数据」做好备份。</text>
				<view class="modal-field">
					<text class="field-label">请输入「确认注销」以继续</text>
					<input v-model="deleteConfirmText" class="field-input" placeholder="请输入 确认注销" />
				</view>
				<view class="modal-actions">
					<view class="modal-btn cancel" @tap="showDeleteModal = false"><text>取消</text></view>
					<view class="modal-btn danger" @tap="confirmDeleteAccount">
						<text>{{ deleting ? '注销中...' : '确认注销' }}</text>
					</view>
				</view>
			</view>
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
	import { logout, getProfile, bindAccount, exportMyData, deleteMyAccount } from '../../api/user'
	import { useUserStore } from '../../store'
	import { useDietPlanStore } from '../../store/dietPlan'
	import { CURRENT_VERSION } from '../../utils/changelog'
	import { loadWorkoutPrefs, saveWorkoutPrefs, REST_PRESET_OPTIONS } from '../../utils/workoutPrefs'
	import AppleIcon from '../../components/AppleIcon.vue'

	const currentVersion = CURRENT_VERSION
	const restPresetOptions = REST_PRESET_OPTIONS
	const prefs = reactive(loadWorkoutPrefs())
	const updatePref = (patch) => {
		const next = saveWorkoutPrefs(patch)
		Object.assign(prefs, next)
		uni.showToast({ title: '训练偏好已保存', icon: 'none' })
	}
	const userStore = useUserStore()
	const dietPlanStore = useDietPlanStore()
	const isLoggedIn = computed(() => userStore.isLoggedIn)

	const hasPassword = ref(false)
	const boundUsername = ref('')
	const showBindModal = ref(false)
	const binding = ref(false)
	const bindForm = reactive({ username: '', password: '' })

	const exporting = ref(false)
	const showPrivacyModal = ref(false)
	const showDeleteModal = ref(false)
	const deleteConfirmText = ref('')
	const deleting = ref(false)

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
	const openWebFeedback = () => {
		uni.showModal({
			title: '意见与反馈',
			content: '如果你发现缺少常练动作、常见食物，或有任何功能建议，欢迎前往项目仓库 Issues 留言或发送邮件至 1747364257@qq.com。',
			confirmText: '复制仓库地址',
			cancelText: '知道了',
			success: (res) => {
				if (res.confirm) {
					uni.setClipboardData({
						data: 'https://github.com/zhoujie0420/Vital/issues',
						success: () => uni.showToast({ title: '反馈地址已复制', icon: 'success' })
					})
				}
			}
		})
	}

	const handleExportData = async () => {
		if (exporting.value) return
		exporting.value = true
		try {
			const res = await exportMyData()
			const payload = res?.data || res
			const jsonText = JSON.stringify(payload, null, 2)
			const d = new Date()
			const dateTag = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
			const fileName = `vital-fitness-export-${dateTag}.json`

			// #ifdef H5
			const blob = new Blob([jsonText], { type: 'application/json;charset=utf-8' })
			const url = URL.createObjectURL(blob)
			const link = document.createElement('a')
			link.href = url
			link.download = fileName
			link.click()
			setTimeout(() => URL.revokeObjectURL(url), 1000)
			uni.showToast({ title: '已导出 JSON 备份', icon: 'success' })
			// #endif

			// #ifndef H5
			let handled = false
			if (typeof wx !== 'undefined' && wx.getFileSystemManager && wx.env?.USER_DATA_PATH) {
				try {
					const fs = wx.getFileSystemManager()
					const filePath = `${wx.env.USER_DATA_PATH}/${fileName}`
					fs.writeFileSync(filePath, jsonText, 'utf8')
					handled = true
					uni.showModal({
						title: '个人数据已导出',
						content: `已生成备份文件 ${fileName}（约 ${Math.max(1, Math.round(jsonText.length / 1024))} KB）。是否同时复制 JSON 内容到剪贴板？`,
						confirmText: '复制内容',
						cancelText: '完成',
						success: (r) => {
							if (r.confirm) {
								uni.setClipboardData({ data: jsonText })
							}
						}
					})
				} catch (e) {}
			}
			if (!handled) {
				uni.setClipboardData({
					data: jsonText,
					success: () => uni.showToast({ title: '已复制 JSON 数据', icon: 'success' })
				})
			}
			// #endif
		} catch (e) {
			uni.showToast({ title: '导出失败，请稍后重试', icon: 'none' })
		} finally {
			exporting.value = false
		}
	}

	const openDeleteModal = () => {
		deleteConfirmText.value = ''
		showDeleteModal.value = true
	}

	const confirmDeleteAccount = async () => {
		if (deleting.value) return
		if (deleteConfirmText.value.trim() !== '确认注销') {
			uni.showToast({ title: '请先准确输入「确认注销」', icon: 'none' })
			return
		}
		deleting.value = true
		try {
			await deleteMyAccount()
			userStore.logout()
			try {
				uni.clearStorageSync()
				dietPlanStore.init()
			} catch (e) {}
			showDeleteModal.value = false
			uni.showToast({ title: '账号已永久注销', icon: 'success' })
			setTimeout(() => {
				uni.switchTab({ url: '/pages/index/index' })
			}, 900)
		} catch (e) {
		} finally {
			deleting.value = false
		}
	}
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
			.icon-green { background: #34C759; }
			.icon-teal { background: #00A8C8; }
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

.danger-zone {
	margin-top: $spacing-lg;
	padding-bottom: $spacing-2xl;
	text-align: center;

	.danger-link {
		font-size: $font-footnote;
		color: $color-label-quaternary;
		text-decoration: underline;
		padding: $spacing-sm;
	}
}

.privacy-scroll {
	max-height: 52vh;
	margin-top: $spacing-md;
	margin-bottom: $spacing-sm;
}

.privacy-section-title {
	display: block;
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
	margin-top: $spacing-md;
	margin-bottom: 6rpx;
}

.privacy-p {
	display: block;
	font-size: $font-footnote;
	color: $color-label-secondary;
	line-height: 1.6;
	margin-bottom: 6rpx;
}

.danger-title {
	color: $color-red;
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
	&.danger {
		background: $color-red;
		color: #ffffff;
	}
}

.section-label {
	display: block;
	font-size: $font-footnote;
	font-weight: 600;
	color: $color-label-tertiary;
	margin: 0 0 12rpx 8rpx;
}

.prefs-card {
	margin-bottom: $spacing-lg;
}

.pref-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 16rpx;
	padding: $spacing-md $spacing-xl;
	position: relative;

	&::after {
		content: '';
		position: absolute;
		bottom: 0;
		left: $spacing-xl;
		right: $spacing-xl;
		height: 0.5rpx;
		background: $color-separator;
	}
	&.last::after { display: none; }
	&.col {
		flex-direction: column;
		align-items: stretch;
		gap: 14rpx;
	}
}

.pref-head-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.unit-seg {
	display: inline-flex;
	background: $color-fill;
	border-radius: 14rpx;
	padding: 4rpx;
	gap: 4rpx;
	flex-shrink: 0;
}

.us-item {
	padding: 8rpx 22rpx;
	border-radius: 10rpx;
	font-size: 24rpx;
	font-weight: 600;
	color: $color-label-secondary;
	&.active {
		background: $color-bg-elevated;
		color: $color-label;
		box-shadow: 0 2rpx 6rpx rgba(0, 0, 0, 0.08);
	}
}

.rest-chips {
	display: flex;
	flex-wrap: wrap;
	gap: 10rpx;
}

.rest-chip {
	padding: 10rpx 22rpx;
	border-radius: 999rpx;
	background: $color-fill;
	color: $color-label-secondary;
	font-size: 24rpx;
	font-weight: 600;
	&.active {
		background: var(--accent-fill);
		color: #ffffff;
	}
}
</style>
