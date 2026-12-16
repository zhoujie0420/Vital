<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<!-- 固定顶部磨砂安全区栏：防止滚动内容与 iOS 状态栏 / 微信胶囊重叠 -->
		<view
			class="top-safe-header"
			:style="{ paddingTop: statusBarHeight + 'px', height: headerBarHeight + 'px' }"
		>
			<text class="safe-header-title">训练</text>
		</view>

		<!-- 进行中训练防丢恢复条 -->
		<view v-if="activeDraft" class="resume-banner" @tap="resumeDraft">
			<view class="resume-left">
				<view class="resume-dot"></view>
				<view>
					<text class="resume-title">训练进行中 · {{ activeDraft.sessionTitle || '自由训练' }}</text>
					<text class="resume-sub tabular-nums">{{ draftClock }} · {{ activeDraft.sessionItems.length }} 个动作</text>
				</view>
			</view>
			<view class="resume-actions">
				<text class="resume-discard" @tap.stop="discardDraft">放弃</text>
				<view class="resume-go"><text>继续</text></view>
			</view>
		</view>

		<!-- 离线待同步训练队列提示条 -->
		<view v-if="pendingOfflineSessions.length > 0" class="offline-banner">
			<view class="offline-left">
				<view class="offline-dot"></view>
				<view>
					<text class="offline-title">待同步离线训练（{{ pendingOfflineSessions.length }} 场）</text>
					<text class="offline-sub">{{ pendingOfflineSessions[0].title }} · {{ pendingOfflineSessions[0].exerciseCount }}动作/{{ pendingOfflineSessions[0].totalSets }}组</text>
				</view>
			</view>
			<view class="offline-btn" :class="{ loading: syncingOffline }" @tap="handleManualSyncOffline">
				<text>{{ syncingOffline ? '同步中...' : '立即同步' }}</text>
			</view>
		</view>

		<!-- 训记风训练打卡日历 -->
		<view class="calendar-card">
			<view class="cal-header">
				<view class="cal-title-row">
					<AppleIcon name="calendar" color="#0062CE" :size="28" />
					<text class="cal-month">{{ calYear }}年{{ calMonth + 1 }}月</text>
					<text class="cal-stat tabular-nums">已练 {{ monthTrainedCount }} 天</text>
				</view>
				<view class="cal-controls">
					<text v-if="expandCalendar" class="cal-nav-btn" @tap="shiftMonth(-1)">‹</text>
					<text v-if="expandCalendar" class="cal-nav-btn" @tap="shiftMonth(1)">›</text>
					<text class="cal-toggle" @tap="expandCalendar = !expandCalendar">
						{{ expandCalendar ? '收起' : '月历' }}
					</text>
				</view>
			</view>

			<!-- 周视图（默认紧凑展示） -->
			<view v-if="!expandCalendar" class="cal-week-grid">
				<view
					v-for="cell in currentWeekCells"
					:key="cell.key"
					class="cal-week-cell"
					:class="{ today: cell.isToday, trained: cell.hasWorkout, future: cell.isFuture }"
					@tap="onCalendarDayTap(cell)"
				>
					<text class="cal-wk-label">{{ cell.weekday }}</text>
					<view class="cal-day-num-wrap">
						<text class="cal-day-num tabular-nums">{{ cell.day }}</text>
					</view>
					<view class="cal-dot" :class="{ visible: cell.hasWorkout }"></view>
				</view>
			</view>

			<!-- 月视图（展开） -->
			<view v-else class="cal-month-wrap">
				<view class="cal-wk-head">
					<text v-for="w in ['一','二','三','四','五','六','日']" :key="w" class="cal-wk-head-item">{{ w }}</text>
				</view>
				<view class="cal-month-grid">
					<view
						v-for="cell in monthCalendarCells"
						:key="cell.key"
						class="cal-month-cell"
						:class="{ empty: cell.empty, today: cell.isToday, trained: cell.hasWorkout, future: cell.isFuture }"
						@tap="!cell.empty && onCalendarDayTap(cell)"
					>
						<view v-if="!cell.empty" class="cal-day-num-wrap">
							<text class="cal-day-num tabular-nums">{{ cell.day }}</text>
						</view>
						<view v-if="!cell.empty" class="cal-dot" :class="{ visible: cell.hasWorkout }"></view>
					</view>
				</view>
			</view>
		</view>

		<!-- 肌群恢复状态条（辅助决策今日分化） -->
		<view v-if="workoutList.length > 0" class="recovery-card">
			<view class="rec-header">
				<text class="rec-title">肌群恢复状态</text>
				<text class="rec-sub">点击部位快速筛选日志</text>
			</view>
			<view class="rec-grid">
				<view
					v-for="m in muscleRecoveryList"
					:key="m.key"
					class="rec-item"
					@tap="filterByMuscle(m.key)"
				>
					<view class="rec-item-top">
						<view class="rec-name-wrap">
							<view class="rec-dot" :style="{ backgroundColor: m.color }"></view>
							<text class="rec-name">{{ m.short }}</text>
						</view>
						<text class="rec-pct tabular-nums" :class="m.status">{{ m.percent }}%</text>
					</view>
					<view class="rec-bar">
						<view class="rec-fill" :style="{ width: m.percent + '%', backgroundColor: m.status === 'ready' ? '#34C759' : (m.status === 'recovering' ? '#FF9500' : '#FA114F') }"></view>
					</view>
					<text class="rec-ago">{{ m.agoText }}</text>
				</view>
			</view>
		</view>

		<!-- 每周训练排程（点击星期分配模板或休息日，支持整周一键套用分化） -->
		<view class="schedule-card">
			<view class="rec-header">
				<text class="rec-title">每周训练排程</text>
				<view class="sched-preset-pill" @tap="openSplitPlanPicker">
					<text>一键套用分化</text>
				</view>
			</view>
			<view class="sched-grid">
				<view
					v-for="wd in scheduleWeekdays"
					:key="wd.key"
					class="sched-cell"
					:class="{
						today: wd.key === todayWeekdayKey,
						assigned: workoutSchedule[wd.key] && workoutSchedule[wd.key].type !== 'rest',
						rest: workoutSchedule[wd.key] && workoutSchedule[wd.key].type === 'rest'
					}"
					@tap="openSchedulePicker(wd)"
				>
					<text class="sched-day">{{ wd.short }}</text>
					<text class="sched-tag">{{ getScheduleShortLabel(wd.key) }}</text>
				</view>
			</view>
		</view>

		<!-- 一键开始空白训练主按钮 -->
		<view class="start-hero-btn" @tap="startBlankWorkout">
			<AppleIcon name="play" color="#ffffff" :size="30" />
			<text class="start-hero-text">{{ activeDraft ? '开始新的自由训练' : '开始自由训练' }}</text>
		</view>

		<!-- 我的训练模板（自定义云端模板 + 全分化内置模板） -->
		<view class="section-head">
			<text class="section-title">训练模板</text>
			<view class="create-tpl-pill" @tap="openCreateTemplate">
				<AppleIcon name="plus" color="#ffffff" :size="20" />
				<text>新建模板</text>
			</view>
		</view>

		<!-- 分化筛选芯片条 -->
		<scroll-view scroll-x class="split-filter-scroll" :show-scrollbar="false">
			<view class="split-filter-bar">
				<text
					v-for="cat in splitCategories"
					:key="cat"
					class="split-pill"
					:class="{ active: selectedSplitCat === cat }"
					@tap="selectedSplitCat = cat"
				>{{ cat }}</text>
			</view>
		</scroll-view>

		<scroll-view scroll-x class="tpl-scroll" :show-scrollbar="false">
			<view class="tpl-row">
				<!-- 用户自定义云端模板 -->
				<view
					v-for="tpl in visibleCustomTemplates"
					:key="'custom-' + tpl.id"
					class="tpl-card custom"
					@tap="startFromCustomTemplate(tpl)"
				>
					<view class="tpl-card-top">
						<text class="tpl-badge">{{ tpl.use_count > 0 ? '已练 ' + tpl.use_count + ' 次' : '我的模板' }}</text>
						<view class="tpl-card-ops">
							<text class="tpl-edit" @tap.stop="openEditTemplate(tpl)">编辑</text>
							<text class="tpl-del" @tap.stop="confirmDeleteTemplate(tpl)">✕</text>
						</view>
					</view>
					<text class="tpl-name">{{ tpl.name }}</text>
					<text class="tpl-sub">{{ formatTemplatePreview(tpl) }}</text>
					<view class="tpl-footer">
						<text class="tpl-count tabular-nums">{{ (tpl.exercises || []).length }} 个动作</text>
						<text class="tpl-go">开练 ›</text>
					</view>
				</view>

				<!-- 内置全分化模板（二/三/四/五分化 + 全身） -->
				<view
					v-for="r in visibleBuiltinTemplates"
					:key="r.id"
					class="tpl-card"
					@tap="startFromRoutine(r)"
				>
					<view class="tpl-card-top">
						<text class="tpl-badge builtin">{{ r.split || '经典分化' }}</text>
						<text class="tpl-edit" @tap.stop="openCloneRoutine(r)">复制微调</text>
					</view>
					<text class="tpl-name">{{ r.title }}</text>
					<text class="tpl-sub">{{ r.subtitle }}</text>
					<view class="tpl-footer">
						<text class="tpl-count tabular-nums">{{ r.exerciseNames.length }} 个动作</text>
						<text class="tpl-go">开练 ›</text>
					</view>
				</view>

				<!-- 空白新建快捷卡（当选「我的」且暂无自定义模板时特别友好） -->
				<view class="tpl-card add-tpl-card" @tap="openCreateTemplate">
					<view class="add-tpl-inner">
						<view class="add-tpl-icon">
							<AppleIcon name="plus" color="#0062CE" :size="36" />
						</view>
						<text class="add-tpl-title">新建自定义模板</text>
						<text class="add-tpl-sub">从 118+ 动作库自由搭配你的专属分化</text>
					</view>
				</view>
			</view>
		</scroll-view>

		<!-- 历史训练记录 -->
		<view class="section-head history-head">
			<text class="section-title">训练日志</text>
			<text class="section-hint tabular-nums" v-if="groupedDays.length > 0">共 {{ groupedDays.length }} 天</text>
		</view>

		<!-- 分类筛选 -->
		<scroll-view scroll-x class="filter-scroll" :show-scrollbar="false">
			<view class="filter-bar">
				<text v-for="(tab, index) in tabList" :key="index" class="filter-pill"
					:class="{ active: currentTab === index }" @tap="changeTab(index)">
					{{ tab.name }}
				</text>
			</view>
		</scroll-view>

		<!-- 骨架屏 -->
		<view v-if="loading && workoutList.length === 0" class="skeleton-list">
			<view v-for="i in 3" :key="i" class="skeleton-card">
				<view class="skeleton-header">
					<view class="skeleton-line skeleton-title"></view>
					<view class="skeleton-line skeleton-meta"></view>
				</view>
				<view class="skeleton-tags">
					<view class="skeleton-tag" v-for="j in 3" :key="j"></view>
				</view>
			</view>
		</view>

		<!-- 训记风按天历史卡片 -->
		<view class="day-list" v-else>
			<view v-for="(day, i) in groupedDays" :key="day.date || i" class="day-card" @tap="goToDetail(day.date)">
				<view class="day-header">
					<view class="day-date-wrap">
						<text class="day-title">{{ day.summary.session_title }}</text>
						<text class="day-date">{{ day.label }} · {{ day.dateStr }}</text>
					</view>
					<text class="sf-chevron">›</text>
				</view>

				<view class="day-metrics">
					<view v-if="day.summary.duration_seconds > 0" class="metric-chip">
						<AppleIcon name="timer" color="#0062CE" :size="22" />
						<text class="metric-text tabular-nums">{{ formatDuration(day.summary.duration_seconds) }}</text>
					</view>
					<view class="metric-chip">
						<text class="metric-text tabular-nums">容量 {{ formatVolume(day.summary.total_volume) }} kg</text>
					</view>
					<view class="metric-chip">
						<text class="metric-text tabular-nums">{{ day.summary.total_sets }} 组</text>
					</view>
				</view>

				<view class="day-tags">
					<text v-for="(w, j) in day.workouts.slice(0, 4)" :key="j" class="exercise-tag">
						{{ w.exercise ? w.exercise.name : '动作' }}{{ w.weight > 0 ? ' · ' + w.weight + 'kg' : '' }}
					</text>
					<text v-if="day.workouts.length > 4" class="exercise-more">+{{ day.workouts.length - 4 }}</text>
				</view>
			</view>
		</view>

		<!-- 空状态 -->
		<view v-if="!loading && groupedDays.length === 0" class="empty">
			<view class="empty-icon">
				<AppleIcon name="dumbbell" color="#8E8E93" :size="48" />
			</view>
			<text class="empty-title">{{ isGuest ? '登录后开始记录' : '暂无训练记录' }}</text>
			<text class="empty-desc">{{ isGuest ? '登录同步训练数据与自定义模板，追踪渐进超负荷' : '点击上方「开始自由训练」或选择一个模板开练' }}</text>
			<view class="empty-btn" @tap="startBlankWorkout">
				<text>{{ isGuest ? '去登录' : '开始训练' }}</text>
			</view>
		</view>

		<!-- 每周训练排程选择弹窗 -->
		<view v-if="showScheduleModal && activeScheduleDay" class="tpl-modal-mask" @tap="showScheduleModal = false">
			<view class="tpl-modal-box" @tap.stop>
				<text class="tpl-modal-title">安排 {{ activeScheduleDay.label }} 训练计划</text>
				<scroll-view scroll-y class="sched-opt-scroll">
					<view class="sched-opt-item" @tap="assignSchedulePlan({ type: 'rest', id: 'rest', title: '休息日' })">
						<text class="so-name">休息日</text>
						<text class="so-sub">主动恢复与营养补充</text>
					</view>
					<view
						v-for="tpl in customTemplates"
						:key="'sc-c-' + tpl.id"
						class="sched-opt-item"
						@tap="assignSchedulePlan({ type: 'custom', id: tpl.id, title: tpl.name })"
					>
						<text class="so-name">{{ tpl.name }}</text>
						<text class="so-sub">我的云端模板 · {{ (tpl.exercises || []).length }} 个动作</text>
					</view>
					<view
						v-for="r in builtinTemplates"
						:key="'sc-b-' + r.id"
						class="sched-opt-item"
						@tap="assignSchedulePlan({ type: 'builtin', id: r.id, title: r.title })"
					>
						<text class="so-name">{{ r.title }}</text>
						<text class="so-sub">{{ r.subtitle }}</text>
					</view>
					<view v-if="workoutSchedule[activeScheduleDay.key]" class="sched-opt-item clear" @tap="assignSchedulePlan(null)">
						<text class="so-name danger">清除当天排程</text>
					</view>
				</scroll-view>
				<view class="tpl-modal-actions">
					<view class="tpl-modal-btn cancel" @tap="showScheduleModal = false"><text>取消</text></view>
				</view>
			</view>
		</view>

		<!-- 一键套用整周分化排程弹窗 -->
		<view v-if="showSplitPlanModal" class="tpl-modal-mask" @tap="showSplitPlanModal = false">
			<view class="tpl-modal-box" @tap.stop>
				<text class="tpl-modal-title">一键套用整周分化</text>
				<text class="split-modal-sub">套用后仍可点击任意星期单独改为自定义模板或休息日</text>
				<scroll-view scroll-y class="sched-opt-scroll">
					<view
						v-for="sp in splitPlans"
						:key="sp.id"
						class="sched-opt-item"
						@tap="applyWholeWeekSplit(sp)"
					>
						<view class="sp-head">
							<text class="so-name">{{ sp.name }}</text>
							<text class="sp-badge">{{ sp.badge }}</text>
						</view>
						<text class="so-sub">{{ sp.desc }}</text>
					</view>
				</scroll-view>
				<view class="tpl-modal-actions">
					<view class="tpl-modal-btn cancel" @tap="showSplitPlanModal = false"><text>取消</text></view>
				</view>
			</view>
		</view>

		<!-- 可视化新建 / 编辑自定义训练模板弹窗 -->
		<TemplateEditorModal
			:visible="showTplEditor"
			:initial-template="editingTemplate"
			@close="showTplEditor = false"
			@saved="loadTemplates"
		/>
	</view>
</template>

<script>
	import { getWorkouts, createWorkoutSession, getWorkoutTemplates, deleteWorkoutTemplate } from '../../api/workout'
	import { getProfile, updateProfile } from '../../api/user'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import { getPendingWorkoutSessions, syncPendingWorkoutSessions } from '../../utils/offlineSync'
	import {
		WORKOUT_ROUTINES,
		WORKOUT_SPLIT_CATEGORIES,
		WORKOUT_SPLIT_PLANS,
		SCHEDULE_WEEKDAYS,
		buildScheduleFromSplitPlan,
		formatClock,
		formatDurationLabel,
		summarizeWorkoutDay,
		buildCalendarMonth,
		buildCurrentWeek,
		loadActiveDraft,
		clearActiveDraft,
		getDraftElapsedSeconds,
		computeMuscleRecovery,
		parseWorkoutSchedule
	} from '../../utils/workoutSession'
	import AppleIcon from '../../components/AppleIcon.vue'
	import TemplateEditorModal from '../../components/TemplateEditorModal.vue'
	import { getShareAppMessage, getShareTimeline } from '../../utils/share'

	export default {
		components: { AppleIcon, TemplateEditorModal },
		data() {
			const now = new Date()
			return {
				tabList: [
					{ name: '全部' }, { name: '胸部' }, { name: '背部' },
					{ name: '腿部' }, { name: '肩部' }, { name: '手臂' }, { name: '核心' }, { name: '有氧' }
				],
				currentTab: 0,
				workoutList: [],
				customTemplates: [],
				builtinTemplates: WORKOUT_ROUTINES.filter(r => r.id !== 'free'),
				splitCategories: WORKOUT_SPLIT_CATEGORIES,
				selectedSplitCat: '全部',
				splitPlans: WORKOUT_SPLIT_PLANS,
				showSplitPlanModal: false,
				page: 1,
				pageSize: 60,
				total: 0,
				loading: false,
				// 日历状态
				expandCalendar: false,
				calYear: now.getFullYear(),
				calMonth: now.getMonth(),
				// 进行中草稿恢复条
				activeDraft: null,
				draftClock: '00:00',
				draftTimer: null,
				// 新建 / 编辑自定义模板弹窗
				showTplEditor: false,
				editingTemplate: null,
				// 每周训练排程
				scheduleWeekdays: SCHEDULE_WEEKDAYS,
				workoutSchedule: {},
				showScheduleModal: false,
				activeScheduleDay: null,
				// 离线待同步队列
				pendingOfflineSessions: [],
				syncingOffline: false
			}
		},
		onShow() {
			this.syncActiveDraft()
			this.refreshOfflineQueue(true)
			this.refresh()
		},
		onShareAppMessage() { return getShareAppMessage('workout') },
		onShareTimeline() { return getShareTimeline('workout') },
		onHide() {
			this.stopDraftTicker()
		},
		onUnload() {
			this.stopDraftTicker()
		},
		onPullDownRefresh() {
			this.refresh().then(() => uni.stopPullDownRefresh())
		},
		onReachBottom() {
			this.loadMore()
		},
		computed: {
			statusBarHeight() {
				const app = getApp()
				return app.globalData?.statusBarHeight ?? 0
			},
			headerBarHeight() {
				const app = getApp()
				const custom = app.globalData?.customBarHeight || 88
				// H5 无微信胶囊时保留紧凑 52px 顶栏高度
				return Math.max(52, custom)
			},
			topPadding() {
				return this.headerBarHeight + 12
			},
			isGuest() {
				return !checkLoggedIn()
			},
			visibleCustomTemplates() {
				if (this.selectedSplitCat === '全部' || this.selectedSplitCat === '我的') {
					return this.customTemplates
				}
				return []
			},
			visibleBuiltinTemplates() {
				if (this.selectedSplitCat === '我的') return []
				if (this.selectedSplitCat === '全部') return this.builtinTemplates
				return this.builtinTemplates.filter(r => r.split === this.selectedSplitCat)
			},
			trainedDateSet() {
				const set = new Set()
				for (const w of this.workoutList) {
					if (!w.workout_date) continue
					const d = new Date(w.workout_date)
					const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
					set.add(key)
				}
				return set
			},
			currentWeekCells() {
				return buildCurrentWeek(this.trainedDateSet)
			},
			monthCalendarCells() {
				return buildCalendarMonth(this.calYear, this.calMonth, this.trainedDateSet)
			},
			monthTrainedCount() {
				const prefix = `${this.calYear}-${String(this.calMonth + 1).padStart(2, '0')}-`
				let count = 0
				this.trainedDateSet.forEach(k => {
					if (k.startsWith(prefix)) count++
				})
				return count
			},
			muscleRecoveryList() {
				return computeMuscleRecovery(this.workoutList)
			},
			todayWeekdayKey() {
				const d = new Date().getDay()
				return d === 0 ? '7' : String(d)
			},
			groupedDays() {
				const map = {}
				this.workoutList.forEach(w => {
					const d = new Date(w.workout_date)
					const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
					if (!map[key]) map[key] = { date: key, workouts: [] }
					map[key].workouts.push(w)
				})
				return Object.values(map).sort((a, b) => b.date.localeCompare(a.date)).map(day => {
					const d = new Date(day.date + 'T00:00:00')
					const today = new Date()
					const yesterday = new Date(today)
					yesterday.setDate(yesterday.getDate() - 1)
					let label = ''
					if (d.toDateString() === today.toDateString()) label = '今天'
					else if (d.toDateString() === yesterday.toDateString()) label = '昨天'
					else label = (d.getMonth() + 1) + '月' + d.getDate() + '日'
					return {
						...day,
						label,
						dateStr: d.getFullYear() + '.' + (d.getMonth() + 1) + '.' + d.getDate(),
						summary: summarizeWorkoutDay(day.date, day.workouts)
					}
				})
			}
		},
		methods: {
			formatDuration(sec) {
				return formatDurationLabel(sec)
			},
			formatVolume(v) {
				const num = Math.round(v || 0)
				return num.toLocaleString ? num.toLocaleString() : String(num)
			},
			formatTemplatePreview(tpl) {
				if (tpl.description) return tpl.description
				const names = (tpl.exercises || []).map(e => e.exercise_name).filter(Boolean)
				return names.length > 0 ? names.slice(0, 4).join(' / ') : '自定义训练动作组合'
			},
			filterByMuscle(catKey) {
				const idx = this.tabList.findIndex(t => t.name === catKey)
				if (idx >= 0) {
					this.changeTab(idx)
				}
			},
			getScheduleShortLabel(dayKey) {
				const item = this.workoutSchedule[dayKey]
				if (!item) return '+'
				if (item.type === 'rest') return '休'
				return String(item.title || '练').slice(0, 2)
			},
			openSchedulePicker(wd) {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.activeScheduleDay = wd
				this.showScheduleModal = true
			},
			openSplitPlanPicker() {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.showSplitPlanModal = true
			},
			async applyWholeWeekSplit(sp) {
				const sched = buildScheduleFromSplitPlan(sp.id)
				if (!sched) return
				this.workoutSchedule = sched
				this.showSplitPlanModal = false
				try {
					await updateProfile({ workout_schedule: JSON.stringify(sched) })
					uni.showToast({ title: `已套用「${sp.name}」`, icon: 'success' })
				} catch (e) {}
			},
			async assignSchedulePlan(plan) {
				if (!this.activeScheduleDay) return
				const next = { ...this.workoutSchedule }
				if (!plan) {
					delete next[this.activeScheduleDay.key]
				} else {
					next[this.activeScheduleDay.key] = plan
				}
				this.workoutSchedule = next
				this.showScheduleModal = false
				try {
					await updateProfile({ workout_schedule: JSON.stringify(next) })
					uni.showToast({ title: `${this.activeScheduleDay.label}排程已更新`, icon: 'success' })
				} catch (e) {}
			},
			async loadWorkoutSchedule() {
				if (!checkLoggedIn()) { this.workoutSchedule = {}; return }
				try {
					const res = await getProfile()
					this.workoutSchedule = parseWorkoutSchedule(res?.data?.workout_schedule)
				} catch (e) {}
			},
			async refreshOfflineQueue(autoTry = false) {
				this.pendingOfflineSessions = getPendingWorkoutSessions()
				if (autoTry && this.pendingOfflineSessions.length > 0 && checkLoggedIn() && !this.syncingOffline) {
					await this.runOfflineSync(false)
				}
			},
			async handleManualSyncOffline() {
				if (!checkLoggedIn()) { requireLogin(); return }
				await this.runOfflineSync(true)
			},
			async runOfflineSync(showFeedback = true) {
				if (this.syncingOffline) return
				this.syncingOffline = true
				try {
					const result = await syncPendingWorkoutSessions((payload) =>
						createWorkoutSession(payload, { silent: true })
					)
					this.pendingOfflineSessions = getPendingWorkoutSessions()
					if (result.synced > 0) {
						uni.showToast({ title: `已自动同步 ${result.synced} 场离线训练`, icon: 'success' })
						this.refresh()
					} else if (showFeedback && result.remaining > 0) {
						uni.showToast({ title: '当前网络仍未恢复，请稍后重试', icon: 'none' })
					}
				} finally {
					this.syncingOffline = false
				}
			},
			syncActiveDraft() {
				this.stopDraftTicker()
				const draft = loadActiveDraft()
				if (draft && draft.sessionItems && draft.sessionItems.length > 0) {
					this.activeDraft = draft
					this.draftClock = formatClock(getDraftElapsedSeconds(draft))
					this.draftTimer = setInterval(() => {
						if (this.activeDraft) {
							this.draftClock = formatClock(getDraftElapsedSeconds(this.activeDraft))
						}
					}, 1000)
				} else {
					this.activeDraft = null
				}
			},
			stopDraftTicker() {
				if (this.draftTimer) {
					clearInterval(this.draftTimer)
					this.draftTimer = null
				}
			},
			resumeDraft() {
				uni.navigateTo({ url: '/pages/workout/add?resume=1' })
			},
			discardDraft() {
				uni.showModal({
					title: '放弃进行中的训练？',
					content: '将清空当前未保存的训练草稿与计时。',
					success: (res) => {
						if (res.confirm) {
							clearActiveDraft()
							this.syncActiveDraft()
						}
					}
				})
			},
			shiftMonth(delta) {
				const d = new Date(this.calYear, this.calMonth + delta, 1)
				this.calYear = d.getFullYear()
				this.calMonth = d.getMonth()
			},
			onCalendarDayTap(cell) {
				if (!cell || cell.empty || cell.isFuture) return
				if (cell.hasWorkout) {
					this.goToDetail(cell.key)
					return
				}
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.showModal({
					title: cell.isToday ? '今天还没有训练记录' : `${cell.key} 暂无训练`,
					content: cell.isToday ? '现在就开始一场训练？' : `要为 ${cell.key} 补录一条训练记录吗？`,
					confirmText: cell.isToday ? '开始训练' : '去补录',
					success: (res) => {
						if (res.confirm) {
							uni.navigateTo({ url: '/pages/workout/add?date=' + cell.key })
						}
					}
				})
			},
			async refresh() {
				this.page = 1
				await Promise.all([this.load(), this.loadTemplates(), this.loadWorkoutSchedule()])
			},
			async loadTemplates() {
				if (!checkLoggedIn()) {
					this.customTemplates = []
					return
				}
				try {
					const res = await getWorkoutTemplates()
					this.customTemplates = res?.data || []
				} catch (e) {}
			},
			async loadMore() {
				if (this.loading || this.workoutList.length >= this.total) return
				this.page++
				await this.load(false)
			},
			async load(force = false) {
				if (!force && this.loading) return
				if (!checkLoggedIn()) { this.loading = false; return }
				const seq = (this._loadSeq || 0) + 1
				this._loadSeq = seq
				this.loading = true
				try {
					const category = this.currentTab === 0 ? '' : this.tabList[this.currentTab].name
					const res = await getWorkouts({ category, page: this.page, page_size: this.pageSize })
					if (seq !== this._loadSeq) return
					const list = res.data || []
					if (this.page === 1) this.workoutList = list
					else this.workoutList = [...this.workoutList, ...list]
					this.total = res.total || 0
				} catch (e) {}
				if (seq === this._loadSeq) {
					this.loading = false
				}
			},
			changeTab(index) {
				this.currentTab = index
				this.page = 1
				this.workoutList = []
				this.load(true)
			},
			startBlankWorkout() {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/workout/add' })
			},
			startFromRoutine(routine) {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/workout/add?routine=' + routine.id })
			},
			startFromCustomTemplate(tpl) {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/workout/add?templateId=' + tpl.id })
			},
			openCreateTemplate() {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.editingTemplate = null
				this.showTplEditor = true
			},
			openEditTemplate(tpl) {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.editingTemplate = tpl
				this.showTplEditor = true
			},
			openCloneRoutine(routine) {
				if (!checkLoggedIn()) { requireLogin(); return }
				this.editingTemplate = {
					id: 0,
					name: routine.title + '（自定义）',
					description: routine.subtitle || '',
					routineExerciseNames: routine.exerciseNames || []
				}
				this.showTplEditor = true
			},
			confirmDeleteTemplate(tpl) {
				uni.showModal({
					title: '删除模板',
					content: `确认删除自定义模板「${tpl.name}」？`,
					success: async (res) => {
						if (res.confirm) {
							try {
								await deleteWorkoutTemplate(tpl.id)
								uni.showToast({ title: '已删除', icon: 'success' })
								this.loadTemplates()
							} catch (e) {}
						}
					}
				})
			},
			goToDetail(date) {
				if (!checkLoggedIn()) { requireLogin(); return }
				uni.navigateTo({ url: '/pages/workout/detail?date=' + date })
			}
		}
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

.top-safe-header {
	position: fixed;
	top: 0;
	left: 0;
	right: 0;
	z-index: 80;
	display: flex;
	align-items: center;
	padding-left: $spacing-lg;
	padding-right: 210rpx;
	background: rgba(242, 242, 247, 0.88);
	backdrop-filter: blur(22px);
	-webkit-backdrop-filter: blur(22px);
	border-bottom: 0.5rpx solid rgba(60, 60, 67, 0.08);
	box-sizing: border-box;
}

@media (prefers-color-scheme: dark) {
	.top-safe-header {
		background: rgba(0, 0, 0, 0.85);
		border-bottom-color: rgba(255, 255, 255, 0.08);
	}
}

/* #ifdef H5 */
@media (min-width: 900px) {
	.top-safe-header {
		left: 248px;
		padding-left: 32px;
		padding-right: 32px;
	}
}
/* #endif */

.safe-header-title {
	font-size: 38rpx;
	font-weight: 700;
	color: $color-label;
	letter-spacing: -0.5rpx;
}

.page-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;

	.page-title { @include page-title; }
	.header-pill {
		display: inline-flex;
		align-items: center;
		gap: 8rpx;
		padding: 10rpx 22rpx;
		border-radius: $radius-full;
		background: var(--accent-tint);
		@include press-effect;
	}
	.header-action {
		font-size: $font-footnote;
		color: var(--accent-text);
		font-weight: 600;
	}
}

// --- Active Draft Resume Banner ---
.resume-banner {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-sm;
	background: var(--accent-fill);
	color: #ffffff;
	padding: $spacing-md $spacing-lg;
	border-radius: $radius-lg;
	margin-bottom: $spacing-md;
	box-shadow: 0 8rpx 24rpx rgba(0, 98, 206, 0.25);
	@include press-effect;

	.resume-left {
		display: flex;
		align-items: center;
		gap: $spacing-sm;
		min-width: 0;
	}
	.resume-dot {
		width: 16rpx;
		height: 16rpx;
		border-radius: 50%;
		background: #34C759;
		box-shadow: 0 0 0 6rpx rgba(52, 199, 89, 0.32);
		flex-shrink: 0;
	}
	.resume-title {
		display: block;
		font-size: $font-subhead;
		font-weight: 600;
		color: #ffffff;
	}
	.resume-sub {
		display: block;
		font-size: $font-caption1;
		color: rgba(255, 255, 255, 0.85);
		margin-top: 2rpx;
	}
	.resume-actions {
		display: flex;
		align-items: center;
		gap: $spacing-sm;
		flex-shrink: 0;
	}
	.resume-discard {
		font-size: $font-caption1;
		color: rgba(255, 255, 255, 0.82);
		padding: 8rpx 12rpx;
	}
	.resume-go {
		background: rgba(255, 255, 255, 0.22);
		padding: 10rpx 22rpx;
		border-radius: $radius-full;
		text {
			font-size: $font-caption1;
			font-weight: 600;
			color: #ffffff;
		}
	}
}

// --- Calendar Card ---
.calendar-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-md;
}

.cal-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: $spacing-md;
}

.cal-title-row {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.cal-month {
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
}

.cal-stat {
	font-size: $font-caption2;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 4rpx 14rpx;
	border-radius: $radius-full;
	font-weight: 600;
}

.cal-controls {
	display: flex;
	align-items: center;
	gap: $spacing-xs;
}

.cal-nav-btn {
	font-size: 32rpx;
	color: $color-label-secondary;
	padding: 4rpx 14rpx;
	font-weight: 500;
}

.cal-toggle {
	font-size: $font-caption1;
	color: var(--accent-text);
	font-weight: 600;
	padding: 6rpx 12rpx;
}

.cal-week-grid {
	display: grid;
	grid-template-columns: repeat(7, 1fr);
	gap: 6rpx;
}

.cal-week-cell, .cal-month-cell {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	padding: 8rpx 0;
	border-radius: $radius-md;

	&.future { opacity: 0.35; }
}

.cal-wk-label {
	font-size: $font-caption2;
	color: $color-label-quaternary;
	margin-bottom: 8rpx;
}

.cal-day-num-wrap {
	width: 56rpx;
	height: 56rpx;
	border-radius: 50%;
	display: flex;
	align-items: center;
	justify-content: center;
}

.cal-week-cell.today .cal-day-num-wrap,
.cal-month-cell.today .cal-day-num-wrap {
	background: var(--accent-fill);
	.cal-day-num { color: #ffffff; font-weight: 700; }
}

.cal-week-cell.trained:not(.today) .cal-day-num-wrap,
.cal-month-cell.trained:not(.today) .cal-day-num-wrap {
	background: var(--accent-tint);
	.cal-day-num { color: var(--accent-text); font-weight: 700; }
}

.cal-day-num {
	font-size: $font-footnote;
	font-weight: 500;
	color: $color-label;
}

.cal-dot {
	width: 10rpx;
	height: 10rpx;
	border-radius: 50%;
	margin-top: 6rpx;
	background: transparent;
	&.visible { background: var(--accent-fill); }
}

.cal-wk-head {
	display: grid;
	grid-template-columns: repeat(7, 1fr);
	margin-bottom: 6rpx;
	.cal-wk-head-item {
		text-align: center;
		font-size: $font-caption2;
		color: $color-label-quaternary;
	}
}

.cal-month-grid {
	display: grid;
	grid-template-columns: repeat(7, 1fr);
	row-gap: 4rpx;
}

// --- Hero Start Button ---
.start-hero-btn {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: $spacing-sm;
	height: 96rpx;
	border-radius: $radius-lg;
	background: var(--accent-fill);
	margin-bottom: $spacing-lg;
	box-shadow: 0 8rpx 20rpx rgba(0, 98, 206, 0.22);
	@include press-effect;

	.start-hero-text {
		font-size: $font-headline;
		font-weight: 600;
		color: #ffffff;
	}
}

// --- Section Heads ---
.section-head {
	display: flex;
	justify-content: space-between;
	align-items: baseline;
	margin-bottom: $spacing-sm;

	.section-title {
		font-size: $font-headline;
		font-weight: 700;
		color: $color-label;
	}
	.section-hint {
		font-size: $font-caption1;
		color: $color-label-quaternary;
	}
}

.history-head {
	margin-top: $spacing-lg;
}

// --- Templates Carousel ---
.tpl-scroll {
	width: 100%;
	white-space: nowrap;
}

.tpl-row {
	display: inline-flex;
	flex-wrap: nowrap;
	width: max-content;
	gap: $spacing-sm;
	padding-right: 12rpx;
	padding-bottom: 8rpx;
}

.tpl-card {
	width: 320rpx;
	@include card;
	padding: $spacing-md $spacing-lg;
	display: inline-flex;
	flex-direction: column;
	justify-content: space-between;
	white-space: normal;
	vertical-align: top;
	@include press-effect;

	&.custom {
		border: 1.5rpx solid var(--accent-tint);
	}
}

.tpl-card-top {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: 10rpx;
}

.tpl-badge {
	font-size: 20rpx;
	font-weight: 600;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 4rpx 12rpx;
	border-radius: $radius-full;

	&.builtin {
		color: $color-label-tertiary;
		background: $color-fill;
	}
}

.tpl-del {
	font-size: $font-caption1;
	color: $color-label-quaternary;
	padding: 4rpx 8rpx;
}

.tpl-name {
	display: block;
	font-size: $font-subhead;
	font-weight: 700;
	color: $color-label;
	margin-bottom: 6rpx;
}

.tpl-sub {
	display: block;
	font-size: $font-caption2;
	color: $color-label-tertiary;
	line-height: 1.4;
	min-height: 60rpx;
}

.tpl-footer {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-top: $spacing-sm;
	padding-top: $spacing-xs;
	border-top: 0.5rpx solid $color-separator;
}

.tpl-count {
	font-size: $font-caption2;
	color: $color-label-quaternary;
}

.tpl-go {
	font-size: $font-caption1;
	font-weight: 600;
	color: var(--accent-text);
}

// --- Filter Pills ---
.filter-scroll {
	width: 100%;
	white-space: nowrap;
	margin-bottom: $spacing-md;
}

.filter-bar {
	display: inline-flex;
	flex-wrap: nowrap;
	width: max-content;
	gap: $spacing-xs;
	padding: 4rpx 0;
}

.filter-pill {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	white-space: nowrap;
	padding: 12rpx 28rpx;
	border-radius: $radius-full;
	font-size: $font-footnote;
	font-weight: 500;
	line-height: 1.25;
	color: $color-label-tertiary;
	background: $color-bg-elevated;
	transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);

	&.active {
		background: var(--accent-fill);
		color: #ffffff;
		font-weight: 600;
	}
	&:active { transform: scale(0.95); }
}

// --- Day Cards ---
.day-card {
	@include card;
	padding: $spacing-lg $spacing-xl;
	margin-bottom: $spacing-sm;
	@include press-effect;

	.day-header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		margin-bottom: $spacing-sm;
	}

	.day-date-wrap {
		display: flex;
		flex-direction: column;
		gap: 4rpx;
	}

	.day-title {
		font-size: $font-headline;
		font-weight: 700;
		color: $color-label;
	}

	.day-date {
		font-size: $font-caption1;
		color: $color-label-quaternary;
	}

	.sf-chevron {
		font-size: 36rpx;
		color: $color-separator-opaque;
		font-weight: 300;
		line-height: 1;
	}

	.day-metrics {
		display: flex;
		flex-wrap: wrap;
		gap: 10rpx;
		margin-bottom: $spacing-md;
	}

	.metric-chip {
		display: inline-flex;
		align-items: center;
		gap: 6rpx;
		background: var(--accent-tint);
		padding: 6rpx 16rpx;
		border-radius: $radius-full;

		.metric-text {
			font-size: $font-caption2;
			font-weight: 600;
			color: var(--accent-text);
		}
	}

	.day-tags {
		display: flex;
		flex-wrap: wrap;
		gap: $spacing-xs;
	}

	.exercise-tag {
		font-size: $font-caption1;
		color: $color-label-secondary;
		background: $color-fill;
		padding: 6rpx $spacing-md;
		border-radius: $radius-sm;
		font-weight: 500;
		font-variant-numeric: tabular-nums;
	}

	.exercise-more {
		font-size: $font-caption1;
		color: var(--accent-text);
		background: var(--accent-tint);
		padding: 6rpx $spacing-md;
		border-radius: $radius-sm;
		font-weight: 600;
	}
}

// --- Skeleton ---
.skeleton-card {
	@include card;
	padding: $spacing-lg $spacing-xl;
	margin-bottom: $spacing-sm;
}
.skeleton-header { display: flex; justify-content: space-between; margin-bottom: $spacing-md; }
.skeleton-line { height: 32rpx; border-radius: 8rpx; @include skeleton-shimmer; }
.skeleton-title { width: 180rpx; }
.skeleton-meta { width: 120rpx; }
.skeleton-tags { display: flex; gap: $spacing-xs; }
.skeleton-tag { width: 140rpx; height: 48rpx; border-radius: $radius-sm; @include skeleton-shimmer; }

.tpl-card-ops {
	display: flex;
	align-items: center;
	gap: 14rpx;
}

.tpl-edit {
	font-size: 22rpx;
	color: var(--accent-text);
	font-weight: 600;
}

.tpl-modal-mask {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.48);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 999;
	padding: $spacing-lg;
}

.tpl-modal-box {
	width: 100%;
	max-width: 640rpx;
	background: $color-bg-elevated;
	border-radius: $radius-xl;
	padding: $spacing-xl;
}

.tpl-modal-title {
	display: block;
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
	margin-bottom: $spacing-md;
}

.tpl-field {
	margin-bottom: $spacing-md;
}

.tpl-field-label {
	display: block;
	font-size: $font-caption1;
	color: $color-label-tertiary;
	margin-bottom: 8rpx;
	font-weight: 500;
}

.tpl-input {
	height: 76rpx;
	background: $color-fill;
	border-radius: $radius-md;
	padding: 0 $spacing-md;
	font-size: $font-subhead;
	color: $color-label;
}

.tpl-ex-scroll {
	max-height: 360rpx;
}

.tpl-ex-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
	padding: 14rpx 16rpx;
	background: $color-fill;
	border-radius: $radius-md;
	margin-bottom: 10rpx;
}

.tpl-ex-info {
	display: flex;
	flex-direction: column;
	min-width: 0;
	flex: 1;
}

.tpl-ex-name {
	font-size: $font-footnote;
	font-weight: 600;
	color: $color-label;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.tpl-ex-rest {
	font-size: 20rpx;
	color: $color-label-quaternary;
}

.tpl-ex-ctrl {
	display: flex;
	align-items: center;
	gap: 8rpx;
	flex-shrink: 0;
}

.tpl-step-btn {
	width: 44rpx;
	height: 44rpx;
	border-radius: 10rpx;
	background: $color-bg-elevated;
	color: $color-label;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: 24rpx;
	font-weight: 700;

	&.disabled { opacity: 0.25; }
}

.tpl-step-val {
	font-size: 22rpx;
	font-weight: 600;
	color: $color-label;
	min-width: 56rpx;
	text-align: center;
}

.tpl-ex-del {
	font-size: 24rpx;
	color: $color-red;
	padding: 0 6rpx;

	&.disabled { opacity: 0.25; }
}

.tpl-modal-actions {
	display: flex;
	gap: $spacing-sm;
	margin-top: $spacing-md;
}

.tpl-modal-btn {
	flex: 1;
	height: 82rpx;
	border-radius: $radius-md;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-subhead;
	font-weight: 600;

	&.cancel { background: $color-fill; color: $color-label-secondary; }
	&.confirm { background: var(--accent-fill); color: #ffffff; }
}

.empty {
	@include empty-state;
}

// --- Muscle Recovery Bar ---
.recovery-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-md;
}

.rec-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: 14rpx;
}

.rec-title {
	font-size: $font-subhead;
	font-weight: 700;
	color: $color-label;
}

.rec-sub {
	font-size: 20rpx;
	color: $color-label-quaternary;
}

.rec-grid {
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 12rpx;
}

.rec-item {
	background: $color-fill;
	border-radius: 16rpx;
	padding: 12rpx 14rpx;
	@include press-effect;
}

.rec-item-top {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: 8rpx;
}

.rec-name-wrap {
	display: flex;
	align-items: center;
	gap: 6rpx;
}

.rec-dot {
	width: 10rpx;
	height: 10rpx;
	border-radius: 50%;
}

.rec-name {
	font-size: 24rpx;
	font-weight: 700;
	color: $color-label;
}

.rec-pct {
	font-size: 20rpx;
	font-weight: 700;
	&.ready { color: $color-green; }
	&.recovering { color: #FF9500; }
	&.fatigued { color: #FA114F; }
}

.rec-bar {
	height: 8rpx;
	border-radius: 999rpx;
	background: rgba(128, 128, 128, 0.16);
	overflow: hidden;
	margin-bottom: 6rpx;
}

.rec-fill {
	height: 100%;
	border-radius: 999rpx;
}

.rec-ago {
	display: block;
	font-size: 18rpx;
	color: $color-label-tertiary;
}

// --- Weekly Workout Schedule ---
.schedule-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-md;
}

.sched-grid {
	display: grid;
	grid-template-columns: repeat(7, 1fr);
	gap: 8rpx;
}

.sched-cell {
	background: $color-fill;
	border-radius: 14rpx;
	padding: 10rpx 4rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	gap: 6rpx;
	border: 2rpx solid transparent;
	@include press-effect;

	&.today {
		border-color: var(--accent-fill);
	}
	&.assigned {
		background: var(--accent-tint);
		.sched-tag { color: var(--accent-text); font-weight: 700; }
	}
	&.rest {
		background: var(--green-tint);
		.sched-tag { color: $color-green; font-weight: 700; }
	}
}

.sched-day {
	font-size: 20rpx;
	color: $color-label-tertiary;
	font-weight: 500;
}

.sched-tag {
	font-size: 22rpx;
	color: $color-label-quaternary;
	font-weight: 600;
}

.sched-opt-scroll {
	max-height: 52vh;
	margin: $spacing-md 0;
}

.sched-opt-item {
	background: $color-fill;
	border-radius: 16rpx;
	padding: 18rpx 20rpx;
	margin-bottom: 10rpx;
	@include press-effect;

	.so-name {
		display: block;
		font-size: $font-subhead;
		font-weight: 600;
		color: $color-label;
		&.danger { color: $color-red; text-align: center; }
	}
	.so-sub {
		display: block;
		font-size: 22rpx;
		color: $color-label-tertiary;
		margin-top: 4rpx;
	}
}

.offline-banner {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 16rpx;
	background: var(--orange-tint);
	border: 1rpx solid rgba(255, 149, 0, 0.3);
	border-radius: $radius-lg;
	padding: 20rpx 22rpx;
	margin-bottom: $spacing-md;
}

.offline-left {
	display: flex;
	align-items: center;
	gap: 14rpx;
	min-width: 0;
	flex: 1;
}

.offline-dot {
	width: 16rpx;
	height: 16rpx;
	border-radius: 50%;
	background: #FF9500;
	flex-shrink: 0;
}

.offline-title {
	display: block;
	font-size: $font-subhead;
	font-weight: 700;
	color: $color-label;
}

.offline-sub {
	display: block;
	font-size: 22rpx;
	color: $color-label-secondary;
	margin-top: 2rpx;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.offline-btn {
	flex-shrink: 0;
	padding: 12rpx 22rpx;
	border-radius: 999rpx;
	background: #FF9500;
	@include press-effect;
	&.loading { opacity: 0.65; }
	text {
		font-size: 24rpx;
		font-weight: 700;
		color: #ffffff;
	}
}

.sched-preset-pill {
	padding: 8rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	@include press-effect;
	text {
		font-size: 22rpx;
		font-weight: 700;
		color: var(--accent-text);
	}
}

.create-tpl-pill {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 8rpx 20rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	@include press-effect;
	text {
		font-size: 22rpx;
		font-weight: 700;
		color: #ffffff;
	}
}

.split-filter-scroll {
	width: 100%;
	white-space: nowrap;
	margin-bottom: $spacing-sm;
}

.split-filter-bar {
	display: inline-flex;
	flex-wrap: nowrap;
	width: max-content;
	gap: 10rpx;
	padding: 2rpx 0;
}

.split-pill {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	white-space: nowrap;
	padding: 8rpx 22rpx;
	border-radius: 999rpx;
	background: $color-bg-elevated;
	color: $color-label-secondary;
	font-size: 23rpx;
	font-weight: 600;
	&.active {
		background: var(--accent-fill);
		color: #ffffff;
	}
}

.add-tpl-card {
	border: 1.5rpx dashed $color-separator-opaque;
	background: transparent;
	box-shadow: none;
	justify-content: center;
}

.add-tpl-inner {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	text-align: center;
	gap: 8rpx;
	padding: 14rpx 6rpx;
}

.add-tpl-icon {
	width: 68rpx;
	height: 68rpx;
	border-radius: 50%;
	background: var(--accent-tint);
	display: flex;
	align-items: center;
	justify-content: center;
}

.add-tpl-title {
	font-size: 26rpx;
	font-weight: 700;
	color: var(--accent-text);
}

.add-tpl-sub {
	font-size: 20rpx;
	color: $color-label-tertiary;
	line-height: 1.4;
}

.split-modal-sub {
	display: block;
	font-size: 22rpx;
	color: $color-label-tertiary;
	margin-top: 6rpx;
}

.sp-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 10rpx;
}

.sp-badge {
	padding: 3rpx 12rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 20rpx;
	font-weight: 700;
	flex-shrink: 0;
}
</style>
