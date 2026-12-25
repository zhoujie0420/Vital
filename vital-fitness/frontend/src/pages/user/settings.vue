<template>
	<view class="page">
		<TopSafeHeader title="设置" show-back />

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
			<view class="pref-row">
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
			<view class="pref-row last">
				<view>
					<text class="menu-text">训练日提醒（微信订阅消息）</text>
					<text class="menu-sub">训练日 {{ reminderPrefs.time }} 轻提醒开练，不打扰休息日</text>
				</view>
				<switch
					:checked="reminderPrefs.enabled"
					color="#007AFF"
					@change="onToggleReminder"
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
			<view v-if="isLoggedIn" class="menu-row" @tap="openMcpModal">
				<view class="menu-left">
					<view class="menu-icon icon-indigo">
						<AppleIcon name="sparkles" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">开发者 MCP 接入</text>
						<text class="menu-sub">生成个人令牌，接入外部客户端构建训练与饮食计划</text>
					</view>
				</view>
				<view class="menu-row-right">
					<text class="menu-value">{{ mcpTokens.length > 0 ? mcpTokens.length + ' 个令牌' : '未配置' }}</text>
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
			<view v-if="isLoggedIn" class="menu-row" @tap="openImportModal">
				<view class="menu-left">
					<view class="menu-icon icon-orange">
						<AppleIcon name="plus" color="#ffffff" :size="32" />
					</view>
					<view>
						<text class="menu-text">导入训练历史（Strong / Hevy）</text>
						<text class="menu-sub">粘贴 CSV 导出文本，一键迁移历史训练记录</text>
					</view>
				</view>
				<view class="menu-row-right">
					<text class="menu-value">CSV</text>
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
		<view v-if="showImportModal" class="modal-mask" @tap="showImportModal = false">
			<view class="modal-box" @tap.stop>
				<text class="modal-title">导入 Strong / Hevy CSV</text>
				<text class="modal-sub">将 Strong 或 Hevy 导出的 CSV 文本粘贴到下方，系统会自动按场次分组并匹配/新建动作后导入。</text>
				<textarea
					v-model="importCsvText"
					class="import-textarea"
					maxlength="50000"
					placeholder="Date,Workout Name,Exercise Name,Set Order,Weight,Reps&#10;2026-12-20,Push Day,Bench Press,1,80,8"
				/>
				<text v-if="importPreview.sessions.length > 0" class="import-preview tabular-nums">
					已解析 {{ importPreview.sessions.length }} 场训练 · 共 {{ importPreview.totalSets }} 组
				</text>
				<view class="modal-actions">
					<view class="modal-btn cancel" @tap="showImportModal = false"><text>取消</text></view>
					<view class="modal-btn primary" :class="{ disabled: importingCsv || importPreview.sessions.length === 0 }" @tap="runCsvImport">
						<text>{{ importingCsv ? '导入中...' : '开始导入' }}</text>
					</view>
				</view>
			</view>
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

		<!-- 开发者 MCP 接入弹窗 -->
		<view v-if="showMcpModal" class="modal-mask" @tap="showMcpModal = false">
			<view class="modal-box mcp-modal" @tap.stop>
				<text class="modal-title">开发者 MCP 接入</text>
				<text class="modal-desc">通过标准 Streamable HTTP MCP 协议，将你的训练/饮食读写能力安全开放给外部客户端，直接协助搭建训练模板、每周分化与饮食规划。</text>

				<view class="mcp-endpoint-box" @tap="copyMcpUrl">
					<text class="mcp-endpoint-label">服务端点（点击复制）</text>
					<text class="mcp-endpoint-val">{{ mcpUrl }}</text>
				</view>

				<!-- 新生成的原始令牌（仅显示一次） -->
				<view v-if="newlyCreatedToken" class="mcp-new-token-box">
					<text class="mcp-new-warn">令牌仅展示这一次，请立即复制保存：</text>
					<text class="mcp-new-val" selectable>{{ newlyCreatedToken }}</text>
					<view class="mcp-copy-row">
						<view class="mcp-mini-btn" @tap="copyRawToken"><text>复制令牌</text></view>
						<view class="mcp-mini-btn primary" @tap="copyMcpJson"><text>复制 MCP 配置 JSON</text></view>
					</view>
				</view>

				<!-- 生成新令牌 -->
				<view class="mcp-create-row">
					<input v-model="newTokenName" class="field-input mcp-name-input" placeholder="令牌备注（如 Claude / Cursor）" />
					<view class="mcp-gen-btn" :class="{ disabled: creatingToken }" @tap="handleCreateToken">
						<text>{{ creatingToken ? '生成中' : '生成令牌' }}</text>
					</view>
				</view>

				<!-- 已有令牌列表 -->
				<scroll-view v-if="mcpTokens.length > 0" scroll-y class="mcp-token-list">
					<view v-for="t in mcpTokens" :key="t.id" class="mcp-token-row">
						<view class="mcp-token-info">
							<text class="mcp-token-name">{{ t.name }}</text>
							<text class="mcp-token-prefix tabular-nums">{{ t.token_prefix }}</text>
						</view>
						<text class="mcp-revoke" @tap="handleRevokeToken(t)">吊销</text>
					</view>
				</scroll-view>
				<text v-else class="mcp-empty-tip">暂无生效中的访问令牌，点击上方「生成令牌」即可开始。</text>

				<view class="modal-actions">
					<view class="modal-btn confirm" @tap="showMcpModal = false"><text>完成</text></view>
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
	import { logout, getProfile, bindAccount, exportMyData, deleteMyAccount, listMcpTokens, createMcpToken, revokeMcpToken } from '../../api/user'
	import { getExercises, createExercise, createWorkoutSession } from '../../api/workout'
	import { useUserStore } from '../../store'
	import { useDietPlanStore } from '../../store/dietPlan'
	import { CURRENT_VERSION } from '../../utils/changelog'
	import { DEFAULT_MCP_URL, buildMcpClientConfig } from '../../utils/mcpConfig'
	import { loadWorkoutPrefs, saveWorkoutPrefs, REST_PRESET_OPTIONS } from '../../utils/workoutPrefs'
	import { getReminderPrefs, saveReminderPrefs, requestWorkoutReminderSubscribe } from '../../utils/reminder'
	import { parseStrongOrHevyCSV } from '../../utils/dataImport'
	import AppleIcon from '../../components/AppleIcon.vue'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'

	const currentVersion = CURRENT_VERSION
	const restPresetOptions = REST_PRESET_OPTIONS
	const prefs = reactive(loadWorkoutPrefs())
	const reminderPrefs = reactive(getReminderPrefs())
	const updatePref = (patch) => {
		const next = saveWorkoutPrefs(patch)
		Object.assign(prefs, next)
		uni.showToast({ title: '训练偏好已保存', icon: 'none' })
	}
	const onToggleReminder = async (e) => {
		const enabled = !!e?.detail?.value
		if (enabled) {
			const res = await requestWorkoutReminderSubscribe()
			const next = saveReminderPrefs({ enabled: true })
			Object.assign(reminderPrefs, next)
			if (res.ok) {
				uni.showToast({ title: '已开启训练日订阅提醒', icon: 'success' })
			} else if (res.reason === 'template_unconfigured' || res.reason === 'unsupported_platform') {
				uni.showToast({ title: '已记录提醒偏好（小程序端配置模板后生效）', icon: 'none' })
			} else {
				uni.showToast({ title: '已保存偏好，可在小程序内重新授权', icon: 'none' })
			}
		} else {
			const next = saveReminderPrefs({ enabled: false })
			Object.assign(reminderPrefs, next)
			uni.showToast({ title: '已关闭训练日提醒', icon: 'none' })
		}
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
	const showImportModal = ref(false)
	const importCsvText = ref('')
	const importingCsv = ref(false)
	const importPreview = computed(() => parseStrongOrHevyCSV(importCsvText.value))
	const showPrivacyModal = ref(false)
	const showDeleteModal = ref(false)
	const deleteConfirmText = ref('')
	const deleting = ref(false)

	// MCP 个人访问令牌管理
	const showMcpModal = ref(false)
	const mcpUrl = ref(DEFAULT_MCP_URL)
	const mcpTokens = ref([])
	const newTokenName = ref('')
	const creatingToken = ref(false)
	const newlyCreatedToken = ref('')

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
		loadMcpTokens()
	})

	const loadMcpTokens = async () => {
		if (!userStore.isLoggedIn) { mcpTokens.value = []; return }
		try {
			const res = await listMcpTokens()
			if (res?.data) {
				mcpTokens.value = res.data.tokens || []
				if (res.data.mcp_url) mcpUrl.value = res.data.mcp_url
			}
		} catch (e) {}
	}

	const openMcpModal = () => {
		newlyCreatedToken.value = ''
		newTokenName.value = ''
		showMcpModal.value = true
		loadMcpTokens()
	}

	const handleCreateToken = async () => {
		if (creatingToken.value) return
		creatingToken.value = true
		try {
			const res = await createMcpToken({ name: newTokenName.value.trim() || 'MCP 客户端' })
			if (res?.data?.token) {
				newlyCreatedToken.value = res.data.token
				if (res.data.mcp_url) mcpUrl.value = res.data.mcp_url
				newTokenName.value = ''
				await loadMcpTokens()
				uni.showToast({ title: '令牌已生成，请及时复制', icon: 'success' })
			}
		} catch (e) {
		} finally {
			creatingToken.value = false
		}
	}

	const handleRevokeToken = (token) => {
		uni.showModal({
			title: '吊销访问令牌',
			content: `吊销后，使用「${token.name}」的外部 MCP 客户端将立即失效，确定继续？`,
			success: async (res) => {
				if (res.confirm) {
					try {
						await revokeMcpToken(token.id)
						await loadMcpTokens()
						uni.showToast({ title: '已吊销', icon: 'success' })
					} catch (e) {}
				}
			}
		})
	}

	const copyMcpUrl = () => {
		uni.setClipboardData({
			data: mcpUrl.value,
			success: () => uni.showToast({ title: '端点地址已复制', icon: 'success' })
		})
	}

	const copyRawToken = () => {
		if (!newlyCreatedToken.value) return
		uni.setClipboardData({
			data: newlyCreatedToken.value,
			success: () => uni.showToast({ title: '令牌已复制', icon: 'success' })
		})
	}

	const copyMcpJson = () => {
		const json = buildMcpClientConfig(newlyCreatedToken.value, mcpUrl.value)
		uni.setClipboardData({
			data: json,
			success: () => uni.showToast({ title: 'MCP 配置 JSON 已复制', icon: 'success' })
		})
	}

	const openBindModal = () => {
		bindForm.username = boundUsername.value || ''
		bindForm.password = ''
		showBindModal.value = true
	}

	const openImportModal = () => {
		importCsvText.value = ''
		showImportModal.value = true
	}

	const runCsvImport = async () => {
		const parsed = importPreview.value
		if (importingCsv.value || parsed.sessions.length === 0) return
		importingCsv.value = true
		try {
			const exRes = await getExercises()
			const exMap = new Map()
			for (const e of (exRes?.data || [])) {
				exMap.set(String(e.name || '').trim().toLowerCase(), e.id)
			}
			let importedCount = 0
			for (const sess of parsed.sessions.slice(0, 30)) {
				const items = []
				for (const ex of sess.exercises) {
					const key = ex.name.trim().toLowerCase()
					let exId = exMap.get(key)
					if (!exId) {
						const created = await createExercise({ name: ex.name.trim(), category: '胸部', description: 'CSV 导入动作' })
						exId = created?.data?.id
						if (exId) exMap.set(key, exId)
					}
					if (exId && ex.sets.length > 0) {
						items.push({ exercise_id: exId, set_details: ex.sets })
					}
				}
				if (items.length > 0) {
					await createWorkoutSession({
						session_title: sess.title,
						workout_date: `${sess.date}T12:00:00.000Z`,
						duration_seconds: 3000,
						notes: 'Strong/Hevy CSV 导入',
						items
					})
					importedCount++
				}
			}
			showImportModal.value = false
			uni.showToast({ title: `成功导入 ${importedCount} 场训练`, icon: 'success' })
		} catch (e) {
			uni.showToast({ title: '导入失败，请检查 CSV 格式', icon: 'none' })
		} finally {
			importingCsv.value = false
		}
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
			.icon-indigo { background: #5856D6; }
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

// --- MCP Modal ---
.mcp-modal {
	max-width: 660rpx;
}
.mcp-endpoint-box {
	background: $color-fill;
	border-radius: $radius-md;
	padding: 16rpx 20rpx;
	margin-bottom: $spacing-md;
	@include press-effect;
	.mcp-endpoint-label {
		display: block;
		font-size: 20rpx;
		color: $color-label-tertiary;
		margin-bottom: 4rpx;
	}
	.mcp-endpoint-val {
		display: block;
		font-size: 23rpx;
		font-weight: 600;
		color: $color-primary;
		word-break: break-all;
	}
}
.mcp-new-token-box {
	background: var(--green-tint);
	border: 1rpx solid rgba(52, 199, 89, 0.35);
	border-radius: $radius-md;
	padding: 18rpx 20rpx;
	margin-bottom: $spacing-md;
	.mcp-new-warn {
		display: block;
		font-size: 21rpx;
		font-weight: 600;
		color: $color-green;
		margin-bottom: 8rpx;
	}
	.mcp-new-val {
		display: block;
		font-size: 22rpx;
		color: $color-label;
		word-break: break-all;
		background: $color-bg-elevated;
		padding: 12rpx 14rpx;
		border-radius: 12rpx;
		margin-bottom: 14rpx;
	}
	.mcp-copy-row {
		display: flex;
		gap: 12rpx;
	}
	.mcp-mini-btn {
		flex: 1;
		text-align: center;
		padding: 12rpx 10rpx;
		border-radius: 12rpx;
		background: $color-bg-elevated;
		@include press-effect;
		text {
			font-size: 22rpx;
			font-weight: 600;
			color: $color-label;
		}
		&.primary {
			background: var(--accent-fill);
			text { color: #ffffff; }
		}
	}
}
.mcp-create-row {
	display: flex;
	align-items: center;
	gap: 12rpx;
	margin-bottom: $spacing-md;
	.mcp-name-input {
		flex: 1;
		height: 76rpx;
		padding: 0 20rpx;
		background: $color-fill;
		border-radius: $radius-md;
		font-size: 26rpx;
		color: $color-label;
	}
	.mcp-gen-btn {
		flex-shrink: 0;
		height: 76rpx;
		padding: 0 24rpx;
		border-radius: $radius-md;
		background: var(--accent-fill);
		display: flex;
		align-items: center;
		justify-content: center;
		@include press-effect;
		&.disabled { opacity: 0.6; }
		text {
			font-size: 24rpx;
			font-weight: 600;
			color: #ffffff;
		}
	}
}
.mcp-token-list {
	max-height: 280rpx;
	margin-bottom: $spacing-sm;
}
.mcp-token-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: 16rpx 18rpx;
	background: $color-fill;
	border-radius: 14rpx;
	margin-bottom: 10rpx;
	.mcp-token-info {
		min-width: 0;
		flex: 1;
		padding-right: 16rpx;
	}
	.mcp-token-name {
		display: block;
		font-size: 26rpx;
		font-weight: 600;
		color: $color-label;
	}
	.mcp-token-prefix {
		display: block;
		font-size: 21rpx;
		color: $color-label-tertiary;
		margin-top: 2rpx;
	}
	.mcp-revoke {
		flex-shrink: 0;
		font-size: 24rpx;
		font-weight: 600;
		color: $color-red;
		padding: 8rpx 12rpx;
	}
}
.mcp-empty-tip {
	display: block;
	font-size: 22rpx;
	color: $color-label-tertiary;
	text-align: center;
	padding: 16rpx 0;
}
.import-textarea {
	width: 100%;
	height: 220rpx;
	padding: 18rpx;
	margin: 16rpx 0 12rpx;
	border-radius: 18rpx;
	background: var(--fill-2);
	color: var(--label);
	font-size: 22rpx;
	box-sizing: border-box;
}
.import-preview {
	display: block;
	font-size: 23rpx;
	font-weight: 600;
	color: var(--accent-text);
	margin-bottom: 14rpx;
}
</style>
