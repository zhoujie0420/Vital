<template>
	<view class="page" :style="{ paddingTop: topPadding + 'px' }">
		<view class="nav-bar">
			<text class="nav-back" @tap="goBack">‹ 返回</text>
			<text class="nav-title">记录训练</text>
			<view class="nav-placeholder"></view>
		</view>

		<view class="card">
			<text class="card-label">选择动作</text>
			<scroll-view scroll-x class="cat-scroll" :show-scrollbar="false">
				<view class="cat-bar">
					<text v-for="cat in categories" :key="cat" class="cat-pill"
						:class="{ active: currentCategory === cat }" @tap="currentCategory = cat">
						{{ cat }}
					</text>
				</view>
			</scroll-view>

			<view class="exercise-grid">
				<view v-for="ex in filteredExercises" :key="ex.id" class="exercise-chip"
					:class="{ selected: selectedExercise && selectedExercise.id === ex.id }"
					@tap="selectExercise(ex)">
					<text class="exercise-name">{{ ex.name }}</text>
				</view>
			</view>
		</view>

		<!-- 组数记录 — Hevy/Strong 风格 -->
		<view class="card" v-if="selectedExercise">
			<view class="exercise-header">
				<view class="exercise-title-wrap">
					<text class="exercise-title">{{ selectedExercise.name }}</text>
					<text class="exercise-cat">{{ selectedExercise.category }}</text>
				</view>
				<text v-if="lastSets.length > 0" class="copy-prev-btn" @tap="applyLastSets">沿用上次</text>
			</view>

			<!-- 历史 PR 摘要栏 -->
			<view v-if="history && history.total_sessions > 0" class="pr-bar">
				<view class="pr-item">
					<text class="pr-val">{{ history.max_weight > 0 ? history.max_weight + 'kg' : '自重' }}</text>
					<text class="pr-label">历史最高</text>
				</view>
				<view class="pr-divider"></view>
				<view class="pr-item">
					<text class="pr-val">{{ history.estimated_1rm > 0 ? history.estimated_1rm + 'kg' : history.max_reps + '次' }}</text>
					<text class="pr-label">{{ history.estimated_1rm > 0 ? '预估 1RM' : '单组最多' }}</text>
				</view>
				<view class="pr-divider"></view>
				<view class="pr-item">
					<text class="pr-val">{{ history.total_sessions }}</text>
					<text class="pr-label">累计训练</text>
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

			<!-- 每组数据 -->
			<view v-for="(set, i) in sets" :key="i" class="set-row" :class="{ done: set.done }">
				<view class="col-set" @tap="removeSet(i)">
					<text class="set-num">{{ i + 1 }}</text>
				</view>
				<text class="col-prev set-prev" @tap="fillFromPrev(i)">{{ formatPrevSet(i) }}</text>
				<view class="col-weight">
					<input type="digit" v-model="set.weight" class="set-input" placeholder="0"
						:class="{ filled: set.weight !== '' }" />
				</view>
				<view class="col-reps">
					<input type="number" v-model="set.reps" class="set-input" placeholder="0"
						:class="{ filled: set.reps !== '' }" />
				</view>
				<view class="col-action">
					<view class="check-btn" :class="{ checked: set.done }" @tap="toggleSetDone(i)">
						<text class="check-icon">✓</text>
					</view>
				</view>
			</view>

			<view class="set-footer-row">
				<text class="set-hint">重量填 0 或留空即记为自重动作；点组号可删除</text>
			</view>

			<!-- 添加组 -->
			<view class="add-set-btn" @tap="addSet">
				<text class="add-set-text">+ 添加一组</text>
			</view>
		</view>

		<!-- 组间休息计时器 & 备注 -->
		<view class="card" v-if="selectedExercise">
			<view class="rest-header">
				<view class="rest-title-row">
					<AppleIcon name="timer" color="#0062CE" :size="30" />
					<text class="card-label rest-label">组间休息计时</text>
				</view>
				<text v-if="restRemaining > 0" class="rest-countdown">{{ formatTime(restRemaining) }}</text>
			</view>
			<view class="rest-controls">
				<view v-for="sec in [60, 90, 120]" :key="sec" class="rest-pill"
					:class="{ active: restTarget === sec && restRunning }" @tap="startRestTimer(sec)">
					<text>{{ sec }}s</text>
				</view>
				<view v-if="restRunning || restRemaining > 0" class="rest-pill rest-stop" @tap="stopRestTimer">
					<text>重置</text>
				</view>
			</view>

			<view class="notes-wrap">
				<input v-model="notes" class="notes-input" placeholder="添加训练备注（可选）" />
			</view>
		</view>

		<view class="bottom-action" v-if="selectedExercise">
			<view class="save-btn" :class="{ loading: saving }" @tap="saveWorkout">
				<text>{{ saving ? '保存中...' : '保存训练' }}</text>
			</view>
		</view>
	</view>
</template>

<script setup>
	import { ref, computed, onMounted, onUnmounted } from 'vue'
	import { getExercises, createWorkout, getExerciseHistory } from '../../api/workout'
	import { isLoggedIn as checkLoggedIn, requireLogin } from '../../utils/authGuard'
	import AppleIcon from '../../components/AppleIcon.vue'

	const topPadding = computed(() => {
		const app = getApp()
		return (app.globalData?.customBarHeight || 88) + 8
	})

	const saving = ref(false)
	const categories = ['全部', '胸部', '背部', '腿部', '肩部', '手臂', '核心']
	const currentCategory = ref('全部')
	const exercises = ref([])
	const selectedExercise = ref(null)
	const history = ref(null)
	const notes = ref('')

	const sets = ref([
		{ weight: '', reps: '', done: false },
		{ weight: '', reps: '', done: false },
		{ weight: '', reps: '', done: false }
	])

	// 组间休息计时器
	const restTarget = ref(90)
	const restRemaining = ref(0)
	const restRunning = ref(false)
	let restTimerId = null

	const lastSets = computed(() => history.value?.last_sets || [])

	const formatPrevSet = (idx) => {
		const prev = lastSets.value[idx]
		if (!prev) return '—'
		const w = prev.weight > 0 ? `${prev.weight}` : '自重'
		return `${w}×${prev.reps}`
	}

	const fillFromPrev = (idx) => {
		const prev = lastSets.value[idx]
		if (!prev) return
		sets.value[idx].weight = prev.weight > 0 ? String(prev.weight) : '0'
		sets.value[idx].reps = String(prev.reps)
	}

	const applyLastSets = () => {
		if (lastSets.value.length === 0) return
		sets.value = lastSets.value.map(s => ({
			weight: s.weight > 0 ? String(s.weight) : '0',
			reps: String(s.reps),
			done: false
		}))
		uni.showToast({ title: '已带入上次数据', icon: 'none' })
	}

	const addSet = () => {
		const last = sets.value[sets.value.length - 1]
		sets.value.push({
			weight: last ? last.weight : '',
			reps: last ? last.reps : '',
			done: false
		})
	}

	const removeSet = (idx) => {
		if (sets.value.length <= 1) return
		sets.value.splice(idx, 1)
	}

	const toggleSetDone = (idx) => {
		const next = !sets.value[idx].done
		sets.value[idx].done = next
		if (next && !restRunning.value) {
			startRestTimer(restTarget.value)
		}
	}

	const startRestTimer = (seconds) => {
		stopRestTimer()
		restTarget.value = seconds
		restRemaining.value = seconds
		restRunning.value = true
		restTimerId = setInterval(() => {
			if (restRemaining.value > 1) {
				restRemaining.value--
			} else {
				stopRestTimer()
				uni.showToast({ title: '休息结束，开始下一组！', icon: 'none' })
				// #ifdef MP-WEIXIN
				uni.vibrateShort && uni.vibrateShort()
				// #endif
			}
		}, 1000)
	}

	const stopRestTimer = () => {
		if (restTimerId) {
			clearInterval(restTimerId)
			restTimerId = null
		}
		restRunning.value = false
		restRemaining.value = 0
	}

	const formatTime = (sec) => {
		const m = Math.floor(sec / 60)
		const s = sec % 60
		return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
	}

	const filteredExercises = computed(() => {
		if (currentCategory.value === '全部') return exercises.value
		return exercises.value.filter(ex => ex.category === currentCategory.value)
	})

	const goBack = () => uni.navigateBack()

	const selectExercise = async (ex) => {
		selectedExercise.value = ex
		history.value = null
		notes.value = ''
		stopRestTimer()
		sets.value = [
			{ weight: '', reps: '', done: false },
			{ weight: '', reps: '', done: false },
			{ weight: '', reps: '', done: false }
		]
		if (!checkLoggedIn()) return
		try {
			const res = await getExerciseHistory(ex.id)
			if (selectedExercise.value?.id !== ex.id) return
			history.value = res.data || null
			if (history.value?.last_sets?.length > 0) {
				sets.value = history.value.last_sets.map(s => ({
					weight: s.weight > 0 ? String(s.weight) : '0',
					reps: String(s.reps),
					done: false
				}))
			}
		} catch (e) {}
	}

	const saveWorkout = async () => {
		if (!checkLoggedIn()) { requireLogin(); return }
		const validSets = sets.value
			.map(s => ({
				weight: s.weight === '' ? 0 : parseFloat(s.weight),
				reps: parseInt(s.reps, 10)
			}))
			.filter(s => !Number.isNaN(s.weight) && s.weight >= 0 && !Number.isNaN(s.reps) && s.reps > 0)

		if (validSets.length === 0) {
			uni.showToast({ title: '请至少填写一组有效次数', icon: 'none' }); return
		}
		saving.value = true
		try {
			const maxWeight = Math.max(...validSets.map(s => s.weight))
			const bestSet = validSets.find(s => s.weight === maxWeight) || validSets[0]
			await createWorkout({
				exercise_id: selectedExercise.value.id,
				workout_date: new Date().toISOString(),
				weight: maxWeight,
				sets: validSets.length,
				reps: bestSet.reps,
				set_details: validSets,
				rest_time: restTarget.value,
				notes: notes.value.trim()
			})
			stopRestTimer()
			uni.showToast({ title: '保存成功', icon: 'success' })
			setTimeout(() => uni.navigateBack(), 1000)
		} catch (e) {} finally { saving.value = false }
	}

	onMounted(async () => {
		try {
			const res = await getExercises('')
			exercises.value = res.data || []
		} catch (e) {}
	})

	onUnmounted(() => {
		stopRestTimer()
	})
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-xl;
	padding-bottom: 180rpx;
	min-height: 100vh;
	background: $color-bg;
}

.nav-bar {
	@include nav-bar;
	.nav-back { font-size: $font-callout; color: $color-primary; font-weight: 500; }
	.nav-title { font-size: $font-headline; font-weight: 600; color: $color-label; }
	.nav-placeholder { width: 80rpx; }
}

.card {
	@include card;
	margin-bottom: $spacing-md;
	.card-label { @include card-label; }
}

// --- Category Scroll ---
.cat-scroll {
	white-space: nowrap;
	margin: 0 -#{$spacing-xl};
	padding: 0 $spacing-xl;
	margin-bottom: $spacing-md;

	.cat-bar { display: inline-flex; gap: $spacing-sm; }

	.cat-pill {
		display: inline-block;
		padding: $spacing-xs $spacing-lg;
		border-radius: $radius-full;
		background: $color-fill;
		font-size: $font-footnote;
		color: $color-label-tertiary;
		font-weight: 500;
		transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1);

		&.active { background: var(--accent-fill); color: #ffffff; }
		&:active { transform: scale(0.94); }
	}
}

// --- Exercise Grid ---
.exercise-grid {
	display: flex;
	flex-wrap: wrap;
	gap: $spacing-sm;

	.exercise-chip {
		padding: $spacing-md $spacing-lg;
		border-radius: $radius-md;
		background: $color-fill;
		border: 2rpx solid transparent;
		transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1);

		&.selected { background: $color-primary-light; border-color: $color-primary; }
		&:active { transform: scale(0.94); }

		.exercise-name { font-size: $font-subhead; color: $color-label; font-weight: 500; }
	}
}

// --- Exercise Header ---
.exercise-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;

	.exercise-title-wrap {
		display: flex;
		align-items: center;
		gap: $spacing-sm;
	}
	.exercise-title {
		font-size: $font-headline;
		font-weight: 700;
		color: $color-primary;
	}
	.exercise-cat {
		font-size: $font-caption1;
		color: $color-label-quaternary;
		font-weight: 500;
		background: $color-fill;
		padding: 4rpx $spacing-md;
		border-radius: $spacing-xs;
	}
	.copy-prev-btn {
		font-size: $font-caption1;
		color: $color-primary;
		font-weight: 600;
		padding: 6rpx $spacing-md;
		background: $color-primary-light;
		border-radius: $radius-full;
	}
}

// --- PR Bar ---
.pr-bar {
	display: flex;
	align-items: center;
	justify-content: space-around;
	background: $color-fill;
	border-radius: $radius-md;
	padding: $spacing-md $spacing-sm;
	margin-bottom: $spacing-lg;

	.pr-item {
		text-align: center;
		flex: 1;
	}
	.pr-val {
		display: block;
		font-size: $font-subhead;
		font-weight: 700;
		color: $color-label;
		font-variant-numeric: tabular-nums;
	}
	.pr-label {
		display: block;
		font-size: $font-caption2;
		color: $color-label-quaternary;
		margin-top: 2rpx;
	}
	.pr-divider {
		width: 1rpx;
		height: 36rpx;
		background: $color-separator;
	}
}

// --- Set Table ---
.set-table-header {
	display: flex;
	align-items: center;
	padding: 0 0 $spacing-sm;
	border-bottom: 0.5rpx solid $color-separator;

	text {
		font-size: $font-caption2;
		font-weight: 600;
		color: $color-label-quaternary;
		text-transform: uppercase;
		letter-spacing: 1rpx;
	}
}

.col-set { width: 56rpx; text-align: center; }
.col-prev { width: 120rpx; text-align: center; }
.col-weight { flex: 1; text-align: center; }
.col-reps { flex: 1; text-align: center; }
.col-action { width: 64rpx; text-align: center; }

.set-row {
	display: flex;
	align-items: center;
	padding: $spacing-sm 0;
	border-bottom: 0.5rpx solid $color-separator;
	transition: background 0.2s ease;

	&.done {
		background: var(--accent-tint);
		border-radius: $radius-sm;
	}

	&:last-of-type {
		border-bottom: none;
	}

	.set-num {
		font-size: $font-subhead;
		font-weight: 700;
		color: $color-label-tertiary;
		text-align: center;
	}
	.set-prev {
		font-size: $font-caption1;
		color: $color-label-quaternary;
		text-align: center;
		font-variant-numeric: tabular-nums;
	}
}

.set-input {
	width: 100%;
	height: 64rpx;
	background: $color-fill;
	border-radius: $radius-sm;
	text-align: center;
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
	font-variant-numeric: tabular-nums;
	margin: 0 $spacing-xs;
	transition: all 0.2s ease;

	&.filled {
		background: $color-primary-light;
		color: $color-primary;
	}
}

.check-btn {
	width: 48rpx;
	height: 48rpx;
	border-radius: 50%;
	border: 2rpx solid $color-separator-opaque;
	display: flex;
	align-items: center;
	justify-content: center;
	margin: 0 auto;
	transition: all 0.2s cubic-bezier(0.16, 1, 0.3, 1);

	.check-icon {
		font-size: $font-caption1;
		color: transparent;
		font-weight: 700;
	}

	&.checked {
		background: var(--accent-fill);
		border-color: var(--accent-fill);

		.check-icon { color: #fff; }
	}

	&:active { transform: scale(0.9); }
}

.set-footer-row {
	padding-top: $spacing-sm;
	.set-hint {
		font-size: $font-caption2;
		color: $color-label-quaternary;
	}
}

// --- Add Set ---
.add-set-btn {
	padding: $spacing-md 0 $spacing-xs;
	text-align: center;
	@include press-effect;

	.add-set-text {
		font-size: $font-subhead;
		color: $color-primary;
		font-weight: 600;
	}
}

// --- Rest Timer & Notes ---
.rest-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-sm;

	.rest-title-row {
		display: flex;
		align-items: center;
		gap: $spacing-xs;
	}
	.rest-label { margin-bottom: 0; }
	.rest-countdown {
		font-size: $font-headline;
		font-weight: 700;
		color: var(--accent-text);
		font-variant-numeric: tabular-nums;
	}
}

.rest-controls {
	display: flex;
	gap: $spacing-sm;
	margin-bottom: $spacing-md;

	.rest-pill {
		flex: 1;
		text-align: center;
		padding: $spacing-sm 0;
		border-radius: $radius-md;
		background: $color-fill;
		font-size: $font-footnote;
		font-weight: 600;
		color: $color-label-tertiary;
		@include press-effect;

		&.active {
			background: var(--accent-fill);
			color: #ffffff;
		}
		&.rest-stop {
			background: $color-red-light;
			color: $color-red;
		}
	}
}

.notes-wrap {
	@include input-field;
	.notes-input {
		flex: 1;
		font-size: $font-subhead;
		color: $color-label;
	}
}

// --- Bottom Action ---
.bottom-action {
	@include bottom-action-bar;
	.save-btn { @include primary-button; }
}
</style>
