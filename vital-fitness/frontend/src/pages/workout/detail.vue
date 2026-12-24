<template>
	<view class="page">
		<TopSafeHeader :title="dayLabel || '训练详情'" show-back>
			<template #right>
				<text class="nav-action" @tap="goAdd">+ 添加</text>
			</template>
		</TopSafeHeader>

		<!-- 当日汇总概览条（训记风） -->
		<view v-if="workouts.length > 0" class="day-summary-card">
			<view class="ds-top">
				<text class="ds-title">{{ daySummary.session_title }}</text>
				<view class="ds-top-actions">
					<view class="ds-repeat-chip" @tap="repeatWorkout">
						<AppleIcon name="play" color="#ffffff" :size="20" />
						<text>再练一次</text>
					</view>
					<view class="ds-poster-chip" @tap="showPosterModal = true">
						<AppleIcon name="image" color="#0062CE" :size="24" />
						<text>海报</text>
					</view>
				</view>
			</view>
			<view class="ds-kpis">
				<view class="ds-kpi">
					<text class="ds-val tabular-nums">{{ daySummary.duration_seconds > 0 ? formatDuration(daySummary.duration_seconds) : '—' }}</text>
					<text class="ds-label">训练时长</text>
				</view>
				<view class="ds-divider"></view>
				<view class="ds-kpi">
					<text class="ds-val tabular-nums">{{ Math.round(daySummary.total_volume) }} kg</text>
					<text class="ds-label">有效容量</text>
				</view>
				<view class="ds-divider"></view>
				<view class="ds-kpi">
					<text class="ds-val tabular-nums">{{ daySummary.total_sets }} 组</text>
					<text class="ds-label">{{ daySummary.exercise_count }} 个动作</text>
				</view>
			</view>
		</view>

		<view class="workout-list">
			<view v-for="(w, i) in workouts" :key="w.id" class="workout-card">
				<view class="card-top">
					<view class="card-title-group">
						<text v-if="w.superset_group" class="card-superset">超级组 {{ w.superset_group }}</text>
						<text class="card-name">{{ w.exercise.name }}</text>
						<text v-if="w.duration_seconds > 0" class="card-duration">{{ Math.max(1, Math.round(w.duration_seconds / 60)) }} 分钟</text>
					</view>
					<view class="card-top-right">
						<text class="card-tut-pill" @tap.stop="openTutorial(w.exercise)">教学 ▶</text>
						<view class="card-badge">
							<text>{{ w.exercise.category }}</text>
						</view>
					</view>
				</view>
				<view class="card-stats">
					<view class="stat">
						<text class="stat-val">{{ w.weight > 0 ? w.weight : '自重' }}</text>
						<text v-if="w.weight > 0" class="stat-unit">kg</text>
					</view>
					<view class="stat-divider"></view>
					<view class="stat">
						<text class="stat-val">{{ w.sets }}</text>
						<text class="stat-unit">组</text>
					</view>
					<view class="stat-divider"></view>
					<view class="stat">
						<text class="stat-val">{{ w.reps }}</text>
						<text class="stat-unit">次</text>
					</view>
				</view>
				<view v-if="parseSetDetails(w).length > 0" class="set-chips" @tap="startEdit(w)">
					<text
						v-for="(s, idx) in parseSetDetails(w)"
						:key="idx"
						class="set-chip"
						:class="getSetChipCls(s)"
					>
						{{ getSetChipPrefix(parseSetDetails(w), idx) }}: {{ s.weight > 0 ? s.weight + 'kg' : '自重' }}×{{ s.reps }}{{ s.rpe > 0 ? ' @' + s.rpe : '' }}
					</text>
				</view>
				<text v-if="w.notes" class="card-notes">{{ w.notes }}</text>
				<view class="card-actions">
					<text class="action-link action-edit" @tap="startEdit(w)">编辑</text>
					<text class="action-link action-delete" @tap="confirmDelete(w)">删除</text>
				</view>
			</view>
		</view>

		<view v-if="workouts.length === 0" class="empty">
			<view class="empty-icon">
				<AppleIcon name="dumbbell" color="#8E8E93" :size="48" />
			</view>
			<text class="empty-title">当天暂无训练记录</text>
			<text class="empty-desc">点击右上角添加训练</text>
		</view>

		<!-- 逐组编辑弹窗 -->
		<view class="mask" v-if="showEdit" @tap="showEdit = false"></view>
		<view class="edit-sheet" v-if="showEdit">
			<view class="sheet-handle"></view>
			<view class="sheet-head-row">
				<text class="sheet-title">编辑 · {{ editExerciseName }}</text>
				<text class="sheet-tip">点击组号切换 W热身/D递减/F力竭</text>
			</view>

			<!-- 批量调整快捷条 -->
			<view class="batch-bar">
				<text class="batch-chip" @tap="batchAdjustWeight(-2.5)">全组 -2.5kg</text>
				<text class="batch-chip" @tap="batchAdjustWeight(2.5)">全组 +2.5kg</text>
				<text class="batch-chip" @tap="batchSyncFromFirst">按第1组同步正式组</text>
			</view>

			<view class="edit-set-head">
				<text class="esh-col esh-idx">组别</text>
				<text class="esh-col esh-w">重量 (kg)</text>
				<text class="esh-col esh-r">次数</text>
				<text class="esh-col esh-rpe">RPE</text>
				<text class="esh-col esh-del"></text>
			</view>

			<scroll-view scroll-y class="edit-set-scroll">
				<view v-for="(s, idx) in editSets" :key="idx" class="edit-set-row">
					<view
						class="edit-set-badge"
						:class="getSetChipCls(s)"
						@tap="cycleEditSetType(idx)"
					>
						<text>{{ getSetChipPrefix(editSets, idx) }}</text>
					</view>
					<input
						type="digit"
						v-model="s.weight"
						class="edit-set-input"
						placeholder="0"
					/>
					<input
						type="number"
						v-model="s.reps"
						class="edit-set-input"
						placeholder="10"
					/>
					<input
						type="digit"
						v-model="s.rpe"
						class="edit-set-input rpe-input"
						placeholder="选填"
					/>
					<text
						class="edit-set-del"
						:class="{ disabled: editSets.length <= 1 }"
						@tap="removeEditSet(idx)"
					>✕</text>
				</view>
			</scroll-view>

			<view class="edit-add-set" @tap="addEditSet">
				<text>+ 添加一组</text>
			</view>

			<view class="sheet-field">
				<text class="sheet-label">备注</text>
				<view class="sheet-input-wrap">
					<input v-model="editForm.notes" placeholder="可选" class="sheet-input" />
				</view>
			</view>

			<view class="sheet-actions">
				<view class="sheet-cancel" @tap="showEdit = false">
					<text>取消</text>
				</view>
				<view class="sheet-save" @tap="saveEdit">
					<text>保存修改</text>
				</view>
			</view>
		</view>

		<!-- 战报海报弹窗 -->
		<WorkoutPosterModal
			:visible="showPosterModal"
			:summary="daySummary"
			@close="showPosterModal = false"
		/>

		<!-- 动作标准教学与视频示范弹窗 -->
		<ExerciseTutorialModal
			:visible="showTutorial"
			:exercise="tutorialExercise"
			@close="showTutorial = false"
		/>
	</view>
</template>

<script>
	import { getWorkouts, updateWorkout, deleteWorkout } from '../../api/workout'
	import { summarizeWorkoutDay, formatDurationLabel, getSetBadge, nextSetType, normalizeSetType } from '../../utils/workoutSession'
	import AppleIcon from '../../components/AppleIcon.vue'
	import WorkoutPosterModal from '../../components/WorkoutPosterModal.vue'
	import ExerciseTutorialModal from '../../components/ExerciseTutorialModal.vue'
	import TopSafeHeader from '../../components/TopSafeHeader.vue'

	export default {
		components: { AppleIcon, WorkoutPosterModal, ExerciseTutorialModal, TopSafeHeader },
		data() {
			return {
				date: '',
				workouts: [],
				showEdit: false,
				showPosterModal: false,
				showTutorial: false,
				tutorialExercise: null,
				editingId: null,
				editExerciseName: '',
				editSets: [],
				editForm: { notes: '' }
			}
		},
		computed: {
			topPadding() {
				const app = getApp()
				return (app.globalData?.customBarHeight || 88) + 8
			},
			dayLabel() {
				if (!this.date) return ''
				const d = new Date(this.date + 'T00:00:00')
				const today = new Date()
				const yesterday = new Date(today)
				yesterday.setDate(yesterday.getDate() - 1)
				if (d.toDateString() === today.toDateString()) return '今天的训练'
				if (d.toDateString() === yesterday.toDateString()) return '昨天的训练'
				return (d.getMonth() + 1) + '月' + d.getDate() + '日训练'
			},
			daySummary() {
				return summarizeWorkoutDay(this.date, this.workouts)
			}
		},
		onLoad(opts) { this.date = opts.date || '' },
		onShow() { this.load() },
		methods: {
			formatDuration(sec) { return formatDurationLabel(sec) },
			openTutorial(ex) {
				if (!ex) return
				this.tutorialExercise = ex
				this.showTutorial = true
			},
			goBack() { uni.navigateBack() },
			goAdd() { uni.navigateTo({ url: '/pages/workout/add' + (this.date ? '?date=' + this.date : '') }) },
			async load() {
				if (!this.date) return
				try {
					const res = await getWorkouts({ page: 1, page_size: 200 })
					const all = res.data || []
					this.workouts = all.filter(w => {
						const d = new Date(w.workout_date)
						const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
						return key === this.date
					})
				} catch (e) {}
			},
			parseSetDetails(w) {
				if (!w || !w.set_details) return []
				try {
					const arr = JSON.parse(w.set_details)
					return Array.isArray(arr) ? arr : []
				} catch (e) {
					return []
				}
			},
			getSetChipPrefix(sets, idx) {
				return getSetBadge(sets, idx).text
			},
			getSetChipCls(s) {
				if (s?.set_type === 'warmup') return 'chip-warmup'
				if (s?.set_type === 'dropset') return 'chip-dropset'
				if (s?.set_type === 'failure') return 'chip-failure'
				return ''
			},
			repeatWorkout() {
				if (!this.workouts || this.workouts.length === 0) return
				const payload = {
					sessionTitle: this.daySummary.session_title || '自由训练',
					items: this.workouts.map(w => {
						const parsed = this.parseSetDetails(w)
						const sets = parsed.length > 0
							? parsed.map(s => ({
								weight: Number(s.weight || 0),
								reps: Number(s.reps || 10),
								set_type: normalizeSetType(s.set_type)
							}))
							: Array.from({ length: Math.max(1, w.sets || 1) }, () => ({
								weight: Number(w.weight || 0),
								reps: Number(w.reps || 10),
								set_type: 'normal'
							}))
						return {
							exercise: w.exercise || { id: w.exercise_id, name: '训练动作', category: '' },
							restTime: w.rest_time || 90,
							sets
						}
					})
				}
				try {
					uni.setStorageSync('vital_repeat_workout_v1', JSON.stringify(payload))
				} catch (e) {}
				uni.navigateTo({ url: '/pages/workout/add?repeat=1' })
			},
			startEdit(w) {
				this.editingId = w.id
				this.editExerciseName = w.exercise?.name || '训练动作'
				const parsed = this.parseSetDetails(w)
				if (parsed.length > 0) {
					this.editSets = parsed.map(s => ({
						weight: String(s.weight ?? 0),
						reps: String(s.reps ?? 10),
						set_type: normalizeSetType(s.set_type),
						rpe: s.rpe > 0 ? String(s.rpe) : ''
					}))
				} else {
					const cnt = Math.max(1, w.sets || 1)
					this.editSets = Array.from({ length: cnt }, () => ({
						weight: String(w.weight ?? 0),
						reps: String(w.reps ?? 10),
						set_type: 'normal',
						rpe: ''
					}))
				}
				this.editForm = { notes: w.notes || '' }
				this.showEdit = true
			},
			cycleEditSetType(idx) {
				if (!this.editSets[idx]) return
				this.editSets[idx].set_type = nextSetType(this.editSets[idx].set_type)
			},
			addEditSet() {
				const last = this.editSets[this.editSets.length - 1] || { weight: '0', reps: '10', set_type: 'normal' }
				this.editSets.push({
					weight: String(last.weight ?? '0'),
					reps: String(last.reps ?? '10'),
					set_type: last.set_type === 'warmup' ? 'normal' : last.set_type
				})
			},
			removeEditSet(idx) {
				if (this.editSets.length <= 1) return
				this.editSets.splice(idx, 1)
			},
			batchAdjustWeight(delta) {
				this.editSets = this.editSets.map(s => {
					const cur = parseFloat(s.weight) || 0
					const next = Math.max(0, Math.round((cur + delta) * 10) / 10)
					return { ...s, weight: String(next) }
				})
			},
			batchSyncFromFirst() {
				const firstNormal = this.editSets.find(s => s.set_type !== 'warmup') || this.editSets[0]
				if (!firstNormal) return
				this.editSets = this.editSets.map(s => {
					if (s.set_type === 'warmup') return s
					return { ...s, weight: String(firstNormal.weight ?? '0'), reps: String(firstNormal.reps ?? '10') }
				})
				uni.showToast({ title: '已同步全部正式组', icon: 'none' })
			},
			async saveEdit() {
				const validSets = []
				for (const s of this.editSets) {
					const w = s.weight === '' || s.weight === null ? 0 : parseFloat(s.weight)
					const r = parseInt(s.reps, 10)
					if (!Number.isNaN(w) && w >= 0 && r > 0) {
						const item = {
							weight: w,
							reps: r,
							set_type: s.set_type === 'normal' ? '' : s.set_type
						}
						const rpeVal = s.rpe ? parseFloat(s.rpe) : 0
						if (rpeVal >= 5 && rpeVal <= 10) {
							item.rpe = rpeVal
						}
						validSets.push(item)
					}
				}
				if (validSets.length === 0) {
					uni.showToast({ title: '请至少保留一组有效的重量和次数', icon: 'none' })
					return
				}
				try {
					await updateWorkout(this.editingId, {
						set_details: validSets,
						notes: this.editForm.notes
					})
					uni.showToast({ title: '更新成功', icon: 'success' })
					this.showEdit = false
					this.load()
				} catch (e) {}
			},
			confirmDelete(w) {
				uni.showModal({
					title: '确认删除',
					content: `删除「${w.exercise.name}」这条记录？`,
					success: async (res) => {
						if (res.confirm) {
							try {
								await deleteWorkout(w.id)
								uni.showToast({ title: '已删除', icon: 'success' })
								this.load()
							} catch (e) {}
						}
					}
				})
			}
		}
	}
</script>

<style lang="scss" scoped>
@import '../../styles/variables.scss';

.page {
	padding: 0 $spacing-xl;
	padding-bottom: 40rpx;
	min-height: 100vh;
	background: $color-bg;
}

.nav-action {
	font-size: $font-footnote;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 8rpx 18rpx;
	border-radius: $radius-full;
	font-weight: 600;
}

// --- Day Summary Card ---
.day-summary-card {
	@include card;
	padding: $spacing-lg;
	margin-bottom: $spacing-md;
}

.ds-top {
	display: flex;
	justify-content: space-between;
	align-items: center;
	margin-bottom: $spacing-md;
}

.ds-title {
	font-size: $font-headline;
	font-weight: 700;
	color: $color-label;
}

.ds-top-actions {
	display: flex;
	align-items: center;
	gap: 12rpx;
}

.ds-repeat-chip {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	padding: 8rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-fill);
	color: #ffffff;
	font-size: $font-caption1;
	font-weight: 600;
	@include press-effect;
}

.ds-poster-chip {
	display: inline-flex;
	align-items: center;
	gap: 6rpx;
	background: var(--accent-tint);
	padding: 8rpx 18rpx;
	border-radius: $radius-full;
	@include press-effect;
	text {
		font-size: $font-caption1;
		font-weight: 600;
		color: var(--accent-text);
	}
}

.ds-kpis {
	display: flex;
	align-items: center;
	padding-top: $spacing-sm;
	border-top: 0.5rpx solid $color-separator;
}

.ds-kpi {
	flex: 1;
	text-align: center;
	.ds-val { display: block; font-size: $font-subhead; font-weight: 700; color: $color-label; }
	.ds-label { display: block; font-size: 20rpx; color: $color-label-quaternary; margin-top: 2rpx; }
}

.ds-divider {
	width: 1rpx;
	height: 36rpx;
	background: $color-separator;
}

// --- Workout Card ---
.workout-card {
	@include card;
	margin-bottom: $spacing-sm;

	.card-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: $spacing-md;

		.card-title-group {
			display: flex;
			align-items: baseline;
			gap: $spacing-sm;
		}
		.card-name {
			font-size: $font-headline;
			font-weight: 600;
			color: $color-label;
		}
		.card-duration {
			font-size: $font-caption1;
			color: var(--label-2);
			font-weight: 500;
		}
		.card-badge {
			padding: 6rpx $spacing-md;
			border-radius: $spacing-xs;
			font-size: $font-caption1;
			font-weight: 500;
			background: $color-primary-light;
			color: $color-primary;
		}
	}

	.card-stats {
		display: flex;
		align-items: center;
		gap: $spacing-lg;
		margin-bottom: $spacing-md;

		.stat {
			display: flex;
			align-items: baseline;
			gap: 4rpx;

			.stat-val {
				font-size: 44rpx;
				font-weight: 700;
				color: $color-label;
				font-variant-numeric: tabular-nums;
			}
			.stat-unit {
				font-size: $font-caption1;
				color: $color-label-quaternary;
			}
		}

		.stat-divider {
			width: 1rpx;
			height: 32rpx;
			background: $color-separator;
		}
	}

	.set-chips {
		display: flex;
		flex-wrap: wrap;
		gap: $spacing-xs;
		margin-bottom: $spacing-md;

		.set-chip {
			padding: 4rpx $spacing-sm;
			border-radius: $spacing-xs;
			background: $color-fill;
			color: $color-label-tertiary;
			font-size: $font-caption2;
			font-weight: 500;
			font-variant-numeric: tabular-nums;

			&.chip-warmup { background: rgba(255, 149, 0, 0.14); color: $color-orange; }
			&.chip-dropset { background: rgba(175, 82, 222, 0.14); color: #AF52DE; }
			&.chip-failure { background: rgba(255, 59, 48, 0.14); color: $color-red; }
		}
	}

	.card-notes {
		display: block;
		font-size: $font-footnote;
		color: $color-label-quaternary;
		margin-bottom: $spacing-md;
		line-height: 1.5;
	}

	.card-actions {
		display: flex;
		gap: $spacing-lg;
		padding-top: $spacing-md;
		border-top: 0.5rpx solid $color-separator;

		.action-link {
			font-size: $font-subhead;
			font-weight: 500;
			padding: $spacing-xs 0;

			&.action-edit { color: $color-primary; }
			&.action-delete { color: $color-red; }
			&:active { opacity: 0.5; }
		}
	}
}

.empty {
	@include empty-state;
}

// --- Edit Sheet ---
.mask {
	position: fixed;
	top: 0; left: 0; right: 0; bottom: 0;
	background: rgba(0, 0, 0, 0.35);
	z-index: 100;
}

.edit-sheet {
	position: fixed;
	bottom: 0;
	left: 0;
	right: 0;
	background: $color-bg-elevated;
	border-radius: $radius-xl $radius-xl 0 0;
	padding: $spacing-md $spacing-xl $spacing-2xl;
	padding-bottom: calc(#{$spacing-2xl} + env(safe-area-inset-bottom));
	z-index: 101;

	.sheet-handle {
		width: 72rpx;
		height: 8rpx;
		background: $color-fill-tertiary;
		border-radius: 4rpx;
		margin: 0 auto $spacing-lg;
	}

	.sheet-title {
		display: block;
		font-size: $font-title3;
		font-weight: 700;
		color: $color-label;
		text-align: center;
		margin-bottom: $spacing-xl;
	}
}

.sheet-head-row {
	display: flex;
	align-items: baseline;
	justify-content: space-between;
	gap: $spacing-sm;
	margin-bottom: $spacing-md;
}

.sheet-tip {
	font-size: 22rpx;
	color: $color-label-quaternary;
}

.edit-set-head {
	display: flex;
	align-items: center;
	gap: 12rpx;
	padding: 0 8rpx 10rpx;
	font-size: 22rpx;
	color: $color-label-quaternary;
	font-weight: 600;
}

.esh-idx { width: 72rpx; text-align: center; }
.esh-w { flex: 1; text-align: center; }
.esh-r { flex: 1; text-align: center; }
.esh-del { width: 52rpx; }

.edit-set-scroll {
	max-height: 440rpx;
	margin-bottom: $spacing-sm;
}

.edit-set-row {
	display: flex;
	align-items: center;
	gap: 12rpx;
	margin-bottom: 12rpx;
}

.edit-set-badge {
	width: 72rpx;
	height: 68rpx;
	border-radius: 14rpx;
	background: $color-fill;
	color: $color-label;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: $font-footnote;
	font-weight: 700;

	&.chip-warmup { background: rgba(255, 149, 0, 0.16); color: #D97706; }
	&.chip-dropset { background: rgba(175, 82, 222, 0.16); color: #9333EA; }
	&.chip-failure { background: rgba(255, 59, 48, 0.16); color: #DC2626; }
}

.edit-set-input {
	flex: 1;
	height: 68rpx;
	background: $color-fill;
	border-radius: 14rpx;
	text-align: center;
	font-size: $font-subhead;
	font-weight: 600;
	color: $color-label;
	font-variant-numeric: tabular-nums;
}

.edit-set-del {
	width: 52rpx;
	text-align: center;
	font-size: 28rpx;
	color: $color-label-quaternary;

	&.disabled { opacity: 0.25; }
}

.edit-add-set {
	text-align: center;
	padding: 16rpx;
	border-radius: 16rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: $font-footnote;
	font-weight: 600;
	margin-bottom: $spacing-md;
}

.edit-row-group {
	display: flex;
	gap: $spacing-sm;
	margin-bottom: $spacing-lg;
}

.edit-row {
	flex: 1;

	.edit-label {
		display: block;
		font-size: $font-caption2;
		color: $color-label-quaternary;
		font-weight: 500;
		margin-bottom: $spacing-xs;
		text-align: center;
	}
}

.edit-input-wrap {
	display: flex;
	align-items: center;
	justify-content: center;
	background: $color-fill;
	border-radius: $radius-md;
	padding: $spacing-md $spacing-sm;
	border: 1.5rpx solid transparent;
	transition: all 0.2s ease;

	&:focus-within {
		background: var(--bg-cell);
		border-color: var(--accent);
	}

	.edit-input {
		width: 80rpx;
		text-align: center;
		font-size: $font-headline;
		font-weight: 700;
		color: $color-label;
		font-variant-numeric: tabular-nums;
	}
	.edit-suffix {
		font-size: $font-caption1;
		color: $color-label-quaternary;
		font-weight: 500;
		margin-left: 4rpx;
	}
}

.sheet-field {
	margin-bottom: $spacing-md;

	.sheet-label {
		display: block;
		font-size: $font-footnote;
		color: $color-label-quaternary;
		font-weight: 500;
		margin-bottom: $spacing-xs;
	}
	.sheet-input-wrap {
		@include input-field;
	}
	.sheet-input {
		flex: 1;
		font-size: $font-body;
		color: $color-label;
	}
}

.sheet-actions {
	display: flex;
	gap: $spacing-md;
	margin-top: $spacing-md;

	.sheet-cancel, .sheet-save {
		flex: 1;
		text-align: center;
		padding: $spacing-lg 0;
		border-radius: $radius-md;
		font-size: $font-callout;
		font-weight: 600;
	}
	.sheet-cancel {
		background: $color-fill;
		color: $color-label-tertiary;
	}
	.sheet-save {
		@include primary-button;
	}
}

.card-superset {
	font-size: 20rpx;
	font-weight: 700;
	padding: 4rpx 12rpx;
	border-radius: 999rpx;
	background: rgba(175, 82, 222, 0.14);
	color: #AF52DE;
}

.esh-rpe {
	width: 96rpx;
	text-align: center;
}

.rpe-input {
	max-width: 96rpx;
}

.card-top-right {
	display: flex;
	align-items: center;
	gap: 10rpx;
	flex-shrink: 0;
}

.card-tut-pill {
	font-size: 20rpx;
	font-weight: 700;
	color: var(--accent-text);
	background: var(--accent-tint);
	padding: 6rpx 14rpx;
	border-radius: 999rpx;
	@include press-effect;
}

.batch-bar {
	display: flex;
	align-items: center;
	gap: 12rpx;
	margin-bottom: 18rpx;
	flex-wrap: wrap;
}

.batch-chip {
	padding: 8rpx 18rpx;
	border-radius: 999rpx;
	background: var(--accent-tint);
	color: var(--accent-text);
	font-size: 22rpx;
	font-weight: 600;
	@include press-effect;
}
</style>
