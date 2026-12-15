<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<!-- 顶部实时训练导航栏 -->
		<view class="nav-bar">
			<text class="nav-back" @tap="confirmBack">‹ 返回</text>
			<view class="timer-pill" @tap="togglePause">
				<AppleIcon :name="isPaused ? 'play' : 'pause'" color="#0062CE" :size="24" />
				<text class="timer-clock tabular-nums">{{ elapsedClock }}</text>
			</view>
			<view class="nav-right-group">
				<text class="unit-pill" @tap="toggleUnit">{{ unit }}</text>
				<view class="finish-pill" :class="{ disabled: saving }" @tap="finishSession">
					<text>{{ saving ? '保存中' : '完成' }}</text>
				</view>
			</view>
		</view>

		<!-- 训练会话标题 + 日期 + 实时三项指标 -->
		<view class="session-hero">
			<view class="hero-top">
				<input
					v-model="sessionTitle"
					class="session-title-input"
					placeholder="本次训练名称（如 推日 / 胸肩三头）"
					@input="persistDraft"
				/>
				<picker mode="date" :value="workoutDate" :end="todayStr" @change="onDateChange">
					<view class="date-chip">
						<AppleIcon name="calendar" color="#0062CE" :size="24" />
						<text class="date-chip-text tabular-nums">{{ workoutDate === todayStr ? '今天' : workoutDate.slice(5) }}</text>
					</view>
				</picker>
			</view>

			<view class="hero-stats">
				<view class="hero-stat">
					<text class="hs-val tabular-nums">{{ elapsedClock }}</text>
					<text class="hs-label">已练时长</text>
				</view>
				<view class="hero-divider"></view>
				<view class="hero-stat">
					<text class="hs-val tabular-nums">{{ displayTotalVolume }}</text>
					<text class="hs-label">有效容量 ({{ unit }})</text>
				</view>
				<view class="hero-divider"></view>
				<view class="hero-stat">
					<text class="hs-val tabular-nums">{{ sessionStats.doneSets }}/{{ sessionStats.validSets }}</text>
					<text class="hs-label">完成组数</text>
				</view>
			</view>
		</view>

		<!-- 快捷分化模板（空白状态下显示） -->
		<view v-if="sessionItems.length === 0" class="card routine-card">
			<view class="card-head-row">
				<text class="card-label-inline">快速开始 · 分化模板</text>
				<text class="card-sub-hint">点选直接带入动作</text>
			</view>
			<view class="routine-grid">
				<view
					v-for="r in routines"
					:key="r.id"
					class="routine-item"
					@tap="applyRoutine(r)"
				>
					<text class="routine-title">{{ r.title }}</text>
					<text class="routine-sub">{{ r.subtitle }}</text>
				</view>
			</view>
		</view>

		<!-- 训记风多动作实时训练卡片 -->
		<view
			v-for="(item, eIdx) in sessionItems"
			:key="item.uid"
			class="card exercise-card"
		>
			<!-- 动作卡片头：名称、有效容量、独立休息时长、调序/替换/删除 -->
			<view class="ex-header">
				<view class="ex-title-wrap">
					<view class="ex-name-row">
						<text class="ex-name">{{ item.exercise.name }}</text>
						<text class="ex-cat">{{ item.exercise.category || '力量' }}</text>
					</view>
					<view class="ex-sub-row">
						<text class="ex-vol tabular-nums">有效容量 {{ getItemDisplayVolume(item) }} {{ unit }}</text>
						<text v-if="item.history && item.history.total_sessions > 0" class="ex-pr-inline tabular-nums">
							· PR {{ formatPrBadge(item.history) }}
						</text>
					</view>
				</view>

				<view class="ex-tools">
					<view class="rest-badge" @tap="cycleExerciseRest(eIdx)">
						<AppleIcon name="timer" color="#0062CE" :size="22" />
						<text class="tabular-nums">{{ item.restTime }}s</text>
					</view>
				</view>
			</view>

			<!-- 快捷动作管理条：上移 / 下移 / 替换 / 删除 -->
			<view class="ex-toolbar">
				<view class="tool-btn" :class="{ disabled: eIdx === 0 }" @tap="moveExercise(eIdx, -1)">
					<AppleIcon name="arrow-up" color="#8E8E93" :size="22" />
					<text>上移</text>
				</view>
				<view class="tool-btn" :class="{ disabled: eIdx === sessionItems.length - 1 }" @tap="moveExercise(eIdx, 1)">
					<AppleIcon name="arrow-down" color="#8E8E93" :size="22" />
					<text>下移</text>
				</view>
				<view class="tool-btn" @tap="openReplacePicker(eIdx)">
					<AppleIcon name="swap" color="#0062CE" :size="22" />
					<text class="accent">替换</text>
				</view>
				<view class="tool-btn" @tap="removeExerciseItem(eIdx)">
					<AppleIcon name="trash" color="#FF3B30" :size="22" />
					<text class="danger">移除</text>
				</view>
			</view>

			<!-- 训记 5 列表格头：组 | 上次 | 重量 | 次数/时长 | ✓ -->
			<view class="set-table-head">
				<text class="col-set">组</text>
				<text class="col-prev">上次</text>
				<text class="col-weight">{{ isTimed(item.exercise) ? '负重(' + unit + ')' : '重量(' + unit + ')' }}</text>
				<text class="col-reps">{{ isTimed(item.exercise) ? '时长(秒)' : '次数' }}</text>
				<text class="col-done">完成</text>
			</view>

			<!-- 逐组列表 -->
			<view
				v-for="(s, sIdx) in item.sets"
				:key="sIdx"
				class="set-row-wrap"
			>
				<view
					class="set-row"
					:class="{ done: s.done, active: isRowActive(eIdx, sIdx), warmup: s.set_type === 'warmup' }"
				>
					<!-- 组类型徽章（点击切换 1/W/D/F） -->
					<view class="col-set">
						<view
							class="set-badge"
							:class="getBadge(item.sets, sIdx).cls"
							@tap="toggleSetType(eIdx, sIdx)"
						>
							<text class="tabular-nums">{{ getBadge(item.sets, sIdx).text }}</text>
						</view>
					</view>

					<!-- 上次对照列（点一下直接抄作业） -->
					<view class="col-prev" @tap="copyPreviousSet(eIdx, sIdx)">
						<text class="prev-text tabular-nums" :class="{ clickable: !!getPrevSet(item, sIdx) }">
							{{ getPrevSetText(item, sIdx) }}
						</text>
					</view>

					<!-- 重量输入 -->
					<view class="col-weight">
						<input
							type="digit"
							v-model="s.weight"
							class="set-input tabular-nums"
							placeholder="0"
							@focus="activateRow(eIdx, sIdx)"
							@input="persistDraft"
						/>
					</view>

					<!-- 次数/时长输入 + 实时 PR 标记 -->
					<view class="col-reps">
						<view class="reps-wrap">
							<input
								type="number"
								v-model="s.reps"
								class="set-input tabular-nums"
								:placeholder="isTimed(item.exercise) ? '60' : '10'"
								@focus="activateRow(eIdx, sIdx)"
								@input="persistDraft"
							/>
							<text v-if="isRowPR(item, s)" class="live-pr-tag">PR</text>
						</view>
					</view>

					<!-- 完成打勾（自动触发本动作专属休息倒计时） -->
					<view class="col-done">
						<view class="done-btn" :class="{ checked: s.done }" @tap="toggleSetDone(eIdx, sIdx)">
							<AppleIcon name="check" :color="s.done ? '#ffffff' : '#8E8E93'" :size="28" />
						</view>
					</view>
				</view>

				<!-- 健身房单手防出汗快捷微调条（聚焦当前组时展开） -->
				<view v-if="isRowActive(eIdx, sIdx)" class="stepper-bar">
					<view class="stepper-group">
						<text class="stepper-tag">重量</text>
						<text class="step-btn" @tap="adjustWeight(eIdx, sIdx, -5)">-5</text>
						<text class="step-btn" @tap="adjustWeight(eIdx, sIdx, -2.5)">-2.5</text>
						<text class="step-btn accent" @tap="adjustWeight(eIdx, sIdx, 2.5)">+2.5</text>
						<text class="step-btn accent" @tap="adjustWeight(eIdx, sIdx, 5)">+5</text>
					</view>
					<view class="stepper-group">
						<text class="stepper-tag">{{ isTimed(item.exercise) ? '秒数' : '次数' }}</text>
						<text class="step-btn" @tap="adjustReps(eIdx, sIdx, isTimed(item.exercise) ? -10 : -1)">{{ isTimed(item.exercise) ? '-10' : '-1' }}</text>
						<text class="step-btn accent" @tap="adjustReps(eIdx, sIdx, isTimed(item.exercise) ? 10 : 1)">{{ isTimed(item.exercise) ? '+10' : '+1' }}</text>
						<text class="step-btn" @tap="duplicateSet(eIdx, sIdx)">复制</text>
						<text v-if="item.sets.length > 1" class="step-btn danger" @tap="removeSet(eIdx, sIdx)">删组</text>
						<text class="step-btn muted" @tap="clearActiveRow">收起</text>
					</view>
				</view>
			</view>

			<!-- 卡片底栏：+ 添加正式组 / + 热身组 -->
			<view class="card-set-footer">
				<view class="add-set-btn" @tap="addSet(eIdx, 'normal')">
					<text>+ 添加一组</text>
				</view>
				<view class="add-warmup-btn" @tap="addSet(eIdx, 'warmup')">
					<text>+ 热身组</text>
				</view>
			</view>
		</view>

		<!-- 添加动作 & 存为模板 双按钮 -->
		<view class="session-footer-actions">
			<view class="add-exercise-btn" @tap="openAddPicker">
				<AppleIcon name="plus" color="#0062CE" :size="30" />
				<text class="add-exercise-text">添加训练动作</text>
			</view>
			<view v-if="sessionItems.length > 0" class="save-tpl-btn" @tap="openSaveTemplateModal">
				<AppleIcon name="bookmark" color="#0062CE" :size="28" />
				<text class="save-tpl-text">存为模板</text>
			</view>
		</view>

		<!-- 组类型图例提示 + 备注 -->
		<view class="legend-strip">
			<text class="legend-chip type-normal">1 正式</text>
			<text class="legend-chip type-warmup">W 热身(不计容量)</text>
			<text class="legend-chip type-dropset">D 递减</text>
			<text class="legend-chip type-failure">F 力竭</text>
		</view>

		<view class="card notes-card">
			<text class="card-label-inline">训练备注</text>
			<input
				v-model="notes"
				class="notes-input"
				placeholder="记录今日状态、泵感、动作要点（可选）"
				@input="persistDraft"
			/>
		</view>

		<!-- 悬浮 Liquid Glass 组间休息倒计时 -->
		<view v-if="restLeft > 0" class="rest-floating">
			<view class="rest-left">
				<AppleIcon name="timer" color="#0062CE" :size="32" />
				<view>
					<text class="rest-title">组间休息 · {{ restExerciseName }}</text>
					<text class="rest-time tabular-nums">{{ formatClockText(restLeft) }}</text>
				</view>
			</view>
			<view class="rest-controls">
				<text class="rest-ctrl-btn" @tap="adjustRest(-15)">-15s</text>
				<text class="rest-ctrl-btn" @tap="adjustRest(15)">+15s</text>
				<text class="rest-ctrl-btn skip" @tap="stopRestTimer">跳过</text>
			</view>
		</view>

		<!-- 动作选择弹窗（支持新增 & 替换动作） -->
		<view v-if="showExercisePicker" class="modal-mask" @tap="showExercisePicker = false">
			<view class="picker-sheet" @tap.stop>
				<view class="sheet-handle"></view>
				<view class="sheet-head">
					<text class="sheet-title">{{ replaceTargetIdx >= 0 ? '替换训练动作' : '选择训练动作' }}</text>
					<text class="sheet-close" @tap="showExercisePicker = false">关闭</text>
				</view>

				<view class="picker-search">
					<AppleIcon name="search" color="#8E8E93" :size="28" />
					<input v-model="exSearch" class="picker-search-input" placeholder="搜索动作名称（如 卧推 / 深蹲）" />
				</view>

				<scroll-view scroll-x class="cat-scroll" :show-scrollbar="false">
					<view class="cat-row">
						<text
							v-for="cat in categories"
							:key="cat"
							class="cat-pill"
							:class="{ active: pickerCat === cat }"
							@tap="pickerCat = cat"
						>{{ cat }}</text>
					</view>
				</scroll-view>

				<scroll-view scroll-y class="picker-list">
					<view
						v-for="ex in filteredExercises"
						:key="ex.id"
						class="picker-item"
						@tap="selectExerciseFromPicker(ex)"
					>
						<view>
							<text class="pi-name">{{ ex.name }}</text>
							<text class="pi-cat">{{ ex.category }}</text>
						</view>
						<text class="pi-add">{{ replaceTargetIdx >= 0 ? '选择' : '+ 添加' }}</text>
					</view>

					<view class="custom-ex-box">
						<text class="custom-ex-title">没找到想练的动作？快速新建</text>
						<view class="custom-ex-row">
							<input v-model="customExName" class="custom-ex-input" placeholder="输入动作名（如 哈克深蹲）" />
							<view class="custom-ex-btn" @tap="createAndSelectExercise"><text>新建并添加</text></view>
						</view>
					</view>
				</scroll-view>
			</view>
		</view>

		<!-- 存为自定义模板弹窗 -->
		<view v-if="showSaveTplModal" class="modal-mask" @tap="showSaveTplModal = false">
			<view class="tpl-modal" @tap.stop>
				<text class="tpl-modal-title">存为我的训练模板</text>
				<text class="tpl-modal-desc">保存当前 {{ templateDraftExercises.length }} 个动作、组数和休息时长，下次一键开练。</text>
				<input
					v-model="tplNameInput"
					class="tpl-name-input"
					placeholder="模板名称（如 胸肩推日 A）"
				/>
				<view class="tpl-modal-actions">
					<view class="tpl-modal-btn cancel" @tap="showSaveTplModal = false"><text>取消</text></view>
					<view class="tpl-modal-btn confirm" @tap="submitSaveTemplate">
						<text>{{ savingTpl ? '保存中...' : '确认保存' }}</text>
					</view>
				</view>
			</view>
		</view>

		<!-- 训练完成战报弹窗 -->
		<view v-if="showSummaryModal && sessionSummary" class="modal-mask">
			<view class="summary-dialog" @tap.stop>
				<view class="summary-badge-wrap">
					<AppleIcon name="trophy" color="#FF9500" :size="56" />
				</view>
				<text class="summary-title">训练完成！</text>
				<text class="summary-sub">{{ sessionSummary.session_title }} · {{ String(sessionSummary.workout_date).slice(0, 10) }}</text>

				<view class="summary-kpi-grid">
					<view class="kpi-box">
						<text class="kpi-val tabular-nums">{{ formatDuration(sessionSummary.duration_seconds) }}</text>
						<text class="kpi-label">训练时长</text>
					</view>
					<view class="kpi-box">
						<text class="kpi-val tabular-nums">{{ Math.round(sessionSummary.total_volume) }} kg</text>
						<text class="kpi-label">有效容量</text>
					</view>
					<view class="kpi-box">
						<text class="kpi-val tabular-nums">{{ sessionSummary.exercise_count }} 动作</text>
						<text class="kpi-label">{{ sessionSummary.total_sets }} 组</text>
					</view>
				</view>

				<view v-if="sessionSummary.new_prs && sessionSummary.new_prs.length > 0" class="pr-celebrate">
					<text class="pr-celebrate-title">🏆 打破 {{ sessionSummary.new_prs.length }} 项个人纪录 (PR)</text>
					<view v-for="(pr, idx) in sessionSummary.new_prs" :key="idx" class="pr-line">
						<text class="pr-name">{{ pr.exercise_name }}</text>
						<text class="pr-detail tabular-nums">
							{{ pr.weight > 0 ? pr.weight + 'kg × ' + pr.reps + ' (1RM ' + pr.estimated_1rm + 'kg)' : '自重 × ' + pr.reps + '次' }}
						</text>
					</view>
				</view>

				<view class="summary-btn-grid">
					<view class="sum-btn poster" @tap="showPosterModal = true">
						<AppleIcon name="image" color="#ffffff" :size="26" />
						<text>生成战报海报</text>
					</view>
					<view class="sum-btn secondary" @tap="copyReport">
						<AppleIcon name="copy" color="#0062CE" :size="26" />
						<text>复制战报</text>
					</view>
					<view class="sum-btn secondary" @tap="saveCompletedAsTemplate">
						<AppleIcon name="bookmark" color="#0062CE" :size="26" />
						<text>存为模板</text>
					</view>
					<view class="sum-btn done" @tap="closeSummaryAndBack">
						<text>完成返回</text>
					</view>
				</view>
			</view>
		</view>

		<!-- 战报海报预览与保存弹窗 -->
		<WorkoutPosterModal
			:visible="showPosterModal"
			:summary="sessionSummary"
			@close="showPosterModal = false"
		/>
	</view>
</template>

<script>
	import {
		getExercises,
		createExercise,
		getExerciseHistory,
		createWorkoutSession,
		getWorkoutTemplates,
		createWorkoutTemplate
	} from '../../api/workout'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import {
		WORKOUT_ROUTINES,
		nextSetType,
		getSetBadge,
		kgToDisplay,
		displayToKg,
		formatClock,
		formatDurationLabel,
		computeExerciseVolume,
		computeSessionStats,
		formatPreviousSetText,
		buildWorkoutReportText,
		saveActiveDraft,
		loadActiveDraft,
		clearActiveDraft,
		getDraftElapsedSeconds,
		isTimedExercise,
		isSetBeatingPR
	} from '../../utils/workoutSession'
	import AppleIcon from '../../components/AppleIcon.vue'
	import WorkoutPosterModal from '../../components/WorkoutPosterModal.vue'

	function getTodayStr() {
		const d = new Date()
		return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
	}

	const REST_OPTIONS = [45, 60, 90, 120, 180]

	export default {
		components: { AppleIcon, WorkoutPosterModal },
		data() {
			const today = getTodayStr()
			return {
				todayStr: today,
				workoutDate: today,
				sessionTitle: '自由训练',
				notes: '',
				unit: 'kg',
				routines: WORKOUT_ROUTINES.filter(r => r.id !== 'free'),
				allExercises: [],
				sessionItems: [],
				// 实时计时器（支持切出后后台自动累加）
				accumulatedSeconds: 0,
				resumedAt: Date.now(),
				elapsedSeconds: 0,
				isPaused: false,
				clockTimer: null,
				// 组间休息倒计时
				restLeft: 0,
				restExerciseName: '',
				restTimer: null,
				// 当前聚焦组（展开单手快捷微调条）
				activeRow: null,
				// 动作选择器
				showExercisePicker: false,
				replaceTargetIdx: -1,
				categories: ['全部', '胸部', '背部', '腿部', '肩部', '手臂', '核心', '有氧'],
				pickerCat: '全部',
				exSearch: '',
				customExName: '',
				// 保存模板弹窗
				showSaveTplModal: false,
				tplNameInput: '',
				savingTpl: false,
				templateDraftExercises: [],
				// 提交 & 战报弹窗
				saving: false,
				showSummaryModal: false,
				sessionSummary: null,
				showPosterModal: false,
				// 启动参数
				sourceTemplateId: 0,
				pendingOpts: {}
			}
		},
		computed: {
			topPadding() {
				const app = getApp()
				return (app.globalData?.customBarHeight || 88) + 8
			},
			elapsedClock() {
				return formatClock(this.elapsedSeconds)
			},
			sessionStats() {
				return computeSessionStats(this.sessionItems, this.unit)
			},
			displayTotalVolume() {
				const kg = this.sessionStats.totalVolume || 0
				if (this.unit === 'lbs') return Math.round(kg * 2.20462)
				return Math.round(kg)
			},
			filteredExercises() {
				const kw = (this.exSearch || '').trim().toLowerCase()
				return this.allExercises.filter(ex => {
					const catOk = this.pickerCat === '全部' || ex.category === this.pickerCat
					const kwOk = !kw || (ex.name || '').toLowerCase().includes(kw) || (ex.category || '').toLowerCase().includes(kw)
					return catOk && kwOk
				})
			}
		},
		async onLoad(opts) {
			this.pendingOpts = opts || {}
			if (opts?.date) {
				this.workoutDate = opts.date
			}
			await this.loadExercises()
			await this.initFromOptions(opts || {})
			this.startClock()
		},
		onUnload() {
			this.stopClock()
			this.stopRestTimer()
			if (!this.showSummaryModal && this.sessionItems.length > 0) {
				this.persistDraft()
			}
		},
		methods: {
			formatClockText(sec) { return formatClock(sec) },
			formatDuration(sec) { return formatDurationLabel(sec) },
			getBadge(sets, idx) { return getSetBadge(sets, idx) },
			getItemDisplayVolume(item) {
				const kg = computeExerciseVolume(item.sets, this.unit)
				return this.unit === 'lbs' ? Math.round(kg * 2.20462) : Math.round(kg)
			},
			formatPrBadge(hist) {
				if (!hist) return ''
				if (hist.max_weight > 0) {
					return `${kgToDisplay(hist.max_weight, this.unit)}${this.unit}`
				}
				return `自重×${hist.max_reps}`
			},
			getPrevSet(item, sIdx) {
				const arr = item?.history?.last_sets || []
				return arr[sIdx] || null
			},
			getPrevSetText(item, sIdx) {
				return formatPreviousSetText(this.getPrevSet(item, sIdx), this.unit)
			},
			async loadExercises() {
				try {
					const res = await getExercises('')
					this.allExercises = res?.data || []
				} catch (e) {}
			},
			async initFromOptions(opts) {
				// 1. 恢复进行中的草稿
				if (opts.resume === '1') {
					const draft = loadActiveDraft()
					if (draft) {
						this.sessionTitle = draft.sessionTitle || '自由训练'
						this.workoutDate = draft.workoutDate || this.todayStr
						this.unit = draft.unit || 'kg'
						this.notes = draft.notes || ''
						this.sourceTemplateId = draft.sourceTemplateId || 0
						this.sessionItems = draft.sessionItems || []
						this.isPaused = !!draft.isPaused
						this.accumulatedSeconds = getDraftElapsedSeconds(draft)
						this.resumedAt = Date.now()
						this.elapsedSeconds = this.accumulatedSeconds
						return
					}
				}

				// 1.5 从历史训练「再练一次」快速复用
				if (opts.repeat === '1') {
					try {
						const raw = uni.getStorageSync('vital_repeat_workout_v1')
						uni.removeStorageSync('vital_repeat_workout_v1')
						const data = typeof raw === 'string' ? JSON.parse(raw) : raw
						if (data && Array.isArray(data.items) && data.items.length > 0) {
							this.sessionTitle = data.sessionTitle || '自由训练'
							for (const it of data.items) {
								const ex = this.allExercises.find(e => e.id === it.exercise?.id) || it.exercise
								if (!ex || !ex.id) continue
								let history = null
								if (checkLoggedIn()) {
									try {
										const res = await getExerciseHistory(ex.id)
										history = res?.data || null
									} catch (e) {}
								}
								const sets = (it.sets || []).map(s => ({
									weight: s.weight > 0 ? String(kgToDisplay(s.weight, this.unit)) : '',
									reps: String(s.reps || 10),
									set_type: s.set_type || 'normal',
									done: false
								}))
								this.sessionItems.push({
									uid: `${ex.id}_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
									exercise: ex,
									restTime: it.restTime || 90,
									history,
									sets: sets.length > 0 ? sets : [{ weight: '', reps: '10', set_type: 'normal', done: false }]
								})
							}
							this.persistDraft()
							return
						}
					} catch (e) {}
				}

				// 2. 从云端自定义模板启动
				if (opts.templateId) {
					try {
						const res = await getWorkoutTemplates()
						const tpl = (res?.data || []).find(t => String(t.id) === String(opts.templateId))
						if (tpl) {
							this.sourceTemplateId = tpl.id
							this.sessionTitle = tpl.name
							for (const te of tpl.exercises || []) {
								const matched = this.allExercises.find(e => e.id === te.exercise_id) || {
									id: te.exercise_id,
									name: te.exercise_name || '训练动作',
									category: te.category || '力量'
								}
								await this.appendExerciseItem(matched, te.default_sets || 3, te.rest_time || 90)
							}
							this.persistDraft()
							return
						}
					} catch (e) {}
				}

				// 3. 从内置推/拉/腿模板启动
				if (opts.routine) {
					const r = WORKOUT_ROUTINES.find(item => item.id === opts.routine)
					if (r) {
						await this.applyRoutine(r)
					}
				}
			},
			// --- 实时计时与防丢草稿 ---
			startClock() {
				this.stopClock()
				this.clockTimer = setInterval(() => {
					if (!this.isPaused) {
						const delta = Math.max(0, Math.floor((Date.now() - this.resumedAt) / 1000))
						this.elapsedSeconds = this.accumulatedSeconds + delta
					}
				}, 1000)
			},
			stopClock() {
				if (this.clockTimer) {
					clearInterval(this.clockTimer)
					this.clockTimer = null
				}
			},
			togglePause() {
				if (this.isPaused) {
					this.resumedAt = Date.now()
					this.isPaused = false
				} else {
					const delta = Math.max(0, Math.floor((Date.now() - this.resumedAt) / 1000))
					this.accumulatedSeconds += delta
					this.elapsedSeconds = this.accumulatedSeconds
					this.isPaused = true
				}
				this.persistDraft()
			},
			persistDraft() {
				if (this.sessionItems.length === 0) {
					clearActiveDraft()
					return
				}
				saveActiveDraft({
					sessionTitle: this.sessionTitle,
					workoutDate: this.workoutDate,
					unit: this.unit,
					sourceTemplateId: this.sourceTemplateId,
					notes: this.notes,
					sessionItems: this.sessionItems,
					isPaused: this.isPaused,
					accumulatedSeconds: this.accumulatedSeconds,
					resumedAt: this.resumedAt
				})
			},
			confirmBack() {
				if (this.sessionItems.length > 0 && !this.showSummaryModal) {
					this.persistDraft()
					uni.showToast({ title: '已暂存，可随时回来继续', icon: 'none' })
				}
				uni.navigateBack()
			},
			onDateChange(e) {
				this.workoutDate = e.detail.value
				this.persistDraft()
			},
			// --- kg / lbs 单位切换 ---
			toggleUnit() {
				const oldUnit = this.unit
				const newUnit = oldUnit === 'kg' ? 'lbs' : 'kg'
				this.sessionItems.forEach(item => {
					item.sets.forEach(s => {
						if (s.weight !== '' && s.weight !== null && s.weight !== undefined) {
							const kg = displayToKg(s.weight, oldUnit)
							s.weight = kgToDisplay(kg, newUnit)
						}
					})
				})
				this.unit = newUnit
				this.persistDraft()
				uni.showToast({ title: `已切换为 ${newUnit}`, icon: 'none' })
			},
			// --- 模板与动作增删改排 ---
			async applyRoutine(routine) {
				this.sessionTitle = routine.title
				for (const name of routine.exerciseNames || []) {
					const found = this.allExercises.find(e => e.name === name)
					if (found) {
						await this.appendExerciseItem(found, 3, 90)
					}
				}
				this.persistDraft()
			},
			async appendExerciseItem(exercise, defaultSets = 3, restTime = 90) {
				const uid = `ex_${exercise.id}_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`
				const item = {
					uid,
					exercise,
					restTime,
					history: null,
					sets: Array.from({ length: defaultSets }, () => ({
						weight: '',
						reps: '10',
						set_type: 'normal',
						done: false
					}))
				}
				this.sessionItems.push(item)
				await this.hydrateExerciseHistory(item)
				this.persistDraft()
			},
			async hydrateExerciseHistory(item) {
				if (!checkLoggedIn()) return
				try {
					const res = await getExerciseHistory(item.exercise.id)
					const hist = res?.data
					if (hist) {
						item.history = hist
						if (hist.last_sets && hist.last_sets.length > 0) {
							item.sets = hist.last_sets.map(ls => ({
								weight: kgToDisplay(ls.weight, this.unit),
								reps: String(ls.reps || 10),
								set_type: ls.set_type || 'normal',
								done: false
							}))
						}
					}
				} catch (e) {}
			},
			openAddPicker() {
				this.replaceTargetIdx = -1
				this.showExercisePicker = true
			},
			openReplacePicker(eIdx) {
				this.replaceTargetIdx = eIdx
				this.showExercisePicker = true
			},
			async selectExerciseFromPicker(ex) {
				this.showExercisePicker = false
				if (this.replaceTargetIdx >= 0 && this.sessionItems[this.replaceTargetIdx]) {
					const target = this.sessionItems[this.replaceTargetIdx]
					target.exercise = ex
					target.history = null
					await this.hydrateExerciseHistory(target)
					this.replaceTargetIdx = -1
					this.persistDraft()
					return
				}
				await this.appendExerciseItem(ex, 3, 90)
			},
			async createAndSelectExercise() {
				const name = (this.customExName || '').trim()
				if (!name) {
					uni.showToast({ title: '请输入动作名称', icon: 'none' })
					return
				}
				const category = this.pickerCat === '全部' ? '胸部' : this.pickerCat
				try {
					const res = await createExercise({ name, category })
					const created = res?.data
					if (created) {
						this.allExercises.unshift(created)
						this.customExName = ''
						await this.selectExerciseFromPicker(created)
					}
				} catch (e) {}
			},
			moveExercise(eIdx, dir) {
				const targetIdx = eIdx + dir
				if (targetIdx < 0 || targetIdx >= this.sessionItems.length) return
				const arr = [...this.sessionItems]
				const tmp = arr[eIdx]
				arr[eIdx] = arr[targetIdx]
				arr[targetIdx] = tmp
				this.sessionItems = arr
				this.activeRow = null
				this.persistDraft()
			},
			removeExerciseItem(eIdx) {
				this.sessionItems.splice(eIdx, 1)
				this.activeRow = null
				this.persistDraft()
			},
			cycleExerciseRest(eIdx) {
				const item = this.sessionItems[eIdx]
				if (!item) return
				const idx = REST_OPTIONS.indexOf(item.restTime)
				item.restTime = REST_OPTIONS[(idx + 1) % REST_OPTIONS.length]
				this.persistDraft()
				uni.showToast({ title: `${item.exercise.name} 组间休息 ${item.restTime}s`, icon: 'none' })
			},
			// --- 训记风单组操作 ---
			activateRow(eIdx, sIdx) {
				this.activeRow = { eIdx, sIdx }
			},
			clearActiveRow() {
				this.activeRow = null
			},
			isRowActive(eIdx, sIdx) {
				return this.activeRow && this.activeRow.eIdx === eIdx && this.activeRow.sIdx === sIdx
			},
			toggleSetType(eIdx, sIdx) {
				const s = this.sessionItems[eIdx]?.sets?.[sIdx]
				if (!s) return
				s.set_type = nextSetType(s.set_type)
				const badge = getSetBadge(this.sessionItems[eIdx].sets, sIdx)
				uni.showToast({ title: `切换为${badge.label}`, icon: 'none' })
				this.persistDraft()
			},
			copyPreviousSet(eIdx, sIdx) {
				const item = this.sessionItems[eIdx]
				const prev = this.getPrevSet(item, sIdx)
				if (!prev) return
				const s = item.sets[sIdx]
				s.weight = kgToDisplay(prev.weight, this.unit)
				s.reps = String(prev.reps || 10)
				this.persistDraft()
				uni.showToast({ title: '已填入上次数据', icon: 'none' })
			},
			adjustWeight(eIdx, sIdx, delta) {
				const s = this.sessionItems[eIdx]?.sets?.[sIdx]
				if (!s) return
				const cur = parseFloat(s.weight) || 0
				const next = Math.max(0, Math.round((cur + delta) * 10) / 10)
				s.weight = String(next)
				this.persistDraft()
			},
			adjustReps(eIdx, sIdx, delta) {
				const s = this.sessionItems[eIdx]?.sets?.[sIdx]
				if (!s) return
				const cur = parseInt(s.reps, 10) || 0
				const next = Math.max(1, cur + delta)
				s.reps = String(next)
				this.persistDraft()
			},
			duplicateSet(eIdx, sIdx) {
				const sets = this.sessionItems[eIdx]?.sets
				if (!sets || !sets[sIdx]) return
				const src = sets[sIdx]
				sets.splice(sIdx + 1, 0, {
					weight: src.weight,
					reps: src.reps,
					set_type: src.set_type || 'normal',
					done: false
				})
				this.activeRow = { eIdx, sIdx: sIdx + 1 }
				this.persistDraft()
			},
			addSet(eIdx, setType = 'normal') {
				const item = this.sessionItems[eIdx]
				if (!item) return
				const last = item.sets[item.sets.length - 1]
				if (setType === 'warmup') {
					item.sets.unshift({
						weight: last ? String(Math.round((parseFloat(last.weight) || 0) * 0.5)) : '',
						reps: '12',
						set_type: 'warmup',
						done: false
					})
				} else {
					item.sets.push({
						weight: last ? last.weight : '',
						reps: last ? last.reps : '10',
						set_type: 'normal',
						done: false
					})
				}
				this.persistDraft()
			},
			removeSet(eIdx, sIdx) {
				const sets = this.sessionItems[eIdx]?.sets
				if (!sets || sets.length <= 1) return
				sets.splice(sIdx, 1)
				this.activeRow = null
				this.persistDraft()
			},
			isTimed(ex) {
				return isTimedExercise(ex)
			},
			isRowPR(item, set) {
				return isSetBeatingPR(item?.history, set, this.unit)
			},
			toggleSetDone(eIdx, sIdx) {
				const item = this.sessionItems[eIdx]
				const s = item?.sets?.[sIdx]
				if (!s) return
				const r = parseInt(s.reps, 10)
				if (!s.done && (!r || r <= 0)) {
					uni.showToast({ title: this.isTimed(item.exercise) ? '请先填写时长(秒)' : '请先填写次数', icon: 'none' })
					return
				}
				s.done = !s.done
				this.persistDraft()
				if (s.done) {
					if (this.isRowPR(item, s)) {
						try {
							if (typeof uni.vibrateShort === 'function') uni.vibrateShort({})
						} catch (e) {}
						uni.showToast({ title: '新 PR 达成！', icon: 'success' })
					}
					this.startRestTimer(item.restTime || 90, item.exercise.name)
				}
			},
			// --- 组间休息倒计时（结束时强震动提醒） ---
			startRestTimer(seconds, exName) {
				this.stopRestTimer()
				this.restLeft = seconds
				this.restExerciseName = exName || ''
				this.restTimer = setInterval(() => {
					if (this.restLeft > 1) {
						this.restLeft--
					} else {
						this.stopRestTimer()
						try {
							if (typeof uni.vibrateLong === 'function') {
								uni.vibrateLong({})
							} else if (typeof uni.vibrateShort === 'function') {
								uni.vibrateShort({})
							}
							if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') {
								navigator.vibrate([220, 100, 220])
							}
						} catch (e) {}
						uni.showToast({ title: '休息结束，开始下一组！', icon: 'none' })
					}
				}, 1000)
			},
			adjustRest(delta) {
				this.restLeft = Math.max(5, this.restLeft + delta)
			},
			stopRestTimer() {
				if (this.restTimer) {
					clearInterval(this.restTimer)
					this.restTimer = null
				}
				this.restLeft = 0
			},
			// --- 存为自定义模板 ---
			openSaveTemplateModal() {
				if (!checkLoggedIn()) { requireLogin(); return }
				if (this.sessionItems.length === 0) return
				this.templateDraftExercises = this.sessionItems.map(item => ({
					exercise_id: item.exercise.id,
					exercise_name: item.exercise.name,
					category: item.exercise.category || '',
					default_sets: Math.max(1, item.sets.length),
					rest_time: item.restTime || 90
				}))
				this.tplNameInput = this.sessionTitle || '我的训练模板'
				this.showSaveTplModal = true
			},
			saveCompletedAsTemplate() {
				if (!this.sessionSummary?.workouts?.length) return
				this.templateDraftExercises = this.sessionSummary.workouts.map(w => ({
					exercise_id: w.exercise_id,
					exercise_name: w.exercise?.name || '',
					category: w.exercise?.category || '',
					default_sets: Math.max(1, w.sets || 3),
					rest_time: w.rest_time || 90
				}))
				this.tplNameInput = this.sessionSummary.session_title || '我的训练模板'
				this.showSaveTplModal = true
			},
			async submitSaveTemplate() {
				const name = (this.tplNameInput || '').trim()
				if (!name) {
					uni.showToast({ title: '请输入模板名称', icon: 'none' })
					return
				}
				this.savingTpl = true
				try {
					await createWorkoutTemplate({
						name,
						exercises: this.templateDraftExercises
					})
					this.showSaveTplModal = false
					uni.showToast({ title: '模板已保存至云端', icon: 'success' })
				} catch (e) {} finally {
					this.savingTpl = false
				}
			},
			// --- 提交整场训练会话 ---
			async finishSession() {
				if (this.saving) return
				if (!checkLoggedIn()) { requireLogin(); return }
				if (this.sessionItems.length === 0) {
					uni.showToast({ title: '请先添加至少一个动作', icon: 'none' })
					return
				}

				const payloadItems = []
				for (const item of this.sessionItems) {
					// 如果该动作有已勾选完成的组，优先提交已完成的组；若用户未勾选则提交全部有效组
					const hasDone = item.sets.some(s => s.done)
					const sourceSets = hasDone ? item.sets.filter(s => s.done) : item.sets
					const validSets = []
					for (const s of sourceSets) {
						const r = parseInt(s.reps, 10)
						const wDisplay = s.weight === '' || s.weight === null ? 0 : parseFloat(s.weight)
						if (!Number.isNaN(wDisplay) && wDisplay >= 0 && r > 0) {
							validSets.push({
								weight: displayToKg(wDisplay, this.unit),
								reps: r,
								set_type: s.set_type === 'normal' ? '' : s.set_type
							})
						}
					}
					if (validSets.length > 0) {
						payloadItems.push({
							exercise_id: item.exercise.id,
							rest_time: item.restTime || 90,
							set_details: validSets
						})
					}
				}

				if (payloadItems.length === 0) {
					uni.showToast({ title: '请至少填写一组有效的重量和次数', icon: 'none' })
					return
				}

				this.saving = true
				try {
					const workoutISO = this.workoutDate === this.todayStr
						? new Date().toISOString()
						: new Date(this.workoutDate + 'T12:00:00').toISOString()
					const res = await createWorkoutSession({
						session_title: (this.sessionTitle || '').trim() || '自由训练',
						workout_date: workoutISO,
						duration_seconds: Math.max(1, this.elapsedSeconds),
						template_id: this.sourceTemplateId || undefined,
						notes: (this.notes || '').trim(),
						items: payloadItems
					})
					clearActiveDraft()
					this.stopClock()
					this.stopRestTimer()
					this.sessionSummary = res?.data || null
					this.showSummaryModal = true
				} catch (e) {} finally {
					this.saving = false
				}
			},
			copyReport() {
				const text = buildWorkoutReportText(this.sessionSummary)
				if (!text) return
				uni.setClipboardData({
					data: text,
					success: () => uni.showToast({ title: '战报已复制', icon: 'success' })
				})
			},
			closeSummaryAndBack() {
				this.showSummaryModal = false
				uni.navigateBack()
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-lg;
	padding-bottom: 220rpx;
	min-height: 100vh;
	background: $color-bg;
}

// --- Sticky Top Nav ---
.nav-bar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	height: 88rpx;
	margin-bottom: $spacing-sm;

	.nav-back { font-size: $font-callout; color: var(--accent-text); font-weight: 500; }
}

.timer-pill {
	display: inline-flex;
	align-items: center;
	gap: 8rpx;
	background: var(--accent-tint);
	padding: 10rpx 22rpx;
	border-radius: $radius-full;
	@include press-effect;

	.timer-clock {
		font-size: $font-subhead;
		font-weight: 700;
		color: var(--accent-text);
	}
}

.nav-right-group {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.unit-pill {
	font-size: $font-caption1;
	font-weight: 700;
	color: $color-label-secondary;
	background: $color-bg-elevated;
	padding: 10rpx 18rpx;
	border-radius: $radius-full;
	text-transform: uppercase;
	@include press-effect;
}

.finish-pill {
	background: var(--accent-fill);
	padding: 10rpx 26rpx;
	border-radius: $radius-full;
	@include press-effect;
	&.disabled { opacity: 0.6; }
	text {
		font-size: $font-footnote;
		font-weight: 600;
		color: #ffffff;
	}
}

// --- Hero Session Card ---
.session-hero {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-md;
}

.hero-top {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-sm;
	margin-bottom: $spacing-md;
}

.session-title-input {
	flex: 1;
	font-size: $font-title3;
	font-weight: 700;
	color: $color-label;
}

.date-chip {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	background: var(--accent-tint);
	padding: 8rpx 16rpx;
	border-radius: $radius-full;

	.date-chip-text {
		font-size: $font-caption1;
		font-weight: 600;
		color: var(--accent-text);
	}
}

.hero-stats {
	display: flex;
	align-items: center;
	padding-top: $spacing-sm;
	border-top: 0.5rpx solid $color-separator;
}

.hero-stat {
	flex: 1;
	text-align: center;
	.hs-val {
		display: block;
		font-size: $font-headline;
		font-weight: 700;
		color: $color-label;
	}
	.hs-label {
		display: block;
		font-size: $font-caption2;
		color: $color-label-quaternary;
		margin-top: 2rpx;
	}
}

.hero-divider {
	width: 1rpx;
	height: 36rpx;
	background: $color-separator;
}

// --- Routine Quick Start ---
.card {
	@include card;
	padding: $spacing-lg;
	margin-bottom: $spacing-md;
}

.card-head-row {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-sm;
}

.card-label-inline {
	font-size: $font-footnote;
	font-weight: 600;
	color: $color-label-tertiary;
}

.card-sub-hint {
	font-size: $font-caption2;
	color: $color-label-quaternary;
}

.routine-grid {
	display: flex;
	flex-direction: column;
	gap: $spacing-xs;
}

.routine-item {
	background: $color-fill;
	border-radius: $radius-md;
	padding: $spacing-md $spacing-lg;
	@include press-effect;

	.routine-title {
		display: block;
		font-size: $font-subhead;
		font-weight: 600;
		color: $color-label;
	}
	.routine-sub {
		display: block;
		font-size: $font-caption2;
		color: $color-label-tertiary;
		margin-top: 4rpx;
	}
}

// --- Exercise Card (训记风核心) ---
.exercise-card {
	padding: $spacing-md $spacing-md $spacing-md;
}

.ex-header {
	display: flex;
	justify-content: space-between;
	align-items: flex-start;
	gap: $spacing-sm;
	margin-bottom: 10rpx;
}

.ex-title-wrap {
	flex: 1;
	min-width: 0;
}

.ex-name-row {
	display: flex;
	align-items: center;
	gap: 10rpx;
	flex-wrap: wrap;
}

.ex-name {
	font-size: $font-headline;
	font-weight: 700;
	color: var(--accent-text);
}

.ex-cat {
	font-size: 20rpx;
	color: $color-label-tertiary;
	background: $color-fill;
	padding: 3rpx 12rpx;
	border-radius: $radius-full;
}

.ex-sub-row {
	display: flex;
	align-items: center;
	flex-wrap: wrap;
	gap: 6rpx;
	margin-top: 6rpx;
}

.ex-vol {
	font-size: $font-caption2;
	color: $color-label-tertiary;
	font-weight: 500;
}

.ex-pr-inline {
	font-size: $font-caption2;
	color: $color-orange;
	font-weight: 600;
}

.rest-badge {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	background: var(--accent-tint);
	padding: 8rpx 16rpx;
	border-radius: $radius-full;
	@include press-effect;

	text {
		font-size: $font-caption1;
		font-weight: 700;
		color: var(--accent-text);
	}
}

.ex-toolbar {
	display: flex;
	align-items: center;
	gap: 10rpx;
	padding-bottom: $spacing-sm;
	margin-bottom: $spacing-sm;
	border-bottom: 0.5rpx solid $color-separator;
}

.tool-btn {
	display: inline-flex;
	align-items: center;
	gap: 4rpx;
	padding: 6rpx 14rpx;
	border-radius: $radius-sm;
	background: $color-fill;
	@include press-effect;
	&.disabled { opacity: 0.35; }

	text {
		font-size: 22rpx;
		color: $color-label-secondary;
		font-weight: 500;
		&.accent { color: var(--accent-text); }
		&.danger { color: $color-red; }
	}
}

// --- 5-Column 训记表格 ---
.set-table-head {
	display: flex;
	align-items: center;
	padding: 6rpx 4rpx 10rpx;
	text {
		font-size: 22rpx;
		font-weight: 600;
		color: $color-label-quaternary;
		text-align: center;
	}
}

.col-set { width: 68rpx; display: flex; justify-content: center; flex-shrink: 0; }
.col-prev { width: 132rpx; text-align: center; flex-shrink: 0; }
.col-weight { flex: 1; padding: 0 6rpx; }
.col-reps { width: 120rpx; padding: 0 6rpx; flex-shrink: 0; }
.col-done { width: 80rpx; display: flex; justify-content: center; flex-shrink: 0; }

.set-row-wrap {
	margin-bottom: 10rpx;
}

.set-row {
	display: flex;
	align-items: center;
	padding: 10rpx 4rpx;
	border-radius: $radius-md;
	transition: background 0.18s ease;

	&.done {
		background: rgba(52, 199, 89, 0.12);
	}
	&.active:not(.done) {
		background: var(--accent-tint);
	}
	&.warmup:not(.done) {
		background: rgba(255, 149, 0, 0.06);
	}
}

.set-badge {
	width: 52rpx;
	height: 52rpx;
	border-radius: $radius-sm;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-footnote;
	font-weight: 700;
	@include press-effect;

	&.type-normal { background: $color-fill; color: $color-label; }
	&.type-warmup { background: rgba(255, 149, 0, 0.18); color: $color-orange; }
	&.type-dropset { background: rgba(175, 82, 222, 0.18); color: #AF52DE; }
	&.type-failure { background: rgba(255, 59, 48, 0.16); color: $color-red; }
}

.prev-text {
	font-size: 22rpx;
	color: $color-label-quaternary;
	display: block;
	text-align: center;
	padding: 8rpx 4rpx;

	&.clickable {
		color: $color-label-tertiary;
		text-decoration: underline;
		text-decoration-style: dotted;
	}
}

.reps-wrap {
	position: relative;
	width: 100%;
}

.live-pr-tag {
	position: absolute;
	top: -12rpx;
	right: -8rpx;
	padding: 2rpx 8rpx;
	border-radius: 8rpx;
	background: linear-gradient(135deg, #FF9500, #FF3B30);
	color: #ffffff;
	font-size: 16rpx;
	font-weight: 800;
	line-height: 1.2;
	pointer-events: none;
}

.set-input {
	width: 100%;
	height: 68rpx;
	background: $color-fill;
	border-radius: $radius-sm;
	text-align: center;
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
	box-sizing: border-box;
}

.done-btn {
	width: 64rpx;
	height: 64rpx;
	border-radius: $radius-md;
	background: $color-fill;
	display: flex;
	align-items: center;
	justify-content: center;
	@include press-effect;

	&.checked {
		background: $color-green;
	}
}

// --- Gym Quick Stepper Bar ---
.stepper-bar {
	margin-top: 8rpx;
	padding: 12rpx 14rpx;
	background: $color-fill;
	border-radius: $radius-md;
	display: flex;
	flex-direction: column;
	gap: 10rpx;
}

.stepper-group {
	display: flex;
	align-items: center;
	gap: 8rpx;
	flex-wrap: wrap;
}

.stepper-tag {
	font-size: 20rpx;
	color: $color-label-quaternary;
	font-weight: 600;
	width: 48rpx;
}

.step-btn {
	padding: 8rpx 16rpx;
	border-radius: $radius-sm;
	background: $color-bg-elevated;
	font-size: 22rpx;
	font-weight: 600;
	color: $color-label;
	font-variant-numeric: tabular-nums;
	@include press-effect;

	&.accent {
		color: var(--accent-text);
		background: var(--accent-tint);
	}
	&.danger {
		color: $color-red;
	}
	&.muted {
		color: $color-label-quaternary;
		margin-left: auto;
	}
}

// --- Card Set Footer ---
.card-set-footer {
	display: flex;
	gap: $spacing-xs;
	margin-top: $spacing-sm;
}

.add-set-btn, .add-warmup-btn {
	height: 72rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-footnote;
	font-weight: 600;
	@include press-effect;
}

.add-set-btn {
	flex: 2;
	background: $color-fill;
	color: var(--accent-text);
}

.add-warmup-btn {
	flex: 1;
	background: rgba(255, 149, 0, 0.1);
	color: $color-orange;
}

// --- Session Footer Buttons ---
.session-footer-actions {
	display: flex;
	gap: $spacing-sm;
	margin-bottom: $spacing-md;
}

.add-exercise-btn {
	flex: 2;
	height: 88rpx;
	border-radius: $radius-lg;
	background: var(--accent-tint);
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 10rpx;
	@include press-effect;

	.add-exercise-text {
		font-size: $font-subhead;
		font-weight: 600;
		color: var(--accent-text);
	}
}

.save-tpl-btn {
	flex: 1;
	height: 88rpx;
	border-radius: $radius-lg;
	background: $color-bg-elevated;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 8rpx;
	@include press-effect;

	.save-tpl-text {
		font-size: $font-footnote;
		font-weight: 600;
		color: var(--accent-text);
	}
}

.legend-strip {
	display: flex;
	flex-wrap: wrap;
	gap: 10rpx;
	margin-bottom: $spacing-md;
	padding: 0 4rpx;
}

.legend-chip {
	font-size: 20rpx;
	font-weight: 600;
	padding: 4rpx 12rpx;
	border-radius: $radius-full;

	&.type-normal { background: $color-fill; color: $color-label-secondary; }
	&.type-warmup { background: rgba(255, 149, 0, 0.14); color: $color-orange; }
	&.type-dropset { background: rgba(175, 82, 222, 0.14); color: #AF52DE; }
	&.type-failure { background: rgba(255, 59, 48, 0.14); color: $color-red; }
}

.notes-card {
	.notes-input {
		margin-top: $spacing-xs;
		width: 100%;
		height: 76rpx;
		background: $color-fill;
		border-radius: $radius-md;
		padding: 0 $spacing-md;
		font-size: $font-subhead;
		color: $color-label;
		box-sizing: border-box;
	}
}

// --- Floating Rest Timer (Liquid Glass) ---
.rest-floating {
	position: fixed;
	left: $spacing-lg;
	right: $spacing-lg;
	bottom: calc(32rpx + env(safe-area-inset-bottom));
	z-index: 90;
	background: var(--glass-bg, rgba(255, 255, 255, 0.88));
	backdrop-filter: blur(20px);
	-webkit-backdrop-filter: blur(20px);
	border: 1rpx solid var(--glass-border, rgba(0, 0, 0, 0.08));
	border-radius: $radius-xl;
	padding: $spacing-md $spacing-lg;
	display: flex;
	align-items: center;
	justify-content: space-between;
	box-shadow: 0 12rpx 32rpx rgba(0, 0, 0, 0.14);
}

.rest-left {
	display: flex;
	align-items: center;
	gap: $spacing-sm;
	.rest-title { display: block; font-size: 22rpx; color: $color-label-tertiary; }
	.rest-time { display: block; font-size: $font-title3; font-weight: 700; color: var(--accent-text); }
}

.rest-controls {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.rest-ctrl-btn {
	font-size: 22rpx;
	font-weight: 600;
	color: $color-label;
	background: $color-fill;
	padding: 10rpx 16rpx;
	border-radius: $radius-full;
	&.skip { background: var(--accent-fill); color: #ffffff; }
}

// --- Modals & Picker Sheet ---
.modal-mask {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.48);
	display: flex;
	align-items: flex-end;
	justify-content: center;
	z-index: 999;
}

.picker-sheet {
	width: 100%;
	max-height: 82vh;
	background: $color-bg-elevated;
	border-radius: $radius-xl $radius-xl 0 0;
	padding: $spacing-md $spacing-lg calc(32rpx + env(safe-area-inset-bottom));
	display: flex;
	flex-direction: column;
}

.sheet-handle {
	width: 72rpx;
	height: 8rpx;
	border-radius: 4rpx;
	background: $color-fill-tertiary;
	margin: 0 auto $spacing-md;
}

.sheet-head {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;
	.sheet-title { font-size: $font-headline; font-weight: 700; color: $color-label; }
	.sheet-close { font-size: $font-subhead; color: var(--accent-text); font-weight: 600; }
}

.picker-search {
	display: flex;
	align-items: center;
	gap: 10rpx;
	background: $color-fill;
	border-radius: $radius-md;
	padding: 0 $spacing-md;
	height: 76rpx;
	margin-bottom: $spacing-sm;
	.picker-search-input { flex: 1; font-size: $font-subhead; color: $color-label; }
}

.cat-scroll { white-space: nowrap; margin-bottom: $spacing-sm; }
.cat-row { display: inline-flex; gap: 10rpx; }
.cat-pill {
	padding: 8rpx 20rpx;
	border-radius: $radius-full;
	background: $color-fill;
	font-size: $font-caption1;
	color: $color-label-secondary;
	&.active { background: var(--accent-fill); color: #ffffff; font-weight: 600; }
}

.picker-list {
	max-height: 54vh;
}

.picker-item {
	display: flex;
	justify-content: space-between;
	align-items: center;
	padding: $spacing-md 4rpx;
	border-bottom: 0.5rpx solid $color-separator;
	.pi-name { display: block; font-size: $font-subhead; font-weight: 600; color: $color-label; }
	.pi-cat { display: block; font-size: 22rpx; color: $color-label-quaternary; margin-top: 2rpx; }
	.pi-add { font-size: $font-footnote; font-weight: 600; color: var(--accent-text); }
}

.custom-ex-box {
	margin-top: $spacing-lg;
	padding: $spacing-md;
	background: $color-fill;
	border-radius: $radius-md;
	.custom-ex-title { display: block; font-size: $font-caption1; color: $color-label-tertiary; margin-bottom: 10rpx; }
	.custom-ex-row { display: flex; gap: 10rpx; }
	.custom-ex-input {
		flex: 1;
		height: 72rpx;
		background: $color-bg-elevated;
		border-radius: $radius-sm;
		padding: 0 $spacing-md;
		font-size: $font-subhead;
		color: $color-label;
	}
	.custom-ex-btn {
		padding: 0 22rpx;
		height: 72rpx;
		border-radius: $radius-sm;
		background: var(--accent-fill);
		display: flex;
		align-items: center;
		text { font-size: $font-caption1; font-weight: 600; color: #ffffff; }
	}
}

// --- Save Template Modal ---
.tpl-modal {
	align-self: center;
	width: 88%;
	max-width: 600rpx;
	background: $color-bg-elevated;
	border-radius: $radius-xl;
	padding: $spacing-xl;
}

.tpl-modal-title { display: block; font-size: $font-headline; font-weight: 700; color: $color-label; }
.tpl-modal-desc { display: block; font-size: $font-caption1; color: $color-label-tertiary; margin-top: 6rpx; margin-bottom: $spacing-md; }
.tpl-name-input {
	width: 100%;
	height: 84rpx;
	background: $color-fill;
	border-radius: $radius-md;
	padding: 0 $spacing-md;
	font-size: $font-body;
	color: $color-label;
	box-sizing: border-box;
	margin-bottom: $spacing-lg;
}
.tpl-modal-actions { display: flex; gap: $spacing-sm; }
.tpl-modal-btn {
	flex: 1;
	height: 84rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;
	&.cancel { background: $color-fill; color: $color-label-secondary; }
	&.confirm { background: var(--accent-fill); color: #ffffff; }
}

// --- Summary Modal ---
.summary-dialog {
	align-self: center;
	width: 90%;
	max-width: 640rpx;
	background: $color-bg-elevated;
	border-radius: $radius-xl;
	padding: $spacing-xl;
	text-align: center;
}

.summary-badge-wrap {
	width: 104rpx;
	height: 104rpx;
	border-radius: 50%;
	background: rgba(255, 149, 0, 0.14);
	display: flex;
	align-items: center;
	justify-content: center;
	margin: 0 auto $spacing-md;
}

.summary-title { display: block; font-size: $font-title2; font-weight: 700; color: $color-label; }
.summary-sub { display: block; font-size: $font-footnote; color: $color-label-tertiary; margin-top: 6rpx; margin-bottom: $spacing-lg; }

.summary-kpi-grid {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 10rpx;
	margin-bottom: $spacing-md;
}

.kpi-box {
	background: $color-fill;
	border-radius: $radius-md;
	padding: $spacing-md 8rpx;
	.kpi-val { display: block; font-size: $font-subhead; font-weight: 700; color: $color-label; }
	.kpi-label { display: block; font-size: 20rpx; color: $color-label-quaternary; margin-top: 4rpx; }
}

.pr-celebrate {
	background: rgba(255, 149, 0, 0.1);
	border-radius: $radius-md;
	padding: $spacing-md;
	text-align: left;
	margin-bottom: $spacing-md;
	.pr-celebrate-title { display: block; font-size: $font-footnote; font-weight: 700; color: $color-orange; margin-bottom: 8rpx; }
	.pr-line { display: flex; justify-content: space-between; align-items: center; padding: 4rpx 0; }
	.pr-name { font-size: $font-caption1; font-weight: 600; color: $color-label; }
	.pr-detail { font-size: 22rpx; color: $color-label-secondary; }
}

.summary-btn-grid {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 12rpx;
}

.sum-btn {
	height: 84rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 8rpx;
	font-size: $font-footnote;
	font-weight: 600;
	@include press-effect;

	&.poster { background: var(--accent-fill); color: #ffffff; grid-column: span 2; }
	&.secondary { background: var(--accent-tint); color: var(--accent-text); }
	&.done { background: $color-fill; color: $color-label; grid-column: span 2; }
}
</style>
