<template>
	<view class="page">
		<TopSafeHeader title="训练">
			<template #right>
				<view class="header-plan-pill" @tap="goToPlan">
					<AppleIcon name="target" color="#0062CE" :size="26" />
					<text class="header-plan-text">训练计划</text>
				</view>
			</template>
		</TopSafeHeader>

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

		<!-- 高频开练主操作区：有今日排程直接一键开练，否则自由训练 + 轻引导 -->
		<view v-if="todaySchedule && todaySchedule.type !== 'rest'" class="hero-plan-wrap">
			<view class="today-hero-card" @tap="startTodaySchedule">
				<view class="thc-left">
					<text class="thc-eyebrow">今日训练计划</text>
					<text class="thc-title">{{ todaySchedule.title }}</text>
				</view>
				<view class="thc-cta">
					<AppleIcon name="play" color="#ffffff" :size="26" />
					<text>开练</text>
				</view>
			</view>
			<view class="hero-sub-actions">
				<view class="sub-action-btn" @tap="startBlankWorkout">
					<text>{{ activeDraft ? '开始新的自由训练' : '开始自由训练' }}</text>
				</view>
				<view class="sub-action-btn secondary" @tap="goToPlan">
					<text>换模板 / 排程 ›</text>
				</view>
			</view>
		</view>
		<view v-else class="hero-free-wrap">
			<view v-if="todaySchedule && todaySchedule.type === 'rest'" class="rest-notice" @tap="goToPlan">
				<view class="rn-left">
					<view class="rn-dot"></view>
					<text class="rn-text">今日排程：休息日（主动恢复）</text>
				</view>
				<text class="rn-link">调整 ›</text>
			</view>
			<view class="start-hero-btn" @tap="startBlankWorkout">
				<AppleIcon name="play" color="#ffffff" :size="30" />
				<text class="start-hero-text">{{ activeDraft ? '开始新的自由训练' : '开始自由训练' }}</text>
			</view>
			<view v-if="!todaySchedule" class="plan-guide-strip" @tap="goToPlan">
				<text class="pg-text">规划每周分化与 16 套全分化训练模板</text>
				<text class="pg-link">去设置 ›</text>
			</view>
		</view>

		<!-- 紧凑打卡日历（默认单行周视图，点「月历」展开） -->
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

		<!-- 肌群恢复状态（默认折叠为单行摘要，不抢占首屏） -->
		<view v-if="workoutList.length > 0" class="recovery-card">
			<view class="rec-header" @tap="expandRecovery = !expandRecovery">
				<view class="rec-header-left">
					<text class="rec-title">肌群恢复</text>
					<text class="rec-summary-pill">{{ recoverySummaryText }}</text>
				</view>
				<text class="rec-toggle">{{ expandRecovery ? '收起' : '详情' }}</text>
			</view>
			<view v-if="expandRecovery" class="rec-grid">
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

		<!-- 历史训练日志（直达第一屏） -->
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

		<!-- 按天历史卡片 -->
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
			<text class="empty-desc">{{ isGuest ? '登录同步训练数据与自定义模板，追踪渐进超负荷' : '点击上方按钮开始自由训练，或进入「训练计划」选用分化模板' }}</text>
			<view class="empty-btn" @tap="startBlankWorkout">
				<text>{{ isGuest ? '去登录' : '开始训练' }}</text>
			</view>
		</view>
	</view>
</template>

<script>
	import { getWorkouts, createWorkoutSession } from '../../api/workout'
	import { getProfile } from '../../api/user'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import { getPendingWorkoutSessions, syncPendingWorkoutSessions } from '../../utils/offlineSync'
	import {
		formatClock,
		formatDurationLabel,
		summarizeWorkoutDay,
		buildCalendarMonth,
		buildCurrentWeek,
		loadActiveDraft,
		clearActiveDraft,
		getDraftElapsedSeconds,
		computeMuscleRecovery,
		getTodaySchedulePlan
	} from '../../utils/workoutSession'
	import AppleIcon from '../../components/AppleIcon.vue'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'
	import { getShareAppMessage, getShareTimeline } from '../../utils/share'

	export default {
		components: { AppleIcon, TopSafeHeader },
		data() {
			const now = new Date()
			return {
				tabList: [
					{ name: '全部' }, { name: '胸部' }, { name: '背部' },
					{ name: '腿部' }, { name: '肩部' }, { name: '手臂' }, { name: '核心' }, { name: '有氧' }
				],
				currentTab: 0,
				workoutList: [],
				page: 1,
				pageSize: 60,
				total: 0,
				loading: false,
				// 日历与恢复折叠状态
				expandCalendar: false,
				expandRecovery: false,
				calYear: now.getFullYear(),
				calMonth: now.getMonth(),
				// 进行中草稿恢复条
				activeDraft: null,
				draftClock: '00:00',
				draftTimer: null,
				// 今日排程摘要
				rawSchedule: '',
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
			isGuest() {
				return !checkLoggedIn()
			},
			todaySchedule() {
				return getTodaySchedulePlan(this.rawSchedule)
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
			recoverySummaryText() {
				const list = this.muscleRecoveryList || []
				const fatigued = list.filter(m => m.status !== 'ready')
				if (fatigued.length === 0) return '各肌群均已恢复就绪'
				return fatigued.slice(0, 3).map(m => `${m.short} ${m.percent}%`).join(' · ')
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
			filterByMuscle(catKey) {
				const idx = this.tabList.findIndex(t => t.name === catKey)
				if (idx >= 0) this.changeTab(idx)
			},
			goToPlan() {
				uni.navigateTo({ url: '/pages/workout/plan' })
			},
			startTodaySchedule() {
				const plan = this.todaySchedule
				if (!plan || plan.type === 'rest') {
					this.goToPlan()
					return
				}
				if (!checkLoggedIn()) { requireLogin(); return }
				if (plan.type === 'custom' && plan.id) {
					uni.navigateTo({ url: '/pages/workout/add?templateId=' + plan.id })
				} else if (plan.id) {
					uni.navigateTo({ url: '/pages/workout/add?routine=' + plan.id })
				} else {
					uni.navigateTo({ url: '/pages/workout/add' })
				}
			},
			async loadWorkoutSchedule() {
				if (!checkLoggedIn()) { this.rawSchedule = ''; return }
				try {
					const res = await getProfile()
					this.rawSchedule = res?.data?.workout_schedule || ''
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
				await Promise.all([this.load(), this.loadWorkoutSchedule()])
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

.header-plan-pill {
	display: inline-flex;
	align-items: center;
	gap: 8rpx;
	padding: 10rpx 20rpx;
	border-radius: $radius-full;
	background: var(--accent-tint);
	@include press-effect;

	.header-plan-text {
		font-size: $font-caption1;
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

// --- Offline Sync Banner ---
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

// --- Hero Plan / Start Area ---
.hero-plan-wrap, .hero-free-wrap {
	margin-bottom: $spacing-md;
}

.today-hero-card {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: $spacing-md;
	background: var(--accent-fill);
	border-radius: $radius-xl;
	padding: $spacing-lg $spacing-xl;
	box-shadow: 0 8rpx 22rpx rgba(0, 98, 206, 0.22);
	@include press-effect;

	.thc-left {
		flex: 1;
		min-width: 0;
	}
	.thc-eyebrow {
		display: block;
		font-size: $font-caption2;
		color: rgba(255, 255, 255, 0.8);
		font-weight: 600;
	}
	.thc-title {
		display: block;
		font-size: $font-title3;
		font-weight: 700;
		color: #ffffff;
		margin-top: 4rpx;
	}
	.thc-cta {
		display: inline-flex;
		align-items: center;
		gap: 8rpx;
		padding: 14rpx 28rpx;
		border-radius: $radius-full;
		background: rgba(255, 255, 255, 0.22);
		flex-shrink: 0;
		text {
			font-size: $font-subhead;
			font-weight: 700;
			color: #ffffff;
		}
	}
}

.hero-sub-actions {
	display: flex;
	gap: $spacing-sm;
	margin-top: $spacing-sm;
}

.sub-action-btn {
	flex: 1;
	@include card;
	padding: 20rpx 16rpx;
	text-align: center;
	@include press-effect;

	text {
		font-size: $font-footnote;
		font-weight: 600;
		color: $color-label;
	}
	&.secondary text {
		color: var(--accent-text);
	}
}

.rest-notice {
	@include card;
	padding: 18rpx $spacing-lg;
	margin-bottom: $spacing-sm;
	display: flex;
	align-items: center;
	justify-content: space-between;
	@include press-effect;

	.rn-left {
		display: flex;
		align-items: center;
		gap: 10rpx;
	}
	.rn-dot {
		width: 12rpx;
		height: 12rpx;
		border-radius: 50%;
		background: $color-green;
	}
	.rn-text {
		font-size: $font-footnote;
		font-weight: 600;
		color: $color-label;
	}
	.rn-link {
		font-size: $font-footnote;
		color: var(--accent-text);
		font-weight: 600;
	}
}

.start-hero-btn {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: $spacing-sm;
	height: 96rpx;
	border-radius: $radius-lg;
	background: var(--accent-fill);
	box-shadow: 0 8rpx 20rpx rgba(0, 98, 206, 0.22);
	@include press-effect;

	.start-hero-text {
		font-size: $font-headline;
		font-weight: 600;
		color: #ffffff;
	}
}

.plan-guide-strip {
	margin-top: $spacing-sm;
	@include card;
	padding: 18rpx $spacing-lg;
	display: flex;
	align-items: center;
	justify-content: space-between;
	@include press-effect;

	.pg-text {
		font-size: $font-caption1;
		color: $color-label-secondary;
	}
	.pg-link {
		font-size: $font-caption1;
		font-weight: 600;
		color: var(--accent-text);
		flex-shrink: 0;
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
	margin-bottom: $spacing-sm;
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
	padding: 6rpx 0;
	border-radius: $radius-md;
	&.future { opacity: 0.35; }
}
.cal-wk-label {
	font-size: $font-caption2;
	color: $color-label-quaternary;
	margin-bottom: 6rpx;
}
.cal-day-num-wrap {
	width: 52rpx;
	height: 52rpx;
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
	margin-top: 4rpx;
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

// --- Collapsible Muscle Recovery Card ---
.recovery-card {
	@include card;
	padding: $spacing-md $spacing-lg;
	margin-bottom: $spacing-md;
}
.rec-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	gap: $spacing-sm;
}
.rec-header-left {
	display: flex;
	align-items: center;
	gap: 12rpx;
	min-width: 0;
	flex: 1;
}
.rec-title {
	font-size: $font-subhead;
	font-weight: 700;
	color: $color-label;
	flex-shrink: 0;
}
.rec-summary-pill {
	font-size: 21rpx;
	color: $color-label-secondary;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}
.rec-toggle {
	font-size: $font-caption1;
	color: var(--accent-text);
	font-weight: 600;
	flex-shrink: 0;
}
.rec-grid {
	margin-top: 14rpx;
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
	margin-top: $spacing-xs;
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

.empty {
	@include empty-state;
}
</style>
