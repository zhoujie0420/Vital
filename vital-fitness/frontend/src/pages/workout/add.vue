<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<!-- 顶部导航 -->
		<view class="nav-bar">
			<text class="nav-back" @tap="confirmGoBack">‹ 返回</text>
			<text class="nav-title">{{ sessionTitle }}</text>
			<view class="nav-timer-pill" :class="{ paused: !sessionRunning }" @tap="toggleSessionTimer">
				<AppleIcon :name="sessionRunning ? 'pause' : 'play'" color="#0062CE" :size="22" />
				<text class="nav-timer-text tabular-nums">{{ formatClock(elapsedSeconds) }}</text>
			</view>
		</view>

		<!-- 实时训练总览栏：时长 / 容量 / 日期补记 -->
		<view class="session-banner">
			<view class="banner-stats">
				<view class="bs-item">
					<text class="bs-val tabular-nums">{{ formatClock(elapsedSeconds) }}</text>
					<text class="bs-label">训练时长</text>
				</view>
				<view class="bs-divider"></view>
				<view class="bs-item">
					<text class="bs-val tabular-nums">{{ sessionStats.doneSets }}/{{ sessionStats.validSets }}</text>
					<text class="bs-label">完成组数</text>
				</view>
				<view class="bs-divider"></view>
				<view class="bs-item">
					<text class="bs-val tabular-nums">{{ sessionStats.totalVolume }}</text>
					<text class="bs-label">容量 (kg)</text>
				</view>
			</view>

			<view class="banner-meta-row">
				<picker mode="date" :value="workoutDate" @change="onDateChange">
					<view class="meta-chip">
						<AppleIcon name="calendar" color="#0062CE" :size="24" />
						<text class="meta-chip-text">{{ workoutDate === todayStr ? '今天' : workoutDate }}</text>
					</view>
				</picker>
				<view class="meta-chip" @tap="openExercisePicker">
					<AppleIcon name="plus" color="#0062CE" :size="24" />
					<text class="meta-chip-text">添加动作</text>
				</view>
			</view>
		</view>

		<!-- 快捷分化模板（尚未添加动作时展示，一键开启整套训练） -->
		<view class="card" v-if="sessionItems.length === 0">
			<text class="card-label">快捷开启训练模板</text>
			<view class="routine-list">
				<view v-for="rt in routines" :key="rt.id" class="routine-row" @tap="applyRoutine(rt)">
					<view class="rt-info">
						<text class="rt-title">{{ rt.title }}</text>
						<text class="rt-sub">{{ rt.subtitle }}</text>
					</view>
					<AppleIcon name="chevron-right" color="#8E8E93" :size="28" />
				</view>
			</view>
		</view>

		<!-- 本次训练动作列表（多动作串联） -->
		<view v-for="(item, exIdx) in sessionItems" :key="item.uid" class="card exercise-card">
			<view class="exercise-header">
				<view class="exercise-title-wrap">
					<text class="exercise-title">{{ item.exercise.name }}</text>
					<text class="exercise-cat">{{ item.exercise.category }}</text>
				</view>
				<view class="exercise-head-actions">
					<text v-if="item.lastSets.length > 0" class="copy-prev-btn" @tap="applyLastSets(exIdx)">沿用上次</text>
					<text class="remove-ex-btn" @tap="removeExercise(exIdx)">移除</text>
				</view>
			</view>

			<!-- 历史 PR 摘要栏 -->
			<view v-if="item.history && item.history.total_sessions > 0" class="pr-bar">
				<view class="pr-item">
					<text class="pr-val tabular-nums">{{ item.history.max_weight > 0 ? item.history.max_weight + 'kg' : '自重' }}</text>
					<text class="pr-label">历史最高</text>
				</view>
				<view class="pr-divider"></view>
				<view class="pr-item">
					<text class="pr-val tabular-nums">{{ item.history.estimated_1rm > 0 ? item.history.estimated_1rm + 'kg' : item.history.max_reps + '次' }}</text>
					<text class="pr-label">{{ item.history.estimated_1rm > 0 ? '预估 1RM' : '单组最多' }}</text>
				</view>
				<view class="pr-divider"></view>
				<view class="pr-item">
					<text class="pr-val tabular-nums">{{ item.history.total_sessions }}</text>
					<text class="pr-label">历史次数</text>
				</view>
			</view>

			<!-- 表头 -->
			<view class="set-table-header">
				<text class="col-set">组</text>
				<text class="col-prev">上次</text>
				<text class="col-weight">重量(kg)</text>
				<text class="col-reps">次数</text>
				<text class="col-action">完成</text>
			</view>

			<!-- 逐组记录 -->
			<view v-for="(set, sIdx) in item.sets" :key="sIdx" class="set-row" :class="{ done: set.done }">
				<view class="col-set" @tap="removeSet(exIdx, sIdx)">
					<text class="set-num">{{ sIdx + 1 }}</text>
				</view>
				<text class="col-prev set-prev tabular-nums" @tap="fillFromPrev(exIdx, sIdx)">{{ formatPrevSet(item, sIdx) }}</text>
				<view class="col-weight">
					<input type="digit" v-model="set.weight" class="set-input" placeholder="0"
						:class="{ filled: set.weight !== '' }" />
				</view>
				<view class="col-reps">
					<input type="number" v-model="set.reps" class="set-input" placeholder="0"
						:class="{ filled: set.reps !== '' }" />
				</view>
				<view class="col-action">
					<view class="check-btn" :class="{ checked: set.done }" @tap="toggleSetDone(exIdx, sIdx)">
						<text class="check-icon">✓</text>
					</view>
				</view>
			</view>

			<view class="set-footer-row">
				<text class="set-hint">重量 0 或留空为自重；点组号可删；勾选完成自动倒计时</text>
			</view>

			<view class="add-set-btn" @tap="addSet(exIdx)">
				<text class="add-set-text">+ 添加一组</text>
			</view>
		</view>

		<!-- 继续添加动作 + 备注 -->
		<view class="add-more-btn" @tap="openExercisePicker">
			<AppleIcon name="plus" color="#0062CE" :size="28" />
			<text class="add-more-text">{{ sessionItems.length > 0 ? '添加下一个动作' : '从动作库选择动作' }}</text>
		</view>

		<view class="card" v-if="sessionItems.length > 0">
			<view class="rest-header">
				<view class="rest-title-row">
					<AppleIcon name="timer" color="#0062CE" :size="28" />
					<text class="card-label rest-label">默认组间休息</text>
				</view>
				<text class="rest-target-hint tabular-nums">{{ restDefault }} 秒</text>
			</view>
			<view class="rest-controls">
				<view v-for="sec in [60, 90, 120, 180]" :key="sec" class="rest-pill"
					:class="{ active: restDefault === sec }" @tap="setDefaultRest(sec)">
					<text>{{ sec }}s</text>
				</view>
			</view>
			<view class="notes-wrap">
				<input v-model="sessionNotes" class="notes-input" placeholder="本次训练总结或感受备注（可选）" />
			</view>
		</view>

		<!-- 悬浮 Liquid Glass 组间休息倒计时条 -->
		<view class="rest-float-bar" v-if="restRunning || restRemaining > 0">
			<view class="rf-left">
				<AppleIcon name="timer" color="#0062CE" :size="30" />
				<view class="rf-info">
					<text class="rf-title">组间休息中</text>
					<text class="rf-time tabular-nums">{{ formatClock(restRemaining) }}</text>
				</view>
			</view>
			<view class="rf-actions">
				<text class="rf-btn" @tap="adjustRest(-15)">-15s</text>
				<text class="rf-btn" @tap="adjustRest(15)">+15s</text>
				<text class="rf-btn rf-skip" @tap="stopRestTimer">跳过</text>
			</view>
		</view>

		<!-- 底部保存栏 -->
		<view class="bottom-action" v-if="sessionItems.length > 0">
			<view class="save-btn" :class="{ loading: saving }" @tap="finishWorkout">
				<text>{{ saving ? '正在生成战报...' : '结束并保存训练' }}</text>
			</view>
		</view>

		<!-- 选择动作 / 新建自定义动作弹窗 -->
		<view class="mask" v-if="showPicker" @tap="showPicker = false"></view>
		<view class="picker-sheet" v-if="showPicker">
			<view class="sheet-handle"></view>
			<view class="sheet-top-row">
				<text class="sheet-title">选择训练动作</text>
				<text class="sheet-link" @tap="showCreateEx = !showCreateEx">{{ showCreateEx ? '返回列表' : '+ 自定义动作' }}</text>
			</view>

			<!-- 自定义动作表单 -->
			<view v-if="showCreateEx" class="create-ex-form">
				<view class="sheet-field">
					<text class="sheet-label">动作名称</text>
					<view class="sheet-input-wrap">
						<input v-model="customEx.name" class="sheet-input" placeholder="如：龙门架夹胸、哈克深蹲" />
					</view>
				</view>
				<view class="sheet-field">
					<text class="sheet-label">所属部位</text>
					<view class="cat-grid">
						<text v-for="cat in exerciseCats" :key="cat" class="cat-pill"
							:class="{ active: customEx.category === cat }" @tap="customEx.category = cat">
							{{ cat }}
						</text>
					</view>
				</view>
				<view class="save-btn" @tap="submitCustomExercise">
					<text>创建并加入本次训练</text>
				</view>
			</view>

			<!-- 动作库搜索与列表 -->
			<view v-else>
				<view class="search-bar">
					<AppleIcon name="search" color="#8E8E93" :size="26" />
					<input v-model="searchKeyword" class="search-input" placeholder="搜索动作名称" />
				</view>

				<scroll-view scroll-x class="cat-scroll" :show-scrollbar="false">
					<view class="cat-bar">
						<text v-for="cat in categories" :key="cat" class="cat-pill"
							:class="{ active: currentCategory === cat }" @tap="currentCategory = cat">
							{{ cat }}
						</text>
					</view>
				</scroll-view>

				<scroll-view scroll-y class="picker-list">
					<view v-for="ex in filteredExercises" :key="ex.id" class="picker-row" @tap="addExerciseToSession(ex)">
						<view class="picker-row-info">
							<text class="picker-row-name">{{ ex.name }}</text>
							<text class="picker-row-cat">{{ ex.category }}</text>
						</view>
						<text class="picker-row-add">+ 加入</text>
					</view>
					<view v-if="filteredExercises.length === 0" class="picker-empty">
						<text class="picker-empty-text">没找到该动作？点右上角「+ 自定义动作」添加</text>
					</view>
				</scroll-view>
			</view>
		</view>

		<!-- 训练完成战报弹窗 -->
		<view class="mask" v-if="sessionSummary"></view>
		<view class="summary-modal" v-if="sessionSummary">
			<view class="summary-badge">
				<AppleIcon name="trophy" color="#ffffff" :size="40" />
			</view>
			<text class="summary-title">训练完成</text>
			<text class="summary-sub">{{ sessionSummary.session_title }} · {{ String(sessionSummary.workout_date || '').slice(0, 10) }}</text>

			<view class="summary-grid">
				<view class="sg-cell">
					<text class="sg-val tabular-nums">{{ formatDurationLabel(sessionSummary.duration_seconds) }}</text>
					<text class="sg-label">总时长</text>
				</view>
				<view class="sg-cell">
					<text class="sg-val tabular-nums">{{ sessionSummary.total_volume }} kg</text>
					<text class="sg-label">总容量</text>
				</view>
				<view class="sg-cell">
					<text class="sg-val tabular-nums">{{ sessionSummary.exercise_count }} 个</text>
					<text class="sg-label">完成动作</text>
				</view>
				<view class="sg-cell">
					<text class="sg-val tabular-nums">{{ sessionSummary.total_sets }} 组</text>
					<text class="sg-label">总组数</text>
				</view>
			</view>

			<view v-if="sessionSummary.new_prs && sessionSummary.new_prs.length > 0" class="pr-summary-box">
				<text class="pr-summary-head">突破个人纪录 (PR)</text>
				<view v-for="(pr, idx) in sessionSummary.new_prs" :key="idx" class="pr-summary-row">
					<text class="psr-name">{{ pr.exercise_name }}</text>
					<text class="psr-val tabular-nums">{{ pr.weight > 0 ? `${pr.weight}kg × ${pr.reps}` : `自重 × ${pr.reps}` }}</text>
				</view>
			</view>

			<view class="summary-actions">
				<view class="btn-secondary" @tap="copySummaryText">
					<AppleIcon name="copy" color="#0062CE" :size="26" />
					<text class="btn-sec-text">复制战报</text>
				</view>
				<view class="btn-primary-done" @tap="closeSummaryAndBack">
					<text class="btn-done-text">完成</text>
				</view>
			</view>
		</view>
	</view>
</template>

<script setup>
	import { ref, computed, onMounted, onUnmounted } from 'vue'
	import { getExercises, createExercise, createWorkoutSession, getExerciseHistory } from '../../api/workout'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import {
		WORKOUT_ROUTINES,
		formatClock,
		formatDurationLabel,
		computeSessionStats,
		buildWorkoutReportText
	} from '../../utils/workoutSession'
	import AppleIcon from '../../components/AppleIcon.vue'

	const topPadding = computed(() => {
		const app = getApp()
		return (app.globalData?.customBarHeight || 88) + 8
	})

	const pad = (n) => String(n).padStart(2, '0')
	const nowDate = new Date()
	const todayStr = `${nowDate.getFullYear()}-${pad(nowDate.getMonth() + 1)}-${pad(nowDate.getDate())}`

	const routines = WORKOUT_ROUTINES
	const categories = ['全部', '胸部', '背部', '腿部', '肩部', '手臂', '核心']
	const exerciseCats = ['胸部', '背部', '腿部', '肩部', '手臂', '核心']

	const sessionTitle = ref('记录训练')
	const workoutDate = ref(todayStr)
	const sessionNotes = ref('')
	const exercises = ref([])
	const sessionItems = ref([])
	const saving = ref(false)
	const sessionSummary = ref(null)

	// 动作选择器与自定义动作
	const showPicker = ref(false)
	const showCreateEx = ref(false)
	const searchKeyword = ref('')
	const currentCategory = ref('全部')
	const customEx = ref({ name: '', category: '胸部' })

	// 训练总时长计时器（基于时间戳防切后台漂移）
	const elapsedBase = ref(0)
	const sessionStartTs = ref(Date.now())
	const sessionRunning = ref(true)
	const tickNow = ref(Date.now())
	let sessionInterval = null

	const elapsedSeconds = computed(() => {
		if (!sessionRunning.value) return elapsedBase.value
		return elapsedBase.value + Math.max(0, Math.floor((tickNow.value - sessionStartTs.value) / 1000))
	})

	const toggleSessionTimer = () => {
		if (sessionRunning.value) {
			elapsedBase.value = elapsedSeconds.value
			sessionRunning.value = false
		} else {
			sessionStartTs.value = Date.now()
			tickNow.value = Date.now()
			sessionRunning.value = true
		}
	}

	// 组间休息倒计时
	const restDefault = ref(90)
	const restRemaining = ref(0)
	const restRunning = ref(false)
	let restEndTs = 0
	let restInterval = null

	const setDefaultRest = (sec) => {
		restDefault.value = sec
		if (restRunning.value) startRestTimer(sec)
	}

	const startRestTimer = (seconds) => {
		stopRestTimer()
		restEndTs = Date.now() + seconds * 1000
		restRemaining.value = seconds
		restRunning.value = true
		restInterval = setInterval(() => {
			const left = Math.ceil((restEndTs - Date.now()) / 1000)
			if (left > 0) {
				restRemaining.value = left
			} else {
				stopRestTimer()
				uni.showToast({ title: '休息结束，开始下一组！', icon: 'none' })
				// #ifdef MP-WEIXIN
				uni.vibrateShort && uni.vibrateShort()
				// #endif
			}
		}, 500)
	}

	const adjustRest = (delta) => {
		if (!restRunning.value) return
		restEndTs += delta * 1000
		const left = Math.ceil((restEndTs - Date.now()) / 1000)
		if (left <= 0) {
			stopRestTimer()
		} else {
			restRemaining.value = left
		}
	}

	const stopRestTimer = () => {
		if (restInterval) {
			clearInterval(restInterval)
			restInterval = null
		}
		restRunning.value = false
		restRemaining.value = 0
	}

	const sessionStats = computed(() => computeSessionStats(sessionItems.value))

	const filteredExercises = computed(() => {
		const kw = searchKeyword.value.trim().toLowerCase()
		return exercises.value.filter(ex => {
			const matchCat = currentCategory.value === '全部' || ex.category === currentCategory.value
			const matchKw = !kw || ex.name.toLowerCase().includes(kw)
			return matchCat && matchKw
		})
	})

	const onDateChange = (e) => {
		workoutDate.value = e.detail.value
	}

	const openExercisePicker = () => {
		showCreateEx.value = false
		showPicker.value = true
	}

	const addExerciseToSession = async (ex, closeSheet = true) => {
		const item = {
			uid: `${ex.id}_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
			exercise: ex,
			history: null,
			lastSets: [],
			sets: [
				{ weight: '', reps: '', done: false },
				{ weight: '', reps: '', done: false },
				{ weight: '', reps: '', done: false }
			]
		}
		sessionItems.value.push(item)
		if (closeSheet) showPicker.value = false

		if (!checkLoggedIn()) return
		try {
			const res = await getExerciseHistory(ex.id)
			const hist = res.data || null
			const target = sessionItems.value.find(i => i.uid === item.uid)
			if (!target || !hist) return
			target.history = hist
			target.lastSets = hist.last_sets || []
			if (target.lastSets.length > 0) {
				target.sets = target.lastSets.map(s => ({
					weight: s.weight > 0 ? String(s.weight) : '0',
					reps: String(s.reps),
					done: false
				}))
			}
		} catch (e) {}
	}

	const applyRoutine = async (routine) => {
		sessionTitle.value = routine.title
		if (routine.exerciseNames.length === 0) {
			openExercisePicker()
			return
		}
		const matched = routine.exerciseNames
			.map(name => exercises.value.find(ex => ex.name === name))
			.filter(Boolean)
		if (matched.length === 0) {
			openExercisePicker()
			return
		}
		for (const ex of matched) {
			await addExerciseToSession(ex, false)
		}
	}

	const removeExercise = (exIdx) => {
		sessionItems.value.splice(exIdx, 1)
	}

	const formatPrevSet = (item, sIdx) => {
		const prev = item.lastSets[sIdx]
		if (!prev) return '—'
		const w = prev.weight > 0 ? `${prev.weight}` : '自重'
		return `${w}×${prev.reps}`
	}

	const fillFromPrev = (exIdx, sIdx) => {
		const item = sessionItems.value[exIdx]
		const prev = item?.lastSets[sIdx]
		if (!prev) return
		item.sets[sIdx].weight = prev.weight > 0 ? String(prev.weight) : '0'
		item.sets[sIdx].reps = String(prev.reps)
	}

	const applyLastSets = (exIdx) => {
		const item = sessionItems.value[exIdx]
		if (!item || item.lastSets.length === 0) return
		item.sets = item.lastSets.map(s => ({
			weight: s.weight > 0 ? String(s.weight) : '0',
			reps: String(s.reps),
			done: false
		}))
		uni.showToast({ title: '已带入上次数据', icon: 'none' })
	}

	const addSet = (exIdx) => {
		const item = sessionItems.value[exIdx]
		const last = item.sets[item.sets.length - 1]
		item.sets.push({
			weight: last ? last.weight : '',
			reps: last ? last.reps : '',
			done: false
		})
	}

	const removeSet = (exIdx, sIdx) => {
		const item = sessionItems.value[exIdx]
		if (item.sets.length <= 1) return
		item.sets.splice(sIdx, 1)
	}

	const toggleSetDone = (exIdx, sIdx) => {
		const set = sessionItems.value[exIdx].sets[sIdx]
		const next = !set.done
		set.done = next
		if (next) {
			startRestTimer(restDefault.value)
		}
	}

	const submitCustomExercise = async () => {
		const name = customEx.value.name.trim()
		if (!name) {
			uni.showToast({ title: '请输入动作名称', icon: 'none' })
			return
		}
		if (!checkLoggedIn()) { requireLogin(); return }
		try {
			const res = await createExercise({ name, category: customEx.value.category })
			const created = res.data
			if (created) {
				exercises.value.unshift(created)
				await addExerciseToSession(created, true)
			}
			customEx.value.name = ''
			showCreateEx.value = false
			uni.showToast({ title: '已创建并加入', icon: 'success' })
		} catch (e) {}
	}

	const finishWorkout = async () => {
		if (!checkLoggedIn()) { requireLogin(); return }

		const payloadItems = []
		for (const item of sessionItems.value) {
			const validSets = item.sets
				.map(s => ({
					weight: s.weight === '' ? 0 : parseFloat(s.weight),
					reps: parseInt(s.reps, 10)
				}))
				.filter(s => !Number.isNaN(s.weight) && s.weight >= 0 && !Number.isNaN(s.reps) && s.reps > 0)
			if (validSets.length > 0) {
				payloadItems.push({
					exercise_id: item.exercise.id,
					set_details: validSets,
					rest_time: restDefault.value
				})
			}
		}

		if (payloadItems.length === 0) {
			uni.showToast({ title: '请至少填写一组有效次数', icon: 'none' })
			return
		}

		saving.value = true
		try {
			const durationSec = elapsedSeconds.value
			const isoDate = workoutDate.value === todayStr
				? new Date().toISOString()
				: new Date(`${workoutDate.value}T12:00:00`).toISOString()

			const res = await createWorkoutSession({
				session_title: sessionTitle.value === '记录训练' ? '自由训练' : sessionTitle.value,
				workout_date: isoDate,
				duration_seconds: durationSec,
				notes: sessionNotes.value.trim(),
				items: payloadItems
			})

			stopRestTimer()
			sessionRunning.value = false
			sessionSummary.value = res.data || null
		} catch (e) {} finally {
			saving.value = false
		}
	}

	const copySummaryText = () => {
		const text = buildWorkoutReportText(sessionSummary.value)
		uni.setClipboardData({
			data: text,
			success: () => uni.showToast({ title: '战报已复制', icon: 'success' })
		})
	}

	const closeSummaryAndBack = () => {
		sessionSummary.value = null
		uni.navigateBack()
	}

	const confirmGoBack = () => {
		if (sessionStats.value.validSets > 0 && !sessionSummary.value) {
			uni.showModal({
				title: '放弃本次训练？',
				content: '当前已填写的训练记录尚未保存，确定退出吗？',
				confirmText: '放弃退出',
				cancelText: '继续训练',
				success: (res) => {
					if (res.confirm) uni.navigateBack()
				}
			})
			return
		}
		uni.navigateBack()
	}

	onMounted(async () => {
		sessionInterval = setInterval(() => {
			if (sessionRunning.value) tickNow.value = Date.now()
		}, 1000)

		try {
			const res = await getExercises('')
			exercises.value = res.data || []
		} catch (e) {}
	})

	onUnmounted(() => {
		if (sessionInterval) clearInterval(sessionInterval)
		stopRestTimer()
	})
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-lg;
	padding-bottom: 240rpx;
	min-height: 100vh;
	background: var(--bg-grouped);
}

.nav-bar {
	@include nav-bar;
	.nav-back { font-size: $font-callout; color: var(--accent-text); font-weight: 500; min-width: 110rpx; }
	.nav-title { font-size: $font-headline; font-weight: 600; color: var(--label); }
	.nav-timer-pill {
		display: inline-flex;
		align-items: center;
		gap: 8rpx;
		padding: 10rpx $spacing-md;
		border-radius: $radius-full;
		background: var(--accent-tint);
		&.paused { background: var(--orange-tint); }
	}
	.nav-timer-text {
		font-size: $font-footnote;
		font-weight: 700;
		color: var(--accent-text);
	}
}

// --- Session Banner ---
.session-banner {
	@include card;
	margin-bottom: $spacing-md;
	padding: $spacing-lg;

	.banner-stats {
		display: flex;
		align-items: center;
		justify-content: space-around;
		margin-bottom: $spacing-md;
	}
	.bs-item { text-align: center; flex: 1; }
	.bs-val {
		display: block;
		font-size: $font-title3;
		font-weight: 700;
		color: var(--label);
	}
	.bs-label {
		display: block;
		font-size: $font-caption1;
		color: var(--label-2);
		margin-top: 2rpx;
	}
	.bs-divider { width: 1px; height: 40rpx; background: var(--separator); }

	.banner-meta-row {
		display: flex;
		gap: $spacing-sm;
		padding-top: $spacing-md;
		border-top: 0.5px solid var(--separator);
	}
	.meta-chip {
		display: inline-flex;
		align-items: center;
		gap: 8rpx;
		padding: 12rpx $spacing-md;
		border-radius: $radius-full;
		background: var(--fill-2);
		cursor: pointer;
		@include press-effect;
	}
	.meta-chip-text {
		font-size: $font-footnote;
		font-weight: 600;
		color: var(--accent-text);
	}
}

.card {
	@include card;
	margin-bottom: $spacing-md;
	.card-label { @include card-label; }
}

// --- Routines ---
.routine-list {
	.routine-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: $spacing-md 0;
		position: relative;
		cursor: pointer;
		@include press-effect;

		&::after {
			content: '';
			position: absolute;
			bottom: 0; left: 0; right: 0;
			height: 0.5px;
			background: var(--separator);
		}
		&:last-child::after { display: none; }
	}
	.rt-title { display: block; font-size: $font-body; font-weight: 600; color: var(--label); }
	.rt-sub { display: block; font-size: $font-footnote; color: var(--label-2); margin-top: 4rpx; }
}

// --- Exercise Card ---
.exercise-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;

	.exercise-title-wrap { display: flex; align-items: center; gap: $spacing-xs; flex: 1; }
	.exercise-title { font-size: $font-headline; font-weight: 700; color: var(--accent-text); }
	.exercise-cat {
		font-size: $font-caption2;
		color: var(--label-2);
		background: var(--fill-2);
		padding: 4rpx $spacing-sm;
		border-radius: $radius-sm;
	}
	.exercise-head-actions { display: flex; align-items: center; gap: $spacing-sm; }
	.copy-prev-btn {
		font-size: $font-caption1;
		color: var(--accent-text);
		font-weight: 600;
		padding: 6rpx $spacing-sm;
		background: var(--accent-tint);
		border-radius: $radius-full;
	}
	.remove-ex-btn { font-size: $font-caption1; color: var(--red); font-weight: 500; padding: 6rpx; }
}

.pr-bar {
	display: flex;
	align-items: center;
	justify-content: space-around;
	background: var(--fill-2);
	border-radius: $radius-sm;
	padding: $spacing-sm;
	margin-bottom: $spacing-md;

	.pr-item { text-align: center; flex: 1; }
	.pr-val { display: block; font-size: $font-subhead; font-weight: 700; color: var(--label); }
	.pr-label { display: block; font-size: $font-caption2; color: var(--label-2); }
	.pr-divider { width: 1px; height: 32rpx; background: var(--separator); }
}

.set-table-header {
	display: flex;
	align-items: center;
	padding-bottom: $spacing-xs;
	border-bottom: 0.5px solid var(--separator);
	text { font-size: $font-caption2; font-weight: 600; color: var(--label-2); }
}

.col-set { width: 56rpx; text-align: center; }
.col-prev { width: 120rpx; text-align: center; }
.col-weight { flex: 1; text-align: center; }
.col-reps { flex: 1; text-align: center; }
.col-action { width: 64rpx; text-align: center; }

.set-row {
	display: flex;
	align-items: center;
	padding: $spacing-xs 0;
	border-bottom: 0.5px solid var(--separator);
	&.done { background: var(--accent-tint); border-radius: $radius-sm; }
	&:last-of-type { border-bottom: none; }

	.set-num { font-size: $font-subhead; font-weight: 700; color: var(--label-2); }
	.set-prev { font-size: $font-caption1; color: var(--label-2); }
}

.set-input {
	width: 100%;
	height: 68rpx;
	background: var(--fill-2);
	border-radius: $radius-sm;
	text-align: center;
	font-size: $font-subhead;
	font-weight: 600;
	color: var(--label);
	margin: 0 6rpx;
	&.filled { background: var(--accent-tint); color: var(--accent-text); }
}

.check-btn {
	width: 52rpx;
	height: 52rpx;
	border-radius: 50%;
	border: 2px solid var(--separator-opaque);
	display: flex;
	align-items: center;
	justify-content: center;
	margin: 0 auto;
	.check-icon { font-size: $font-caption1; color: transparent; font-weight: 700; }
	&.checked {
		background: var(--accent-fill);
		border-color: var(--accent-fill);
		.check-icon { color: #ffffff; }
	}
}

.set-footer-row { padding-top: $spacing-xs; .set-hint { font-size: $font-caption2; color: var(--label-2); } }

.add-set-btn {
	padding: $spacing-sm 0 0;
	text-align: center;
	.add-set-text { font-size: $font-subhead; color: var(--accent-text); font-weight: 600; }
}

.add-more-btn {
	@include card;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: $spacing-xs;
	min-height: 92rpx;
	margin-bottom: $spacing-md;
	cursor: pointer;
	@include press-effect;
	.add-more-text { font-size: $font-body; color: var(--accent-text); font-weight: 600; }
}

// --- Rest Defaults & Notes ---
.rest-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-sm;
	.rest-title-row { display: flex; align-items: center; gap: 8rpx; }
	.rest-label { margin-bottom: 0; }
	.rest-target-hint { font-size: $font-footnote; color: var(--label-2); font-weight: 600; }
}

.rest-controls {
	display: flex;
	gap: $spacing-sm;
	margin-bottom: $spacing-md;
	.rest-pill {
		flex: 1;
		text-align: center;
		padding: $spacing-sm 0;
		border-radius: $radius-sm;
		background: var(--fill-2);
		font-size: $font-footnote;
		font-weight: 600;
		color: var(--label);
		&.active { background: var(--accent-fill); color: #ffffff; }
	}
}

.notes-wrap {
	@include input-field;
	.notes-input { flex: 1; font-size: $font-subhead; color: var(--label); }
}

// --- Floating Rest Timer (Liquid Glass functional layer) ---
.rest-float-bar {
	position: fixed;
	left: $spacing-lg;
	right: $spacing-lg;
	bottom: calc(144rpx + env(safe-area-inset-bottom));
	z-index: 35;
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: $spacing-sm $spacing-lg;
	border-radius: $radius-full;
	background: var(--glass-bg);
	backdrop-filter: blur(24px) saturate(180%);
	-webkit-backdrop-filter: blur(24px) saturate(180%);
	border: 0.5px solid var(--glass-outer-stroke);
	box-shadow: var(--shadow-float);

	.rf-left { display: flex; align-items: center; gap: $spacing-sm; }
	.rf-title { display: block; font-size: $font-caption2; color: var(--label-2); font-weight: 500; }
	.rf-time { display: block; font-size: $font-headline; font-weight: 700; color: var(--accent-text); line-height: 1.1; }
	.rf-actions { display: flex; align-items: center; gap: $spacing-xs; }
	.rf-btn {
		padding: 10rpx $spacing-sm;
		border-radius: $radius-full;
		background: var(--fill-2);
		font-size: $font-caption1;
		font-weight: 600;
		color: var(--label);
	}
	.rf-skip { background: var(--red-tint); color: var(--red); }
}

.bottom-action {
	@include bottom-action-bar;
	.save-btn { @include primary-button; }
}

// --- Picker Sheet & Summary Modal ---
.mask {
	position: fixed;
	inset: 0;
	background: rgba(0, 0, 0, 0.4);
	z-index: 100;
}

.picker-sheet {
	position: fixed;
	left: 0; right: 0; bottom: 0;
	z-index: 101;
	background: var(--bg-cell);
	border-radius: $radius-2xl $radius-2xl 0 0;
	padding: $spacing-sm $spacing-lg calc($spacing-xl + env(safe-area-inset-bottom));
	max-height: 78vh;

	.sheet-handle {
		width: 72rpx; height: 10rpx;
		border-radius: $radius-full;
		background: var(--label-4);
		margin: 0 auto $spacing-md;
	}
	.sheet-top-row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: $spacing-md;
	}
	.sheet-title { font-size: $font-title3; font-weight: 700; color: var(--label); }
	.sheet-link { font-size: $font-subhead; color: var(--accent-text); font-weight: 600; }
}

.search-bar {
	@include input-field;
	gap: $spacing-sm;
	margin-bottom: $spacing-md;
	.search-input { flex: 1; font-size: $font-subhead; color: var(--label); }
}

.cat-scroll {
	white-space: nowrap;
	margin-bottom: $spacing-md;
	.cat-bar { display: inline-flex; gap: $spacing-xs; }
}

.cat-grid {
	display: flex;
	flex-wrap: wrap;
	gap: $spacing-xs;
}

.cat-pill {
	display: inline-block;
	padding: 10rpx $spacing-md;
	border-radius: $radius-full;
	background: var(--fill-2);
	font-size: $font-footnote;
	color: var(--label);
	font-weight: 500;
	&.active { background: var(--accent-fill); color: #ffffff; }
}

.picker-list { max-height: 46vh; }
.picker-row {
	display: flex;
	justify-content: space-between;
	align-items: center;
	min-height: 92rpx;
	padding: $spacing-sm 0;
	border-bottom: 0.5px solid var(--separator);
	.picker-row-name { font-size: $font-body; font-weight: 500; color: var(--label); margin-right: $spacing-sm; }
	.picker-row-cat { font-size: $font-caption1; color: var(--label-2); }
	.picker-row-add { font-size: $font-subhead; color: var(--accent-text); font-weight: 600; }
}
.picker-empty { padding: $spacing-xl 0; text-align: center; .picker-empty-text { font-size: $font-footnote; color: var(--label-2); } }

.create-ex-form {
	.sheet-field { margin-bottom: $spacing-lg; }
	.sheet-label { display: block; font-size: $font-footnote; color: var(--label-2); margin-bottom: $spacing-xs; font-weight: 600; }
	.sheet-input-wrap { @include input-field; }
	.sheet-input { flex: 1; font-size: $font-body; color: var(--label); }
	.save-btn { @include primary-button; margin-top: $spacing-md; }
}

.summary-modal {
	position: fixed;
	left: $spacing-lg;
	right: $spacing-lg;
	top: 50%;
	transform: translateY(-50%);
	z-index: 105;
	background: var(--bg-cell);
	border-radius: $radius-2xl;
	padding: $spacing-xl;
	box-shadow: var(--shadow-float);
	max-width: 680rpx;
	margin: 0 auto;

	.summary-badge {
		width: 88rpx; height: 88rpx;
		border-radius: 24rpx;
		background: var(--accent-fill);
		display: flex; align-items: center; justify-content: center;
		margin: 0 auto $spacing-md;
	}
	.summary-title { display: block; text-align: center; font-size: $font-title2; font-weight: 700; color: var(--label); }
	.summary-sub { display: block; text-align: center; font-size: $font-footnote; color: var(--label-2); margin: 4rpx 0 $spacing-lg; }

	.summary-grid {
		display: flex;
		flex-wrap: wrap;
		gap: $spacing-sm;
		margin-bottom: $spacing-lg;
	}
	.sg-cell {
		width: calc(50% - #{$spacing-sm} / 2);
		background: var(--fill-2);
		border-radius: $radius-md;
		padding: $spacing-md;
		text-align: center;
	}
	.sg-val { display: block; font-size: $font-headline; font-weight: 700; color: var(--label); }
	.sg-label { display: block; font-size: $font-caption1; color: var(--label-2); margin-top: 4rpx; }

	.pr-summary-box {
		background: var(--green-tint);
		border-radius: $radius-md;
		padding: $spacing-md;
		margin-bottom: $spacing-lg;
		.pr-summary-head { display: block; font-size: $font-footnote; font-weight: 700; color: var(--green); margin-bottom: $spacing-xs; }
		.pr-summary-row { display: flex; justify-content: space-between; padding: 4rpx 0; }
		.psr-name { font-size: $font-footnote; color: var(--label); font-weight: 500; }
		.psr-val { font-size: $font-footnote; color: var(--green); font-weight: 700; }
	}

	.summary-actions {
		display: flex;
		gap: $spacing-sm;
	}
	.btn-secondary {
		flex: 1;
		min-height: 88rpx;
		border-radius: $radius-md;
		background: var(--fill-2);
		display: flex; align-items: center; justify-content: center; gap: 8rpx;
		.btn-sec-text { font-size: $font-subhead; font-weight: 600; color: var(--accent-text); }
	}
	.btn-primary-done {
		flex: 1;
		@include primary-button;
		.btn-done-text { color: #ffffff; font-size: $font-subhead; font-weight: 600; }
	}
}
</style>
